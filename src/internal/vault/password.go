package vault

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
)

const guide = "Use a trusted copy of Ghost Restore or 7-Zip on a clean computer.\r\nOpen dated .7z files with your passphrase. Ignore .pending files. Dates are UTC.\r\nIdentity archives contain complete generations. Keep continuity.v1.json with its documents.\r\nFiles archives contain changes only. Look backwards from the desired date for each file.\r\nGhostIndex.json lists the batch. Missing batches may mean missing versions.\r\nExtract into a new private folder. Never execute programs from this drive.\r\n"

type record struct {
	Epoch        int
	Index        index
	File, Digest string
	Bytes        int64
}

func (v Vault) records() ([]record, error) {
	var list []record
	e := marker.Read(v.local("archives.json"), &list)
	if os.IsNotExist(e) {
		return nil, nil
	}
	for _, r := range list {
		if !filepath.IsLocal(r.File) || filepath.Base(r.File) != r.File || r.Index.Repo != v.profile.Repo {
			return nil, invalidArchive
		}
	}
	return list, e
}
func (v Vault) archiveHistory(dir string) ([]Snapshot, error) {
	rows := []Snapshot{}
	list, e := v.records()
	if e != nil {
		return rows, e
	}
	for _, r := range list {
		path := filepath.Join(dir, r.File)
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Size() != r.Bytes || !secure(path) {
			return rows, invalidArchive
		}
		if r.Index.Kind != "Identity" {
			continue
		}
		s := Snapshot{ID: r.Index.ID, When: r.Index.When, Files: len(r.Index.Files), Changed: len(r.Index.Files)}
		for _, m := range r.Index.Files {
			s.Bytes += m.Size
			s.Memory = s.Memory || m.Name == memory
		}
		rows = append(rows, s)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].When > rows[j].When })
	if !contains(rows, v.last().ID) {
		return rows, invalidArchive
	}
	return rows, nil
}
func newIndex(k binding, kind string) index {
	return index{Version: 1, Repo: k.Repo, ID: randomID(), When: time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z"), Kind: kind}
}
func fileDigest(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, io.LimitReader(f, householdLimit+3<<20))
	return fmt.Sprintf("%x", h.Sum(nil)), e
}
func (v Vault) commitArchive(k binding, dir string, idx index, open opener, stable func() bool) (string, error) {
	records, e := v.records()
	if e != nil {
		return "", e
	}
	if n := len(records); n > 0 {
		last := records[n-1].Index
		if last.When >= idx.When {
			return "", invalidArchive
		}
		idx.Parent = last.ID
	}
	size := int64(2 << 20)
	for _, m := range idx.Files {
		size += m.Size
	}
	if !v.fits(k, dir, size) || v.password == "" {
		return "", invalidArchive
	}
	when, _ := time.Parse(time.RFC3339Nano, idx.When)
	name := when.Format("20060102-150405.000000000") + "-" + idx.ID + ".7z"
	final := filepath.Join(dir, name)
	tmp := final + ".pending"
	f, e := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	hash := sha256.New()
	if e = errors.Join(idx.write(io.MultiWriter(f, hash), v.password, open), f.Sync(), f.Close()); e != nil {
		return "", e
	}
	got, e := readArchive(tmp, v.password, func(_ member, r io.Reader) error { _, err := io.Copy(io.Discard, r); return err })
	if e != nil || !reflect.DeepEqual(got, idx) || !stable() {
		return "", invalidArchive
	}
	sum, e := fileDigest(tmp)
	if e != nil || sum != fmt.Sprintf("%x", hash.Sum(nil)) || v.checkDevice(k, dir) != nil {
		return "", invalidArchive
	}
	if e = publish(tmp, final); e != nil {
		return "", e
	}
	st, e := os.Stat(final)
	if e != nil {
		return "", e
	}
	return name, marker.Write(v.local("archives.json"), append(records, record{v.profile.Epoch, idx, name, sum, st.Size()}))
}
func (v Vault) copyPassword(k binding, _ Volume, dir string) (string, string, error) {
	if v.password == "" {
		return "", "", invalidArchive
	}
	if _, e := v.archiveHistory(dir); e != nil {
		return "", "", e
	}
	records, e := v.records()
	if e != nil {
		return "", "", e
	}
	var old record
	for _, r := range records {
		if r.Index.Kind == "Identity" {
			old = r
		}
	}
	prev := manifest{Objects: map[string]string{}}
	for _, m := range old.Index.Files {
		prev.Objects[m.Name] = old.Index.ID
	}
	data, e := v.sources(prev)
	if e != nil {
		return "", "", e
	}
	open := func(s string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data[s])), nil }
	idx := newIndex(k, "Identity")
	for _, name := range names {
		if b, ok := data[name]; ok {
			if e = idx.add(name, int64(len(b)), open); e != nil {
				return "", "", e
			}
		}
	}
	if old.File != "" {
		sum, e := fileDigest(filepath.Join(dir, old.File))
		if e != nil || sum != old.Digest {
			return "", "", invalidArchive
		}
		if old.Epoch == v.profile.Epoch && reflect.DeepEqual(old.Index.Files, idx.Files) {
			return "unchanged", old.Index.ID, nil
		}
	}
	_, e = v.commitArchive(k, dir, idx, open, func() bool { again, e := v.sources(prev); return e == nil && reflect.DeepEqual(again, data) })
	return "created", idx.ID, e
}

type sourceReader struct {
	io.Reader
	io.Closer
}

func (v Vault) encryptedBatch(ctx context.Context, k binding, dir string, batch []candidate) (string, error) {
	idx := newIndex(k, "Files")
	sources := map[string]candidate{}
	open := func(name string) (io.ReadCloser, error) {
		c := sources[name]
		p := filepath.Join(c.root.path, c.rel)
		st, e := os.Lstat(p)
		if e != nil || !c.matches(st) || !secure(p) || repositoryPath(filepath.Dir(p)) {
			return nil, invalidArchive
		}
		f, e := os.Open(p)
		if e != nil {
			return nil, e
		}
		actual, e := f.Stat()
		if e != nil || !os.SameFile(st, actual) {
			f.Close()
			return nil, invalidArchive
		}
		return sourceReader{cancelReader{ctx, f}, f}, nil
	}
	for _, c := range batch {
		name := filepath.ToSlash(c.name())
		sources[name] = c
		if e := idx.add(name, c.size, open); e != nil {
			return "", e
		}
	}
	return v.commitArchive(k, dir, idx, open, func() bool {
		for name := range sources {
			r, e := open(name)
			if e != nil {
				return false
			}
			r.Close()
		}
		return ctx.Err() == nil
	})
}
