package store

import "context"

// Page by waking ID so a new scheduled run cannot shift older pages.
type RecordedChat struct {
	ID      int64  `json:"id"`
	Sensor  string `json:"sensor"`
	Started string `json:"started"`
	Trigger string `json:"trigger"`
}

func (s *Store) RecordedChats(ctx context.Context, before int64, limit int) ([]RecordedChat, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT w.id,w.sensor,w.started_at,r.trigger
 FROM waking w JOIN run r ON r.run_id=w.run_id WHERE w.id < ? ORDER BY w.id DESC LIMIT ?`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	page := []RecordedChat{}
	for rows.Next() {
		var row RecordedChat
		if err := rows.Scan(&row.ID, &row.Sensor, &row.Started, &row.Trigger); err != nil {
			return nil, err
		}
		page = append(page, row)
	}
	return page, rows.Err()
}
