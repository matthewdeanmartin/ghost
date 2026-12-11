package store

import (
	"context"
	"sort"
	"time"
)

// ComparableRate uses the same end-to-end measurement as an utterance. Bound
// prompt, fresh and output lengths because both prefill and decoding cost time.
func (s *Store) ComparableRate(ctx context.Context, model, task string, prompt, fresh, output int) (float64, int, error) {
	if output < 16 {
		return 0, 0, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.gen_tok_s FROM utterance u JOIN waking w ON w.id=u.waking_id
 WHERE w.model=? AND w.sensor=? AND u.accepted=1 AND u.gen_tok_s>0 AND u.said_at>=?
 AND u.prompt_tok BETWEEN ? AND ? AND u.out_tok BETWEEN ? AND ? AND u.fresh_tok BETWEEN ? AND ?
 ORDER BY u.id DESC LIMIT 12`, model, task, time.Now().UTC().AddDate(0, 0, -7).Format(timeFmt), prompt*3/4, prompt*5/4, max(16, output*3/4), output*5/4, max(0, fresh*3/4-8), fresh*5/4+8)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	var rates []float64
	for rows.Next() {
		var rate float64
		if err := rows.Scan(&rate); err != nil {
			return 0, 0, err
		}
		rates = append(rates, rate)
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}
	n := len(rates)
	if n == 0 {
		return 0, 0, nil
	}
	sort.Float64s(rates)
	return (rates[(n-1)/2] + rates[n/2]) / 2, n, nil
}
