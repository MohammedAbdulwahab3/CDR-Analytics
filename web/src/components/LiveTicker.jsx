import React, { useEffect, useRef, useState } from "react";
import { subscribeLive } from "../api.js";

// Live operational feed (SSE). Shows a rolling list of synthetic new CDRs and
// alerts. Numbers are clickable to jump into a subscriber.
export default function LiveTicker({ onPick, max = 14 }) {
  const [events, setEvents] = useState([]);
  const [live, setLive] = useState(true);
  const seq = useRef(0);

  useEffect(() => {
    if (!live) return undefined;
    const unsub = subscribeLive((ev) => {
      seq.current += 1;
      setEvents((prev) => [{ ...ev, _id: seq.current }, ...prev].slice(0, max));
    });
    return unsub;
  }, [live, max]);

  const Num = ({ n }) =>
    onPick && n && n !== "—" ? (
      <button className="linkbtn" onClick={() => onPick(n)}>{n}</button>
    ) : (
      <span className="c-num">{n}</span>
    );

  return (
    <div className="panel live-panel">
      <div className="timeline-head">
        <h3><span className={`live-dot ${live ? "on" : ""}`} /> Live feed</h3>
        <button className="ghost-btn" onClick={() => setLive((v) => !v)}>
          {live ? "⏸ Pause" : "▶ Resume"}
        </button>
      </div>
      {events.length === 0 && <p className="muted small">Waiting for events…</p>}
      <ul className="live-list">
        {events.map((e) => (
          <li key={e._id} className={`live-item ${e.type}`}>
            <span className="live-ts">{e.ts}</span>
            {e.type === "alert" ? (
              <span className="live-body">
                <span className={`pill pill-${e.severity === "high" ? "danger" : e.severity === "medium" ? "warn" : "neutral"}`}>
                  {e.severity}
                </span>{" "}
                {e.label} — <Num n={e.number} />
              </span>
            ) : (
              <span className="live-body">
                <Num n={e.caller} /> <span className="arrow">→</span> <Num n={e.callee} />
                <span className="muted small"> · {e.call_type} · {e.location} · {e.network}</span>
              </span>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}
