package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/redis/go-redis/v9"
)

// Store is durable analyst state — investigation cases and watchlists — kept in
// Redis under non-expiring keys (distinct from the short-TTL result Cache). In a
// production build this would be a relational store; Redis keeps the demo
// self-contained while still surviving restarts (with AOF/RDB persistence).
type Store struct {
	rdb *redis.Client
}

func newStore(addr string) *Store {
	return &Store{rdb: redis.NewClient(&redis.Options{Addr: addr})}
}

const (
	kCaseSeq   = "cdr:case_seq"
	kCaseSet   = "cdr:cases"     // sorted set: case id -> created unix
	kCaseHash  = "cdr:case:%s"   // JSON blob per case
	kWatchSet  = "cdr:watchlist" // sorted set: number -> added unix
	kWatchHash = "cdr:watch:%s"  // JSON blob per watch item
)

// --- cases ---

type CaseNote struct {
	Ts      string `json:"ts"`
	Analyst string `json:"analyst"`
	Text    string `json:"text"`
}

type Case struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Status    string     `json:"status"` // open | closed
	CreatedBy string     `json:"created_by"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
	Targets   []string   `json:"targets"`
	Notes     []CaseNote `json:"notes"`
}

func nowISO() string { return time.Now().UTC().Format(time.RFC3339) }

func (s *Store) saveCase(ctx context.Context, c *Case) error {
	c.UpdatedAt = nowISO()
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, fmt.Sprintf(kCaseHash, c.ID), b, 0).Err()
}

func (s *Store) CreateCase(ctx context.Context, title, analyst string) (*Case, error) {
	seq, err := s.rdb.Incr(ctx, kCaseSeq).Result()
	if err != nil {
		return nil, err
	}
	c := &Case{
		ID: fmt.Sprintf("INV-%03d", seq), Title: title, Status: "open",
		CreatedBy: analyst, CreatedAt: nowISO(), Targets: []string{}, Notes: []CaseNote{},
	}
	if err := s.saveCase(ctx, c); err != nil {
		return nil, err
	}
	if err := s.rdb.ZAdd(ctx, kCaseSet, redis.Z{
		Score: float64(time.Now().Unix()), Member: c.ID,
	}).Err(); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Store) GetCase(ctx context.Context, id string) (*Case, error) {
	b, err := s.rdb.Get(ctx, fmt.Sprintf(kCaseHash, id)).Bytes()
	if err != nil {
		return nil, err
	}
	var c Case
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListCases(ctx context.Context) ([]Case, error) {
	ids, err := s.rdb.ZRevRange(ctx, kCaseSet, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	out := []Case{}
	for _, id := range ids {
		if c, err := s.GetCase(ctx, id); err == nil {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (s *Store) AddTarget(ctx context.Context, id, number string) (*Case, error) {
	c, err := s.GetCase(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, t := range c.Targets {
		if t == number {
			return c, nil // already present
		}
	}
	c.Targets = append(c.Targets, number)
	return c, s.saveCase(ctx, c)
}

func (s *Store) RemoveTarget(ctx context.Context, id, number string) (*Case, error) {
	c, err := s.GetCase(ctx, id)
	if err != nil {
		return nil, err
	}
	kept := c.Targets[:0]
	for _, t := range c.Targets {
		if t != number {
			kept = append(kept, t)
		}
	}
	c.Targets = kept
	return c, s.saveCase(ctx, c)
}

func (s *Store) AddNote(ctx context.Context, id, analyst, text string) (*Case, error) {
	c, err := s.GetCase(ctx, id)
	if err != nil {
		return nil, err
	}
	c.Notes = append(c.Notes, CaseNote{Ts: nowISO(), Analyst: analyst, Text: text})
	return c, s.saveCase(ctx, c)
}

func (s *Store) SetStatus(ctx context.Context, id, status string) (*Case, error) {
	c, err := s.GetCase(ctx, id)
	if err != nil {
		return nil, err
	}
	c.Status = status
	return c, s.saveCase(ctx, c)
}

func (s *Store) DeleteCase(ctx context.Context, id string) error {
	if err := s.rdb.Del(ctx, fmt.Sprintf(kCaseHash, id)).Err(); err != nil {
		return err
	}
	return s.rdb.ZRem(ctx, kCaseSet, id).Err()
}

// --- watchlist ---

type WatchItem struct {
	Number  string `json:"number"`
	Reason  string `json:"reason"`
	AddedBy string `json:"added_by"`
	AddedAt string `json:"added_at"`
}

func (s *Store) AddWatch(ctx context.Context, number, reason, analyst string) error {
	item := WatchItem{Number: number, Reason: reason, AddedBy: analyst, AddedAt: nowISO()}
	b, _ := json.Marshal(item)
	if err := s.rdb.Set(ctx, fmt.Sprintf(kWatchHash, number), b, 0).Err(); err != nil {
		return err
	}
	return s.rdb.ZAdd(ctx, kWatchSet, redis.Z{Score: float64(time.Now().Unix()), Member: number}).Err()
}

func (s *Store) RemoveWatch(ctx context.Context, number string) error {
	if err := s.rdb.Del(ctx, fmt.Sprintf(kWatchHash, number)).Err(); err != nil {
		return err
	}
	return s.rdb.ZRem(ctx, kWatchSet, number).Err()
}

func (s *Store) ListWatch(ctx context.Context) ([]WatchItem, error) {
	nums, err := s.rdb.ZRevRange(ctx, kWatchSet, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	out := []WatchItem{}
	for _, n := range nums {
		if b, err := s.rdb.Get(ctx, fmt.Sprintf(kWatchHash, n)).Bytes(); err == nil {
			var w WatchItem
			if json.Unmarshal(b, &w) == nil {
				out = append(out, w)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].AddedAt > out[j].AddedAt })
	return out, nil
}
