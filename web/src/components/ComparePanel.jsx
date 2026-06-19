import React, { useState } from "react";
import { useCompare } from "../api.js";

function pct(v) { return `${Math.round((v || 0) * 100)}%`; }

const ROWS = [
  { key: "operator", label: "Operator", fmt: (v) => v },
  { key: "calls", label: "Calls", num: true },
  { key: "contacts", label: "Contacts", num: true },
  { key: "minutes", label: "Minutes", num: true },
  { key: "out_ratio", label: "Outgoing", fmt: pct },
  { key: "night_ratio", label: "Night activity", fmt: pct },
  { key: "top_tower", label: "Top tower", fmt: (v) => v || "—" },
];

export default function ComparePanel({ a }) {
  const [bInput, setBInput] = useState("");
  const [b, setB] = useState("");
  const { data, isLoading, isError, error } = useCompare(a, b);

  function submit(e) {
    e.preventDefault();
    const n = bInput.trim();
    if (n) setB(n);
  }

  // higher value wins highlight (except text rows)
  function winner(key) {
    if (!data || !["calls", "contacts", "minutes"].includes(key)) return null;
    const av = data.a[key], bv = data.b[key];
    if (av === bv) return null;
    return av > bv ? "a" : "b";
  }

  return (
    <div className="panel">
      <h3>Compare subscribers</h3>
      <form className="searchbar" onSubmit={submit}>
        <input inputMode="numeric"
          placeholder={`Compare ${a} with… (second number)`}
          value={bInput} onChange={(e) => setBInput(e.target.value)} />
        <button type="submit">Compare</button>
      </form>

      {b && isLoading && <p className="muted">Comparing…</p>}
      {b && isError && <p className="error">{String(error.message)}</p>}

      {b && data && (
        <>
          <div className="compare-banner">
            <span><strong>{data.direct_calls}</strong> direct calls</span>
            <span><strong>{data.common_contacts}</strong> shared contacts</span>
          </div>
          <table className="compare-table">
            <thead>
              <tr>
                <th></th>
                <th>{data.a.number}<div className="muted small">{data.a.name}</div></th>
                <th>{data.b.number}<div className="muted small">{data.b.name}</div></th>
              </tr>
            </thead>
            <tbody>
              {ROWS.map((r) => {
                const w = winner(r.key);
                const av = r.fmt ? r.fmt(data.a[r.key]) : Number(data.a[r.key]).toLocaleString();
                const bv = r.fmt ? r.fmt(data.b[r.key]) : Number(data.b[r.key]).toLocaleString();
                return (
                  <tr key={r.key}>
                    <td className="muted">{r.label}</td>
                    <td className={w === "a" ? "win" : ""}>{av}</td>
                    <td className={w === "b" ? "win" : ""}>{bv}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </>
      )}
    </div>
  );
}
