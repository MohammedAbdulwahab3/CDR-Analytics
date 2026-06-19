package main

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := loadConfig()

	// --- connect to stores (with a short retry window for compose startup) ---
	ch := mustCH(cfg)
	mg := mustMG(cfg)
	defer mg.close(context.Background())
	cache := newCache(cfg.RedisAddr, cfg.CacheTTL)
	store := newStore(cfg.RedisAddr)

	h := &Handlers{ch: ch, mg: mg, cache: cache, auth: newAuth(cfg), store: store}
	app := buildApp(h)

	log.Printf("listening on :%s (auth enabled: %v)", cfg.Port, cfg.AuthEnabled)
	log.Fatal(app.Listen(":" + cfg.Port))
}

// buildApp wires middleware and routes. Extracted so tests can exercise the
// HTTP layer without live datastores.
func buildApp(h *Handlers) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "Telecom CDR Analytics API",
		ErrorHandler: errorHandler,
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Public auth endpoint.
	app.Post("/auth/login", h.auth.Login)

	// Live SSE feed authenticates via a query-param token (EventSource cannot
	// set headers), so it sits outside the requireAuth group.
	app.Get("/live", h.Live)

	// Everything below requires a valid analyst token. Targeted routes also
	// pass through warrantGate (active-warrant check + audit). Dataset-wide
	// routes are audited without a per-number warrant.
	api := app.Group("/", h.requireAuth)
	api.Get("/me", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"analyst": c.Locals("analyst")})
	})

	// Per-number routes — warrant-gated + audited.
	api.Get("/search/:number", h.warrantGate, h.Search)
	api.Get("/graph/:number", h.warrantGate, h.Graph)
	api.Get("/timeline/:number", h.warrantGate, h.Timeline)
	api.Get("/colocation/:number", h.warrantGate, h.CoLocation)
	api.Get("/link/:a/:b", h.warrantGate, h.Link)
	api.Get("/flags/:number", h.warrantGate, h.Flags)
	api.Get("/patterns/:number", h.warrantGate, h.Patterns)
	api.Get("/trajectory/:number", h.warrantGate, h.Trajectory)
	api.Get("/anomalies/:number", h.warrantGate, h.Anomalies)
	api.Get("/network/:number", h.warrantGate, h.Network)
	api.Get("/compare/:a/:b", h.warrantGate, h.Compare)

	// Dataset-wide analytics — audited, no per-number warrant.
	api.Get("/stats", h.auditOnly("stats"), h.Stats)
	api.Get("/find", h.auditOnly("find"), h.Find)
	api.Get("/alerts", h.auditOnly("alerts"), h.Alerts)
	api.Get("/audit", h.auditOnly("audit"), h.Audit)
	api.Get("/samples", h.Samples)

	// Investigation cases.
	api.Get("/cases", h.ListCases)
	api.Post("/cases", h.CreateCase)
	api.Get("/cases/:id", h.GetCase)
	api.Delete("/cases/:id", h.DeleteCase)
	api.Post("/cases/:id/notes", h.AddCaseNote)
	api.Post("/cases/:id/targets", h.AddCaseTarget)
	api.Delete("/cases/:id/targets/:number", h.RemoveCaseTarget)
	api.Post("/cases/:id/status", h.SetCaseStatus)

	// Watchlist.
	api.Get("/watchlist", h.ListWatch)
	api.Post("/watchlist", h.AddWatch)
	api.Delete("/watchlist/:number", h.RemoveWatch)

	// Warrant management.
	api.Get("/warrants", h.ListWarrants)
	api.Post("/warrants", h.CreateWarrant)
	api.Post("/warrants/:id/revoke", h.RevokeWarrant)

	// Flagged-persons registry (advanced flagging).
	api.Get("/flagged", h.ListFlagged)
	api.Post("/flagged", h.FlagPerson)
	api.Delete("/flagged/:number", h.UnflagPerson)
	return app
}

func mustCH(cfg Config) *CHStore {
	var lastErr error
	for i := 0; i < 30; i++ {
		s, err := newCHStore(cfg)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err = s.ping(ctx)
			cancel()
			if err == nil {
				log.Println("connected to ClickHouse")
				return s
			}
		}
		lastErr = err
		log.Printf("waiting for ClickHouse (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("ClickHouse unavailable: %v", lastErr)
	return nil
}

func mustMG(cfg Config) *MGStore {
	var lastErr error
	for i := 0; i < 30; i++ {
		s, err := newMGStore(cfg)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err = s.ping(ctx)
			cancel()
			if err == nil {
				log.Println("connected to Memgraph")
				return s
			}
		}
		lastErr = err
		log.Printf("waiting for Memgraph (%d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("Memgraph unavailable: %v", lastErr)
	return nil
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{"error": err.Error()})
}
