package main

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// Ego-network analytics for a single subscriber: who the key players are and how
// tightly knit their contact circle is. Implemented in pure Cypher so it works
// on the core Memgraph image (no MAGE algorithm library required).

type KeyPlayer struct {
	Number string `json:"number"`
	Name   string `json:"name"`
	Degree int64  `json:"degree"` // overall contact count of this player
}

type NetworkAnalytics struct {
	Number         string      `json:"number"`
	EgoSize        int64       `json:"ego_size"`        // distinct subscribers within 2 hops
	DirectContacts int64       `json:"direct_contacts"` // depth-1 neighbours
	InternalEdges  int64       `json:"internal_edges"`  // contact↔contact links (cohesion)
	Density        float64     `json:"density"`         // 0..1, how interconnected the circle is
	KeyPlayers     []KeyPlayer `json:"key_players"`
}

// Network computes ego-network metrics + key players for a number.
func (s *MGStore) Network(ctx context.Context, number string) (*NetworkAnalytics, error) {
	sess := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer sess.Close(ctx)

	res := &NetworkAnalytics{Number: number, KeyPlayers: []KeyPlayer{}}
	params := map[string]any{"number": number}

	// Sizes: direct contacts and the 2-hop ego size.
	if r, err := sess.Run(ctx, `
		MATCH (s:Subscriber {number: $number})-[:CALLED]-(c:Subscriber)
		RETURN count(DISTINCT c) AS direct`, params); err == nil && r.Next(ctx) {
		res.DirectContacts = asInt64(mustGet(r.Record(), "direct"))
	}
	if r, err := sess.Run(ctx, `
		MATCH (s:Subscriber {number: $number})-[:CALLED*1..2]-(n:Subscriber)
		WHERE n.number <> $number
		RETURN count(DISTINCT n) AS ego`, params); err == nil && r.Next(ctx) {
		res.EgoSize = asInt64(mustGet(r.Record(), "ego"))
	}

	// Cohesion: how many of the target's contacts also call each other.
	if r, err := sess.Run(ctx, `
		MATCH (s:Subscriber {number: $number})-[:CALLED]-(a:Subscriber)
		MATCH (s)-[:CALLED]-(b:Subscriber)
		WHERE a.number < b.number
		MATCH (a)-[:CALLED]-(b)
		RETURN count(DISTINCT [a.number, b.number]) AS edges`, params); err == nil && r.Next(ctx) {
		res.InternalEdges = asInt64(mustGet(r.Record(), "edges"))
	}
	if res.DirectContacts > 1 {
		possible := float64(res.DirectContacts) * float64(res.DirectContacts-1) / 2
		res.Density = float64(res.InternalEdges) / possible
	}

	// Key players: members of the contact circle with the highest overall degree.
	r, err := sess.Run(ctx, `
		MATCH (s:Subscriber {number: $number})-[:CALLED]-(c:Subscriber)
		WITH DISTINCT c
		MATCH (c)-[:CALLED]-(m:Subscriber)
		RETURN c.number AS number, c.name AS name, count(DISTINCT m) AS degree
		ORDER BY degree DESC
		LIMIT 10`, params)
	if err != nil {
		return nil, err
	}
	for r.Next(ctx) {
		rec := r.Record()
		num, _ := rec.Get("number")
		name, _ := rec.Get("name")
		deg, _ := rec.Get("degree")
		res.KeyPlayers = append(res.KeyPlayers, KeyPlayer{
			Number: asString(num), Name: asString(name), Degree: asInt64(deg),
		})
	}
	return res, r.Err()
}
