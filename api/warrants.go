package main

import (
	"context"
	"fmt"
	"time"
)

// Warrant lifecycle management over the existing telecom.warrants table. The
// warrantGate middleware already reads this table to authorize per-number
// access; here analysts can list, issue, and revoke warrants from the UI
// instead of relying solely on the ingest-time auto-seed.

type Warrant struct {
	WarrantID string `json:"warrant_id"`
	Target    string `json:"target_number"`
	Analyst   string `json:"analyst"`
	Reason    string `json:"reason"`
	ValidFrom string `json:"valid_from"`
	ValidTo   string `json:"valid_to"`
	CreatedAt string `json:"created_at"`
	Active    bool   `json:"active"`
}

// ListWarrants returns warrants, optionally filtered by a target-number prefix,
// active ones first, then most-recently created.
func (s *CHStore) ListWarrants(ctx context.Context, q string, limit int) ([]Warrant, error) {
	where := ""
	args := []any{}
	if q != "" {
		where = "WHERE target_number LIKE ?"
		args = append(args, q+"%")
	}
	args = append(args, limit)
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT warrant_id, target_number, analyst, reason,
		       toString(valid_from), toString(valid_to), toString(created_at),
		       (valid_from <= now() AND valid_to >= now()) AS active
		FROM %s.warrants
		%s
		ORDER BY active DESC, created_at DESC
		LIMIT ?`, s.db, where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Warrant{}
	for rows.Next() {
		var w Warrant
		var active uint8
		if err := rows.Scan(&w.WarrantID, &w.Target, &w.Analyst, &w.Reason,
			&w.ValidFrom, &w.ValidTo, &w.CreatedAt, &active); err != nil {
			return nil, err
		}
		w.Active = active == 1
		out = append(out, w)
	}
	return out, rows.Err()
}

// CreateWarrant issues a new active warrant for a number, valid for `days`.
func (s *CHStore) CreateWarrant(ctx context.Context, number, analyst, reason string, days int) (*Warrant, error) {
	if days < 1 {
		days = 90
	}
	id := fmt.Sprintf("W-%s-%d", number, time.Now().Unix())
	from := time.Now().Add(-1 * time.Minute)
	to := time.Now().AddDate(0, 0, days)
	if reason == "" {
		reason = "Issued via analyst console"
	}
	err := s.conn.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %s.warrants
			(warrant_id, target_number, analyst, reason, valid_from, valid_to)
		VALUES (?, ?, ?, ?, ?, ?)`, s.db),
		id, number, analyst, reason, from, to)
	if err != nil {
		return nil, err
	}
	return &Warrant{
		WarrantID: id, Target: number, Analyst: analyst, Reason: reason,
		ValidFrom: from.Format("2006-01-02 15:04:05"),
		ValidTo:   to.Format("2006-01-02 15:04:05"),
		Active:    true,
	}, nil
}

// RevokeWarrant expires a warrant immediately (keeps the row for the audit
// trail). Uses a ClickHouse lightweight UPDATE mutation.
func (s *CHStore) RevokeWarrant(ctx context.Context, warrantID string) error {
	return s.conn.Exec(ctx, fmt.Sprintf(`
		ALTER TABLE %s.warrants UPDATE valid_to = now() - INTERVAL 1 SECOND
		WHERE warrant_id = ?`, s.db), warrantID)
}
