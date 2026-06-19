import { useQuery } from "@tanstack/react-query";

// All requests go through /api, which Vite (dev) and nginx (prod) proxy to the
// Go service. Override with VITE_API_BASE if needed.
const BASE = import.meta.env.VITE_API_BASE || "/api";

const TOKEN_KEY = "cdr_token";
export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || "";
}
export function setToken(t) {
  localStorage.setItem(TOKEN_KEY, t);
}
export function clearToken() {
  localStorage.removeItem(TOKEN_KEY);
}

export async function login(username, password) {
  const res = await fetch(`${BASE}/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });
  if (!res.ok) throw new Error("Invalid credentials");
  const data = await res.json();
  setToken(data.token);
  return data;
}

class HttpError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

async function request(path, { method = "GET", body } = {}) {
  const headers = { Authorization: `Bearer ${getToken()}` };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${BASE}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      const data = await res.json();
      if (data.error) msg = data.error;
    } catch {
      /* ignore */
    }
    if (res.status === 401) {
      clearToken();
      window.dispatchEvent(new Event("auth-expired"));
    }
    throw new HttpError(res.status, msg);
  }
  if (res.status === 204) return null;
  return res.json();
}

function getJSON(path) {
  return request(path);
}
export function postJSON(path, body) {
  return request(path, { method: "POST", body });
}
export function delJSON(path) {
  return request(path, { method: "DELETE" });
}

// Subscribe to the live SSE feed. Returns an unsubscribe function. The token is
// passed as a query param because EventSource cannot set an Authorization header.
export function subscribeLive(onEvent) {
  const url = `${BASE}/live?token=${encodeURIComponent(getToken())}`;
  let es;
  try {
    es = new EventSource(url);
  } catch {
    return () => {};
  }
  es.onmessage = (e) => {
    try {
      onEvent(JSON.parse(e.data));
    } catch {
      /* ignore malformed frame */
    }
  };
  return () => es.close();
}

export function useSearch(number) {
  return useQuery({
    queryKey: ["search", number],
    queryFn: () => getJSON(`/search/${number}`),
    enabled: !!number,
  });
}

export function useGraph(number, depth = 2) {
  return useQuery({
    queryKey: ["graph", number, depth],
    queryFn: () => getJSON(`/graph/${number}?depth=${depth}`),
    enabled: !!number,
  });
}

export function useAudit(enabled) {
  return useQuery({
    queryKey: ["audit"],
    queryFn: () => getJSON(`/audit`),
    enabled: !!enabled,
    refetchInterval: 5000,
  });
}

export function usePatterns(number) {
  return useQuery({
    queryKey: ["patterns", number],
    queryFn: () => getJSON(`/patterns/${number}`),
    enabled: !!number,
  });
}

export function useTrajectory(number) {
  return useQuery({
    queryKey: ["trajectory", number],
    queryFn: () => getJSON(`/trajectory/${number}?limit=500`),
    enabled: !!number,
  });
}

export function useSamples(enabled) {
  return useQuery({
    queryKey: ["samples"],
    queryFn: () => getJSON(`/samples`),
    enabled: !!enabled,
  });
}

export function useFlags(number) {
  return useQuery({
    queryKey: ["flags", number],
    queryFn: () => getJSON(`/flags/${number}`),
    enabled: !!number,
  });
}

export function useAlerts(enabled) {
  return useQuery({
    queryKey: ["alerts"],
    queryFn: () => getJSON(`/alerts`),
    enabled: !!enabled,
  });
}

export function useColocation(number, windowMin = 10) {
  return useQuery({
    queryKey: ["colocation", number, windowMin],
    queryFn: () => getJSON(`/colocation/${number}?window=${windowMin}`),
    enabled: !!number,
  });
}

export function useLink(a, b) {
  return useQuery({
    queryKey: ["link", a, b],
    queryFn: () => getJSON(`/link/${a}/${b}`),
    enabled: !!a && !!b,
  });
}

export function useTimeline(number, { page, pageSize, from, to }) {
  const params = new URLSearchParams({ page, page_size: pageSize });
  if (from) params.set("from", from);
  if (to) params.set("to", to);
  return useQuery({
    queryKey: ["timeline", number, page, pageSize, from, to],
    queryFn: () => getJSON(`/timeline/${number}?${params.toString()}`),
    enabled: !!number,
    placeholderData: (prev) => prev,
  });
}

// --- new: dataset analytics + investigation workflow ---

export function useStats(enabled = true) {
  return useQuery({
    queryKey: ["stats"],
    queryFn: () => getJSON(`/stats`),
    enabled: !!enabled,
    staleTime: 60_000,
  });
}

export function useFind(q) {
  const term = (q || "").trim();
  return useQuery({
    queryKey: ["find", term],
    queryFn: () => getJSON(`/find?q=${encodeURIComponent(term)}`),
    enabled: term.length >= 2,
    placeholderData: (prev) => prev,
  });
}

export function useAnomalies(number) {
  return useQuery({
    queryKey: ["anomalies", number],
    queryFn: () => getJSON(`/anomalies/${number}`),
    enabled: !!number,
  });
}

export function useNetwork(number) {
  return useQuery({
    queryKey: ["network", number],
    queryFn: () => getJSON(`/network/${number}`),
    enabled: !!number,
  });
}

export function useCompare(a, b) {
  return useQuery({
    queryKey: ["compare", a, b],
    queryFn: () => getJSON(`/compare/${a}/${b}`),
    enabled: !!a && !!b,
  });
}

export function useCases(enabled = true) {
  return useQuery({
    queryKey: ["cases"],
    queryFn: () => getJSON(`/cases`),
    enabled: !!enabled,
  });
}

export function useCase(id) {
  return useQuery({
    queryKey: ["case", id],
    queryFn: () => getJSON(`/cases/${id}`),
    enabled: !!id,
  });
}

export function useWatchlist(enabled = true) {
  return useQuery({
    queryKey: ["watchlist"],
    queryFn: () => getJSON(`/watchlist`),
    enabled: !!enabled,
  });
}

export function useFlagged(enabled = true) {
  return useQuery({
    queryKey: ["flagged"],
    queryFn: () => getJSON(`/flagged`),
    enabled: !!enabled,
  });
}

export function useWarrants(q, enabled = true) {
  const term = (q || "").trim();
  return useQuery({
    queryKey: ["warrants", term],
    queryFn: () => getJSON(`/warrants${term ? `?q=${encodeURIComponent(term)}` : ""}`),
    enabled: !!enabled,
    placeholderData: (prev) => prev,
  });
}
