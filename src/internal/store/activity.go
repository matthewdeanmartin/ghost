package store

import (
	"context"
	"time"
)

// ActivityCount counts outcomes in their own units. A review and a file move
// are different events even when they belong to the same job.
type ActivityCount struct {
	Job      string `json:"job"`
	Activity string `json:"activity"`
	Count    int    `json:"count"`
}

// Most jobs already leave a timestamped receipt in the store. Record only
// outcomes that would otherwise exist solely in command output or a log.
func (s *Store) RecordActivity(ctx context.Context, job, activity string, count int) error {
	if count == 0 {
		return nil
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO job_activity(job,activity,quantity,at) VALUES(?,?,?,?)", job, activity, count, nowUTC())
	return err
}

func (s *Store) JobActivity(ctx context.Context, from, to time.Time) ([]ActivityCount, error) {
	rows, err := s.db.QueryContext(ctx, `
	WITH observed(sensor,activity) AS (
	 SELECT sensor,'findings' FROM finding WHERE created_at BETWEEN ?1 AND ?2 AND COALESCE(rule,'') NOT LIKE 'outcome.%'
	 UNION ALL SELECT sensor,'checks failed' FROM reading WHERE ok=0 AND taken_at BETWEEN ?1 AND ?2
	), events(job, activity, quantity) AS (
	 SELECT job,activity,quantity FROM job_activity WHERE at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'health','checks',COUNT(DISTINCT run_id) FROM reading WHERE sensor IN ('uptime','memory','model_gpu','battery','linux_cpu','linux_memory','linux_thermal') AND ok=1 AND taken_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'storage','checks',COUNT(DISTINCT run_id) FROM reading WHERE sensor IN ('disk','linux_disk') AND ok=1 AND taken_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'services','checks',COUNT(DISTINCT run_id) FROM reading WHERE sensor IN ('immich','calibre_web','docker_state') AND ok=1 AND taken_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT CASE sensor WHEN 'curate_desktop' THEN 'desktop' ELSE 'downloads' END,'reviews',COUNT(DISTINCT run_id) FROM waking WHERE sensor IN ('curate_desktop','curate_downloads') AND started_at BETWEEN ?1 AND ?2 GROUP BY sensor
	 UNION ALL SELECT 'books','reviews',COUNT(DISTINCT run_id) FROM book_review WHERE reviewed_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'services','repair attempts',1 FROM proposal WHERE action IN ('start_docker','restart_docker_desktop','restart_immich','restart_calibre_web')
	  AND done_at BETWEEN ?1 AND ?2 AND COALESCE(done_note,'')<>'' AND done_note NOT LIKE 'refused%' AND done_note NOT LIKE 'not needed%'
	 UNION ALL SELECT lower(area), CASE kind WHEN 'undo' THEN 'put back' ELSE 'filed' END,1 FROM file_move WHERE moved_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT lower(json_extract(params,'$.Area')),'groups proposed',1 FROM proposal WHERE action='file_curated_group' AND json_valid(params) AND created_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'books','recommended',1 FROM book_review b WHERE work<>'' AND EXISTS
	  (SELECT 1 FROM letter l WHERE l.run_id=b.run_id AND substr(l.subject,-length(?3))=?3 AND l.created_at BETWEEN ?1 AND ?2)
	 UNION ALL SELECT 'ideas','suggestions',1 FROM suggestion WHERE suggested_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'ideas','ideas',1 FROM idea WHERE suggested_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'correspondence','letters',1 FROM letter WHERE created_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'correspondence','notes',1 FROM day_note WHERE written_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'correspondence','replies received',1 FROM reply WHERE accepted=1 AND received_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT CASE WHEN sensor IN ('immich','immich_release','calibre_web','docker_state','docker_desktop','docker_cpu','docker_disk') THEN 'services'
	 WHEN sensor IN ('disk','linux_disk','disk_usage','disk_growth') THEN 'storage' ELSE 'health' END,activity,1 FROM observed
	 UNION ALL SELECT 'storage','volumes scanned',json_array_length(payload,'$.scans') FROM reading
	  WHERE sensor='disk_usage' AND ok=1 AND taken_at BETWEEN ?1 AND ?2
	 UNION ALL SELECT 'services',CASE verdict WHEN 'worked' THEN 'repairs verified' WHEN 'failed' THEN 'repairs failed' ELSE 'repairs unverified' END,1
	  FROM action_check c JOIN proposal p ON p.id=c.proposal_id WHERE p.action IN ('restart_immich','restart_calibre_web','start_docker','restart_docker_desktop') AND checked_at BETWEEN ?1 AND ?2
	)
	SELECT job,activity,SUM(quantity) FROM events WHERE job IS NOT NULL GROUP BY job,activity HAVING SUM(quantity)>0 ORDER BY job,activity
	`, from.UTC().Format(timeFmt), to.UTC().Format(timeFmt), BooksSubject)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ActivityCount{}
	for rows.Next() {
		var a ActivityCount
		if err := rows.Scan(&a.Job, &a.Activity, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
