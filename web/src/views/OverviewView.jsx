import React from "react";
import { useStats } from "../api.js";
import { Kpi, SkeletonPanel } from "../ui/primitives.jsx";
import { VolumeArea, SplitDonut, HBar, HourBars, PALETTE } from "../components/charts.jsx";
import LiveTicker from "../components/LiveTicker.jsx";

function Legend({ data }) {
  return (
    <ul className="legend">
      {(data || []).map((d, i) => (
        <li key={d.label}>
          <span className="dot" style={{ background: PALETTE[i % PALETTE.length] }} />
          {d.label} <span className="muted">({Number(d.value).toLocaleString()})</span>
        </li>
      ))}
    </ul>
  );
}

const fmt = (n) => Number(n || 0).toLocaleString();

export default function OverviewView({ onPick }) {
  const { data, isLoading, isError, error } = useStats(true);

  if (isLoading) {
    return (
      <div className="view">
        <div className="kpi-row">
          {Array.from({ length: 6 }).map((_, i) => <SkeletonPanel key={i} rows={1} />)}
        </div>
        <SkeletonPanel rows={4} />
      </div>
    );
  }
  if (isError) return <p className="error">Could not load overview: {String(error.message)}</p>;
  if (!data) return null;

  const towerBars = (data.top_towers || []).map((t) => ({
    label: t.location_name + " · " + t.cell_id.slice(-4),
    value: Number(t.hits),
  }));

  return (
    <div className="view">
      <div className="kpi-row">
        <Kpi label="Total CDRs" value={fmt(data.total_cdrs)} accent="#3a86ff"
          sub={`${data.first_call} → ${data.last_call}`} />
        <Kpi label="Subscribers" value={fmt(data.subscribers)} accent="#43b581" />
        <Kpi label="Cell towers" value={fmt(data.towers)} accent="#9b5de5" />
        <Kpi label="Total minutes" value={fmt(data.total_minutes)} accent="#00bbf9" />
        <Kpi label="Shared handsets" value={fmt(data.shared_devices)} accent="#e4572e"
          sub="possible SIM-swap" />
        <Kpi label="Roaming" value={`${(data.roaming_pct || 0).toFixed(1)}%`} accent="#ffb020" />
      </div>

      <div className="panel">
        <h3>Call volume over time</h3>
        <VolumeArea data={data.volume} />
      </div>

      <div className="grid-3">
        <div className="panel">
          <h3>Operators</h3>
          <SplitDonut data={data.operators} />
          <Legend data={data.operators} />
        </div>
        <div className="panel">
          <h3>Call types</h3>
          <SplitDonut data={data.call_types} />
          <Legend data={data.call_types} />
        </div>
        <div className="panel">
          <h3>Network</h3>
          <SplitDonut data={data.network_types} />
          <Legend data={data.network_types} />
        </div>
      </div>

      <div className="grid-2">
        <div className="panel">
          <h3>Busiest towers</h3>
          <HBar data={towerBars} color="#e4572e" />
        </div>
        <div className="panel">
          <h3>Activity by hour of day</h3>
          <HourBars data={data.hourly} />
        </div>
      </div>

      <LiveTicker onPick={onPick} />
    </div>
  );
}
