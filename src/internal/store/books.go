package store

import (
	"context"
	"strings"
	"time"
)

const BooksSubject = "[ghost] from the bookshelf"

// A quiet review counts immediately. A proposed pick becomes history only once its letter was posted.
func (s *Store) BookHistory(ctx context.Context) (time.Time, map[string]bool, map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT work,author,reviewed_at FROM book_review b WHERE work='' OR EXISTS
 (SELECT 1 FROM letter l WHERE l.run_id=b.run_id AND substr(l.subject,-length(?1))=?1)`, BooksSubject)
	if err != nil {
		return time.Time{}, nil, nil, err
	}
	defer rows.Close()
	works, authors := map[string]bool{}, map[string]bool{}
	var latest time.Time
	for rows.Next() {
		var work, author, ts string
		if err := rows.Scan(&work, &author, &ts); err != nil {
			return latest, nil, nil, err
		}
		at, err := time.Parse(timeFmt, ts)
		if err != nil {
			return latest, nil, nil, err
		}
		if at.After(latest) {
			latest = at
		}
		if work != "" {
			works[work] = true
			if time.Since(at) < 28*24*time.Hour {
				for _, person := range strings.Split(author, ";") {
					authors[person] = true
				}
			}
		}
	}
	return latest, works, authors, rows.Err()
}
func (s *Store) RecordBookReview(ctx context.Context, run string, works map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if len(works) == 0 {
		works = map[string]string{"": ""}
	}
	for title, author := range works {
		if _, err := tx.ExecContext(ctx, "INSERT INTO book_review(run_id,work,author,reviewed_at) VALUES(?,?,?,?)", run, title, author, nowUTC()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
