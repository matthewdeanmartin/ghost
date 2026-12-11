package tidy

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
)

// A manifest binds the correspondent's approval to one root, one folder and the
// contents of each selected file. Names remain individual path components.
type Filing struct {
	Area, Root, Folder string
	Files              []FilingFile
}
type FilingFile struct {
	Name, SHA256   string
	Size, Modified int64
}

func safeName(s string) bool {
	return s != "" && s != "." && filepath.IsLocal(s) && filepath.Base(s) == s &&
		!strings.ContainsAny(s, `/\:*?"<>|`) && strings.TrimRight(s, ". ") == s &&
		strings.IndexFunc(s, unicode.IsControl) < 0 && !reserved(s)
}

func areaRoot(root, area string) (string, error) {
	if area != "Downloads" && area != "Desktop" {
		return "", errors.New("unknown filing area")
	}
	p, err := resolve(root, area)
	if err != nil || !strings.EqualFold(p, filepath.Clean(root)) {
		return "", fmt.Errorf("cannot resolve %s directly", area)
	}
	return p, nil
}

func eligible(area, name string, filed map[string]bool) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return safeName(name) && !filed[strings.ToLower(name)] && (area != "Desktop" || (ext != ".lnk" && ext != ".url"))
}

func excerpt(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	return string(r[:min(len(r), 300)])
}

func evidence(f *os.File, info os.FileInfo) string {
	ext := strings.ToLower(filepath.Ext(info.Name()))
	switch ext {
	case ".txt", ".md", ".csv", ".tsv", ".log", ".rst", ".srt":
		b, err := io.ReadAll(io.LimitReader(f, 4096))
		s := strings.ToValidUTF8(string(b), "")
		if err == nil && !strings.ContainsRune(s, 0) && excerpt(s) != "" {
			return excerpt(s)
		}
	case ".docx":
		z, err := zip.NewReader(f, info.Size())
		if err == nil {
			for _, part := range z.File {
				if part.Name != "word/document.xml" {
					continue
				}
				r, err := part.Open()
				if err != nil {
					break
				}
				defer r.Close()
				dec := xml.NewDecoder(io.LimitReader(r, 128<<10))
				var b strings.Builder
				for b.Len() < 1200 {
					token, err := dec.Token()
					if err != nil {
						break
					}
					if t, ok := token.(xml.StartElement); ok && t.Name.Local == "t" {
						var word string
						if dec.DecodeElement(&word, &t) != nil {
							break
						}
						b.WriteString(word)
						b.WriteByte(' ')
					}
				}
				if s := excerpt(b.String()); s != "" {
					return s
				}
			}
		}
	}
	return fmt.Sprintf("Filename and size only (%d bytes). Contents have not been identified.", info.Size())
}

// Gather rotates through loose files and nonempty seed folders. An unchanged
// first page of a large Downloads directory cannot starve later files.
func Gather(ctx context.Context, dir, area, preference, afterFile, afterFolder string, age time.Duration, limit int, filed map[string]bool) (curate.Pile, map[string]FilingFile, error) {
	p := curate.Pile{Preference: preference}
	refs := map[string]FilingFile{}
	root, err := areaRoot(dir, area)
	if err != nil {
		return p, nil, err
	}
	release, err := pinDirectory(root)
	if err != nil {
		return p, nil, err
	}
	defer release()
	entries, err := os.ReadDir(root)
	if err != nil {
		return p, nil, err
	}
	rotate := func(after string) []os.DirEntry {
		n := sort.Search(len(entries), func(i int) bool { return entries[i].Name() > after })
		return append(append([]os.DirEntry{}, entries[n:]...), entries[:n]...)
	}
	for _, e := range rotate(afterFile) {
		if err := ctx.Err(); err != nil {
			return p, nil, err
		}
		if len(p.Files) >= min(12, limit) {
			break
		}
		if e.IsDir() || !eligible(area, e.Name(), filed) || utf8.RuneCountInString(e.Name()) > 100 {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || time.Since(info.ModTime()) < age {
			continue
		}
		f, err := os.Open(filepath.Join(root, e.Name()))
		if err != nil {
			continue
		}
		actual, err := f.Stat()
		if err == nil && os.SameFile(info, actual) {
			p.Files = append(p.Files, curate.Card{Name: e.Name(), Evidence: evidence(f, info)})
			refs[e.Name()] = FilingFile{Name: e.Name(), Size: info.Size(), Modified: info.ModTime().UnixNano()}
		}
		f.Close()
	}
	for _, e := range rotate(afterFolder) {
		if err := ctx.Err(); err != nil {
			return p, nil, err
		}
		if len(p.Files) == 0 || len(p.Folders) == 8 {
			break
		}
		if !e.IsDir() || !safeName(e.Name()) || utf8.RuneCountInString(e.Name()) > 100 {
			continue
		}
		path := filepath.Join(root, e.Name())
		closeDir, err := pinDirectory(path)
		if err != nil {
			continue
		}
		f, err := os.Open(path)
		var examples []string
		if err == nil {
			items, _ := f.ReadDir(24)
			f.Close()
			for _, item := range items {
				if safeName(item.Name()) {
					examples = append(examples, item.Name())
					if len(examples) == 4 {
						break
					}
				}
			}
		}
		closeDir()
		if len(examples) > 0 {
			p.Folders = append(p.Folders, curate.Card{Name: e.Name(), Evidence: excerpt("Contains: " + strings.Join(examples, ", "))})
		}
	}
	return p, refs, nil
}

func fingerprint(ctx context.Context, path string, ref FilingFile) (string, error) {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != ref.Size || fi.ModTime().UnixNano() != ref.Modified {
		return "", errors.New("file changed since review")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(fi, actual) {
		return "", errors.New("file changed while opening")
	}
	h := sha256.New()
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		_, err = io.CopyN(h, f, 1<<20)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	actual, err = f.Stat()
	if err != nil || actual.Size() != ref.Size || actual.ModTime().UnixNano() != ref.Modified {
		return "", errors.New("file changed while reading")
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func Manifest(ctx context.Context, dir, area string, group curate.Group, refs map[string]FilingFile) (Filing, error) {
	root, err := areaRoot(dir, area)
	m := Filing{Area: area, Root: root, Folder: group.Folder}
	if err != nil {
		return m, err
	}
	if !safeName(m.Folder) {
		return m, errors.New("invalid destination folder name")
	}
	release, err := pinDirectory(root)
	if err != nil {
		return m, err
	}
	defer release()
	dest := filepath.Join(root, m.Folder)
	switch {
	case group.Existing:
		closeFolder, err := pinDirectory(dest)
		if err != nil {
			return m, errors.New("reviewed folder is no longer available")
		}
		closeFolder()
	case !absent(dest):
		return m, errors.New("suggested folder name is already in use")
	}
	for _, member := range group.Members {
		ref, ok := refs[member.File]
		if !ok || !eligible(area, ref.Name, nil) {
			return m, errors.New("unknown file")
		}
		ref.SHA256, err = fingerprint(ctx, filepath.Join(root, ref.Name), ref)
		if err != nil {
			return m, err
		}
		m.Files = append(m.Files, ref)
	}
	return m, nil
}

func FileApproved(ctx context.Context, dir, area string, m Filing, age time.Duration, limit int, filed map[string]bool, record func(string, string) error) ([]Outcome, error) {
	root, err := areaRoot(dir, area)
	if err != nil {
		return nil, err
	}
	if m.Area != area || !strings.EqualFold(root, m.Root) || !safeName(m.Folder) || len(m.Files) == 0 || len(m.Files) > min(12, limit) {
		return nil, errors.New("manifest no longer matches this area")
	}
	var outcomes []Outcome
	release, err := pinDirectory(root)
	if err != nil {
		return nil, err
	}
	defer release()
	for _, ref := range m.Files {
		if !eligible(area, ref.Name, filed) {
			return outcomes, errors.New("ineligible source file")
		}
		src := filepath.Join(root, ref.Name)
		dst := filepath.Join(root, m.Folder, ref.Name)
		verify := func(from string) error {
			sum, err := fingerprint(ctx, from, ref)
			if err != nil {
				return err
			}
			if sum != ref.SHA256 {
				return errors.New("contents changed since approval")
			}
			return nil
		}
		why, stop := applyReviewed(root, quiet.Move{From: src, To: dst}, time.Now(), age, limit, verify, moveFile, record)
		outcomes = append(outcomes, Outcome{From: src, To: dst, Done: why == "", Why: why})
		if stop {
			break
		}
	}
	return outcomes, nil
}
