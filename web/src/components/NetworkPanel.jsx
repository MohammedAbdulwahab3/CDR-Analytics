import React from "react";
import { useNetwork } from "../api.js";

export default function NetworkPanel({ number, onPick }) {
  const { data, isLoading } = useNetwork(number);
  if (isLoading || !data) return null;
  const density = Math.round((data.density || 0) * 100);

  return (
    <div className="panel">
      <h3>Network intelligence</h3>
      <div className="stat-row">
        <div className="stat">
          <div className="stat-num">{data.direct_contacts}</div>
          <div className="stat-label">Direct contacts</div>
        </div>
        <div className="stat">
          <div className="stat-num">{data.ego_size}</div>
          <div className="stat-label">Reach (2 hops)</div>
        </div>
        <div className="stat">
          <div className="stat-num">{data.internal_edges}</div>
          <div className="stat-label">Circle links</div>
        </div>
        <div className="stat">
          <div className="stat-num">{density}%</div>
          <div className="stat-label">Cohesion</div>
        </div>
      </div>
      <div className="density-bar" title={`Contact circle is ${density}% interconnected`}>
        <div className="density-fill" style={{ width: `${density}%` }} />
      </div>

      <h4>Key players (most-connected contacts)</h4>
      {data.key_players?.length ? (
        <ul className="ranked">
          {data.key_players.map((p) => (
            <li key={p.number}>
              <button className="linkbtn" onClick={() => onPick && onPick(p.number)}>{p.number}</button>
              <span className="muted"> {p.name}</span>
              <span className="bar-inline">
                <span className="bar-inline-fill" style={{
                  width: `${Math.min(100, (p.degree / (data.key_players[0].degree || 1)) * 100)}%`,
                }} />
              </span>
              <span className="muted small">{p.degree} contacts</span>
            </li>
          ))}
        </ul>
      ) : <p className="muted small">No contact network found.</p>}
    </div>
  );
}
