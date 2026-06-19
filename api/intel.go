package main

import (
	"context"
	"fmt"
	"math"
	"time"
)

// Cross-dataset intelligence: fuzzy find, side-by-side compare, and per-number
// temporal anomaly detection. All ClickHouse-backed, all cached by the handler.

// --- find: search the dataset by number / name / IMEI / location ---

type FindHit struct {
	Number   string `json:"number"`
	Name     string `json:"name"`
	Operator string `json:"operator"`
	IMEI     string `json:"imei"`
	Location string `json:"location"`
	Calls    uint64 `json:"calls"`
	Match    string `json:"match"` // which field matched: number|name|imei|location
}

// Find resolves a free-text query to candidate subscribers. It matches a number
// prefix, a case-insensitive name substring, an IMEI prefix, or a location
// substring. Patterns are bound as parameters (never concatenated into SQL).
func (s *CHStore) Find(ctx context.Context, q string, limit int) ([]FindHit, error) {
	prefix := q + "%"
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT caller_number AS number,
		       any(subscriber_name) AS name,
		       any(operator) AS operator,
		       any(imei) AS dev_imei,
		       any(location_name) AS location,
		       count() AS calls,
		       multiIf(
		           caller_number LIKE ?, 'number',
		           any(imei) LIKE ?, 'imei',
		           positionCaseInsensitive(any(subscriber_name), ?) > 0, 'name',
		           'location') AS match
		FROM %s.cdr
		WHERE caller_number LIKE ?
		   OR imei LIKE ?
		   OR positionCaseInsensitive(subscriber_name, ?) > 0
		   OR positionCaseInsensitive(location_name, ?) > 0
		GROUP BY number
		ORDER BY calls DESC
		LIMIT ?`, s.db),
		prefix, prefix, q, // multiIf args
		prefix, prefix, q, q, // WHERE args
		limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FindHit{}
	for rows.Next() {
		var h FindHit
		if err := rows.Scan(&h.Number, &h.Name, &h.Operator, &h.IMEI,
			&h.Location, &h.Calls, &h.Match); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// --- compare: two subscribers side by side ---

type CompareMetrics struct {
	Number     string  `json:"number"`
	Name       string  `json:"name"`
	Operator   string  `json:"operator"`
	Calls      uint64  `json:"calls"`
	Contacts   uint64  `json:"contacts"`
	Minutes    uint64  `json:"minutes"`
	NightRatio float64 `json:"night_ratio"`
	OutRatio   float64 `json:"out_ratio"`
	TopTower   string  `json:"top_tower"`
}

type CompareResult struct {
	A              *CompareMetrics `json:"a"`
	B              *CompareMetrics `json:"b"`
	DirectCalls    uint64          `json:"direct_calls"`
	CommonContacts uint64          `json:"common_contacts"`
}

func (s *CHStore) compareMetrics(ctx context.Context, number string) (*CompareMetrics, error) {
	m := &CompareMetrics{Number: number}
	var totalDur uint64
	row := s.conn.QueryRow(ctx, fmt.Sprintf(`
		WITH ev AS (
			SELECT call_start, duration_sec, (caller_number = ?) AS is_out,
			       if(caller_number = ?, callee_number, caller_number) AS other
			FROM %s.cdr WHERE caller_number = ? OR callee_number = ?
		)
		SELECT count() AS calls, uniqExact(other) AS contacts, sum(duration_sec) AS dur,
		       if(count() = 0, 0, countIf(toHour(call_start) < 5) / count()) AS night,
		       if(count() = 0, 0, countIf(is_out) / count()) AS out_ratio
		FROM ev`, s.db), number, number, number, number)
	if err := row.Scan(&m.Calls, &m.Contacts, &totalDur, &m.NightRatio, &m.OutRatio); err != nil {
		return nil, err
	}
	m.Minutes = totalDur / 60

	// Identity fields + most-used tower (best-effort).
	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT any(subscriber_name), any(operator)
		FROM %s.cdr WHERE caller_number = ?`, s.db), number).Scan(&m.Name, &m.Operator)
	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT location_name FROM %s.cdr
		WHERE caller_number = ? OR callee_number = ?
		GROUP BY location_name ORDER BY count() DESC LIMIT 1`, s.db),
		number, number).Scan(&m.TopTower)
	return m, nil
}

// Compare returns behavioral metrics for two numbers plus how directly they are
// linked (direct calls + count of contacts they share).
func (s *CHStore) Compare(ctx context.Context, a, b string) (*CompareResult, error) {
	ma, err := s.compareMetrics(ctx, a)
	if err != nil {
		return nil, err
	}
	mb, err := s.compareMetrics(ctx, b)
	if err != nil {
		return nil, err
	}
	res := &CompareResult{A: ma, B: mb}

	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT count() FROM %s.cdr
		WHERE (caller_number = ? AND callee_number = ?)
		   OR (caller_number = ? AND callee_number = ?)`, s.db),
		a, b, b, a).Scan(&res.DirectCalls)

	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT count() FROM (
			(SELECT DISTINCT if(caller_number = ?, callee_number, caller_number) AS other
			 FROM %s.cdr WHERE caller_number = ? OR callee_number = ?)
			INTERSECT
			(SELECT DISTINCT if(caller_number = ?, callee_number, caller_number) AS other
			 FROM %s.cdr WHERE caller_number = ? OR callee_number = ?)
		)
		WHERE other != ? AND other != ?`, s.db, s.db),
		a, a, a, b, b, b, a, b).Scan(&res.CommonContacts)

	return res, nil
}

// --- temporal anomaly detection ---

type AnomalyDay struct {
	Date    string  `json:"date"`
	Calls   uint64  `json:"calls"`
	ZScore  float64 `json:"zscore"`
	Anomaly bool    `json:"anomaly"`
}

type AnomalyResult struct {
	Number  string       `json:"number"`
	Mean    float64      `json:"mean"`
	Stddev  float64      `json:"stddev"`
	Series  []AnomalyDay `json:"series"`
	Spikes  []AnomalyDay `json:"spikes"`
}

// Anomalies returns the number's daily call-volume series and flags days whose
// volume sits more than 2.5 standard deviations above the mean (a spike that
// often marks a burst of activity worth a closer look).
func (s *CHStore) Anomalies(ctx context.Context, number string) (*AnomalyResult, error) {
	res := &AnomalyResult{Number: number, Series: []AnomalyDay{}, Spikes: []AnomalyDay{}}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT toDate(call_start) AS d, count() AS c
		FROM %s.cdr WHERE caller_number = ? OR callee_number = ?
		GROUP BY d ORDER BY d`, s.db), number, number)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type pt struct {
		date string
		c    uint64
	}
	pts := []pt{}
	var sum float64
	for rows.Next() {
		var d time.Time
		var c uint64
		if err := rows.Scan(&d, &c); err != nil {
			return nil, err
		}
		pts = append(pts, pt{d.Format("2006-01-02"), c})
		sum += float64(c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(pts) == 0 {
		return res, nil
	}

	mean := sum / float64(len(pts))
	var varSum float64
	for _, p := range pts {
		d := float64(p.c) - mean
		varSum += d * d
	}
	std := math.Sqrt(varSum / float64(len(pts)))
	res.Mean = math.Round(mean*100) / 100
	res.Stddev = math.Round(std*100) / 100

	for _, p := range pts {
		z := 0.0
		if std > 0 {
			z = (float64(p.c) - mean) / std
		}
		day := AnomalyDay{
			Date: p.date, Calls: p.c,
			ZScore:  math.Round(z*100) / 100,
			Anomaly: z >= 2.5 && p.c >= 5,
		}
		res.Series = append(res.Series, day)
		if day.Anomaly {
			res.Spikes = append(res.Spikes, day)
		}
	}
	return res, nil
}
