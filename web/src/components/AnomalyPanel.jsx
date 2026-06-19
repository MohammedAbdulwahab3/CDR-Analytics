import React from "react";
import { useAnomalies } from "../api.js";
import { AnomalyLine } from "./charts.jsx";

export default function AnomalyPanel({ number }) {
  const { data, isLoading } = useAnomalies(number);
  if (isLoading || !data) return null;
  const spikes = data.spikes || [];

  return (
    <div className="panel">
      <div className="timeline-head">
        <h3>Activity anomalies</h3>
        <span className="muted small">
          mean {data.mean}/day · σ {data.stddev} · {spikes.length} spike{spikes.length === 1 ? "" : "s"}
        </span>
      </div>
      <p className="muted small">
        Daily call volume; red dots mark days more than 2.5σ above this number's own baseline.
      </p>
      <AnomalyLine series={data.series} />
      {spikes.length > 0 && (
        <div className="chip-row" style={{ marginTop: 10 }}>
          {spikes.map((s) => (
            <span className="chip" key={s.date} title={`z-score ${s.zscore}`}>
              {s.date} · <strong>{s.calls}</strong> calls
            </span>
          ))}
        </div>
      )}
    </div>
  );
}
