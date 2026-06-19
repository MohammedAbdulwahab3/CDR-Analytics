package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// Live operational feed. There is no real streaming ingest in this demo, so the
// API synthesizes a believable live ticker from the actual dataset: it samples
// real numbers and towers once, then emits Server-Sent Events (new CDRs and the
// occasional alert) on an interval. The browser consumes it with EventSource,
// which reconnects automatically when the stream is capped.

type livePool struct {
	numbers  []SampleTarget
	towers   []string
	networks []string
}

// LivePool samples a handful of real numbers and towers to drive the feed.
func (s *CHStore) LivePool(ctx context.Context) livePool {
	p := livePool{networks: []string{"2G", "3G", "4G", "5G"}}
	if rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT caller_number, any(subscriber_name)
		FROM %s.cdr GROUP BY caller_number ORDER BY count() DESC LIMIT 60`, s.db)); err == nil {
		for rows.Next() {
			var t SampleTarget
			if rows.Scan(&t.Number, &t.Name) == nil {
				p.numbers = append(p.numbers, t)
			}
		}
		rows.Close()
	}
	if rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT DISTINCT location_name FROM %s.cdr LIMIT 20`, s.db)); err == nil {
		for rows.Next() {
			var loc string
			if rows.Scan(&loc) == nil {
				p.towers = append(p.towers, loc)
			}
		}
		rows.Close()
	}
	return p
}

type liveEvent struct {
	Type     string `json:"type"` // cdr | alert
	Ts       string `json:"ts"`
	Caller   string `json:"caller,omitempty"`
	Callee   string `json:"callee,omitempty"`
	CallType string `json:"call_type,omitempty"`
	Location string `json:"location,omitempty"`
	Network  string `json:"network,omitempty"`
	Severity string `json:"severity,omitempty"`
	Label    string `json:"label,omitempty"`
	Number   string `json:"number,omitempty"`
}

var (
	liveCallTypes = []string{"voice", "voice", "voice", "sms", "data", "video"}
	liveAlerts    = []struct{ sev, label string }{
		{"high", "Possible burner activated"},
		{"high", "SIM-swap: handset shared"},
		{"medium", "Late-night activity spike"},
		{"low", "Cross-region roaming"},
	}
)

func (p livePool) gen(r *rand.Rand) liveEvent {
	now := time.Now().UTC().Format("15:04:05")
	if len(p.numbers) < 2 {
		return liveEvent{Type: "cdr", Ts: now, Caller: "—", Callee: "—"}
	}
	// ~1 in 9 events is an alert.
	if r.Intn(9) == 0 {
		a := liveAlerts[r.Intn(len(liveAlerts))]
		return liveEvent{
			Type: "alert", Ts: now, Severity: a.sev, Label: a.label,
			Number: p.numbers[r.Intn(len(p.numbers))].Number,
		}
	}
	a := p.numbers[r.Intn(len(p.numbers))]
	b := p.numbers[r.Intn(len(p.numbers))]
	loc := "Addis Ababa"
	if len(p.towers) > 0 {
		loc = p.towers[r.Intn(len(p.towers))]
	}
	return liveEvent{
		Type: "cdr", Ts: now, Caller: a.Number, Callee: b.Number,
		CallType: liveCallTypes[r.Intn(len(liveCallTypes))],
		Location: loc, Network: p.networks[r.Intn(len(p.networks))],
	}
}

// Live streams the synthetic operational feed as SSE. EventSource cannot send an
// Authorization header, so the token is accepted as a query parameter.
func (h *Handlers) Live(c *fiber.Ctx) error {
	if h.auth != nil && h.auth.enabled {
		tok := c.Query("token")
		if _, ok := h.auth.analystFromToken(tok); !ok {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool := h.ch.LivePool(ctx)
	cancel()

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		// Cap the stream; EventSource reconnects, which keeps goroutines bounded.
		for i := 0; i < 400; i++ {
			ev := pool.gen(r)
			b, _ := json.Marshal(ev)
			if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
				return
			}
			if err := w.Flush(); err != nil {
				return // client disconnected
			}
			time.Sleep(time.Duration(700+r.Intn(900)) * time.Millisecond)
		}
	}))
	return nil
}
