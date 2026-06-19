import React from "react";
import {
  ResponsiveContainer,
  AreaChart, Area,
  BarChart, Bar,
  LineChart, Line,
  PieChart, Pie, Cell,
  XAxis, YAxis, CartesianGrid, Tooltip, ReferenceDot,
} from "recharts";

// Shared recharts wrappers. Colours come from a fixed palette that reads well on
// both themes; axis/grid styling uses currentColor-ish muted tones.

export const PALETTE = [
  "#3a86ff", "#e4572e", "#43b581", "#ffb020",
  "#9b5de5", "#00bbf9", "#f15bb5", "#8b98a5",
];

const AXIS = { fontSize: 11, fill: "var(--muted)" };
const GRID = "var(--line)";

function ChartTip({ active, payload, label, unit }) {
  if (!active || !payload || !payload.length) return null;
  return (
    <div className="chart-tip">
      {label != null && <div className="chart-tip-label">{label}</div>}
      {payload.map((p, i) => (
        <div key={i} className="chart-tip-row">
          <span className="dot" style={{ background: p.color || p.fill }} />
          {p.name}: <strong>{Number(p.value).toLocaleString()}{unit || ""}</strong>
        </div>
      ))}
    </div>
  );
}

export function VolumeArea({ data, height = 220 }) {
  return (
    <ResponsiveContainer width="100%" height={height}>
      <AreaChart data={data} margin={{ top: 8, right: 8, left: -18, bottom: 0 }}>
        <defs>
          <linearGradient id="volFill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#3a86ff" stopOpacity={0.55} />
            <stop offset="100%" stopColor="#3a86ff" stopOpacity={0.05} />
          </linearGradient>
        </defs>
        <CartesianGrid stroke={GRID} vertical={false} />
        <XAxis dataKey="date" tick={AXIS} tickFormatter={(d) => (d || "").slice(5)} minTickGap={28} />
        <YAxis tick={AXIS} width={48} />
        <Tooltip content={<ChartTip />} />
        <Area type="monotone" dataKey="calls" name="Calls" stroke="#3a86ff"
          strokeWidth={2} fill="url(#volFill)" />
      </AreaChart>
    </ResponsiveContainer>
  );
}

export function SplitDonut({ data, height = 200 }) {
  const rows = (data || []).map((d) => ({ name: d.label, value: Number(d.value) }));
  return (
    <ResponsiveContainer width="100%" height={height}>
      <PieChart>
        <Pie data={rows} dataKey="value" nameKey="name" innerRadius="55%" outerRadius="82%"
          paddingAngle={2} stroke="none">
          {rows.map((_, i) => <Cell key={i} fill={PALETTE[i % PALETTE.length]} />)}
        </Pie>
        <Tooltip content={<ChartTip />} />
      </PieChart>
    </ResponsiveContainer>
  );
}

export function HBar({ data, height = 240, color = "#3a86ff" }) {
  // data: [{ label, value }]
  return (
    <ResponsiveContainer width="100%" height={height}>
      <BarChart data={data} layout="vertical" margin={{ top: 4, right: 12, left: 8, bottom: 4 }}>
        <CartesianGrid stroke={GRID} horizontal={false} />
        <XAxis type="number" tick={AXIS} />
        <YAxis type="category" dataKey="label" tick={AXIS} width={96} />
        <Tooltip content={<ChartTip />} cursor={{ fill: "rgba(127,127,127,0.08)" }} />
        <Bar dataKey="value" name="Hits" fill={color} radius={[0, 4, 4, 0]} />
      </BarChart>
    </ResponsiveContainer>
  );
}

export function HourBars({ data, height = 180 }) {
  return (
    <ResponsiveContainer width="100%" height={height}>
      <BarChart data={data} margin={{ top: 4, right: 8, left: -20, bottom: 0 }}>
        <CartesianGrid stroke={GRID} vertical={false} />
        <XAxis dataKey="label" tick={AXIS} interval={1} />
        <YAxis tick={AXIS} width={44} />
        <Tooltip content={<ChartTip />} cursor={{ fill: "rgba(127,127,127,0.08)" }} />
        <Bar dataKey="value" name="Calls" fill="#9b5de5" radius={[3, 3, 0, 0]} />
      </BarChart>
    </ResponsiveContainer>
  );
}

// Daily volume line with red dots on anomaly days.
export function AnomalyLine({ series, height = 200 }) {
  const spikes = (series || []).filter((d) => d.anomaly);
  return (
    <ResponsiveContainer width="100%" height={height}>
      <LineChart data={series} margin={{ top: 8, right: 10, left: -18, bottom: 0 }}>
        <CartesianGrid stroke={GRID} vertical={false} />
        <XAxis dataKey="date" tick={AXIS} tickFormatter={(d) => (d || "").slice(5)} minTickGap={26} />
        <YAxis tick={AXIS} width={44} />
        <Tooltip content={<ChartTip />} />
        <Line type="monotone" dataKey="calls" name="Calls" stroke="#3a86ff"
          strokeWidth={2} dot={false} />
        {spikes.map((s, i) => (
          <ReferenceDot key={i} x={s.date} y={s.calls} r={4}
            fill="#e4572e" stroke="#fff" strokeWidth={1} />
        ))}
      </LineChart>
    </ResponsiveContainer>
  );
}
