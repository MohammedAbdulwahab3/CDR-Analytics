import React from "react";
import { useSearch, useGraph } from "../api.js";
import SearchBar from "../components/SearchBar.jsx";
import ProfilePanel from "../components/ProfilePanel.jsx";
import MapPanel from "../components/MapPanel.jsx";
import GraphPanel from "../components/GraphPanel.jsx";
import TimelineTable from "../components/TimelineTable.jsx";
import CoLocationPanel from "../components/CoLocationPanel.jsx";
import LinkPanel from "../components/LinkPanel.jsx";
import FlagsPanel from "../components/FlagsPanel.jsx";
import PatternsPanel from "../components/PatternsPanel.jsx";
import TrajectoryPanel from "../components/TrajectoryPanel.jsx";
import SampleTargets from "../components/SampleTargets.jsx";
import NetworkPanel from "../components/NetworkPanel.jsx";
import AnomalyPanel from "../components/AnomalyPanel.jsx";
import ComparePanel from "../components/ComparePanel.jsx";
import SubjectActions from "../components/SubjectActions.jsx";
import { SkeletonPanel } from "../ui/primitives.jsx";

export default function SearchView({ number, setNumber }) {
  const search = useSearch(number);
  const graph = useGraph(number);
  const denied = search.isError && search.error?.status === 403;

  return (
    <div className="view">
      <SearchBar onSearch={setNumber} initial={number} />

      {!number && (
        <div className="empty">
          <p>Search a subscriber number to view their profile, locations, contact
            network, risk flags, movements, anomalies, and call timeline.</p>
          <p className="muted">Access is gated by an active <strong>warrant</strong>; every
            lookup is recorded in the <strong>Audit</strong> log.</p>
          <SampleTargets onPick={setNumber} />
        </div>
      )}

      {number && search.isLoading && <SkeletonPanel rows={4} />}
      {denied && (
        <div className="panel warrant-deny">
          <h3>⛔ Access denied</h3>
          <p>No active warrant covers <code>{number}</code>. This access attempt has been
            recorded in the audit log. Issue a warrant from the <strong>Warrants</strong> tab to proceed.</p>
        </div>
      )}
      {number && search.isError && !denied && (
        <p className="error">Could not load {number}: {String(search.error.message)}</p>
      )}

      {number && search.data && (
        <>
          <SubjectActions number={number} />
          <div className="top-grid">
            <ProfilePanel profile={search.data.profile} />
            <MapPanel points={search.data.map_points} />
          </div>

          <FlagsPanel number={number} onPick={setNumber} />

          <div className="grid-2">
            <NetworkPanel number={number} onPick={setNumber} />
            <AnomalyPanel number={number} />
          </div>

          <PatternsPanel number={number} />

          {graph.isLoading && <SkeletonPanel rows={3} />}
          {graph.data && <GraphPanel data={graph.data} center={number} />}

          <TrajectoryPanel number={number} />
          <ComparePanel a={number} />
          <LinkPanel a={number} />
          <CoLocationPanel number={number} />
          <TimelineTable number={number} />
        </>
      )}
    </div>
  );
}
