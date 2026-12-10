package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type SuggestedItem struct {
	ID                                  int64
	Kind, Ref, Text, Model, SuggestedAt string
	Declined                            bool
}
type Idea struct{ Title, Why, Cost, Model string }

func refKey(kind, ref string) string {
	if kind == "idea" {
		return strings.ToLower(strings.Join(strings.Fields(ref), " "))
	}
	return ref
}
func (s *Store) Declined(ctx context.Context, kind, ref string) (bool, error) {
	var declined bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM suggestion_decline WHERE kind=? AND ref_key=?)`, kind, refKey(kind, ref)).Scan(&declined)
	return declined, err
}
func (s *Store) Decline(ctx context.Context, kind, ref string) error {
	if kind != "catalogue" && kind != "idea" {
		return errors.New("unknown suggestion kind")
	}
	key := refKey(kind, ref)
	r, err := s.db.ExecContext(ctx, `INSERT INTO suggestion_decline(kind,ref,ref_key,declined_at)
 SELECT ?,?,?,? WHERE EXISTS(SELECT 1 FROM suggestion WHERE ?='catalogue' AND candidate_id=? UNION ALL SELECT 1 FROM idea WHERE ?='idea' AND ref_key=?)
 ON CONFLICT(kind,ref_key) DO NOTHING`, kind, ref, key, nowUTC(), kind, key, kind, key)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		ok, err := s.Declined(ctx, kind, ref)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("unknown suggestion")
		}
	}
	return nil
}

// Check the permanent decline again in the insert: the site may have received a
// click while the model was generating. A refused insert never enters the letter.
func (s *Store) OfferIdea(ctx context.Context, run string, i Idea) error {
	key := refKey("idea", i.Title)
	r, err := s.db.ExecContext(ctx, `INSERT INTO idea(run_id,idea,why,cost,model,ref_key,suggested_at)
 SELECT ?,?,?,?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM suggestion_decline WHERE kind='idea' AND ref_key=?)`, run, i.Title, i.Why, i.Cost, i.Model, key, nowUTC(), key)
	return offered(r, err)
}
func (s *Store) OfferCandidate(ctx context.Context, run, id, text string) error {
	r, err := s.db.ExecContext(ctx, `INSERT INTO suggestion(run_id,candidate_id,job,suggested_at,description)
 SELECT ?,?,'lab_suggestion',?,? WHERE NOT EXISTS(SELECT 1 FROM suggestion_decline WHERE kind='catalogue' AND ref_key=?)`, run, id, nowUTC(), text, id)
	return offered(r, err)
}
func offered(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err == nil && n == 0 {
		return errors.New("declined")
	}
	return err
}
func (s *Store) Suggestions(ctx context.Context) ([]SuggestedItem, error) {
	rows, err := s.db.QueryContext(ctx, `WITH items AS (
 SELECT id,'catalogue' kind,candidate_id ref,candidate_id ref_key,COALESCE(description,candidate_id) text,'' model,suggested_at FROM suggestion
 UNION ALL SELECT id,'idea',idea,ref_key,'An idea of my own: '||idea||'. '||why||' Cost: '||cost,model,suggested_at FROM idea)
 SELECT id,kind,ref,text,model,suggested_at,EXISTS(SELECT 1 FROM suggestion_decline d WHERE d.kind=i.kind AND d.ref_key=i.ref_key)
 FROM items i WHERE suggested_at>=? ORDER BY suggested_at DESC,id DESC,kind`, time.Now().UTC().Add(-30*24*time.Hour).Format(timeFmt))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SuggestedItem{}
	for rows.Next() {
		var i SuggestedItem
		if err := rows.Scan(&i.ID, &i.Kind, &i.Ref, &i.Text, &i.Model, &i.SuggestedAt, &i.Declined); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}
func (s *Store) WeeklyProcesses(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT lower(json_extract(j.value,'$.name')),sum(json_extract(j.value,'$.instances'))
 FROM reading d JOIN run r ON r.run_id=d.run_id,json_each(d.payload,'$.top') j
 WHERE d.sensor='process_list' AND d.ok=1 AND r.trigger<>'sim' AND d.taken_at>=?
 GROUP BY lower(json_extract(j.value,'$.name'))`, time.Now().UTC().Add(-7*24*time.Hour).Format(timeFmt))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]int{}
	for rows.Next() {
		var name string
		var n int
		if err := rows.Scan(&name, &n); err != nil {
			return nil, fmt.Errorf("process history: %w", err)
		}
		seen[name] = n
	}
	return seen, rows.Err()
}
