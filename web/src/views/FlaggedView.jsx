import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useFlagged, postJSON, delJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";
import { EmptyState } from "../ui/primitives.jsx";

const CATEGORIES = ["suspect", "known_offender", "poi", "associate", "informant"];
const SEVERITIES = ["low", "medium", "high", "critical"];

export default function FlaggedView({ onPick }) {
  const { data, isLoading } = useFlagged(true);
  const people = data?.flagged || [];
  const toast = useToast();
  const qc = useQueryClient();

  const [number, setNumber] = useState("");
  const [cat, setCat] = useState("suspect");
  const [sev, setSev] = useState("high");
  const [reason, setReason] = useState("");

  function refresh() {
    qc.invalidateQueries({ queryKey: ["flagged"] });
  }
  async function flag(e) {
    e.preventDefault();
    if (!/^\d{6,15}$/.test(number)) {
      toast("Enter a valid number (6–15 digits)", "danger");
      return;
    }
    try {
      await postJSON("/flagged", { number, category: cat, severity: sev, reason: reason.trim() });
      refresh();
      toast(`${number} flagged as ${cat}/${sev}`, "ok");
      setNumber(""); setReason("");
    } catch (err) { toast(String(err.message), "danger"); }
  }
  async function unflag(n) {
    try {
      await delJSON(`/flagged/${n}`);
      refresh();
      toast(`${n} unflagged`, "info");
    } catch (err) { toast(String(err.message), "danger"); }
  }

  const byCat = {};
  for (const p of people) (byCat[p.category] ||= []).push(p);

  return (
    <div className="view">
      <div className="panel">
        <h3>Flag a person</h3>
        <p className="muted small">
          Designate a number as a subject of interest. The risk engine raises a flag on the person
          and scores anyone <strong>connected</strong> to them ("connected to N flagged persons").
        </p>
        <form className="warrant-form" onSubmit={flag}>
          <input placeholder="Number" value={number} onChange={(e) => setNumber(e.target.value)} />
          <select value={cat} onChange={(e) => setCat(e.target.value)}>
            {CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
          </select>
          <select value={sev} onChange={(e) => setSev(e.target.value)}>
            {SEVERITIES.map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
          <input placeholder="Reason / intelligence note" value={reason} onChange={(e) => setReason(e.target.value)} />
          <button type="submit">🚩 Flag person</button>
        </form>
      </div>

      <div className="panel">
        <h3>Flagged persons registry ({people.length})</h3>
        {isLoading && <p className="muted">Loading…</p>}
        {!isLoading && people.length === 0 && (
          <EmptyState icon="🚩" title="No flagged persons">Flag a number above to start.</EmptyState>
        )}
        {people.length > 0 && (
          <table className="mini-table">
            <thead>
              <tr><th>Number</th><th>Name</th><th>Category</th><th>Severity</th><th>Reason</th><th>By</th><th>When</th><th></th></tr>
            </thead>
            <tbody>
              {people.map((p) => (
                <tr key={p.number}>
                  <td><button className="linkbtn" onClick={() => onPick(p.number)}>{p.number}</button></td>
                  <td>{p.name || "—"}</td>
                  <td>{p.category}</td>
                  <td><span className={`pill pill-sev-${p.severity}`}>{p.severity}</span></td>
                  <td className="reason-cell" title={p.reason}>{p.reason}</td>
                  <td>{p.analyst}</td>
                  <td className="muted small">{(p.flagged_at || "").replace("T", " ").slice(0, 16)}</td>
                  <td><button className="ghost-btn sm danger-text" onClick={() => unflag(p.number)}>remove</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
