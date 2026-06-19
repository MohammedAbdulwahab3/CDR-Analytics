import React from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useWatchlist, delJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";
import { EmptyState } from "../ui/primitives.jsx";

export default function WatchlistView({ onPick }) {
  const { data, isLoading } = useWatchlist(true);
  const items = data?.watchlist || [];
  const toast = useToast();
  const qc = useQueryClient();

  async function remove(number) {
    try {
      await delJSON(`/watchlist/${number}`);
      qc.invalidateQueries({ queryKey: ["watchlist"] });
      toast(`${number} removed from watchlist`, "info");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  return (
    <div className="view">
      <div className="panel">
        <h3>Watchlist ({items.length})</h3>
        <p className="muted small">Numbers flagged for follow-up. Open one to investigate.</p>
        {isLoading && <p className="muted">Loading…</p>}
        {!isLoading && items.length === 0 && (
          <EmptyState icon="⭐" title="Nothing watched yet">
            Add numbers from Find or a subscriber profile.
          </EmptyState>
        )}
        {items.length > 0 && (
          <table className="mini-table">
            <thead>
              <tr><th>Number</th><th>Reason</th><th>Added by</th><th>When</th><th></th></tr>
            </thead>
            <tbody>
              {items.map((w) => (
                <tr key={w.number}>
                  <td><button className="linkbtn" onClick={() => onPick(w.number)}>{w.number}</button></td>
                  <td>{w.reason || "—"}</td>
                  <td>{w.added_by}</td>
                  <td className="muted small">{(w.added_at || "").replace("T", " ").slice(0, 16)}</td>
                  <td><button className="ghost-btn sm" onClick={() => remove(w.number)}>remove</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
