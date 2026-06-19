import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useFind, postJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";
import { Badge, EmptyState } from "../ui/primitives.jsx";

const matchTone = { number: "info", imei: "warn", name: "ok", location: "neutral" };

export default function FindView({ onPick }) {
  const [input, setInput] = useState("");
  const [q, setQ] = useState("");
  const { data, isLoading, isFetching, isError, error } = useFind(q);
  const toast = useToast();
  const qc = useQueryClient();
  const hits = data?.hits || [];

  function submit(e) {
    e.preventDefault();
    setQ(input.trim());
  }

  async function watch(number) {
    try {
      await postJSON("/watchlist", { number, reason: `Flagged from search "${q}"` });
      qc.invalidateQueries({ queryKey: ["watchlist"] });
      toast(`${number} added to watchlist`, "ok");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  return (
    <div className="view">
      <div className="panel">
        <h3>Find across the dataset</h3>
        <p className="muted small">
          Search by number prefix, subscriber name, IMEI, or location — not just an exact match.
        </p>
        <form className="searchbar" onSubmit={submit}>
          <input
            placeholder="e.g. 25191 · Abebe · Mekelle · 3590…"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            autoFocus
          />
          <button type="submit">Search</button>
        </form>

        {q.length >= 2 && isLoading && <p className="muted">Searching…</p>}
        {isError && <p className="error">{String(error.message)}</p>}
        {q.length >= 2 && !isLoading && hits.length === 0 && (
          <EmptyState icon="🔍" title="No matches">Try a different prefix or name.</EmptyState>
        )}

        {hits.length > 0 && (
          <>
            <p className="muted small">
              {hits.length} match{hits.length === 1 ? "" : "es"} {isFetching && "· updating…"}
            </p>
            <table className="mini-table">
              <thead>
                <tr><th>Number</th><th>Name</th><th>Operator</th><th>IMEI</th>
                  <th>Location</th><th>Calls</th><th>Match</th><th></th></tr>
              </thead>
              <tbody>
                {hits.map((h) => (
                  <tr key={h.number}>
                    <td><button className="linkbtn" onClick={() => onPick(h.number)}>{h.number}</button></td>
                    <td>{h.name || "—"}</td>
                    <td>{h.operator}</td>
                    <td><code>{h.imei}</code></td>
                    <td>{h.location}</td>
                    <td>{Number(h.calls).toLocaleString()}</td>
                    <td><Badge tone={matchTone[h.match] || "neutral"}>{h.match}</Badge></td>
                    <td><button className="ghost-btn sm" onClick={() => watch(h.number)}>+ watch</button></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </div>
    </div>
  );
}
