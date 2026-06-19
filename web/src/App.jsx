import React, { useEffect, useState } from "react";
import Sidebar from "./components/Sidebar.jsx";
import LoginScreen from "./components/LoginScreen.jsx";
import OverviewView from "./views/OverviewView.jsx";
import SearchView from "./views/SearchView.jsx";
import FindView from "./views/FindView.jsx";
import CasesView from "./views/CasesView.jsx";
import WatchlistView from "./views/WatchlistView.jsx";
import WarrantsView from "./views/WarrantsView.jsx";
import FlaggedView from "./views/FlaggedView.jsx";
import AlertsView from "./components/AlertsView.jsx";
import AuditView from "./components/AuditView.jsx";
import { getToken, clearToken } from "./api.js";

const TITLES = {
  overview: "Operations overview",
  search: "Subscriber investigation",
  find: "Find",
  alerts: "Dataset alerts",
  flagged: "Flagged persons",
  cases: "Investigation cases",
  watchlist: "Watchlist",
  warrants: "Warrant management",
  audit: "Audit log",
};

export default function App() {
  const [authed, setAuthed] = useState(!!getToken());
  const [analyst, setAnalyst] = useState(localStorage.getItem("cdr_analyst") || "");
  const [number, setNumber] = useState("");
  const [view, setView] = useState("overview");

  useEffect(() => {
    const onExpire = () => setAuthed(false);
    window.addEventListener("auth-expired", onExpire);
    return () => window.removeEventListener("auth-expired", onExpire);
  }, []);

  if (!authed) {
    return (
      <LoginScreen
        onLogin={(a) => {
          setAnalyst(a);
          localStorage.setItem("cdr_analyst", a);
          setAuthed(true);
          setView("overview");
        }}
      />
    );
  }

  // Navigate to a number → jump into the investigation view.
  function pick(n) {
    setNumber(n);
    setView("search");
  }
  function logout() {
    clearToken();
    setAuthed(false);
    setNumber("");
  }

  return (
    <div className="shell">
      <Sidebar view={view} setView={setView} analyst={analyst} onLogout={logout} />
      <main className="main">
        <header className="topbar">
          <h1>{TITLES[view] || "Dashboard"}</h1>
          <span className="tag">synthetic data · all access audited</span>
        </header>

        {view === "overview" && <OverviewView onPick={pick} />}
        {view === "search" && <SearchView number={number} setNumber={setNumber} />}
        {view === "find" && <FindView onPick={pick} />}
        {view === "alerts" && <AlertsView onPick={pick} />}
        {view === "flagged" && <FlaggedView onPick={pick} />}
        {view === "cases" && <CasesView onPick={pick} />}
        {view === "watchlist" && <WatchlistView onPick={pick} />}
        {view === "warrants" && <WarrantsView onPick={pick} />}
        {view === "audit" && <AuditView />}
      </main>
    </div>
  );
}
