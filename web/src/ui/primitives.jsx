import React from "react";

// Small presentational primitives shared across views.

export function Skeleton({ height = 16, width = "100%", radius = 6, style }) {
  return (
    <span
      className="skeleton"
      style={{ height, width, borderRadius: radius, display: "block", ...style }}
    />
  );
}

export function SkeletonPanel({ rows = 3 }) {
  return (
    <div className="panel">
      <Skeleton height={20} width="40%" style={{ marginBottom: 14 }} />
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton key={i} height={14} width={`${90 - i * 12}%`} style={{ marginBottom: 8 }} />
      ))}
    </div>
  );
}

// KPI tile for the overview dashboard.
export function Kpi({ label, value, sub, accent }) {
  return (
    <div className="kpi" style={accent ? { borderTopColor: accent } : undefined}>
      <div className="kpi-value">{value}</div>
      <div className="kpi-label">{label}</div>
      {sub && <div className="kpi-sub">{sub}</div>}
    </div>
  );
}

export function Badge({ children, tone = "neutral" }) {
  return <span className={`pill pill-${tone}`}>{children}</span>;
}

export function EmptyState({ icon = "∅", title, children }) {
  return (
    <div className="empty-state">
      <div className="empty-icon">{icon}</div>
      {title && <h4>{title}</h4>}
      {children && <p className="muted">{children}</p>}
    </div>
  );
}
