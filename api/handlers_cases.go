package main

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Handlers for investigation cases, watchlists, and warrant management. None are
// cached (they are mutable analyst state). Case/watchlist state lives in the
// durable Store; warrants live in ClickHouse.

func (h *Handlers) analyst(c *fiber.Ctx) string {
	if a, _ := c.Locals("analyst").(string); a != "" {
		return a
	}
	return "anonymous"
}

func (h *Handlers) storeCtx(c *fiber.Ctx) (context.Context, context.CancelFunc, error) {
	if h.store == nil {
		return nil, nil, fiber.NewError(fiber.StatusServiceUnavailable, "case store unavailable")
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	return ctx, cancel, nil
}

// --- cases ---

func (h *Handlers) ListCases(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	cases, err := h.store.ListCases(ctx)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"cases": cases})
}

func (h *Handlers) CreateCase(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	var body struct {
		Title string `json:"title"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Title) == "" {
		return fiber.NewError(fiber.StatusBadRequest, "title required")
	}
	cs, err := h.store.CreateCase(ctx, strings.TrimSpace(body.Title), h.analyst(c))
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(cs)
}

func (h *Handlers) GetCase(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	cs, err := h.store.GetCase(ctx, c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "case not found")
	}
	return c.JSON(cs)
}

func (h *Handlers) DeleteCase(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	if err := h.store.DeleteCase(ctx, c.Params("id")); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handlers) AddCaseNote(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	var body struct {
		Text string `json:"text"`
	}
	if err := c.BodyParser(&body); err != nil || strings.TrimSpace(body.Text) == "" {
		return fiber.NewError(fiber.StatusBadRequest, "text required")
	}
	cs, err := h.store.AddNote(ctx, c.Params("id"), h.analyst(c), strings.TrimSpace(body.Text))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "case not found")
	}
	return c.JSON(cs)
}

func (h *Handlers) AddCaseTarget(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	var body struct {
		Number string `json:"number"`
	}
	if err := c.BodyParser(&body); err != nil || !validNumber(body.Number) {
		return fiber.NewError(fiber.StatusBadRequest, "valid number required")
	}
	cs, err := h.store.AddTarget(ctx, c.Params("id"), body.Number)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "case not found")
	}
	return c.JSON(cs)
}

func (h *Handlers) RemoveCaseTarget(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	cs, err := h.store.RemoveTarget(ctx, c.Params("id"), c.Params("number"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "case not found")
	}
	return c.JSON(cs)
}

func (h *Handlers) SetCaseStatus(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	var body struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&body); err != nil || (body.Status != "open" && body.Status != "closed") {
		return fiber.NewError(fiber.StatusBadRequest, "status must be open or closed")
	}
	cs, err := h.store.SetStatus(ctx, c.Params("id"), body.Status)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "case not found")
	}
	return c.JSON(cs)
}

// --- watchlist ---

func (h *Handlers) ListWatch(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	items, err := h.store.ListWatch(ctx)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"watchlist": items})
}

func (h *Handlers) AddWatch(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	var body struct {
		Number string `json:"number"`
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&body); err != nil || !validNumber(body.Number) {
		return fiber.NewError(fiber.StatusBadRequest, "valid number required")
	}
	if err := h.store.AddWatch(ctx, body.Number, strings.TrimSpace(body.Reason), h.analyst(c)); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"ok": true})
}

func (h *Handlers) RemoveWatch(c *fiber.Ctx) error {
	ctx, cancel, err := h.storeCtx(c)
	if err != nil {
		return err
	}
	defer cancel()
	if err := h.store.RemoveWatch(ctx, c.Params("number")); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

// --- warrant management ---

func (h *Handlers) ListWarrants(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
	defer cancel()
	limit := c.QueryInt("limit", 100)
	if limit < 1 || limit > 500 {
		limit = 100
	}
	warrants, err := h.ch.ListWarrants(ctx, c.Query("q"), limit)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"warrants": warrants})
}

func (h *Handlers) CreateWarrant(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
	defer cancel()
	var body struct {
		Number string `json:"number"`
		Reason string `json:"reason"`
		Days   int    `json:"days"`
	}
	if err := c.BodyParser(&body); err != nil || !validNumber(body.Number) {
		return fiber.NewError(fiber.StatusBadRequest, "valid number required")
	}
	w, err := h.ch.CreateWarrant(ctx, body.Number, h.analyst(c), strings.TrimSpace(body.Reason), body.Days)
	if err != nil {
		return err
	}
	h.ch.WriteAudit(ctx, h.analyst(c), "warrant_issue", body.Number, w.WarrantID, "allowed", c.IP())
	return c.Status(fiber.StatusCreated).JSON(w)
}

func (h *Handlers) RevokeWarrant(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
	defer cancel()
	id := c.Params("id")
	if err := h.ch.RevokeWarrant(ctx, id); err != nil {
		return err
	}
	h.ch.WriteAudit(ctx, h.analyst(c), "warrant_revoke", id, id, "allowed", c.IP())
	return c.JSON(fiber.Map{"ok": true, "warrant_id": id})
}

// --- flagged-persons registry ---

func (h *Handlers) ListFlagged(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
	defer cancel()
	limit := c.QueryInt("limit", 200)
	if limit < 1 || limit > 1000 {
		limit = 200
	}
	people, err := h.ch.ListFlagged(ctx, limit)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"flagged": people})
}

func (h *Handlers) FlagPerson(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
	defer cancel()
	var body struct {
		Number   string `json:"number"`
		Category string `json:"category"`
		Severity string `json:"severity"`
		Reason   string `json:"reason"`
	}
	if err := c.BodyParser(&body); err != nil || !validNumber(body.Number) {
		return fiber.NewError(fiber.StatusBadRequest, "valid number required")
	}
	if err := h.ch.FlagPerson(ctx, body.Number, body.Category, body.Severity,
		strings.TrimSpace(body.Reason), h.analyst(c)); err != nil {
		return err
	}
	h.ch.WriteAudit(ctx, h.analyst(c), "flag_person", body.Number, "", "allowed", c.IP())
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"ok": true, "number": body.Number})
}

func (h *Handlers) UnflagPerson(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 15*time.Second)
	defer cancel()
	number := c.Params("number")
	if !validNumber(number) {
		return fiber.NewError(fiber.StatusBadRequest, "invalid number format")
	}
	if err := h.ch.UnflagPerson(ctx, number, h.analyst(c)); err != nil {
		return err
	}
	h.ch.WriteAudit(ctx, h.analyst(c), "unflag_person", number, "", "allowed", c.IP())
	return c.JSON(fiber.Map{"ok": true, "number": number})
}
