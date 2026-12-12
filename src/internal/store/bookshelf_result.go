package store

import (
	"context"
	"encoding/json"
)

type BookshelfEvidence struct {
	Picks    []string
	Problem  string
	LetterID int64
	Reviewed bool
}

// Keep the display credits as selected. BookHistory uses normalized titles for
// deduplication, which cannot reconstruct capitalization, subtitles or credits.
func (s *Store) RecordBookshelfResult(ctx context.Context, waking int64, picks []string, path, problem string) error {
	names, err := json.Marshal(picks)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO bookshelf_result(waking_id,picks,problem,letter_id)
 VALUES(?,?,?,(SELECT l.id FROM letter l JOIN waking w ON w.run_id=l.run_id
 WHERE w.id=? AND l.path=? AND substr(l.subject,-length(?))=? ORDER BY l.id DESC LIMIT 1))`, waking, string(names), problem, waking, path, BooksSubject, BooksSubject)
	return err
}

func (s *Store) BookshelfEvidence(ctx context.Context, id int64) (BookshelfEvidence, error) {
	var e BookshelfEvidence
	var picks string
	// Older runs only link book reviews and letters to a run. Attribute those
	// records only if the run has a single bookshelf waking and a single matching letter.
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(b.picks,''),coalesce(b.problem,CASE WHEN r.outcome='failed' AND coalesce(r.note,'')<>'' THEN 'Run reported: '||r.note ELSE '' END),
 CASE WHEN b.waking_id IS NOT NULL THEN coalesce(b.letter_id,0)
 WHEN (SELECT count(*) FROM waking WHERE run_id=w.run_id AND sensor='bookshelf')=1
 THEN (SELECT CASE WHEN count(*)=1 THEN max(id) ELSE 0 END FROM letter
 WHERE run_id=w.run_id AND substr(subject,-length(?1))=?1) ELSE 0 END,
 EXISTS(SELECT 1 FROM book_review WHERE run_id=w.run_id AND work='') AND
 (CASE WHEN b.waking_id IS NOT NULL THEN b.problem='' ELSE (SELECT count(*) FROM waking WHERE run_id=w.run_id AND sensor='bookshelf')=1 END)
 FROM waking w JOIN run r ON r.run_id=w.run_id LEFT JOIN bookshelf_result b ON b.waking_id=w.id WHERE w.id=?2`, BooksSubject, id).Scan(&picks, &e.Problem, &e.LetterID, &e.Reviewed)
	if err == nil && picks != "" {
		err = json.Unmarshal([]byte(picks), &e.Picks)
	}
	return e, err
}
