import React from "react";
import { useTheme } from "../ui/theme.jsx";

const NAV = [
  { id: "overview", icon: "▦", label: "Overview" },
  { id: "search", icon: "◎", label: "Investigate" },
  { id: "find", icon: "⌕", label: "Find" },
  { id: "alerts", icon: "⚑", label: "Alerts" },
  { id: "flagged", icon: "🚩", label: "Flagged" },
  { id: "cases", icon: "🗂", label: "Cases" },
  { id: "watchlist", icon: "⭐", label: "Watchlist" },
  { id: "warrants", icon: "§", label: "Warrants" },
  { id: "audit", icon: "❑", label: "Audit" },
];

export default function Sidebar({ view, setView, analyst, onLogout }) {
  const { theme, toggle } = useTheme();
  return (
    <aside className="sidebar">
      <div className="brand">
        <span className="brand-mark">📡</span>
        <div className="brand-text">
          <strong>CDR Analytics</strong>
          <span className="muted small">INSA · lawful-interception</span>
        </div>
      </div>

      <nav className="side-nav">
        {NAV.map((n) => (
          <button key={n.id} className={view === n.id ? "active" : ""} onClick={() => setView(n.id)}>
            <span className="nav-icon">{n.icon}</span>
            <span className="nav-label">{n.label}</span>
          </button>
        ))}
      </nav>

      <div className="side-foot">
        <button className="theme-toggle" onClick={toggle}>
          {theme === "dark" ? "☀ Light" : "☾ Dark"}
        </button>
        <div className="analyst-chip">
          <span className="avatar">{(analyst || "?").slice(0, 1).toUpperCase()}</span>
          <span className="analyst-name">{analyst || "analyst"}</span>
          <button className="ghost-btn sm" onClick={onLogout} title="Sign out">⎋</button>
        </div>
      </div>
    </aside>
  );
}
