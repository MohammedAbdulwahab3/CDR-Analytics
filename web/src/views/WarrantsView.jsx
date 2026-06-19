import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useWarrants, postJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";
import { Badge } from "../ui/primitives.jsx";

export default function WarrantsView({ onPick }) {
  const [q, setQ] = useState("");
  const { data, isLoading, isFetching } = useWarrants(q, true);
  const warrants = data?.warrants || [];
  const toast = useToast();
  const qc = useQueryClient();

  const [number, setNumber] = useState("");
  const [reason, setReason] = useState("");
  const [days, setDays] = useState(90);

  function refresh() {
    qc.invalidateQueries({ queryKey: ["warrants"] });
    qc.invalidateQueries({ queryKey: ["samples"] });
  }

  async function issue(e) {
    e.preventDefault();
    if (!/^\d{6,15}$/.test(number)) {
      toast("Enter a valid number (6–15 digits)", "danger");
      return;
    }
    try {
      await postJSON("/warrants", { number, reason, days: Number(days) });
      refresh();
      toast(`Warrant issued for ${number}`, "ok");
      setNumber(""); setReason("");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  async function revoke(id) {
    try {
      await postJSON(`/warrants/${id}/revoke`, {});
      refresh();
      toast(`Warrant ${id} revoked`, "info");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  return (
    <div className="view">
      <div className="panel">
        <h3>Issue a warrant</h3>
        <p className="muted small">
          Grants analyst access to a number. The <strong>warrant gate</strong> reads this table on every
          per-number request; issuing here opens a target, revoking closes it (logged to the audit trail).
        </p>
        <form className="warrant-form" onSubmit={issue}>
          <input placeholder="Target number" value={number} onChange={(e) => setNumber(e.target.value)} />
          <input placeholder="Reason / authority" value={reason} onChange={(e) => setReason(e.target.value)} />
          <select value={days} onChange={(e) => setDays(e.target.value)}>
            <option value={30}>30 days</option>
            <option value={90}>90 days</option>
            <option value={180}>180 days</option>
            <option value={365}>1 year</option>
          </select>
          <button type="submit">Issue warrant</button>
        </form>
      </div>

      <div className="panel">
        <div className="timeline-head">
          <h3>Warrants {isFetching && <span className="muted small">· updating…</span>}</h3>
          <div className="filters">
            <input placeholder="Filter by number prefix…" value={q} onChange={(e) => setQ(e.target.value)} />
          </div>
        </div>
        {isLoading && <p className="muted">Loading…</p>}
        {!isLoading && (
          <table className="mini-table">
            <thead>
              <tr><th>Warrant</th><th>Target</th><th>Analyst</th><th>Reason</th>
                <th>Valid to</th><th>Status</th><th></th></tr>
            </thead>
            <tbody>
              {warrants.map((w) => (
                <tr key={w.warrant_id}>
                  <td><code>{w.warrant_id}</code></td>
                  <td><button className="linkbtn" onClick={() => onPick(w.target_number)}>{w.target_number}</button></td>
                  <td>{w.analyst}</td>
                  <td className="reason-cell" title={w.reason}>{w.reason}</td>
                  <td className="muted small">{(w.valid_to || "").slice(0, 16)}</td>
                  <td><Badge tone={w.active ? "ok" : "neutral"}>{w.active ? "active" : "expired"}</Badge></td>
                  <td>{w.active && <button className="ghost-btn sm danger-text" onClick={() => revoke(w.warrant_id)}>revoke</button>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
