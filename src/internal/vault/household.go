package vault

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

// Only the local admin page can display names. The model gets totals. The local ledger remembers
// which source revision was successfully copied and read back.
type BackupItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	Choice string `json:"choice"`
	Saved  bool   `json:"saved"`
}
type FileGroup struct {
	Items    []BackupItem `json:"items"`
	ID       string       `json:"id"`
	Folder   string       `json:"folder"`
	Kind     string       `json:"kind"`
	Count    int          `json:"count"`
	Bytes    int64        `json:"bytes"`
	Saved    int          `json:"saved"`
	Oversize int          `json:"oversize"`
	Choice   string       `json:"choice"`
	Advice   string       `json:"advice"`
}
type Coverage struct {
	ExcludeArchives bool        `json:"excludeArchives"`
	Groups          []FileGroup `json:"groups"`
	Scanned         string      `json:"scanned"`
	Limited         bool        `json:"limited"`
	Problem         string      `json:"problem"`
}
type savedFile struct {
	Size, Modified int64
	Version        string
}
type ledger struct {
	Coverage
	Choices      map[string]string
	Saved        map[string]savedFile
	Fingerprints map[string]string
}
type sourceRoot struct{ name, path string }
type candidate struct {
	root           sourceRoot
	rel, group     string
	size, modified int64
}

const householdLimit = 256 << 20
const ledgerFile = "household-backup.json"

func subdir(root string, parts ...string) (string, error) {
	if !secure(root) {
		return "", errors.New("unsafe destination")
	}
	for _, part := range parts {
		if !filepath.IsLocal(part) || filepath.Base(part) != part || part == "." {
			return "", errors.New("invalid directory")
		}
		root = filepath.Join(root, part)
		if err := os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
		if !secure(root) {
			return "", errors.New("linked destination")
		}
	}
	return root, nil
}

func (v Vault) ledger() (ledger, error) {
	l := ledger{Choices: map[string]string{}, Saved: map[string]savedFile{}, Fingerprints: map[string]string{}}
	err := marker.Read(v.local(ledgerFile), &l)
	if os.IsNotExist(err) {
		err = nil
	}
	if l.Choices == nil || l.Saved == nil || l.Fingerprints == nil {
		return l, errors.New("invalid coverage ledger")
	}
	return l, err
}
func (v Vault) Coverage() Coverage {
	l, err := v.ledger()
	if err != nil {
		return Coverage{Problem: "Cannot read the local backup ledger."}
	}
	if l.Groups == nil {
		l.Groups = []FileGroup{}
	}
	return l.Coverage
}
func (v Vault) Choose(id, choice string) error {
	lock, err := runlock.Acquire(v.local("vault-lock"))
	if err != nil {
		return err
	}
	defer lock.Release()
	l, err := v.ledger()
	if err != nil {
		return err
	}
	if choice == "include" {
		k, e := v.binding()
		if e != nil || k.Key != "" {
			return errors.New("household files need a readable repository")
		}
	} else if choice != "skip" && choice != "review" {
		return errors.New("unknown choice")
	}
	if id == "archive-policy" && (choice == "skip" || choice == "review") {
		l.ExcludeArchives = choice == "skip"
		return marker.Write(v.local(ledgerFile), l)
	}
	for i, g := range l.Groups {
		for j, item := range g.Items {
			if item.ID == id {
				if choice == "include" && item.Bytes > householdLimit {
					return errors.New("file too large")
				}
				l.Choices[id] = choice
				l.Groups[i].Items[j].Choice = choice
				return marker.Write(v.local(ledgerFile), l)
			}
		}
		if g.ID == id {
			if choice == "include" && (g.Folder == "Downloads" || g.Kind == "Likely personal archives") {
				return errors.New("choose individual downloads and archives")
			}
			l.Choices[id] = choice
			l.Groups[i].Choice = choice
			return marker.Write(v.local(ledgerFile), l)
		}
	}
	return errors.New("unknown group")
}

// Apply the machine policy before grouping, advice or saved permissions.
// Also catch loose exports and files inside unpacked account archives.
func archivePath(rel string) bool {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".zip", ".7z", ".tar", ".gz":
		return true
	}
	path := strings.ToLower(filepath.ToSlash(rel))
	for _, word := range []string{"archive", "export", "takeout", "account data", "account_data", "account-data", "twitter-20", "download-your-information", "download_your_information"} {
		if strings.Contains(path, word) {
			return true
		}
	}
	return false
}

func category(rel string) string {
	name := strings.ToLower(filepath.Base(rel))
	for _, word := range []string{"password", "credential", "secret", "recovery-key", "private-key", "private_key", "token", "wallet"} {
		if strings.Contains(name, word) {
			return ""
		}
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".doc", ".docx", ".odt", ".rtf", ".pdf", ".xls", ".xlsx", ".ods", ".ppt", ".pptx", ".pages", ".numbers":
		for _, word := range []string{"resume", "cover letter", "paystub", "statement", "invoice", "insurance", "1099", "receipt", "agreement", "interview", "tax", "medical", "certificate", "benefits"} {
			if strings.Contains(name, word) {
				return "Likely personal records"
			}
		}
		for _, word := range []string{"manual", "tutorial", "template", "user guide", "handbook", "datasheet", "arxiv"} {
			if strings.Contains(name, word) {
				return ""
			}
		}
		return "Documents"
	case ".md", ".txt", ".tex", ".csv", ".opml", ".apkg":
		return "Notes and data"
	case ".xcf", ".psd", ".kra", ".aseprite", ".ora", ".afphoto", ".blend", ".clip":
		return "Editable artwork"
	case ".jpg", ".jpeg", ".heic", ".png", ".webp", ".gif", ".avif", ".dng", ".raw", ".tif", ".tiff":
		if strings.Contains(strings.ToLower(rel), "screenshot") || strings.HasPrefix(name, "screen shot") {
			return "Screenshots"
		}
		return "Images"
	case ".mov", ".mp4", ".m4a", ".wav", ".webm", ".avi":
		return "Audio and video"
	case ".zip", ".7z", ".tar", ".gz":
		for _, skip := range []string{".iso", ".exe", ".msi", ".dmg", "installer", "-setup", "portable", "template", "linux-", "windows-", "x86_64", "amd64", "win64", "driver"} {
			if strings.Contains(name, skip) {
				return ""
			}
		}
		for _, hint := range []string{"export", "archive", "backup", "resume", "twitter", "takeout"} {
			if strings.Contains(name, hint) {
				return "Likely personal archives"
			}
		}
		return ""
	}
	return ""
}

// Breadth first so a large subtree cannot crowd out loose files.
// Never read file bodies to decide eligibility.
func inventory(ctx context.Context, root sourceRoot) ([]candidate, bool) {
	if root.path == "" || !filepath.IsAbs(root.path) || !secure(root.path) {
		return nil, true
	}
	queue := []string{""}
	var files []candidate
	remaining := 2048
	limited := false
	for len(queue) > 0 {
		if ctx.Err() != nil || remaining <= 0 {
			return files, true
		}
		rel := queue[0]
		queue = queue[1:]
		path := filepath.Join(root.path, rel)
		if !secure(path) {
			limited = true
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			limited = true
			continue
		}
		items, err := f.ReadDir(remaining)
		f.Close()
		if err != nil && err != io.EOF {
			limited = true
		}
		remaining -= len(items)
		for _, item := range items {
			if ctx.Err() != nil {
				return files, true
			}
			name := item.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "\x7e$") || item.Type()&os.ModeSymlink != 0 {
				continue
			}
			info, err := item.Info()
			if err != nil {
				limited = true
				continue
			}
			if !available(info) {
				limited = true
				continue
			}
			child := filepath.Join(rel, name)
			if info.IsDir() {
				lower := strings.ToLower(name)
				if root.name == "Downloads" || lower == "node_modules" || lower == "__pycache__" || strings.HasSuffix(lower, "_files") {
					continue
				}
				if strings.Count(child, string(filepath.Separator)) >= 2 {
					limited = true
					continue
				}
				queue = append(queue, child)
				continue
			}
			kind := category(child)
			if kind == "" || !info.Mode().IsRegular() || info.Size() == 0 {
				continue
			}
			files = append(files, candidate{root, child, root.name + " / " + kind, info.Size(), info.ModTime().UnixNano()})
		}
	}
	return files, limited || remaining == 0
}

func (c candidate) name() string { return filepath.Join(c.root.name, c.rel) }
func (c candidate) matches(st os.FileInfo) bool {
	return st != nil && st.Mode().IsRegular() && available(st) && st.Size() == c.size && st.ModTime().UnixNano() == c.modified
}
func (c candidate) covered(dir string, s savedFile) bool {
	if s.Size != c.size || s.Modified != c.modified || !filepath.IsLocal(s.Version) {
		return false
	}
	if dir == "" {
		return true
	} // last recorded read-back while the drive is away
	path := filepath.Join(dir, "Files", s.Version, c.name())
	st, err := os.Lstat(path)
	return err == nil && st.Mode().IsRegular() && st.Size() == c.size && secure(path)
}

// Give each changed batch a fresh tree that opens directly in a file manager.
// A failed or interrupted copy cannot replace an older version.
func (c candidate) copy(ctx context.Context, dir, version string) error {
	src := filepath.Join(c.root.path, c.rel)
	st, err := os.Lstat(src)
	if err != nil || !c.matches(st) || !secure(src) {
		return errors.New("source changed")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	opened, err := in.Stat()
	if err != nil || !os.SameFile(st, opened) {
		return errors.New("source replaced")
	}
	parts := strings.Split(c.name(), string(filepath.Separator))
	folder, err := subdir(dir, append([]string{"Files", version}, parts[:len(parts)-1]...)...)
	if err != nil {
		return err
	}
	dest := filepath.Join(folder, filepath.Base(src))
	pending := dest + ".pending"
	out, err := os.OpenFile(pending, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	buf := make([]byte, 256<<10)
	n, writeErr := io.CopyBuffer(io.MultiWriter(out, hash), io.LimitReader(cancelReader{ctx, in}, c.size+1), buf)
	if err = errors.Join(writeErr, out.Sync(), out.Close()); err != nil {
		return err
	}
	st, err = os.Lstat(src)
	if err != nil || n != c.size || !c.matches(st) || !os.SameFile(st, opened) || !secure(pending) {
		return errors.New("unstable copy")
	}
	reread, err := os.Open(pending)
	if err != nil {
		return err
	}
	verify := sha256.New()
	_, err = io.CopyBuffer(verify, io.LimitReader(cancelReader{ctx, reread}, n+1), buf)
	if err = errors.Join(err, reread.Close()); err != nil {
		return err
	}
	if !bytes.Equal(hash.Sum(nil), verify.Sum(nil)) {
		return errors.New("read-back failed")
	}
	return publish(pending, dest)
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
