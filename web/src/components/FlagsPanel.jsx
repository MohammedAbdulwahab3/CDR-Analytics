import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useFlags, postJSON, delJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";

const LEVEL_COLOR = { low: "#43b581", medium: "#ffb020", high: "#e4572e", critical: "#f44336" };
const CAT_LABEL = {
  designation: "Designation", network: "Network", device: "Device",
  behavioral: "Behavioral", mobility: "Mobility",
};
const CATEGORIES = ["suspect", "known_offender", "poi", "associate", "informant"];
const SEVERITIES = ["low", "medium", "high", "critical"];

function Gauge({ score, level }) {
  const r = 46, c = 2 * Math.PI * r;
  const off = c * (1 - Math.min(100, Math.max(0, score)) / 100);
  const col = LEVEL_COLOR[level] || "#8b98a5";
  return (
    <svg width="120" height="120" viewBox="0 0 120 120" className="gauge">
      <circle cx="60" cy="60" r={r} fill="none" stroke="var(--panel-2)" strokeWidth="11" />
      <circle cx="60" cy="60" r={r} fill="none" stroke={col} strokeWidth="11"
        strokeLinecap="round" strokeDasharray={c} strokeDashoffset={off}
        transform="rotate(-90 60 60)" style={{ transition: "stroke-dashoffset .5s ease" }} />
      <text x="60" y="56" textAnchor="middle" className="gauge-score" fill="var(--text)">{score}</text>
      <text x="60" y="76" textAnchor="middle" className="gauge-level" fill={col}>{level.toUpperCase()}</text>
    </svg>
  );
}

function Metric({ label, value, warn }) {
  return (
    <div className={`metric-cell${warn ? " warn" : ""}`}>
      <div className="metric-val">{value}</div>
      <div className="metric-lbl">{label}</div>
    </div>
  );
}

export default function FlagsPanel({ number, onPick }) {
  const { data, isLoading } = useFlags(number);
  const toast = useToast();
  const qc = useQueryClient();
  const [cat, setCat] = useState("suspect");
  const [sev, setSev] = useState("high");
  const [reason, setReason] = useState("");

  if (isLoading || !data) return null;
  const flags = data.flags || [];
  const fc = data.flagged_contacts || [];
  const pct = (v) => `${Math.round((v || 0) * 100)}%`;

  function refresh() {
    qc.invalidateQueries({ queryKey: ["flags", number] });
    qc.invalidateQueries({ queryKey: ["flagged"] });
  }
  async function flag() {
    try {
      await postJSON("/flagged", { number, category: cat, severity: sev, reason: reason.trim() });
      refresh();
      toast(`${number} flagged as ${cat}/${sev}`, "ok");
      setReason("");
    } catch (e) { toast(String(e.message), "danger"); }
  }
  async function unflag() {
    try {
      await delJSON(`/flagged/${number}`);
      refresh();
      toast(`${number} unflagged`, "info");
    } catch (e) { toast(String(e.message), "danger"); }
  }

  return (
    <div className="panel risk-panel">
      <div className="risk-head">
        <Gauge score={data.risk_score} level={data.risk_level} />
        <div className="risk-head-body">
          <div className="risk-title">
            <h3>Risk assessment</h3>
            <span className={`pill pill-sev-${data.risk_level}`}>{data.risk_level} risk</span>
          </div>
          {data.is_flagged_person && data.designation && (
            <div className="designation-banner">
              🚩 Designated <strong>{data.designation.category}</strong> ({data.designation.severity}) by {data.designation.analyst}
              {data.designation.reason ? ` — ${data.designation.reason}` : ""}
            </div>
          )}
          <div className="metric-grid">
            <Metric label="calls" value={(data.total_calls || 0).toLocaleString()} />
            <Metric label="contacts" value={data.contacts} />
            <Metric label="calls/day" value={data.calls_per_day?.toFixed(1)} />
            <Metric label="night" value={pct(data.night_ratio)} warn={data.night_ratio >= 0.4} />
            <Metric label="short ≤10s" value={pct(data.short_ratio)} warn={data.short_ratio >= 0.5} />
            <Metric label="failed" value={pct(data.failed_ratio)} warn={data.failed_ratio >= 0.5} />
            <Metric label="outgoing" value={pct(data.out_ratio)} />
            <Metric label="roaming" value={pct(data.roaming_ratio)} warn={data.roaming_ratio >= 0.25} />
            <Metric label="handsets" value={data.device_count} warn={data.device_count >= 3} />
            <Metric label="regions" value={data.city_count} warn={data.city_count >= 4} />
            <Metric label="max gap" value={`${data.max_gap_days}d`} warn={data.max_gap_days >= 21} />
            <Metric label="flagged links" value={data.flagged_contact_count} warn={data.flagged_contact_count > 0} />
          </div>
        </div>
      </div>

      <h4>Flags ({flags.length})</h4>
      {flags.length === 0 ? (
        <p className="muted">No suspicious patterns detected.</p>
      ) : (
        <div className="flag-list">
          {flags.map((f, i) => (
            <div key={i} className={`flag sev-${f.severity}`}>
              <div className="flag-main">
                <span className="flag-label">{f.label}</span>
                <span className="flag-detail">{f.detail}</span>
              </div>
              <div className="flag-meta">
                <span className="cat-chip">{CAT_LABEL[f.category] || f.category}</span>
                <span className={`pill pill-sev-${f.severity}`}>{f.severity}</span>
                <span className="flag-score">+{f.score}</span>
              </div>
            </div>
          ))}
        </div>
      )}

      {fc.length > 0 && (
        <>
          <h4>Connected flagged persons ({data.flagged_contact_count})</h4>
          <table className="mini-table">
            <thead><tr><th>Number</th><th>Name</th><th>Designation</th><th>Calls</th></tr></thead>
            <tbody>
              {fc.map((c) => (
                <tr key={c.number}>
                  <td><button className="linkbtn" onClick={() => onPick && onPick(c.number)}>{c.number}</button></td>
                  <td>{c.name || "—"}</td>
                  <td><span className={`pill pill-sev-${c.severity}`}>{c.category} · {c.severity}</span></td>
                  <td>{c.calls}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}

      <div className="flag-actions">
        {data.is_flagged_person ? (
          <button className="ghost-btn sm danger-text" onClick={unflag}>🚩 Remove designation</button>
        ) : (
          <>
            <span className="muted small">Flag this person:</span>
            <select value={cat} onChange={(e) => setCat(e.target.value)}>
              {CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
            </select>
            <select value={sev} onChange={(e) => setSev(e.target.value)}>
              {SEVERITIES.map((s) => <option key={s} value={s}>{s}</option>)}
            </select>
            <input className="reason-inp" placeholder="reason (optional)" value={reason}
              onChange={(e) => setReason(e.target.value)} />
            <button className="ghost-btn sm" onClick={flag}>🚩 Flag</button>
          </>
        )}
      </div>
    </div>
  );
}
