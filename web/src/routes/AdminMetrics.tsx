import { useCallback, useEffect, useRef, useState } from "react";
import { Navigate } from "react-router";
import { getAdminMetrics, type AdminMetricsResponse } from "../api/client";
import { adminLoadState } from "../adminAccess";
import AdminNoAccess from "../components/AdminNoAccess";

const refreshIntervalMs = 5_000;

function formatDuration(seconds: number) {
  const days = Math.floor(seconds / 86_400);
  const hours = Math.floor((seconds % 86_400) / 3_600);
  const minutes = Math.floor((seconds % 3_600) / 60);
  return [days ? `${days}d` : "", hours ? `${hours}h` : "", `${minutes}m`].filter(Boolean).join(" ");
}

function MetricStat({ label, value, detail, alert = false }: { label: string; value: string | number; detail: string; alert?: boolean }) {
  return <div className="console-stat">
    <dt className="console-stat-label">{label}{alert ? " · elevated" : ""}</dt>
    <dd className={`console-stat-value${typeof value === "string" && value.length > 6 ? " console-stat-value--small" : ""}`}>{value}</dd>
    <p className="console-stat-sub" style={{ margin: "0.45rem 0 0" }}>{detail}</p>
  </div>;
}

export default function AdminMetrics() {
  const [snapshot, setSnapshot] = useState<AdminMetricsResponse | null>(null);
  const [error, setError] = useState("");
  const [denied, setDenied] = useState(false);
  const [forbidden, setForbidden] = useState(false);
  const running = useRef(false);

  const load = useCallback(async () => {
    if (running.current) return;
    running.current = true;
    try {
      setSnapshot(await getAdminMetrics());
      setError("");
    } catch (cause) {
      const state = adminLoadState(cause);
      if (state === "denied") setDenied(true);
      else if (state === "forbidden") { setForbidden(true); setError(""); }
      else setError("Metrics unavailable. Try again.");
    } finally {
      running.current = false;
    }
  }, []);

  useEffect(() => {
    void load();
    const timer = window.setInterval(() => {
      if (document.visibilityState === "visible") void load();
    }, refreshIntervalMs);
    return () => window.clearInterval(timer);
  }, [load]);
  if (denied) return <Navigate to="/login" replace />;
  const auditPercent = snapshot && snapshot.audit.queue_capacity > 0
    ? Math.round(snapshot.audit.queue_depth / snapshot.audit.queue_capacity * 100)
    : 0;
  const unhealthyAudit = Boolean(snapshot && (snapshot.audit.dropped > 0 || auditPercent >= 80));
  if (forbidden) return (
    <section data-testid="page-admin-metrics" aria-labelledby="admin-metrics-title" className="animate-[pageEnter_200ms_ease]">
      <h2 id="admin-metrics-title" className="m-0 mb-1 text-[1.65rem] font-bold leading-tight tracking-[-0.02em] text-navy">Live gateway metrics</h2>
      <div className="mt-4 max-w-2xl">
        <AdminNoAccess testId="page-admin-metrics-forbidden" />
      </div>
    </section>
  );
  return <section data-testid="page-admin-metrics" aria-labelledby="admin-metrics-title" className="animate-[pageEnter_200ms_ease]">
    <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4 border-b border-border pb-5 mb-6">
      <div className="min-w-0 max-w-[70ch]">
        <p className="mb-1 text-xs font-semibold uppercase tracking-[0.14em] text-red">Operations</p>
        <h2 id="admin-metrics-title" className="m-0 mb-1 text-[1.65rem] font-bold leading-tight tracking-[-0.02em] text-navy">Live gateway metrics</h2>
        <p className="m-0 text-sm text-text-secondary">Process-local load and saturation. Refreshes every five seconds while this tab is visible.</p>
      </div>
    </div>
    {error && <div role="alert" className="mb-4 flex items-center justify-between gap-4 rounded-md border border-red bg-error-bg px-4 py-3 text-sm font-medium text-red"><span>{error}</span><button type="button" onClick={() => void load()} className="underline">Retry</button></div>}
    {!snapshot && !error && (
      <div role="status" aria-label="Loading metrics">
        <p className="text-sm text-text-secondary">Loading metrics…</p>
        <div className="console-ledger" aria-hidden="true">
          <div className="console-ledger-row"><div className="skeleton h-4 w-24" /><div className="skeleton h-7 w-16" /></div>
          <div className="console-ledger-row"><div className="skeleton h-4 w-24" /><div className="skeleton h-7 w-16" /></div>
        </div>
      </div>
    )}
    {snapshot && <>
      <div className="console-ledger mb-4" role="status" aria-label="Live gateway state">
        <div className="console-ledger-row console-ledger-head">
          <span className="console-ledger-live">
            <span aria-hidden="true" className="console-live-dot" />
            Live gateway
          </span>
          <span className="console-ledger-note">Refreshes every five seconds</span>
        </div>
        <dl className="m-0 p-0 list-none grid grid-cols-2 lg:grid-cols-4">
          <MetricStat label="Uptime" value={formatDuration(snapshot.uptime_seconds)} detail="Since this server process started" />
          <MetricStat label="Bridges online" value={snapshot.bridge.online} detail={`${snapshot.bridge.reconnects} reconnects this process`} />
          <MetricStat label="MCP in flight" value={snapshot.mcp.inflight} detail={`${snapshot.mcp.total_requests} calls observed`} />
          <MetricStat label="Audit queue" value={`${auditPercent}%`} detail={`${snapshot.audit.queue_depth} of ${snapshot.audit.queue_capacity} events buffered`} alert={unhealthyAudit} />
        </dl>
      </div>
      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <section aria-labelledby="latency-title" className="panel console-panel p-5">
          <h3 id="latency-title" className="m-0 mb-4 text-base font-semibold text-navy">MCP latency</h3>
          <dl className="m-0 grid grid-cols-3 gap-3">
            {([['p50', snapshot.mcp.latency_ms.p50], ['p95', snapshot.mcp.latency_ms.p95], ['p99', snapshot.mcp.latency_ms.p99]] as const).map(([label, value]) => <div key={label}><dt className="text-xs font-semibold uppercase text-text-muted">{label}</dt><dd className="mt-1 font-mono text-xl font-semibold tabular-nums text-navy">{value.toFixed(1)} ms</dd></div>)}
          </dl>
        </section>
        <section aria-labelledby="pressure-title" className="panel console-panel p-5">
          <h3 id="pressure-title" className="m-0 mb-4 text-base font-semibold text-navy">Pressure signals</h3>
          <dl className="m-0 grid gap-3 text-sm">
            <div className="flex justify-between gap-4"><dt className="text-text-secondary">Slow bridge consumers dropped</dt><dd className="m-0 font-mono font-semibold tabular-nums text-navy">{snapshot.bridge.slow_consumer_drops}</dd></div>
            <div className="flex justify-between gap-4"><dt className="text-text-secondary">Success audit events dropped</dt><dd className={`m-0 font-mono font-semibold tabular-nums ${snapshot.audit.dropped ? "text-red" : "text-success"}`}>{snapshot.audit.dropped}</dd></div>
          </dl>
        </section>
      </div>
    </>}
  </section>;
}
