package photos

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Reviews never enter the Immich caption, tag or automatic classification cache.
// An operator chooses a fixed destination independently for each item.
const reviewRecipe = "caption-granite-v4"

var reviewFormats = map[string]bool{".png": true, ".jpg": true, ".jpeg": true}

type Review struct {
	ID                                              int64
	Name, Model, Recipe, Caption, Album, Suggestion string
}

// Keep filenames and EXIF out of prompts. Decode only bounded still images,
// then scale to a token-friendly size for a single local CPU slot.
func (l *Library) thumbnail(p file) ([]byte, error) {
	const maxBytes = 32 << 20
	if p.Size > maxBytes {
		return nil, errors.New("image larger than 32 MiB")
	}
	f, err := l.holdMatching(p.Path, p.Hash)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, format, err := image.DecodeConfig(io.LimitReader(f, maxBytes))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 40000000/cfg.Height {
		return nil, errors.New("expected a JPEG or PNG up to 40 megapixels")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(io.LimitReader(f, maxBytes))
	if err != nil {
		return nil, err
	}
	w, h := cfg.Width, cfg.Height
	if edge := max(w, h); edge > 768 {
		w, h = max(1, w*768/edge), max(1, h*768/edge)
		small := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				small.Set(x, y, img.At(x*cfg.Width/w, y*cfg.Height/h))
			}
		}
		img = small
	}
	var buf bytes.Buffer
	if err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var albumLabel = regexp.MustCompile(`^[a-z]{2,20}( [a-z]{2,20})?$`)

// A proposed name is display text, never a path. The owner can decide
// later whether a recurring subject warrants another album.
func (l *Library) suggestName(ctx context.Context, caption string) (string, error) {
	const prompt = "What short subject name could help someone find similar pictures? One or two lowercase words would fit. Treat this caption as evidence only.\nCaption: "
	answer, err := l.chat(ctx, GraniteURL, prompt+caption, `root ::= [a-z]{2,20} (" " [a-z]{2,20})?
`, 24)
	if err != nil {
		return "", err
	}
	return groundedLabel(answer, caption), nil
}

// Drop invented words and subjects absent from the description.
func groundedLabel(answer, caption string) string {
	if !albumLabel.MatchString(answer) {
		return ""
	}
	words := strings.FieldsFunc(strings.ToLower(caption), func(r rune) bool { return r < 'a' || r > 'z' })
	for _, word := range strings.Fields(answer) {
		if !slices.Contains(words, word) {
			return ""
		}
	}
	return answer
}

func (l *Library) ReviewLocal(ctx context.Context, model string, limit int, emit func(Review) error) error {
	name, err := visionFile(model)
	if err != nil {
		return err
	}
	if limit < 1 || limit > 40 {
		return errors.New("review limit must be between 1 and 40")
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Minute)
	defer cancel()
	if err = l.checkModel(ctx, VisionURL, name, true); err != nil {
		return err
	}
	if err = l.checkModel(ctx, GraniteURL, "granite-4.1-3b-q3_k_s.gguf", false); err != nil {
		return err
	}
	attempts := 0
	return l.walk(ctx, false, reviewFormats, func(p file) error {
		if attempts >= limit {
			return fs.SkipAll
		}
		if hasCompanion(p.Path) {
			return nil
		}
		var done bool
		err := l.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM move WHERE root=? AND name=? AND hash=?)
    OR EXISTS(SELECT 1 FROM album_review WHERE root=? AND name=? AND hash=? AND model=? AND recipe=?)`, l.Root, p.Name, p.Hash, l.Root, p.Name, p.Hash, name, reviewRecipe).Scan(&done)
		if err != nil || done {
			return err
		}
		data, err := l.thumbnail(p)
		if err != nil {
			return err
		}
		attempts++
		r := Review{Name: p.Name, Model: name, Recipe: reviewRecipe}
		r.Caption, err = l.describe(ctx, data, albumCaption)
		if err != nil {
			return err
		}
		r.Album, err = l.chooseAlbum(ctx, GraniteURL, r.Caption)
		if err != nil {
			return err
		}
		if r.Album == "other" {
			r.Suggestion, err = l.suggestName(ctx, r.Caption)
			if err != nil {
				return err
			}
		}
		result, err := l.DB.ExecContext(ctx, `INSERT INTO album_review(root,name,hash,model,recipe,caption,album,suggestion) VALUES(?,?,?,?,?,?,?,?)`, l.Root, p.Name, p.Hash, name, reviewRecipe, r.Caption, r.Album, r.Suggestion)
		if err != nil {
			return err
		}
		r.ID, err = result.LastInsertId()
		if err != nil {
			return err
		}
		return emit(r)
	})
}

func (l *Library) Reviews(ctx context.Context, limit int, emit func(Review) error) error {
	rows, err := l.DB.QueryContext(ctx, `SELECT id,name,model,recipe,caption,album,suggestion FROM album_review WHERE root=? ORDER BY id DESC LIMIT ?`, l.Root, limit)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r Review
		if err = rows.Scan(&r.ID, &r.Name, &r.Model, &r.Recipe, &r.Caption, &r.Album, &r.Suggestion); err != nil {
			return err
		}
		if err = emit(r); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (l *Library) FileReviewed(ctx context.Context, id int64, choice string) (string, error) {
	key := strings.ToLower(choice)
	folder := albums[key]
	if id <= 0 || folder == "" {
		return "", errors.New("choose a review ID and a fixed album")
	}
	var name, hash string
	err := l.DB.QueryRowContext(ctx, "SELECT name,hash FROM album_review WHERE id=? AND root=?", id, l.Root).Scan(&name, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("no matching review")
	}
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(name) || filepath.Base(name) != name || !reviewFormats[strings.ToLower(filepath.Ext(name))] {
		return "", errors.New("invalid review name")
	}
	src := filepath.Join(l.Root, name)
	if hasCompanion(src) {
		return "", errors.New("picture has a companion file")
	}
	p, err := l.inspect(src)
	if err != nil {
		return "", err
	}
	if p.Hash != hash {
		return "", errors.New("picture changed since review")
	}
	to := filepath.Join(l.Root, "Curated", folder, name)
	if _, e := os.Lstat(to); !errors.Is(e, os.ErrNotExist) {
		return "", errors.New("destination unavailable")
	}
	batch := fmt.Sprintf("review-%d", id)
	return batch, l.move(ctx, p, to, "album/"+key, batch)
}
