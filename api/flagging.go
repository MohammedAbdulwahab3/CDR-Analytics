package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ============================================================================
// Advanced flagging engine
// ============================================================================
// Two parts:
//   1. A flagged-persons registry (telecom.flagged_persons) that analysts curate
//      — designating numbers as suspect / known_offender / poi / associate /
//      informant with a severity.
//   2. A per-number risk engine that derives a weighted RiskScore (0-100) from
//      many behavioral, device, mobility, and *network* signals — including how
//      many flagged persons the number is connected to.
// ============================================================================

// --- registry types ---

type FlaggedPerson struct {
	Number    string `json:"number"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Severity  string `json:"severity"`
	Reason    string `json:"reason"`
	Analyst   string `json:"analyst"`
	FlaggedAt string `json:"flagged_at"`
}

var validFlagCategory = map[string]bool{
	"suspect": true, "known_offender": true, "poi": true,
	"associate": true, "informant": true,
}
var severityRank = map[string]int{"low": 1, "medium": 2, "high": 3, "critical": 4}

// FlagPerson designates (or re-designates) a number as a flagged individual.
func (s *CHStore) FlagPerson(ctx context.Context, number, category, severity, reason, analyst string) error {
	if !validFlagCategory[category] {
		category = "suspect"
	}
	if severityRank[severity] == 0 {
		severity = "medium"
	}
	if reason == "" {
		reason = "Flagged via analyst console"
	}
	return s.conn.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %s.flagged_persons (number, category, severity, reason, analyst, removed)
		VALUES (?, ?, ?, ?, ?, 0)`, s.db),
		number, category, severity, reason, analyst)
}

// UnflagPerson clears a designation by inserting a newer tombstone row.
func (s *CHStore) UnflagPerson(ctx context.Context, number, analyst string) error {
	return s.conn.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %s.flagged_persons (number, category, severity, reason, analyst, removed)
		VALUES (?, 'suspect', 'low', 'cleared', ?, 1)`, s.db),
		number, analyst)
}

// ListFlagged returns the active flagged-person registry, names enriched.
func (s *CHStore) ListFlagged(ctx context.Context, limit int) ([]FlaggedPerson, error) {
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT number, category, severity, reason, analyst, toString(flagged_at)
		FROM %s.flagged_persons FINAL
		WHERE removed = 0
		ORDER BY flagged_at DESC
		LIMIT ?`, s.db), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FlaggedPerson{}
	nums := []string{}
	for rows.Next() {
		var p FlaggedPerson
		if err := rows.Scan(&p.Number, &p.Category, &p.Severity, &p.Reason,
			&p.Analyst, &p.FlaggedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
		nums = append(nums, p.Number)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	names := s.namesFor(ctx, nums)
	for i := range out {
		out[i].Name = names[out[i].Number]
	}
	return out, nil
}

// flaggedSet loads the active registry into a map for fast in-Go membership
// tests (designation + shared-device-with-flagged checks).
func (s *CHStore) flaggedSet(ctx context.Context) map[string]FlaggedPerson {
	m := map[string]FlaggedPerson{}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT number, category, severity, reason FROM %s.flagged_persons FINAL
		WHERE removed = 0`, s.db))
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var p FlaggedPerson
		if rows.Scan(&p.Number, &p.Category, &p.Severity, &p.Reason) == nil {
			m[p.Number] = p
		}
	}
	return m
}

// namesFor resolves subscriber names for a set of numbers via a PK IN lookup.
func (s *CHStore) namesFor(ctx context.Context, nums []string) map[string]string {
	names := map[string]string{}
	if len(nums) == 0 {
		return names
	}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT caller_number, any(subscriber_name) FROM %s.cdr
		WHERE caller_number IN (?) GROUP BY caller_number`, s.db), nums)
	if err != nil {
		return names
	}
	defer rows.Close()
	for rows.Next() {
		var num, name string
		if rows.Scan(&num, &name) == nil {
			names[num] = name
		}
	}
	return names
}

// --- per-number risk engine ---

type Flag struct {
	Code     string `json:"code"`
	Label    string `json:"label"`
	Severity string `json:"severity"` // low | medium | high | critical
	Category string `json:"category"` // designation | network | device | behavioral | mobility
	Detail   string `json:"detail"`
	Score    int    `json:"score"` // contribution to the overall risk score
}

type FlaggedContact struct {
	Number   string `json:"number"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Severity string `json:"severity"`
	Calls    uint64 `json:"calls"`
}

type FlagsResult struct {
	Number string `json:"number"`

	// headline behavioral metrics
	TotalCalls uint64  `json:"total_calls"`
	OutCalls   uint64  `json:"out_calls"`
	Contacts   uint64  `json:"contacts"`
	ActiveDays uint64  `json:"active_days"`
	CallsPerDay float64 `json:"calls_per_day"`
	OutRatio   float64 `json:"out_ratio"`
	NightRatio float64 `json:"night_ratio"`
	ShortRatio float64 `json:"short_ratio"`
	FailedRatio float64 `json:"failed_ratio"`
	RoamingRatio float64 `json:"roaming_ratio"`
	AvgCallSec float64 `json:"avg_call_sec"`
	DeviceCount uint64 `json:"device_count"`
	CityCount  uint64  `json:"city_count"`
	MaxGapDays int     `json:"max_gap_days"`
	FirstSeen  string  `json:"first_seen"`
	LastSeen   string  `json:"last_seen"`

	// designation + network
	IsFlaggedPerson     bool             `json:"is_flagged_person"`
	Designation         *FlaggedPerson   `json:"designation"`
	SharedIMEI          []string         `json:"shared_imei_numbers"`
	FlaggedContacts     []FlaggedContact `json:"flagged_contacts"`
	FlaggedContactCount uint64           `json:"flagged_contact_count"`

	// scored output
	RiskScore int    `json:"risk_score"` // 0-100
	RiskLevel string `json:"risk_level"` // low | medium | high | critical
	Flags     []Flag `json:"flags"`
}

// Flags runs the full risk engine for a number.
func (s *CHStore) Flags(ctx context.Context, number string) (*FlagsResult, error) {
	res := &FlagsResult{Number: number, SharedIMEI: []string{}, FlaggedContacts: []FlaggedContact{}, Flags: []Flag{}}

	// 1. Behavioral metrics in one pass over the number's records (both parties).
	row := s.conn.QueryRow(ctx, fmt.Sprintf(`
		WITH ev AS (
			SELECT call_start, duration_sec, call_result, roaming_flag, location_name,
			       (caller_number = ?) AS is_out,
			       if(caller_number = ?, callee_number, caller_number) AS other
			FROM %s.cdr WHERE caller_number = ? OR callee_number = ?
		)
		SELECT count() AS total,
		       countIf(is_out) AS out_calls,
		       uniqExact(other) AS contacts,
		       uniqExact(toDate(call_start)) AS active_days,
		       if(count()=0,0,countIf(is_out)/count()) AS out_ratio,
		       if(count()=0,0,countIf(toHour(call_start)<5)/count()) AS night_ratio,
		       if(count()=0,0,countIf(call_result='answered' AND duration_sec<=10)/count()) AS short_ratio,
		       if(count()=0,0,countIf(call_result IN ('missed','failed','busy'))/count()) AS failed_ratio,
		       if(count()=0,0,countIf(roaming_flag=1)/count()) AS roaming_ratio,
		       avg(duration_sec) AS avg_sec,
		       uniqExact(location_name) AS city_count,
		       toString(min(call_start)) AS first_seen,
		       toString(max(call_start)) AS last_seen
		FROM ev`, s.db), number, number, number, number)
	if err := row.Scan(&res.TotalCalls, &res.OutCalls, &res.Contacts, &res.ActiveDays,
		&res.OutRatio, &res.NightRatio, &res.ShortRatio, &res.FailedRatio,
		&res.RoamingRatio, &res.AvgCallSec, &res.CityCount, &res.FirstSeen, &res.LastSeen); err != nil {
		return nil, err
	}
	if res.ActiveDays > 0 {
		res.CallsPerDay = float64(res.TotalCalls) / float64(res.ActiveDays)
	}

	// 2. Distinct handsets the number used (as the A-party / device owner).
	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT uniqExact(imei) FROM %s.cdr WHERE caller_number = ?`, s.db),
		number).Scan(&res.DeviceCount)

	// 3. Dormancy: largest gap (days) between consecutive active days.
	res.MaxGapDays = s.maxGapDays(ctx, number)

	// 4. Numbers sharing this number's handset (SIM-swap signal).
	_ = s.conn.QueryRow(ctx, fmt.Sprintf(`
		SELECT groupUniqArray(caller_number) FROM %s.cdr
		WHERE imei = (SELECT any(imei) FROM %s.cdr WHERE caller_number = ?)
		  AND caller_number != ?`, s.db, s.db), number, number).Scan(&res.SharedIMEI)

	// 5. Registry: designation + connections to flagged persons.
	flagged := s.flaggedSet(ctx)
	if fp, ok := flagged[number]; ok {
		res.IsFlaggedPerson = true
		cp := fp
		cp.Number = number
		res.Designation = &cp
	}
	res.FlaggedContacts = s.flaggedContacts(ctx, number)
	res.FlaggedContactCount = uint64(len(res.FlaggedContacts))

	// 6. Derive flags + score.
	s.deriveFlags(res, flagged)
	return res, nil
}

// maxGapDays returns the largest gap in days between consecutive active days.
func (s *CHStore) maxGapDays(ctx context.Context, number string) int {
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT toDate(call_start) AS d FROM %s.cdr
		WHERE caller_number = ? OR callee_number = ?
		GROUP BY d ORDER BY d`, s.db), number, number)
	if err != nil {
		return 0
	}
	defer rows.Close()
	var prev time.Time
	first := true
	maxGap := 0
	for rows.Next() {
		var d time.Time
		if rows.Scan(&d) != nil {
			continue
		}
		if !first {
			if g := int(d.Sub(prev).Hours() / 24); g > maxGap {
				maxGap = g
			}
		}
		prev = d
		first = false
	}
	return maxGap
}

// flaggedContacts finds the number's direct contacts that are flagged persons,
// with how many calls passed between them and the contact's designation.
func (s *CHStore) flaggedContacts(ctx context.Context, number string) []FlaggedContact {
	out := []FlaggedContact{}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(`
		SELECT t.other AS number, t.calls AS calls, fp.category AS category, fp.severity AS severity
		FROM (
			SELECT if(caller_number = ?, callee_number, caller_number) AS other, count() AS calls
			FROM %s.cdr WHERE caller_number = ? OR callee_number = ?
			GROUP BY other
		) AS t
		INNER JOIN (
			SELECT number, category, severity FROM %s.flagged_persons FINAL WHERE removed = 0
		) AS fp ON t.other = fp.number
		WHERE t.other != ?
		ORDER BY calls DESC
		LIMIT 50`, s.db, s.db), number, number, number, number)
	if err != nil {
		return out
	}
	defer rows.Close()
	nums := []string{}
	for rows.Next() {
		var c FlaggedContact
		if rows.Scan(&c.Number, &c.Calls, &c.Category, &c.Severity) == nil {
			out = append(out, c)
			nums = append(nums, c.Number)
		}
	}
	names := s.namesFor(ctx, nums)
	for i := range out {
		out[i].Name = names[out[i].Number]
	}
	return out
}

// deriveFlags turns the metrics + registry data into discrete flags and a
// weighted 0-100 risk score.
func (s *CHStore) deriveFlags(r *FlagsResult, flagged map[string]FlaggedPerson) {
	add := func(code, label, sev, cat, detail string, score int) {
		r.Flags = append(r.Flags, Flag{Code: code, Label: label, Severity: sev,
			Category: cat, Detail: detail, Score: score})
		r.RiskScore += score
	}

	// --- designation ---
	if r.Designation != nil {
		sev := r.Designation.Severity
		score := map[string]int{"low": 20, "medium": 35, "high": 45, "critical": 55}[sev]
		add("flagged_person", "Designated flagged person ("+r.Designation.Category+")",
			sev, "designation",
			fmt.Sprintf("Marked %s by %s — %s", r.Designation.Severity,
				r.Designation.Analyst, r.Designation.Reason), score)
	}

	// --- network: connections to flagged persons ---
	if r.FlaggedContactCount > 0 {
		hi := 0
		labels := []string{}
		for _, c := range r.FlaggedContacts {
			if severityRank[c.Severity] >= 3 {
				hi++
			}
			if len(labels) < 3 {
				name := c.Number
				if c.Name != "" {
					name = c.Name
				}
				labels = append(labels, fmt.Sprintf("%s (%s)", name, c.Severity))
			}
		}
		sev := "medium"
		score := int(r.FlaggedContactCount) * 8
		if hi > 0 {
			sev = "high"
			score += hi * 6
		}
		if r.FlaggedContactCount >= 3 && hi >= 2 {
			sev = "critical"
		}
		if score > 40 {
			score = 40
		}
		detail := fmt.Sprintf("In direct contact with %d flagged individual(s)",
			r.FlaggedContactCount)
		if hi > 0 {
			detail += fmt.Sprintf(" (%d high/critical)", hi)
		}
		detail += ": " + strings.Join(labels, ", ")
		add("connected_to_flagged", "Connected to flagged persons", sev, "network", detail, score)
	}

	// --- shared device with a flagged person ---
	flaggedShared := []string{}
	for _, n := range r.SharedIMEI {
		if _, ok := flagged[n]; ok {
			flaggedShared = append(flaggedShared, n)
		}
	}
	if len(flaggedShared) > 0 {
		add("shared_device_flagged", "Shares a handset with a flagged person",
			"critical", "network",
			fmt.Sprintf("Same IMEI as flagged: %s", strings.Join(flaggedShared, ", ")), 30)
	}

	// --- device / SIM-swap ---
	if len(r.SharedIMEI) > 0 {
		add("shared_device", "Shared device (possible SIM-swap)", "high", "device",
			fmt.Sprintf("IMEI also used by %d other number(s)", len(r.SharedIMEI)), 20)
	}
	if r.DeviceCount >= 3 {
		add("multi_device", "Frequent handset changes", "medium", "device",
			fmt.Sprintf("Used %d distinct handsets (IMEIs)", r.DeviceCount), 14)
	}

	// --- behavioral ---
	if r.Contacts <= 3 && r.ActiveDays <= 10 && r.TotalCalls > 0 && r.TotalCalls <= 30 {
		add("burner", "Possible burner phone", "high", "behavioral",
			fmt.Sprintf("%d calls, %d contacts, active %d day(s)",
				r.TotalCalls, r.Contacts, r.ActiveDays), 20)
	}
	if r.ActiveDays >= 3 && r.CallsPerDay >= 30 {
		add("high_velocity", "High call velocity", "medium", "behavioral",
			fmt.Sprintf("%.0f calls/active-day", r.CallsPerDay), 12)
	}
	if r.TotalCalls >= 20 && r.Contacts >= 20 && r.OutRatio >= 0.8 &&
		float64(r.Contacts)/float64(r.TotalCalls) >= 0.6 {
		add("broadcaster", "Broadcaster / fan-out pattern", "medium", "behavioral",
			fmt.Sprintf("%d contacts over %d calls, %.0f%% outgoing",
				r.Contacts, r.TotalCalls, r.OutRatio*100), 12)
	}
	if r.ShortRatio >= 0.5 && r.TotalCalls >= 10 {
		add("short_calls", "Mostly very short calls", "medium", "behavioral",
			fmt.Sprintf("%.0f%% of calls ≤10s (signalling/coordination)", r.ShortRatio*100), 10)
	}
	if r.FailedRatio >= 0.5 && r.TotalCalls >= 10 {
		add("high_failed", "High unanswered ratio", "low", "behavioral",
			fmt.Sprintf("%.0f%% missed/failed/busy", r.FailedRatio*100), 8)
	}
	if r.NightRatio >= 0.4 && r.TotalCalls >= 10 {
		add("night_activity", "High late-night activity", "medium", "behavioral",
			fmt.Sprintf("%.0f%% of calls 00:00–05:00", r.NightRatio*100), 10)
	}
	if r.OutRatio >= 0.85 && r.TotalCalls >= 10 {
		add("mostly_outgoing", "Almost exclusively outgoing", "low", "behavioral",
			fmt.Sprintf("%.0f%% outgoing", r.OutRatio*100), 5)
	}
	if r.MaxGapDays >= 21 {
		add("dormant_reactivated", "Dormant then reactivated", "medium", "behavioral",
			fmt.Sprintf("Gap of %d days then renewed activity", r.MaxGapDays), 8)
	}

	// --- mobility ---
	if r.CityCount >= 4 {
		add("high_mobility", "High geographic mobility", "medium", "mobility",
			fmt.Sprintf("Seen across %d regions", r.CityCount), 8)
	}
	if r.RoamingRatio >= 0.25 && r.TotalCalls >= 10 {
		add("roaming_heavy", "Heavy roaming", "low", "mobility",
			fmt.Sprintf("%.0f%% of activity while roaming", r.RoamingRatio*100), 8)
	}

	// --- centrality ---
	if r.Contacts >= 50 {
		add("hub", "Network hub (high degree)", "low", "network",
			fmt.Sprintf("%d distinct contacts", r.Contacts), 6)
	}

	if r.RiskScore > 100 {
		r.RiskScore = 100
	}
	switch {
	case r.RiskScore >= 70:
		r.RiskLevel = "critical"
	case r.RiskScore >= 45:
		r.RiskLevel = "high"
	case r.RiskScore >= 20:
		r.RiskLevel = "medium"
	default:
		r.RiskLevel = "low"
	}

	// Most severe / highest-scoring flags first.
	sort.SliceStable(r.Flags, func(i, j int) bool {
		if severityRank[r.Flags[i].Severity] != severityRank[r.Flags[j].Severity] {
			return severityRank[r.Flags[i].Severity] > severityRank[r.Flags[j].Severity]
		}
		return r.Flags[i].Score > r.Flags[j].Score
	})
}
