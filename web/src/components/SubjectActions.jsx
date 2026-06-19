import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useCases, postJSON } from "../api.js";
import { useToast } from "../ui/Toast.jsx";

// Actions for the subscriber currently under investigation: add to the
// watchlist or attach to an existing case.
export default function SubjectActions({ number }) {
  const { data } = useCases(true);
  const cases = data?.cases || [];
  const [caseId, setCaseId] = useState("");
  const toast = useToast();
  const qc = useQueryClient();

  async function watch() {
    try {
      await postJSON("/watchlist", { number, reason: "Added from profile" });
      qc.invalidateQueries({ queryKey: ["watchlist"] });
      toast(`${number} added to watchlist`, "ok");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  async function addToCase() {
    if (!caseId) {
      toast("Pick a case first", "warn");
      return;
    }
    try {
      await postJSON(`/cases/${caseId}/targets`, { number });
      qc.invalidateQueries({ queryKey: ["case", caseId] });
      qc.invalidateQueries({ queryKey: ["cases"] });
      toast(`${number} attached to ${caseId}`, "ok");
    } catch (err) {
      toast(String(err.message), "danger");
    }
  }

  return (
    <div className="subject-actions">
      <button className="ghost-btn sm" onClick={watch}>⭐ Watchlist</button>
      <span className="action-group">
        <select value={caseId} onChange={(e) => setCaseId(e.target.value)}>
          <option value="">Attach to case…</option>
          {cases.map((c) => <option key={c.id} value={c.id}>{c.id} · {c.title}</option>)}
        </select>
        <button className="ghost-btn sm" onClick={addToCase}>+ Add</button>
      </span>
    </div>
  );
}
