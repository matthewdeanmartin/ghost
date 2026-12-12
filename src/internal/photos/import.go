package photos

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

func (l *Library) request(ctx context.Context, method, url, kind string, body io.Reader, size int64, out any, immich bool) error {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	if size >= 0 {
		req.ContentLength = size
	}
	if immich {
		req.Header.Set("x-api-key", l.Key)
	}
	resp, err := l.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s: HTTP %d", method, req.URL.Path, resp.StatusCode)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

func (l *Library) json(ctx context.Context, method, path string, body, out any) error {
	var b []byte
	if body != nil {
		var err error
		b, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	return l.request(ctx, method, l.Immich+"/api"+path, "application/json", bytes.NewReader(b), int64(len(b)), out, true)
}

type ImportStats struct{ Created, Existing, Trashed, Tagged int }

func (l *Library) Import(ctx context.Context, publishTags bool) (ImportStats, error) {
	var stats ImportStats
	if l.Key == "" {
		return stats, errors.New("set IMMICH_API_KEY in the private .env or environment")
	}
	var types struct{ Image, Video []string }
	if err := l.json(ctx, "GET", "/server/media-types", nil, &types); err != nil {
		return stats, err
	}
	exts := map[string]bool{}
	for _, e := range append(types.Image, types.Video...) {
		exts[e] = true
	}
	if len(exts) == 0 {
		return stats, errors.New("Immich returned no media types")
	}
	err := l.walk(ctx, true, exts, func(p file) error {
		asset, err := l.lookup(ctx, p.Hash)
		if err != nil {
			return err
		}
		if asset.IsTrashed {
			stats.Trashed++
			return nil
		}
		if asset.AssetID == "" {
			var created bool
			asset.AssetID, created, err = l.upload(ctx, p)
			if err != nil {
				return err
			}
			if created {
				stats.Created++
			} else {
				stats.Existing++
			}
		} else {
			stats.Existing++
		}
		if !publishTags {
			return nil
		}
		var raw string
		err = l.DB.QueryRowContext(ctx, "SELECT tags FROM photo WHERE hash=? AND category<>''", p.Hash).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var tags []string
		if err = json.Unmarshal([]byte(raw), &tags); err != nil {
			return err
		}
		if len(tags) == 0 {
			return nil
		}
		var published int
		if err = l.DB.QueryRowContext(ctx, "SELECT count(*) FROM published_tags WHERE asset=? AND labels=?", asset.AssetID, raw).Scan(&published); err != nil || published != 0 {
			return err
		}
		if err = l.tag(ctx, asset.AssetID, tags); err != nil {
			return err
		}
		if _, err = l.DB.ExecContext(ctx, "INSERT INTO published_tags(asset,labels) VALUES(?,?) ON CONFLICT(asset) DO UPDATE SET labels=excluded.labels", asset.AssetID, raw); err != nil {
			return err
		}
		stats.Tagged++
		return nil
	})
	return stats, err
}

type match struct {
	ID, Action, Reason, AssetID string
	IsTrashed                   bool
}

func (l *Library) lookup(ctx context.Context, hash string) (match, error) {
	raw, err := hex.DecodeString(hash)
	if err != nil {
		return match{}, err
	}
	var reply struct{ Results []match }
	body := map[string]any{"assets": []map[string]string{{"id": hash, "checksum": base64.StdEncoding.EncodeToString(raw)}}}
	if err = l.json(ctx, "POST", "/assets/bulk-upload-check", body, &reply); err != nil {
		return match{}, err
	}
	if len(reply.Results) != 1 || reply.Results[0].ID != hash {
		return match{}, errors.New("Immich returned an incomplete checksum check")
	}
	m := reply.Results[0]
	if m.Action == "accept" || (m.Action == "reject" && m.Reason == "duplicate" && m.AssetID != "") {
		return m, nil
	}
	return match{}, errors.New("Immich rejected the asset")
}

func (l *Library) upload(ctx context.Context, p file) (string, bool, error) {
	f, err := l.holdMatching(p.Path, p.Hash)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", false, err
	}
	if st.Size() != p.Size || !st.ModTime().Equal(p.Time) {
		return "", false, errors.New("media changed before upload")
	}
	var header bytes.Buffer
	w := multipart.NewWriter(&header)
	for k, stamp := range map[string]time.Time{"fileCreatedAt": creation(st), "fileModifiedAt": p.Time} {
		if err = w.WriteField(k, stamp.UTC().Format(time.RFC3339Nano)); err != nil {
			return "", false, err
		}
	}
	if _, err = w.CreateFormFile("assetData", p.Name); err != nil {
		return "", false, err
	}
	start := header.Len()
	if err = w.Close(); err != nil {
		return "", false, err
	}
	content := header.Bytes()
	body := io.MultiReader(bytes.NewReader(content[:start]), io.LimitReader(f, p.Size), bytes.NewReader(content[start:]))
	var reply struct{ ID, Status string }
	err = l.request(ctx, "POST", l.Immich+"/api/assets", w.FormDataContentType(), body, int64(len(content))+p.Size, &reply, true)
	if err != nil {
		return "", false, err
	}
	if reply.ID == "" || (reply.Status != "created" && reply.Status != "duplicate") {
		return "", false, errors.New("Immich did not confirm the upload")
	}
	return reply.ID, reply.Status == "created", nil
}

func (l *Library) tag(ctx context.Context, id string, labels []string) error {
	var names []string
	for _, label := range labels {
		names = append(names, "Ghost/"+strings.TrimSpace(label))
	}
	var tags []struct{ ID string }
	if err := l.json(ctx, "PUT", "/tags", map[string]any{"tags": names}, &tags); err != nil {
		return err
	}
	var ids []string
	for _, t := range tags {
		if t.ID != "" {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) != len(names) {
		return errors.New("Immich did not confirm the tags")
	}
	return l.json(ctx, "PUT", "/tags/assets", map[string]any{"tagIds": ids, "assetIds": []string{id}}, nil)
}
