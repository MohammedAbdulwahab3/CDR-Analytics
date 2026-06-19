package main

import (
	"context"
	"fmt"
	"time"
)

// This file holds dataset-wide analytics that power the Overview dashboard and
// the cross-dataset tools (find / compare / anomalies). All queries are
// ClickHouse aggregations; the handlers front them with the Redis cache.

// --- result types ---

// Bucket is a generic label→count pair (operator split, call-type split, …).
type Bucket struct {
	Label string `json:"label"`
	Value uint64 `json:"value"`
}

// TimePoint is one day on the call-volume time series.
type TimePoint struct {
	Date    string `json:"date"`
	Calls   uint64 `json:"calls"`
	Minutes uint64 `json:"minutes"`
}

// TopTower is a busiest-cell entry for the dataset map / bar chart.
type TopTower struct {
	CellID       string  `json:"cell_id"`
	LocationName string  `json:"location_name"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Hits         uint64  `json:"hits"`
}

// DatasetStats is the full payload behind GET /stats.
type DatasetStats struct {
	TotalCDRs     uint64      `json:"total_cdrs"`
	Subscribers   uint64      `json:"subscribers"`
	Towers        uint64      `json:"towers"`
	TotalMinutes  uint64      `json:"total_minutes"`
	SharedDevices uint64      `json:"shared_devices"`
	RoamingPct    float64     `json:"roaming_pct"`
	FirstCall     string      `json:"first_call"`
	LastCall      string      `json:"last_call"`
	Volume        []TimePoint `json:"volume"`
	Operators     []Bucket    `json:"operators"`
	CallTypes     []Bucket    `json:"call_types"`
	NetworkTypes  []Bucket    `json:"network_types"`
	Results       []Bucket    `json:"results"`
	Hourly        []Bucket    `json:"hourly"`
	TopTowers     []TopTower  `json:"top_towers"`
}

// Stats computes the dataset-wide overview. Heavier than the per-number
// endpoints (several full scans) but cached for the configured TTL.
func (s *CHStore) Stats(ctx context.Context) (*DatasetStats, error) {
	res := &DatasetStats{
		Volume: []TimePoint{}, Operators: []Bucket{}, CallTypes: []Bucket{},
		NetworkTypes: []Bucket{}, Results: []Bucket{}, Hourly: []Bucket{},
		TopTowers: []TopTower{},
	}

	// Headline counters in a single pass over the fact table.
	var first, last time.Time
	row := s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT count() AS total,
		       uniqExact(caller_number) AS subs,
		       uniqExact(cell_id) AS towers,
		       sum(duration_sec) AS dur,
		       countIf(roaming_flag = 1) AS roaming,
		       min(call_start) AS first_call,
		       max(call_start) AS last_call
		FROM %s.cdr`, s.db))
	var totalDur, roaming uint64
	if err := row.Scan(&res.TotalCDRs, &res.Subscribers, &res.Towers,
		&totalDur, &roaming, &first, &last); err != nil {
		return nil, err
	}
	res.TotalMinutes = totalDur / 60
	if res.TotalCDRs > 0 {
		res.RoamingPct = float64(roaming) / float64(res.TotalCDRs) * 100
	}
	res.FirstCall = first.Format("2006-01-02")
	res.LastCall = last.Format("2006-01-02")

	// Distinct IMEIs shared by more than one subscriber (SIM-swap signal count).
	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT count() FROM (
			SELECT imei FROM %s.cdr GROUP BY imei HAVING uniqExact(caller_number) > 1
		)`, s.db)).Scan(&res.SharedDevices)

	// Daily call-volume time series.
	if rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT toDate(call_start) AS d, count() AS c, sum(duration_sec) AS dur
		FROM %s.cdr GROUP BY d ORDER BY d`, s.db)); err == nil {
		for rows.Next() {
			var d time.Time
			var c, dur uint64
			if err := rows.Scan(&d, &c, &dur); err != nil {
				rows.Close()
				return nil, err
			}
			res.Volume = append(res.Volume, TimePoint{
				Date: d.Format("2006-01-02"), Calls: c, Minutes: dur / 60,
			})
		}
		rows.Close()
	}

	// Categorical splits.
	res.Operators, _ = s.bucket(ctx, "operator")
	res.CallTypes, _ = s.bucket(ctx, "call_type")
	res.NetworkTypes, _ = s.bucket(ctx, "network_type")
	res.Results, _ = s.bucket(ctx, "call_result")

	// Hourly distribution (0..23).
	if rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT toHour(call_start) AS h, count() AS c
		FROM %s.cdr GROUP BY h ORDER BY h`, s.db)); err == nil {
		for rows.Next() {
			var h uint8
			var c uint64
			if err := rows.Scan(&h, &c); err != nil {
				rows.Close()
				return nil, err
			}
			res.Hourly = append(res.Hourly, Bucket{Label: fmt.Sprintf("%02d", h), Value: c})
		}
		rows.Close()
	}

	// Busiest towers.
	if rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT cell_id, any(location_name), any(latitude), any(longitude), count() AS c
		FROM %s.cdr GROUP BY cell_id ORDER BY c DESC LIMIT 12`, s.db)); err == nil {
		for rows.Next() {
			var t TopTower
			if err := rows.Scan(&t.CellID, &t.LocationName, &t.Latitude, &t.Longitude, &t.Hits); err != nil {
				rows.Close()
				return nil, err
			}
			res.TopTowers = append(res.TopTowers, t)
		}
		rows.Close()
	}

	return res, nil
}

// bucket runs a GROUP BY <col> count and returns label→value pairs, biggest
// first. col is a fixed identifier from our own call sites (never user input).
func (s *CHStore) bucket(ctx context.Context, col string) ([]Bucket, error) {
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT %s AS label, count() AS c FROM %s.cdr
		GROUP BY label ORDER BY c DESC`, col, s.db))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bucket{}
	for rows.Next() {
		var b Bucket
		if err := rows.Scan(&b.Label, &b.Value); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
