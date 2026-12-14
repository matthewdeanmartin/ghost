package vault

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

type RestorePlan struct {
	Files      []string
	Identity   string
	Incomplete bool
	Bytes      int64
	batches    []record
	latest     map[string]string
	password   string
}

func validEntry(kind, name string) bool {
	if !safeName(name) || !filepath.IsLocal(filepath.FromSlash(name)) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if !filepath.IsLocal(part) || strings.ContainsAny(part, "\n\r\t") {
			return false
		}
		for _, ch := range part {
			if ch < 32 {
				return false
			}
		}
	}
	if kind == "Identity" {
		for _, s := range names {
			if name == s {
				return true
			}
		}
		return false
	}
	folder, _, ok := strings.Cut(name, "/")
	return kind == "Files" && ok && (folder == "Desktop" || folder == "Documents" || folder == "Pictures" || folder == "Downloads")
}

// Preview checks the shape of the headers. Payload digests are
// checked during extraction. A missing tail needs an independent receipt.
func Preview(dir, pass, day string) (RestorePlan, error) {
	plan := RestorePlan{password: pass, latest: map[string]string{}}
	if day != "" && day != "latest" {
		if _, e := time.Parse(time.DateOnly, day); e != nil {
			return plan, e
		}
	}
	raw, e := read(filepath.Join(dir, "identity.v1"), 32)
	if e != nil || !valid(string(raw), 32) {
		return plan, invalidArchive
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return plan, e
	}
	prev := ""
	last := ""
	identity := map[string]bool{}
	for _, ent := range entries {
		if strings.HasSuffix(ent.Name(), ".pending") {
			plan.Incomplete = true
		}
		if !strings.HasSuffix(ent.Name(), ".7z") {
			continue
		}
		filename := filepath.Join(dir, ent.Name())
		idx, err := readArchive(filename, pass, nil)
		if err != nil {
			plan.Incomplete = true
			continue
		}
		stamp, err := time.Parse(time.RFC3339Nano, idx.When)
		if err != nil || idx.Repo != string(raw) || idx.When <= last || ent.Name() != stamp.UTC().Format("20060102-150405.000000000")+"-"+idx.ID+".7z" {
			return plan, invalidArchive
		}
		if day != "" && day != "latest" && idx.When[:10] > day {
			continue
		}
		if prev != idx.Parent {
			plan.Incomplete = true
		}
		prev = idx.ID
		last = idx.When
		if idx.Kind == "Identity" {
			plan.Identity = idx.ID
			identity = map[string]bool{}
		}
		for _, m := range idx.Files {
			if !validEntry(idx.Kind, m.Name) {
				return plan, invalidArchive
			}
			if idx.Kind == "Identity" {
				if m.Size > maxFile {
					return plan, invalidArchive
				}
				identity[m.Name] = true
			} else {
				plan.latest[m.Name] = idx.ID
			}
		}
		plan.batches = append(plan.batches, record{Index: idx, File: filename})
	}
	if len(plan.batches) == 0 {
		return plan, invalidArchive
	}
	if plan.Identity != "" && (!identity[names[0]] || !identity[names[1]]) {
		return plan, invalidArchive
	}
	seen := map[string]bool{}
	for name := range plan.latest {
		key := strings.ToLower(name)
		if seen[key] {
			return plan, invalidArchive
		}
		seen[key] = true
		plan.Files = append(plan.Files, name)
	}
	sort.Strings(plan.Files)
	for _, b := range plan.batches {
		for _, m := range b.Index.Files {
			if plan.latest[m.Name] == b.Index.ID || b.Index.ID == plan.Identity {
				plan.Bytes += m.Size
			}
		}
	}
	return plan, nil
}

// Choose all, identity, or one exact path printed in the preview.
func (p RestorePlan) Extract(out, choice string) error {
	if choice != "all" && choice != "identity" && p.latest[choice] == "" || choice == "identity" && p.Identity == "" {
		return errors.New("selection unavailable")
	}
	out, e := filepath.Abs(out)
	if e != nil || !secure(filepath.Dir(out)) {
		return invalidArchive
	}
	if e = os.Mkdir(out, 0700); e != nil {
		return e
	}
	docs := map[string][]byte{}
	for _, b := range p.batches {
		id := b.Index.ID
		selected := func(name string) bool {
			if b.Index.Kind == "Identity" {
				return id == p.Identity && (choice == "all" || choice == "identity")
			}
			return p.latest[name] == id && (choice == "all" || choice == name)
		}
		needed := false
		for _, m := range b.Index.Files {
			needed = needed || selected(m.Name)
		}
		if !needed {
			continue
		}
		// Pin the preview to this read before allowing an entry to affect output.
		i := 0
		got, err := readArchive(b.File, p.password, func(m member, r io.Reader) error {
			if i >= len(b.Index.Files) || m != b.Index.Files[i] {
				return invalidArchive
			}
			i++
			if !selected(m.Name) {
				_, e := io.Copy(io.Discard, r)
				return e
			}
			if b.Index.Kind == "Identity" {
				var buf bytes.Buffer
				_, e := io.Copy(&buf, r)
				docs[m.Name] = buf.Bytes()
				return e
			}
			parts := strings.Split(m.Name, "/")
			folder, e := subdir(out, parts[:len(parts)-1]...)
			if e != nil {
				return e
			}
			dest := filepath.Join(folder, parts[len(parts)-1])
			f, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			_, e = io.Copy(f, r)
			return errors.Join(e, f.Sync(), f.Close())
		})
		if err != nil || !reflect.DeepEqual(got, b.Index) {
			return fmt.Errorf("incomplete output for batch %s", id)
		}
	}
	if len(docs) > 0 {
		return restoreIdentity(docs, filepath.Join(out, "Identity"))
	}
	return nil
}
