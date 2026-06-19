import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useCases, useCase, postJSON, delJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";
import { Badge, EmptyState } from "../ui/primitives.jsx";

function downloadCSV(c) {
  const esc = (s) => `"${String(s).replace(/"/g, '""')}"`;
  const lines = [
    `Case,${c.id}`, `Title,${esc(c.title)}`, `Status,${c.status}`,
    `Created by,${c.created_by}`, `Created at,${c.created_at}`, "",
    "Targets", ...(c.targets || []), "",
    "Timestamp,Analyst,Note",
    ...(c.notes || []).map((n) => [n.ts, n.analyst, esc(n.text)].join(",")),
  ];
  const blob = new Blob([lines.join("\n")], { type: "text/csv" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `${c.id}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}

function CaseDetail({ id, onPick }) {
  const { data: c, isLoading } = useCase(id);
  const [note, setNote] = useState("");
  const toast = useToast();
  const qc = useQueryClient();

  function refresh() {
    qc.invalidateQueries({ queryKey: ["case", id] });
    qc.invalidateQueries({ queryKey: ["cases"] });
  }
  const act = async (fn, ok) => {
    try { await fn(); refresh(); if (ok) toast(ok, "ok"); }
    catch (err) { toast(String(err.message), "danger"); }
  };

  if (isLoading || !c) return <div className="panel"><p className="muted">Loading case…</p></div>;

  return (
    <div className="panel case-detail">
      <div className="profile-header">
        <h2>{c.id}</h2>
        <Badge tone={c.status === "open" ? "ok" : "neutral"}>{c.status}</Badge>
        <span className="spacer" />
        <button className="ghost-btn sm" onClick={() => downloadCSV(c)}>⬇ CSV</button>
        <button className="ghost-btn sm" onClick={() => window.print()}>🖶 Print</button>
        <button className="ghost-btn sm"
          onClick={() => act(() => postJSON(`/cases/${id}/status`, { status: c.status === "open" ? "closed" : "open" }))}>
          {c.status === "open" ? "Close" : "Reopen"}
        </button>
        <button className="ghost-btn sm danger-text"
          onClick={() => act(() => delJSON(`/cases/${id}`), "Case deleted")}>Delete</button>
      </div>
      <h3 className="case-title">{c.title}</h3>
      <p className="muted small">Opened by {c.created_by} · {(c.created_at || "").replace("T", " ").slice(0, 16)}</p>

      <h4>Targets ({c.targets?.length || 0})</h4>
      {c.targets?.length ? (
        <div className="chip-row">
          {c.targets.map((t) => (
            <span className="chip target-chip" key={t}>
              <button className="linkbtn" onClick={() => onPick(t)}>{t}</button>
              <button className="chip-x" title="remove"
                onClick={() => act(() => delJSON(`/cases/${id}/targets/${t}`))}>×</button>
            </span>
          ))}
        </div>
      ) : <p className="muted small">No targets attached yet. Add from a subscriber profile.</p>}

      <h4>Notes ({c.notes?.length || 0})</h4>
      <div className="notes">
        {(c.notes || []).map((n, i) => (
          <div className="note" key={i}>
            <div className="note-meta">{n.analyst} · {(n.ts || "").replace("T", " ").slice(0, 16)}</div>
            <div>{n.text}</div>
          </div>
        ))}
      </div>
      <form className="note-form" onSubmit={(e) => {
        e.preventDefault();
        const text = note.trim();
        if (!text) return;
        act(() => postJSON(`/cases/${id}/notes`, { text }));
        setNote("");
      }}>
        <input placeholder="Add a note…" value={note} onChange={(e) => setNote(e.target.value)} />
        <button type="submit">Add</button>
      </form>
    </div>
  );
}

export default function CasesView({ onPick }) {
  const { data, isLoading } = useCases(true);
  const cases = data?.cases || [];
  const [selected, setSelected] = useState(null);
  const [title, setTitle] = useState("");
  const toast = useToast();
  const qc = useQueryClient();

  const sel = selected || cases[0]?.id || null;

  async function create(e) {
    e.preventDefault();
    const t = title.trim();
    if (!t) return;
    try {
      const c = await postJSON("/cases", { title: t });
      qc.invalidateQueries({ queryKey: ["cases"] });
      setTitle("");
      setSelected(c.id);
      toast(`Case ${c.id} created`, "ok");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  return (
    <div className="view cases-layout">
      <div className="cases-list panel">
        <h3>Cases ({cases.length})</h3>
        <form className="case-create" onSubmit={create}>
          <input placeholder="New case title…" value={title} onChange={(e) => setTitle(e.target.value)} />
          <button type="submit">+ New</button>
        </form>
        {isLoading && <p className="muted">Loading…</p>}
        {!isLoading && cases.length === 0 && (
          <EmptyState icon="🗂" title="No cases">Create one to start an investigation.</EmptyState>
        )}
        <ul className="case-items">
          {cases.map((c) => (
            <li key={c.id} className={c.id === sel ? "active" : ""} onClick={() => setSelected(c.id)}>
              <div className="case-row-top">
                <strong>{c.id}</strong>
                <Badge tone={c.status === "open" ? "ok" : "neutral"}>{c.status}</Badge>
              </div>
              <div className="case-row-title">{c.title}</div>
              <div className="muted small">{c.targets?.length || 0} target(s) · {c.notes?.length || 0} note(s)</div>
            </li>
          ))}
        </ul>
      </div>
      <div className="cases-detail">
        {sel ? <CaseDetail id={sel} onPick={onPick} /> :
          <EmptyState icon="🗂" title="Select a case">Pick a case on the left, or create one.</EmptyState>}
      </div>
    </div>
  );
}
