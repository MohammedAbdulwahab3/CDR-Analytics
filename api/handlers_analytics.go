package main

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Handlers for the dataset-wide and cross-dataset analytics endpoints.

// GET /stats — dataset overview (KPIs + chart series).
func (h *Handlers) Stats(c *fiber.Ctx) error {
	return h.cached(c, "stats", func() (any, error) {
		ctx, cancel := context.WithTimeout(c.UserContext(), 30*time.Second)
		defer cancel()
		return h.ch.Stats(ctx)
	})
}

// GET /find?q=&limit= — fuzzy search across the dataset.
func (h *Handlers) Find(c *fiber.Ctx) error {
	q := c.Query("q")
	if len(q) < 2 {
		return fiber.NewError(fiber.StatusBadRequest, "query must be at least 2 characters")
	}
	limit := c.QueryInt("limit", 25)
	if limit < 1 || limit > 100 {
		limit = 25
	}
	key := fmt.Sprintf("find:%s:%d", q, limit)
	return h.cached(c, key, func() (any, error) {
		ctx, cancel := context.WithTimeout(c.UserContext(), 20*time.Second)
		defer cancel()
		hits, err := h.ch.Find(ctx, q, limit)
		if err != nil {
			return nil, err
		}
		return fiber.Map{"query": q, "hits": hits}, nil
	})
}

// GET /compare/:a/:b — two subscribers side by side.
func (h *Handlers) Compare(c *fiber.Ctx) error {
	a, b := c.Params("a"), c.Params("b")
	if !validNumber(a) || !validNumber(b) {
		return fiber.NewError(fiber.StatusBadRequest, "invalid number format")
	}
	key := fmt.Sprintf("compare:%s:%s", a, b)
	return h.cached(c, key, func() (any, error) {
		ctx, cancel := context.WithTimeout(c.UserContext(), 20*time.Second)
		defer cancel()
		return h.ch.Compare(ctx, a, b)
	})
}

// GET /anomalies/:number — daily volume series + flagged spikes.
func (h *Handlers) Anomalies(c *fiber.Ctx) error {
	number := c.Params("number")
	if !validNumber(number) {
		return fiber.NewError(fiber.StatusBadRequest, "invalid number format")
	}
	return h.cached(c, "anomalies:"+number, func() (any, error) {
		ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
		defer cancel()
		return h.ch.Anomalies(ctx, number)
	})
}

// GET /network/:number — ego-network analytics + key players.
func (h *Handlers) Network(c *fiber.Ctx) error {
	number := c.Params("number")
	if !validNumber(number) {
		return fiber.NewError(fiber.StatusBadRequest, "invalid number format")
	}
	return h.cached(c, "network:"+number, func() (any, error) {
		ctx, cancel := context.WithTimeout(c.UserContext(), 20*time.Second)
		defer cancel()
		return h.mg.Network(ctx, number)
	})
}
