package vault

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

const registryFile = "backup-destinations.json"

var invalidPolicy = errors.New("invalid or ambiguous backup destination")

type profile struct {
	Name, Repo, Protection, Priority string
	LastDrill                        string
	Epoch                            int
	Serial                           uint32
	Capacity                         uint64
	Reserve                          int
	Automatic, Legacy, Retired       bool
	Verifier, Protected              []byte
}
type registry struct {
	Version, Next int
	Drives        []profile
}
type suggestion struct {
	Name, VolumeSerial, Protection, Priority, Fit string
	VolumeBytes                                   uint64
	ReserveMiB                                    int
	Automatic                                     bool
}
type Destination struct {
	LastSeen   string `json:"lastSeen"`
	LastDrill  string `json:"lastDrill"`
	Name       string `json:"name"`
	ID         string `json:"id"`
	Connected  bool   `json:"connected"`
	Protection string `json:"protection"`
	Priority   string `json:"priority"`
	LastCheck  string `json:"lastCheck"`
	Result     string `json:"result"`
	Automatic  bool   `json:"automatic"`
	Problem    string `json:"problem"`
}

func (v Vault) reserve() int { return max(16, v.profile.Reserve) }
func (v Vault) fits(k binding, dir string, n int64) bool {
	d, current, e := v.device(k)
	return e == nil && dir == current && n <= int64(d.FreeMiB-v.reserve())<<20
}
func (v Vault) registry() (registry, error) {
	r := registry{Version: 1}
	e := marker.Read(v.local(registryFile), &r)
	if os.IsNotExist(e) {
		if !v.legacy() {
			return r, nil
		}
		k, err := v.binding()
		if err != nil {
			return r, err
		}
		if _, a := os.Lstat(v.local(keyFile)); a == nil {
			if _, b := os.Lstat(v.local(driveFile)); !os.IsNotExist(b) {
				return r, invalidPolicy
			}
		}
		mode := "readable"
		if k.Key != "" {
			mode = "key"
		}
		return registry{Version: 1, Drives: []profile{{Name: "Original", Repo: k.Repo, Serial: k.Serial, Protection: mode, Priority: "all", Reserve: 16, Legacy: true, Automatic: true}}}, nil
	}
	if e != nil || r.Version != 1 || r.Next < 0 || len(r.Drives) == 0 {
		return r, invalidPolicy
	}
	seen := map[uint32]bool{}
	ids := map[string]bool{}
	for _, p := range r.Drives {
		if !valid(p.Repo, 32) || p.Serial == 0 || seen[p.Serial] || ids[p.Repo] || p.Reserve < 16 || p.Reserve > 1<<20 || p.Priority != "all" && p.Priority != "high" || p.Protection != "key" && p.Protection != "password" && p.Protection != "readable" || (p.Protection == "password") != (len(p.Verifier) == 16) {
			return r, invalidPolicy
		}
		seen[p.Serial] = true
		ids[p.Repo] = true
		child := v
		child.profile = p
		k, err := child.binding()
		if err != nil || k.Repo != p.Repo || k.Serial != p.Serial || (k.Key != "") != (p.Protection == "key") {
			return r, invalidPolicy
		}
	}
	return r, nil
}
func (v Vault) available(r registry) ([]Volume, error) {
	var plan struct {
		Version      int
		Destinations []suggestion
	}
	raw, e := read(v.local("backup-destinations.pending.json"), 65536)
	if !os.IsNotExist(e) {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if e != nil || dec.Decode(&plan) != nil || dec.Decode(new(any)) != io.EOF || plan.Version != 1 {
			return nil, invalidPolicy
		}
	}
	suggestions := map[string]suggestion{}
	for _, s := range plan.Destinations {
		id := strings.ToUpper(s.VolumeSerial)
		if !valid(id, 8) || suggestions[id].Name != "" || s.VolumeBytes == 0 || s.Name == "" || s.Automatic || s.Fit != "skip-oversize" || s.ReserveMiB < 16 || s.ReserveMiB > 1<<20 || s.Priority != "all" && s.Priority != "high" || s.Protection != "password" && s.Protection != "readable" {
			return nil, invalidPolicy
		}
		suggestions[id] = s
	}
	devices := v.list()
	seen := map[uint32]int{}
	for _, p := range r.Drives {
		seen[p.Serial]++
	}
	for _, d := range devices {
		seen[d.serial]++
	}
	out := []Volume{}
	for _, d := range devices {
		if seen[d.serial] != 1 || d.serial == 0 {
			continue
		}
		if s, ok := suggestions[fmt.Sprintf("%08X", d.serial)]; ok {
			if s.VolumeBytes != d.capacity {
				continue
			}
			d.Suggestion = s.Name
			d.Protection = s.Protection
			d.Priority = s.Priority
			d.reserve = s.ReserveMiB
		}
		out = append(out, d)
	}
	return out, nil
}
func (v Vault) Select(id string) (Vault, error) {
	r, e := v.registry()
	if e != nil {
		return v, e
	}
	if id == "" && len(r.Drives) == 0 {
		return v, nil
	}
	for _, p := range r.Drives {
		if !p.Retired && (p.Repo == id || id == "" && len(r.Drives) == 1) {
			v.profile = p
			return v, nil
		}
	}
	return v, invalidPolicy
}
func (v Vault) Dashboard(id string, enabled bool) (Status, error) {
	return v.dashboard(id, enabled, true)
}

// Monitor avoids walking a readable drive for routine sensor checks.
func (v Vault) Monitor() (Status, error) { return v.dashboard("", true, false) }
func (v Vault) dashboard(id string, enabled, measure bool) (Status, error) {
	r, e := v.registry()
	if e != nil {
		return Status{}, e
	}
	var destinations []Destination
	for _, p := range r.Drives {
		if p.Retired {
			continue
		}
		if id == "" {
			id = p.Repo
		}
		child := v
		child.profile = p
		s := child.Status()
		seen := s.LastCheck
		var previous string
		if marker.Read(child.local("last-seen.json"), &previous) == nil && previous > seen {
			seen = previous
		}
		if s.Connected {
			seen = time.Now().UTC().Format(time.RFC3339)
		}
		destinations = append(destinations, Destination{Name: p.Name, ID: p.Repo, Connected: s.Connected, Protection: p.Protection, Priority: p.Priority, LastCheck: s.LastCheck, Result: s.Result, Automatic: p.Automatic && enabled, Problem: s.Problem, LastSeen: seen, LastDrill: p.LastDrill})
	}
	child := v
	if id != "" {
		child, e = v.Select(id)
		if e != nil {
			return Status{}, e
		}
	}
	s := child.Status()
	s.Enrolled = id != ""
	s.Automatic = s.Automatic && enabled
	s.Destinations = destinations
	if !measure {
		return s, nil
	}
	if s.Connected {
		s.Contents = child.contents(s)
	}
	s.Volumes, e = v.available(r)
	s.Coverage = child.Coverage()
	if e != nil {
		s.Problem = "Check the private destination suggestions before enrollment."
		s.Volumes = []Volume{}
	}
	for _, p := range r.Drives {
		if p.Retired {
			continue
		}
		other := v
		other.profile = p
		l, err := other.ledger()
		if err != nil {
			continue
		}
		for _, g := range s.Coverage.Groups {
			for j, item := range g.Items {
				saved, ok := l.Saved[filepath.Join(g.Folder, item.Name)]
				if ok && saved.Epoch == p.Epoch && saved.Size == item.Bytes && saved.Modified == item.Modified && (p.Repo != id || item.Saved) {
					g.Items[j].Copies++
				}
			}
		}
	}
	return s, nil
}
func verifier(password, repo string) []byte {
	b := make([]byte, 16)
	archiveKey(password, []byte(repo)).Encrypt(b, b)
	return b
}

// AllowsOutbound checks local credentials without exposing them to callers.
// It never visits the drives or derives an archive key. A broken registry
// or unreadable saved password prevents sending the request.
func (v Vault) AllowsOutbound(body []byte) bool {
	r, err := v.registry()
	if err != nil {
		return false
	}
	for _, p := range r.Drives {
		if p.Protection == "key" {
			child := v
			child.profile = p
			k, err := child.binding()
			if err != nil || k.Key == "" || bytes.Contains(body, []byte(k.Key)) {
				return false
			}
		}
		if len(p.Protected) == 0 {
			continue
		}
		raw, err := unprotect(p.Protected)
		if err != nil || len(raw) == 0 {
			return false
		}
		// json.Marshal escapes quotes, control characters and HTML delimiters.
		encoded, err := json.Marshal(string(raw))
		found := err != nil || bytes.Contains(body, raw) || bytes.Contains(body, encoded[1:len(encoded)-1])
		clear(raw)
		clear(encoded)
		if found {
			return false
		}
	}
	return true
}

func (v Vault) Unlock(pass string) (Vault, error) {
	if v.profile.Protection != "password" {
		return v, nil
	}
	if pass == "" && len(v.profile.Protected) > 0 {
		raw, e := unprotect(v.profile.Protected)
		if e != nil {
			return v, e
		}
		pass = string(raw)
		clear(raw)
	}
	if pass == "" || len(pass) > 256 || subtle.ConstantTimeCompare(verifier(pass, v.profile.Repo), v.profile.Verifier) != 1 {
		return v, invalidArchive
	}
	v.password = pass
	return v, nil
}
func (v Vault) Register(device, name, mode, priority, pass string, reserve int, enabled, remember bool) error {
	lock, e := runlock.Acquire(v.local("registry-lock"))
	if e != nil {
		return e
	}
	defer lock.Release()
	r, e := v.registry()
	if e != nil {
		return e
	}
	devices, e := v.available(r)
	if e != nil {
		return e
	}
	for _, d := range devices {
		if d.ID != device {
			continue
		}
		if priority == "" {
			priority = "all"
		}
		if d.Suggestion != "" {
			if mode != d.Protection || priority != d.Priority {
				return invalidPolicy
			}
			name = d.Suggestion
			reserve = d.reserve
		}
		if name == "" {
			name = fmt.Sprintf("Drive %d", len(r.Drives)+1)
		}
		if len(name) > 96 || priority != "high" && priority != "all" || reserve < 0 || reserve > 1<<20 || mode != "password" && mode != "readable" && mode != "key" {
			return invalidPolicy
		}
		p := profile{Name: name, Repo: randomID(), Serial: d.serial, Capacity: d.capacity, Priority: priority, Protection: mode, Reserve: max(16, reserve)}
		if mode == "password" {
			if len([]rune(pass)) < 12 || len(pass) > 256 || strings.ContainsRune(pass, 0) {
				return invalidPolicy
			}
			p.Verifier = verifier(pass, p.Repo)
			if remember {
				p.Protected, e = protect([]byte(pass))
				if e != nil {
					return e
				}
			}
		}
		if len(r.Drives) == 1 && r.Drives[0].Legacy && !enabled {
			r.Drives[0].Automatic = false
		}
		child := v
		child.profile = p
		if _, e = subdir(v.state, "destinations", p.Repo); e != nil {
			return e
		}
		if e = child.Enroll(device, mode == "key"); e != nil {
			return e
		}
		if mode == "password" {
			k, e := child.binding()
			if e != nil {
				return e
			}
			_, dir, e := child.device(k)
			if e != nil {
				return e
			}
			if e = create(filepath.Join(dir, "RESTORE.txt"), []byte(guide)); e != nil {
				return e
			}
		}
		r.Drives = append(r.Drives, p)
		return marker.Write(v.local(registryFile), r)
	}
	return invalidPolicy
}
func (v Vault) Configure(id, action, pass string, enabled bool) error {
	lock, e := runlock.Acquire(v.local("registry-lock"))
	if e != nil {
		return e
	}
	defer lock.Release()
	r, e := v.registry()
	if e != nil {
		return e
	}
	if !enabled && len(r.Drives) == 1 && r.Drives[0].Legacy {
		r.Drives[0].Automatic = false
	}
	for i := range r.Drives {
		p := &r.Drives[i]
		if p.Repo != id || p.Retired {
			continue
		}
		switch action {
		case "enable", "remember":
			if p.Protection == "password" {
				child := v
				child.profile = *p
				if _, e = child.Unlock(pass); e != nil {
					return e
				}
				if pass != "" {
					p.Protected, e = protect([]byte(pass))
					if e != nil {
						return e
					}
				}
			} else if action == "remember" {
				return invalidPolicy
			}
			if action == "enable" {
				p.Automatic = true
			}
		case "confirm-drill":
			child := v
			child.profile = *p
			if child.last().ID == "" {
				return invalidPolicy
			}
			p.LastDrill = time.Now().UTC().Format(time.RFC3339)
		case "disable", "retire", "forget":
			p.Automatic = false
			if action != "disable" {
				p.Protected = nil
			}
			p.Retired = action == "retire"
		case "high", "all":
			p.Priority = action
		default:
			return invalidPolicy
		}
		return marker.Write(v.local(registryFile), r)
	}
	return invalidPolicy
}

// Select one connected repository per waking. Persist the turn before
// attempting a write so a full or faulty device cannot starve another.
func (v Vault) Next(now time.Time) (Vault, error) {
	lock, e := runlock.Acquire(v.local("registry-lock"))
	if e != nil {
		return v, e
	}
	defer lock.Release()
	r, e := v.registry()
	if e != nil {
		return v, e
	}
	for n := range r.Drives {
		i := (r.Next + n) % len(r.Drives)
		p := r.Drives[i]
		if p.Retired || !p.Automatic {
			continue
		}
		child := v
		child.profile = p
		if !child.Status().Connected {
			continue
		}
		last, _ := time.Parse(time.RFC3339, child.Coverage().Scanned)
		if !child.Due(now) && now.Sub(last) < time.Hour {
			continue
		}
		r.Next = (i + 1) % len(r.Drives)
		if e = marker.Write(v.local(registryFile), r); e != nil {
			return v, e
		}
		return child.Unlock("")
	}
	return v, os.ErrNotExist
}

// Changing the passphrase starts a fresh generation and disables automatic
// writes until the user explicitly opts in again. Old archives stay intact.
func (v Vault) ChangePassword(id, current, next string) error {
	if len([]rune(next)) < 12 || len(next) > 256 || strings.ContainsRune(next, 0) || current == "" || current == next {
		return invalidPolicy
	}
	lock, e := runlock.Acquire(v.local("registry-lock"))
	if e != nil {
		return e
	}
	defer lock.Release()
	r, e := v.registry()
	if e != nil {
		return e
	}
	for i, p := range r.Drives {
		if p.Repo != id || p.Retired || p.Protection != "password" {
			continue
		}
		child := v
		child.profile = p
		if _, e = child.Unlock(current); e != nil {
			return e
		}
		p.Automatic = false
		if len(p.Protected) > 0 {
			p.Protected, e = protect([]byte(next))
			if e != nil {
				return e
			}
		}
		p.Verifier = verifier(next, id)
		p.Epoch++
		r.Drives[i] = p
		return marker.Write(v.local(registryFile), r)
	}
	return invalidPolicy
}

// The registry lock serializes all media writers with policy changes.
// Reject stale selections made before acquiring it.
func (v Vault) writer() (*runlock.Lock, error) {
	lock, e := runlock.Acquire(filepath.Join(v.state, "registry-lock"))
	if e != nil {
		return nil, e
	}
	if v.profile.Repo != "" {
		root := v
		root.profile = profile{}
		fresh, err := root.Select(v.profile.Repo)
		if err != nil || fresh.profile.Epoch != v.profile.Epoch || fresh.profile.Priority != v.profile.Priority || (len(fresh.profile.Protected) > 0) != (len(v.profile.Protected) > 0) || fresh.profile.Automatic != v.profile.Automatic || fresh.profile.Protection != v.profile.Protection {
			lock.Release()
			return nil, invalidPolicy
		}
	}
	return lock, nil
}
