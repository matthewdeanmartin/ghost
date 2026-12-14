// Package vault stores readable or encrypted identity snapshots. Only enrollment creates
// a repository. No API accepts a filesystem path from the browser.
package vault

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

const memory = "continuity.v1.json"

var names = []string{"buddha_nature.md", "days.md", "digest.md", "digests.md", memory}

const Feature = "identity_backup"
const maxFile = 32 << 20
const driveFile = "identity-drive.json"
const keyFile = "identity-recovery.key"

type Volume struct {
	Suggestion string `json:"suggestion"`
	Protection string `json:"protection"`
	Priority   string `json:"priority"`
	capacity   uint64
	reserve    int
	ID         string `json:"id"`
	Drive      string `json:"drive"`
	FreeMiB    int    `json:"freeMiB"`
	root       string
	serial     uint32
}
type Snapshot struct {
	ID      string `json:"id"`
	When    string `json:"when"`
	Files   int    `json:"files"`
	Changed int    `json:"changed"`
	Memory  bool   `json:"memory"`
	Bytes   int64  `json:"bytes"`
}
type Status struct {
	Contents     Contents      `json:"contents"`
	Remembered   bool          `json:"remembered"`
	Manual       ManualStatus  `json:"manual"`
	KeyPath      string        `json:"keyPath"`
	Destinations []Destination `json:"destinations"`
	Password     bool          `json:"password"`
	HighOnly     bool          `json:"highOnly"`
	Reserve      int           `json:"reserve"`

	Coverage   Coverage   `json:"coverage"`
	Encrypted  bool       `json:"encrypted"`
	Volumes    []Volume   `json:"volumes"`
	History    []Snapshot `json:"history"`
	Enrolled   bool       `json:"enrolled"`
	Connected  bool       `json:"connected"`
	Drive      string     `json:"drive"`
	Repository string     `json:"repository"`
	FreeMiB    int        `json:"freeMiB"`
	Automatic  bool       `json:"automatic"`
	LastCheck  string     `json:"lastCheck"`
	Result     string     `json:"result"`
	Problem    string     `json:"problem"`
}
type binding struct {
	Serial uint32
	Repo   string
	Key    string
}
type manifest struct {
	Parent string
	Snapshot
	Objects   map[string]string
	Checksums map[string]string `json:",omitempty"`
}
type receipt struct{ When, Result, ID string }
type Vault struct {
	profile  profile
	password string

	state string
	list  func() []Volume
}

func Open(state string) Vault { return Vault{state: state, list: volumes} }
func (v Vault) local(name string) string {
	if v.profile.Repo != "" && !v.profile.Legacy {
		return filepath.Join(v.state, "destinations", v.profile.Repo, name)
	}
	return filepath.Join(v.state, name)
}
func (v Vault) Enrolled() bool {
	if v.profile.Repo != "" {
		return true
	}
	if _, e := os.Stat(v.local(registryFile)); e == nil {
		r, e := v.registry()
		return e == nil && len(r.Drives) > 0
	}
	return v.legacy()
}
func (v Vault) legacy() bool {
	for _, name := range []string{keyFile, driveFile} {
		if _, err := os.Lstat(v.local(name)); !os.IsNotExist(err) {
			return true
		}
	}
	return false
}
func (v Vault) binding() (binding, error) {
	if _, err := os.Lstat(v.local(keyFile)); !os.IsNotExist(err) {
		return loadKey(v.local(keyFile))
	}
	var k binding
	b, err := read(v.local(driveFile), 4096)
	if err != nil || json.Unmarshal(b, &k) != nil || k.Key != "" || !valid(k.Repo, 32) || k.Serial == 0 {
		return binding{}, errors.New("invalid drive registration")
	}
	return k, nil
}
func randomID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func valid(s string, n int) bool { _, e := hex.DecodeString(s); return e == nil && len(s) == n }
func secure(path string) bool {
	_, ok := checkedPath(path)
	return ok
}

func checkedPath(path string) (string, bool) {
	resolved, err := filepath.EvalSymlinks(path)
	return resolved, err == nil && samePath(filepath.Clean(resolved), filepath.Clean(path))
}
func read(path string, limit int64) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > limit || !secure(path) {
		return nil, errors.New("invalid or oversized file")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(b)) != st.Size() {
		return nil, errors.New("incomplete read")
	}
	return b, nil
}

// Every published object, snapshot, and key is create-only. A short write
// leaves an unreferenced object and never replaces an earlier generation.
func create(path string, b []byte) error {
	if !secure(filepath.Dir(path)) {
		return errors.New("unsafe parent")
	}
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	return errors.Join(e, f.Close())
}
func loadKey(path string) (binding, error) {
	var k binding
	data, e := read(path, 4096)
	if e != nil || json.Unmarshal(data, &k) != nil || !valid(k.Repo, 32) || !valid(k.Key, 64) || k.Serial == 0 {
		return k, errors.New("invalid recovery key")
	}
	return k, nil
}
func (k binding) cipher() cipher.AEAD {
	raw, _ := hex.DecodeString(k.Key)
	block, _ := aes.NewCipher(raw)
	a, _ := cipher.NewGCM(block)
	return a
}
func (k binding) put(dir, file string, data []byte) error {
	sealed := data
	if k.Key != "" {
		a := k.cipher()
		nonce := make([]byte, a.NonceSize())
		if _, e := rand.Read(nonce); e != nil {
			return e
		}
		sealed = a.Seal(nonce, nonce, data, []byte(k.Repo+"/"+file))
	}
	path := filepath.Join(dir, file)
	if !strings.HasSuffix(file, ".snapshot") {
		return create(path, sealed)
	}
	pending := path + ".pending"
	if err := create(pending, sealed); err != nil {
		return err
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return errors.New("snapshot already exists")
	}
	return publish(pending, path)
}
func (k binding) get(dir, file string) ([]byte, error) {
	raw, e := read(filepath.Join(dir, file), maxFile+64)
	if k.Key == "" {
		return raw, e
	}
	a := k.cipher()
	n := a.NonceSize()
	if e != nil || len(raw) < n {
		return nil, errors.New("missing or invalid backup object")
	}
	return a.Open(nil, raw[:n], raw[n:], []byte(k.Repo+"/"+file))
}
func (v Vault) independent(d Volume) bool {
	// Compare canonical spellings so an 8.3 alias cannot hide nesting.
	state, ok := checkedPath(v.state)
	root, safe := checkedPath(d.root)
	if !ok || !safe || !filepath.IsAbs(state) || !filepath.IsAbs(root) {
		return false
	}
	for _, pair := range [][2]string{{root, state}, {state, root}} {
		rel, err := filepath.Rel(pair[0], pair[1])
		if err == nil && filepath.IsLocal(rel) {
			return false
		}
	}
	return true
}
func (v Vault) Enroll(id string, encrypted bool) error {
	lock, e := runlock.Acquire(v.local("vault-lock"))
	if e != nil {
		return e
	}
	defer lock.Release()
	if v.legacy() {
		return errors.New("already enrolled")
	}
	for _, d := range v.list() {
		if d.ID != id || v.profile.Repo != "" && (d.serial != v.profile.Serial || d.capacity != v.profile.Capacity) || !v.independent(d) {
			continue
		}
		k := binding{Serial: d.serial, Repo: v.profile.Repo}
		if k.Repo == "" {
			k.Repo = randomID()
		}
		registration := driveFile
		if encrypted {
			k.Key = randomID() + randomID()
			registration = keyFile
		}
		base := filepath.Join(d.root, "GhostBackup")
		if e := os.Mkdir(base, 0700); e != nil && !os.IsExist(e) {
			return e
		}
		if !secure(base) {
			return errors.New("unsafe location")
		}
		dir := filepath.Join(base, k.Repo)
		if e := os.Mkdir(dir, 0700); e != nil {
			return e
		}
		if e := k.put(dir, "identity.v1", []byte(k.Repo)); e != nil {
			return e
		}
		if marker, e := k.get(dir, "identity.v1"); e != nil || string(marker) != k.Repo {
			return errors.New("cannot verify repository marker")
		}
		data, _ := json.Marshal(k)
		return create(v.local(registration), data)
	}
	return errors.New("removable device unavailable")
}
func (v Vault) device(k binding) (Volume, string, error) {
	devices := v.list()
	count := 0
	for _, d := range devices {
		if d.serial == k.Serial {
			count++
		}
	}
	if count != 1 || v.profile.Repo != "" && (v.profile.Repo != k.Repo || v.profile.Serial != k.Serial) {
		return Volume{}, "", errors.New("ambiguous or missing device")
	}
	for _, d := range devices {
		if v.profile.Capacity != 0 && d.capacity != v.profile.Capacity {
			continue
		}
		if d.serial != k.Serial || !v.independent(d) {
			continue
		}
		dir := filepath.Join(d.root, "GhostBackup", k.Repo)
		if b, e := k.get(dir, "identity.v1"); e == nil && string(b) == k.Repo {
			return d, dir, nil
		}
	}
	return Volume{}, "", errors.New("enrolled drive or marker missing")
}
func (k binding) manifest(dir, id string) (manifest, error) {
	var m manifest
	if !valid(id, 32) {
		return m, errors.New("invalid snapshot ID")
	}
	data, e := k.get(dir, id+".snapshot")
	if e != nil || json.Unmarshal(data, &m) != nil || m.ID != id || m.Files != len(m.Objects) || m.Files < 2 || m.Files > len(names) {
		return m, errors.New("snapshot failed authentication")
	}
	for i, name := range names {
		hash, ok := m.Objects[name]
		if (!ok && i < 2) || (ok && !valid(hash, 32)) {
			return m, errors.New("invalid file list")
		}
	}
	return m, nil
}
func (k binding) verify(dir string, m manifest) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range names {
		if id, ok := m.Objects[name]; ok {
			var b []byte
			var e error
			if k.Key == "" {
				b, e = read(filepath.Join(dir, "Identity", id, name), maxFile)
				if e == nil && fmt.Sprintf("%x", sha256.Sum256(b)) != m.Checksums[name] {
					return nil, errors.New("identity checksum mismatch")
				}
			} else {
				b, e = k.get(dir, id+".data")
			}
			if e != nil {
				return nil, e
			}
			files[name] = b
		}
	}
	if len(files) != len(m.Objects) {
		return nil, errors.New("unexpected source")
	}
	return files, nil
}
func history(dir string, k binding) ([]Snapshot, error) {
	parents := map[string]string{}
	rows := []Snapshot{}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return rows, e
	}
	for _, ent := range entries {
		id, ok := strings.CutSuffix(ent.Name(), ".snapshot")
		if !ok {
			continue
		}
		m, e := k.manifest(dir, id)
		if e != nil {
			return rows, e
		}
		parents[id] = m.Parent
		m.Memory = m.Objects[memory] != ""
		rows = append(rows, m.Snapshot)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].When > rows[j].When })
	for i, r := range rows {
		parent := ""
		if i+1 < len(rows) {
			parent = rows[i+1].ID
		}
		if parents[r.ID] != parent {
			return nil, errors.New("snapshot chain incomplete")
		}
	}
	return rows, nil
}

func contains(rows []Snapshot, id string) bool {
	for _, row := range rows {
		if row.ID == id {
			return true
		}
	}
	return id == ""
}
func (v Vault) checkDevice(k binding, dir string) error {
	_, current, e := v.device(k)
	if e != nil || current != dir {
		return errors.New("backup device changed")
	}
	return nil
}
func (v Vault) last() receipt {
	var r receipt
	if b, e := read(v.local("identity-check.json"), 4096); e == nil {
		_ = json.Unmarshal(b, &r)
	}
	return r
}

// Due uses a successful check on this host's local calendar day. Sleeping
// through several days still causes only one check on the next wake.
func (v Vault) Due(now time.Time) bool {
	r := v.last()
	last, e := time.Parse(time.RFC3339, r.When)
	return e != nil || r.Result == "failed" || last.In(now.Location()).Format(time.DateOnly) != now.Format(time.DateOnly)
}
func (v Vault) Status() Status {
	s := Status{Remembered: len(v.profile.Protected) > 0, Password: v.profile.Protection == "password", HighOnly: v.profile.Priority == "high", Reserve: v.reserve(), Automatic: v.profile.Automatic, Volumes: v.list(), History: []Snapshot{}, Enrolled: v.profile.Repo != "" || v.legacy()}
	if !s.Enrolled {
		return s
	}
	r := v.last()
	s.LastCheck = r.When
	s.Result = r.Result
	k, e := v.binding()
	if e != nil {
		s.Problem = "Drive registration or recovery key unreadable."
		return s
	}
	s.Encrypted = k.Key != "" || s.Password
	s.Repository = k.Repo
	if k.Key != "" {
		s.KeyPath, _ = filepath.Rel(v.state, v.local(keyFile))
	}
	d, dir, e := v.device(k)
	if e != nil {
		s.Problem = "Connect the enrolled drive. Check its identity marker if already attached."
		return s
	}
	s.Connected = true
	s.Drive = d.Drive
	s.FreeMiB = d.FreeMiB
	if s.Password {
		s.Encrypted = true
		s.History, e = v.archiveHistory(dir)
		if e != nil {
			s.Problem = "Incomplete archive history."
		}
		return s
	}
	s.History, e = history(dir, k)
	if e != nil {
		s.Problem = "Snapshot history failed verification."
	} else if !contains(s.History, r.ID) {
		s.Problem = "Latest receipt does not match this drive."
	}
	return s
}
func (v Vault) sources(prev manifest) (map[string][]byte, error) {
	data := map[string][]byte{}
	for i, name := range names {
		if name == memory {
			path := filepath.Join(v.state, "ghost.db")
			st, err := os.Lstat(path)
			if os.IsNotExist(err) && prev.Objects[name] == "" {
				continue
			}
			if err != nil || !st.Mode().IsRegular() || !secure(path) {
				return nil, errors.New("missing or unsafe memory database")
			}
			for _, suffix := range []string{"-wal", "-shm", "-journal"} {
				if _, err := os.Lstat(path + suffix); !os.IsNotExist(err) && !secure(path+suffix) {
					return nil, errors.New("unsafe database sidecar")
				}
			}
			b, err := store.ExportContinuity(path)
			if err != nil || len(b) > maxFile {
				return nil, errors.New("memory export failed or exceeds size limit")
			}
			data[name] = b
			continue
		}
		b, e := read(filepath.Join(v.state, name), maxFile)
		if os.IsNotExist(e) && i >= 2 && prev.Objects[name] == "" {
			continue
		}
		if e != nil || len(bytes.TrimSpace(b)) == 0 {
			return nil, errors.New("identity file missing, empty, linked or unreadable")
		}
		data[name] = b
	}
	return data, nil
}
func (v Vault) Run() (string, error) {
	writer, err := v.writer()
	if err != nil {
		return "", err
	}
	defer writer.Release()
	lock, e := runlock.Acquire(v.local("vault-lock"))
	if e != nil {
		return "", e
	}
	defer lock.Release()
	return v.runLocked()
}
func (v Vault) runLocked() (string, error) {
	result, id, e := v.copy()
	r := v.last()
	if e != nil {
		result = "failed"
	} else {
		r.ID = id
		r.When = time.Now().UTC().Format(time.RFC3339)
	}
	r.Result = result
	data, _ := json.Marshal(r)
	// Only the host's current status cache is replaceable.
	path := v.local("identity-check.json")
	tmp := path + "." + randomID()
	if err := create(tmp, data); err != nil {
		return "", err
	}
	return result, errors.Join(e, os.Rename(tmp, path))
}
func (v Vault) copy() (string, string, error) {
	k, e := v.binding()
	if e != nil {
		return "", "", e
	}
	drive, dir, e := v.device(k)
	if e != nil {
		return "", "", e
	}
	if v.profile.Repo != "" {
		_ = marker.Write(v.local("last-seen.json"), time.Now().UTC().Format(time.RFC3339))
	}
	if v.profile.Protection == "password" {
		return v.copyPassword(k, drive, dir)
	}
	rows, e := history(dir, k)
	if e != nil {
		return "", "", e
	}
	var prev manifest
	if len(rows) > 0 {
		prev, e = k.manifest(dir, rows[0].ID)
		if e != nil {
			return "", "", e
		}
	}
	if last := v.last(); !contains(rows, last.ID) {
		return "", "", errors.New("drive history differs from last receipt")
	}
	old, e := k.verify(dir, prev)
	if e != nil {
		return "", "", e
	}
	data, e := v.sources(prev)
	if e != nil {
		return "", "", e
	}
	m := manifest{Parent: prev.ID, Snapshot: Snapshot{ID: randomID(), When: time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z"), Files: len(data)}, Objects: map[string]string{}}
	if m.When <= prev.When {
		return "", "", errors.New("clock reversed")
	}
	if k.Key == "" {
		m.Checksums = map[string]string{}
	}
	if v.profile.Repo != "" {
		need := int64(2 << 20)
		for name, b := range data {
			if !bytes.Equal(b, old[name]) {
				need += int64(len(b)) + 128<<10
			}
		}
		if need > 2<<20 && !v.fits(k, dir, need) {
			return "", "", errors.New("insufficient space for complete identity")
		}
	}
	for name, b := range data {
		if k.Key == "" {
			m.Checksums[name] = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		m.Bytes += int64(len(b))
		if bytes.Equal(b, old[name]) {
			m.Objects[name] = prev.Objects[name]
			continue
		}
		m.Changed++
		obj := randomID()
		if e = v.checkDevice(k, dir); e != nil {
			return "", "", e
		}
		if v.profile.Repo != "" && !v.fits(k, dir, int64(len(b))+2<<20) {
			return "", "", errors.New("insufficient space")
		}
		if k.Key == "" {
			obj = m.ID
			folder, err := subdir(dir, "Identity", obj)
			if err != nil {
				return "", "", err
			}
			e = create(filepath.Join(folder, name), b)
		} else {
			e = k.put(dir, obj+".data", b)
		}
		if e != nil {
			return "", "", e
		}
		m.Objects[name] = obj
	}
	again, e := v.sources(m)
	if e != nil || !reflect.DeepEqual(data, again) {
		return "", "", errors.New("source changed during backup")
	}
	if m.Changed == 0 {
		return "unchanged", prev.ID, nil
	}
	restored, e := k.verify(dir, m)
	if e != nil || !reflect.DeepEqual(data, restored) {
		return "", "", errors.New("verification failed")
	}
	if e = v.checkDevice(k, dir); e != nil {
		return "", "", e
	}
	raw, _ := json.Marshal(m)
	if e = k.put(dir, m.ID+".snapshot", raw); e != nil {
		return "", "", e
	}
	check, e := k.manifest(dir, m.ID)
	if e != nil || !reflect.DeepEqual(m, check) {
		return "", "", errors.New("invalid snapshot readback")
	}
	return "created", m.ID, nil
}

// Recover accepts a repository directory and an independently held key.
// It never needs the original installation, volume serial, or live state.
func Recover(dir, key, id, out string) error {
	var k binding
	var e error
	if key == "" {
		marker, err := read(filepath.Join(dir, "identity.v1"), 128)
		if err != nil || !valid(string(marker), 32) {
			return errors.New("readable repository marker missing or encrypted repository requires --key")
		}
		k.Repo = string(marker)
	} else {
		k, e = loadKey(key)
		if e != nil {
			return e
		}
	}
	if id == "latest" {
		rows, err := history(dir, k)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return errors.New("no snapshots found")
		}
		id = rows[0].ID
	}
	m, e := k.manifest(dir, id)
	if e != nil {
		return e
	}
	files, e := k.verify(dir, m)
	if e != nil {
		return e
	}
	return restoreIdentity(files, out)
}
func restoreIdentity(files map[string][]byte, out string) error {
	out, e := filepath.Abs(out)
	if e != nil || !secure(filepath.Dir(out)) {
		return errors.New("unsafe restore parent")
	}
	if e = os.Mkdir(out, 0700); e != nil {
		return fmt.Errorf("choose a new output directory: %w", e)
	}
	if payload, ok := files[memory]; ok {
		delete(files, memory)
		path := filepath.Join(out, "ghost.db")
		if e = create(path, nil); e != nil {
			return e
		}
		db, err := store.Open(path)
		if err != nil {
			return err
		}
		if err = errors.Join(db.ImportContinuity(payload), db.Close()); err != nil {
			return err
		}
		restored, err := store.ExportContinuity(path)
		if err != nil || !bytes.Equal(restored, payload) {
			return errors.New("restored memory did not match snapshot")
		}
	}
	for name, b := range files {
		if e = create(filepath.Join(out, name), b); e != nil {
			return e
		}
	}
	return nil
}
