package web

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/chat"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type ChatIndex struct {
	Profiles []chat.Profile     `json:"profiles"`
	Resident string             `json:"resident"`
	Threads  []store.ChatThread `json:"threads"`
}
type ChatDetail struct {
	Turns []store.ChatTurn `json:"turns"`
	Cache string           `json:"cache"`
}
type ChatRequest struct {
	ID        string `json:"id"`
	Thread    string `json:"thread"`
	Model     string `json:"model"`
	Prompt    string `json:"prompt"`
	Character bool   `json:"character"`
	Thinking  bool   `json:"thinking"`
	Mode      string `json:"mode"`
}
type ChatRead struct {
	ID string `json:"id"`
}
type ChatNotice struct {
	Unread int `json:"unread"`
}
type chatWorker struct {
	mu   sync.Mutex
	live store.ChatTurn
}

var chatID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

func (s *Server) v1Chat(r *http.Request) (any, error) {
	threads, err := s.Store.ChatThreads(r.Context())
	if err != nil {
		return nil, err
	}
	policy, err := advisor.Policy(r.Context(), s.Cfg, s.Store)
	if err != nil {
		return nil, err
	}
	if policy.Mode == "cloud" {
		p := cloudProfile(policy.Model)
		return ChatIndex{[]chat.Profile{p}, p.ID, threads}, nil
	}
	p, _ := chat.Resident(r.Context(), s.Cfg.Model.BaseURL)
	profiles := chat.Profiles
	if !s.Cfg.ManagedModel() {
		profiles = []chat.Profile{}
		if p.ID != "" {
			profiles = append(profiles, p)
		}
	}
	return ChatIndex{profiles, p.ID, threads}, nil
}
func (s *Server) v1ChatNotice(r *http.Request) (any, error) {
	n, err := s.Store.ChatUnread(r.Context())
	return ChatNotice{n}, err
}
func (s *Server) v1ChatThread(r *http.Request) (any, error) {
	thread := r.URL.Query().Get("id")
	if _, err := sourceID(thread); err != nil {
		return nil, err
	}
	turns, err := s.Store.ChatTurns(r.Context(), thread)
	if err != nil {
		return nil, err
	}
	cache := "No reply yet"
	if n := len(turns); n > 0 {
		s.chat.mu.Lock()
		live := s.chat.live
		s.chat.mu.Unlock()
		last := &turns[n-1]
		if last.ID == live.ID && last.Status == "generating" {
			*last = live
		}
		cache = "Shared slot occupancy unknown"
		if strings.HasPrefix(last.Model, "cloud-") {
			cache = "OpenRouter"
		} else if last.Status != "generating" {
			seed := chat.SlotSeed(r.Context(), s.Cfg.Model.BaseURL)
			if seed >= 0 {
				cache = "Outside the active slot"
				if seed == last.Seed {
					cache = "In the active slot"
				}
			}
		}
	}
	return ChatDetail{turns, cache}, nil
}

func (s *Server) markChatRead(w http.ResponseWriter, r *http.Request) error {
	if err := s.Store.ReadChat(r.Context(), r.FormValue("id")); err != nil {
		return err
	}
	return wrote(w)
}
func cloudProfile(provider string) chat.Profile {
	return chat.Profile{ID: "cloud-" + provider, Name: advisor.Model(provider), File: provider}
}
func (s *Server) sendChat(w http.ResponseWriter, r *http.Request) error {
	if !s.Cfg.HasModel() {
		return errors.New("chat is disabled in the go-only profile")
	}
	id, thread, prompt := r.FormValue("id"), r.FormValue("thread"), strings.TrimSpace(r.FormValue("prompt"))
	p, ok := chat.Find(r.FormValue("model"))
	policy, err := advisor.Policy(r.Context(), s.Cfg, s.Store)
	if err != nil {
		return err
	}
	if policy.Mode == "cloud" {
		p = cloudProfile(policy.Model)
		ok = r.FormValue("model") == p.ID
	}
	waking, sourceErr := sourceID(thread)
	if sourceErr != nil {
		return sourceErr
	}
	if !ok || !chatID.MatchString(id) || prompt == "" || len(prompt) > 48000 {
		return errors.New("choose a supported model and enter a message under 48 KB")
	}
	mode := r.FormValue("mode")
	if mode != "auto" && mode != "stream" && mode != "background" {
		return errors.New("unknown delivery mode")
	}
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	exists, err := s.Store.ChatExists(r.Context(), id)
	if err != nil {
		return err
	}
	if exists {
		return wrote(w)
	}
	if s.chat.live.ID != "" {
		return errors.New("another chat reply is generating")
	}
	source, err := s.recordedContext(r.Context(), waking)
	if err != nil {
		return err
	}
	lock, err := runlock.Acquire(s.Cfg.LockDir())
	if err != nil {
		return fmt.Errorf("shared model is reserved: %w", err)
	}
	history, err := s.Store.ChatTurns(r.Context(), thread)
	if err != nil {
		lock.Release()
		return err
	}
	t := store.ChatTurn{ID: id, Thread: thread, Model: p.ID, Prompt: prompt, Seed: int64(rand.Uint32N(2147483646)) + 1, Status: "generating", Started: time.Now().UnixMilli(), Cached: -1, Slow: mode == "background" || mode == "auto" && p.Rate < chat.Profiles[0].Rate}
	if r.FormValue("character") == "true" {
		source.Character = s.chatCharacter(r.Context(), prompt, uint64(t.Seed))
	}
	if err = s.Store.StartChat(r.Context(), t); err != nil {
		lock.Release()
		return err
	}
	s.chat.live = t
	go s.runChat(p, t, history, source, r.FormValue("thinking") == "true", lock)
	return wrote(w)
}
func (s *Server) runChat(p chat.Profile, t store.ChatTurn, history []store.ChatTurn, source chat.Source, thinking bool, lock *runlock.Lock) {
	defer lock.Release()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	base := s.Cfg.Model.BaseURL
	var err error
	if strings.HasPrefix(p.ID, "cloud-") {
		client := model.New("", "", 1536, 0.7, 90*time.Second)
		advisor.Attach(client, s.Store, p.File, "chat")
		err = chat.GenerateCloud(ctx, client, history, source, &t)
	} else {
		var resident chat.Profile
		resident, err = chat.Resident(ctx, base)
		switched := false
		if err == nil && resident.ID != p.ID {
			if !s.Cfg.ManagedModel() {
				err = errors.New("choose the resident model on this machine")
			} else {
				err = chat.Switch(ctx, base, p)
			}
			switched = err == nil
		}
		if err == nil {
			err = chat.Generate(ctx, base, p, thinking, history, source, &t, func() { s.chat.mu.Lock(); s.chat.live = t; s.chat.mu.Unlock() })
		}
		if switched {
			restore, done := context.WithTimeout(context.Background(), 2*time.Minute)
			restoreErr := chat.Switch(restore, base, resident)
			done()
			if restoreErr != nil {
				t.Problem += " Could not restore " + resident.Name + ": " + restoreErr.Error()
			}
		}
	}
	t.Status = "complete"
	if err != nil {
		t.Status = "failed"
		t.Problem = strings.TrimSpace(t.Problem + " " + err.Error())
		if t.Elapsed == 0 {
			t.Elapsed = time.Now().UnixMilli() - t.Started
		}
	}
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if err := s.Store.FinishChat(context.Background(), t); err != nil {
		s.logf("saving chat reply: %v", err)
	}
	s.chat.live = store.ChatTurn{}
}
