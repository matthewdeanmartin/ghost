package vault

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Contents counts published backup data, including older revisions. It
// deliberately ignores selections, free space, markers and pending writes.
type Contents struct {
	Bytes     int64  `json:"bytes"`
	Files     int    `json:"files"`
	Versions  int    `json:"versions"`
	LastFiles string `json:"lastFiles"`
	Partial   bool   `json:"partial"`
}

func (v Vault) contents(s Status) Contents {
	var total Contents
	k, err := v.binding()
	if err != nil {
		return Contents{Partial: true}
	}
	_, dir, err := v.device(k)
	if err != nil {
		return Contents{Partial: true}
	}
	distinct := map[string]bool{}
	if s.Password {
		// The encrypted archive index is available in the local write receipts.
		// Count only those whose size still matches the connected medium.
		records, e := v.records()
		if e != nil {
			return Contents{Partial: true}
		}
		for _, rec := range records {
			path := filepath.Join(dir, rec.File)
			st, e := os.Lstat(path)
			if e != nil || !st.Mode().IsRegular() || st.Size() != rec.Bytes || !secure(path) {
				total.Partial = true
				continue
			}
			total.Bytes += rec.Bytes
			if rec.Index.Kind != "Files" {
				continue
			}
			for _, m := range rec.Index.Files {
				distinct[m.Name] = true
				total.Versions++
			}
			total.LastFiles = rec.Index.When
		}
	} else {
		// Plain copies are stored under Files/<generation>/<known folder>/...
		// Never descend into redirected directories or count partial transfers.
		left := 100000
		e := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			left--
			if left < 0 {
				total.Partial = true
				return filepath.SkipAll
			}
			if err != nil {
				total.Partial = true
				return nil
			}
			if entry.Type()&os.ModeSymlink != 0 || !secure(path) {
				total.Partial = true
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.IsDir() || !entry.Type().IsRegular() || strings.HasSuffix(entry.Name(), ".pending") {
				return nil
			}
			rel, e := filepath.Rel(dir, path)
			if e != nil {
				total.Partial = true
				return nil
			}
			parts := strings.SplitN(filepath.ToSlash(rel), "/", 3)
			file := len(parts) == 3 && parts[0] == "Files"
			if !file && !(len(parts) == 3 && parts[0] == "Identity") && !(len(parts) == 1 && (strings.HasSuffix(rel, ".snapshot") || strings.HasSuffix(rel, ".data"))) {
				return nil
			}
			st, e := entry.Info()
			if e != nil {
				total.Partial = true
				return nil
			}
			total.Bytes += st.Size()
			if file {
				total.Versions++
				distinct[parts[2]] = true
				stamp := st.ModTime().UTC().Format(time.RFC3339)
				if stamp > total.LastFiles {
					total.LastFiles = stamp
				}
			}
			return nil
		})
		if e != nil {
			total.Partial = true
		}
	}
	total.Files = len(distinct)
	return total
}
