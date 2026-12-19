import { useEffect, useState } from "react";
import { Link, Navigate } from "react-router";
import {
  type DeviceView,
  type StudioView,
  type ConnectorView,
  type MeSnapshot,
  UnauthorizedError,
  getDevices,
  getStudios,
  getConnectors,
  getMeSnapshot,
  trialDaysRemaining,
} from "../api/client";
import StatusBadge from "../components/StatusBadge";

export default function Dashboard() {
  const [devices, setDevices] = useState<DeviceView[] | null>(null);
  const [studios, setStudios] = useState<StudioView[] | null>(null);
  const [connectors, setConnectors] = useState<ConnectorView[] | null>(null);
  const [meSnapshot, setMeSnapshot] = useState<MeSnapshot | null>(null);
  const [denied, setDenied] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    async function loadData() {
      try {
        const [devRes, stuRes, conRes, meSnap] = await Promise.all([
          getDevices(),
          getStudios(),
          getConnectors(),
          getMeSnapshot(),
        ]);
        if (!cancelled) {
          setDevices(devRes.devices);
          setStudios(stuRes.studios);
          setConnectors(conRes.connectors);
          setMeSnapshot(meSnap);
          setError("");
        }
      } catch (err) {
        if (!cancelled) {
          if (err instanceof UnauthorizedError) setDenied(true);
          else setError("Could not load dashboard data. Check your connection.");
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    }

    void loadData();
    const interval = setInterval(loadData, 10000);
    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, []);

  if (denied) {
    return <Navigate to="/login?next=%2Fdashboard" replace />;
  }

  const activeDevices = devices?.filter((d) => d.status === "active") ?? [];
  const onlineDevices = activeDevices.filter((d) => d.online);
  const offlineDevices = activeDevices.filter((d) => !d.online);
  const activeStudios = studios?.filter((s) => s.status === "active" && !s.ended_at) ?? [];
  const activeConnectors = connectors?.filter((c) => !c.revoked_at) ?? [];

  const trial = meSnapshot?.me.trial;
  const daysLeft =
    trial?.active && trial.ends_at && meSnapshot
      ? trialDaysRemaining(trial.ends_at, meSnapshot.clock)
      : null;

  const attention: string[] = [];
  if (devices !== null && studios !== null && connectors !== null) {
    if (activeDevices.length === 0) attention.push("No computers connected yet — pair one to start the trial clock.");
    if (offlineDevices.length > 0) attention.push(`${offlineDevices.length} connected ${offlineDevices.length === 1 ? "computer is" : "computers are"} offline.`);
    if (activeConnectors.length === 0 && activeDevices.length > 0) attention.push("No AI assistant authorized yet.");
  }
  const attentionCount = attention.length;

  return (
    <section aria-labelledby="dashboard-title" className="animate-[pageEnter_200ms_ease] max-w-none">
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4 border-b border-border pb-5 mb-6">
        <div className="min-w-0 max-w-[70ch]">
          <h2 id="dashboard-title" className="text-[1.65rem] leading-tight font-bold tracking-[-0.02em] text-navy mb-1">
            Dashboard
          </h2>
          <p className="text-sm text-text-secondary m-0">
            Real-time overview of your Buildly infrastructure and AI connections.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            to="/setup"
            className="inline-flex items-center px-4 min-h-[36px] text-sm font-semibold bg-red text-white rounded-md hover:bg-red-hover transition-colors no-underline"
          >
            Setup Guide
          </Link>
        </div>
      </div>

      {error && (
        <div role="alert" className="mb-6 px-4 py-3 bg-error-bg text-red border border-red rounded-md text-sm font-medium">
          {error}
        </div>
      )}

      {loading && !devices ? (
        <div role="status" aria-label="Loading workspace status">
          <p className="text-sm text-text-secondary">Loading workspace status…</p>
          <div className="console-ledger mb-6" aria-hidden="true">
            <div className="console-ledger-row"><div className="skeleton h-4 w-24" /><div className="skeleton h-7 w-16" /></div>
            <div className="console-ledger-row"><div className="skeleton h-4 w-24" /><div className="skeleton h-7 w-16" /></div>
            <div className="console-ledger-row"><div className="skeleton h-4 w-24" /><div className="skeleton h-7 w-16" /></div>
            <div className="console-ledger-row"><div className="skeleton h-4 w-24" /><div className="skeleton h-7 w-16" /></div>
          </div>
        </div>
      ) : (
        <>
          <div className="console-ledger mb-6" role="status" aria-label="Live workspace state">
            <div className="console-ledger-row console-ledger-head">
              <span className="console-ledger-live">
                <span aria-hidden="true" className="console-live-dot" />
                Live state
              </span>
              <span className="console-ledger-note">Refreshes every 10 seconds</span>
            </div>
            <dl className="m-0 p-0 list-none grid grid-cols-2 lg:grid-cols-4">
              <div className="console-stat">
                <dt className="console-stat-label">Computers</dt>
                <dd className="console-stat-value">
                  {onlineDevices.length}
                  <span className="console-stat-sub">/ {activeDevices.length} online</span>
                </dd>
                <Link to="/devices" className="console-stat-link">
                  Manage computers &rarr;
                </Link>
              </div>
              <div className="console-stat">
                <dt className="console-stat-label">Studios</dt>
                <dd className="console-stat-value">{activeStudios.length}</dd>
                <Link to="/studios" className="console-stat-link">
                  View Studio sessions &rarr;
                </Link>
              </div>
              <div className="console-stat">
                <dt className="console-stat-label">AI Connectors</dt>
                <dd className="console-stat-value">{activeConnectors.length}</dd>
                <Link to="/connectors" className="console-stat-link">
                  Configure AI &rarr;
                </Link>
              </div>
              <div className="console-stat">
                <dt className="console-stat-label">License</dt>
                <dd className="console-stat-value console-stat-value--small">
                  {trial?.active ? (
                    <span className="text-success font-bold">
                      {daysLeft !== null ? `${daysLeft} days trial` : "Trial Active"}
                    </span>
                  ) : (
                    <span className="text-text-muted font-normal text-sm">Free / Inactive</span>
                  )}
                </dd>
                <Link to="/license" className="console-stat-link">
                  License details &rarr;
                </Link>
              </div>
            </dl>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-[minmax(0,7fr)_minmax(0,5fr)] gap-4 items-start">
            <section aria-labelledby="dashboard-computers-title" className="panel console-panel p-0 overflow-hidden">
              <div className="flex items-center justify-between gap-4 px-5 pt-4 pb-3 border-b border-border">
                <h3 id="dashboard-computers-title" className="text-base font-semibold text-navy m-0">Computers</h3>
                <Link to="/devices" className="text-xs text-navy font-semibold hover:underline hover:underline-offset-4 inline-flex items-center min-h-[32px]">
                  View all
                </Link>
              </div>
              {activeDevices.length === 0 ? (
                <div className="empty-state m-4">
                  <p className="text-sm text-text-secondary m-0 mb-3">No computers connected yet.</p>
                  <Link
                    to="/download"
                    className="inline-flex items-center px-4 min-h-[36px] text-xs font-semibold bg-red text-white rounded-md no-underline hover:bg-red-hover transition-colors"
                  >
                    Download Companion
                  </Link>
                </div>
              ) : (
                <ul className="list-none p-0 m-0 divide-y divide-border">
                  {activeDevices.slice(0, 4).map((device) => (
                    <li key={device.id} className="px-5 py-3 flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <div className="text-sm font-semibold text-navy truncate">{device.name}</div>
                        <div className="text-xs text-text-muted truncate">
                          {device.hostname || "Unknown Host"} &middot; {device.platform || "Windows"}
                        </div>
                      </div>
                      <StatusBadge status={device.online ? "online" : "offline"} />
                    </li>
                  ))}
                </ul>
              )}
            </section>

            <div className="grid gap-4">
              <section aria-labelledby="dashboard-attention-title" className="panel console-panel p-5">
                <div className="flex items-baseline justify-between gap-4 mb-2">
                  <h3 id="dashboard-attention-title" className="text-base font-semibold text-navy m-0">Needs attention</h3>
                  <span className="font-mono text-xs text-text-muted tabular-nums" aria-label={`${attentionCount} open items`}>
                    {attentionCount} open
                  </span>
                </div>
                {attentionCount === 0 ? (
                  <p className="m-0 text-sm text-text-secondary">No dashboard actions need attention.</p>
                ) : (
                  <ul className="list-none p-0 m-0 grid gap-2">
                    {attention.map((item) => (
                      <li key={item} className="flex items-start gap-2 text-sm text-navy">
                        <span aria-hidden="true" className="mt-[7px] h-1.5 w-1.5 shrink-0 rounded-full bg-red" />
                        <span>{item}</span>
                      </li>
                    ))}
                  </ul>
                )}
              </section>

              <section aria-labelledby="dashboard-connectors-title" className="panel console-panel p-0 overflow-hidden">
                <div className="flex items-center justify-between gap-4 px-5 pt-4 pb-3 border-b border-border">
                  <h3 id="dashboard-connectors-title" className="text-base font-semibold text-navy m-0">AI Connectors</h3>
                  <Link to="/connectors" className="text-xs text-navy font-semibold hover:underline hover:underline-offset-4 inline-flex items-center min-h-[32px]">
                    View all
                  </Link>
                </div>
                {activeConnectors.length === 0 ? (
                  <div className="empty-state m-4">
                    <p className="text-sm text-text-secondary m-0 mb-3">No AI assistant authorized yet.</p>
                    <Link
                      to="/download#chatgpt-setup-title"
                      className="inline-flex items-center px-4 min-h-[36px] text-xs font-semibold bg-navy text-white rounded-md no-underline hover:bg-navy-light transition-colors"
                    >
                      Connect ChatGPT / Claude
                    </Link>
                  </div>
                ) : (
                  <ul className="list-none p-0 m-0 divide-y divide-border">
                    {activeConnectors.slice(0, 4).map((connector) => (
                      <li key={connector.id} className="px-5 py-3 flex items-center justify-between gap-3">
                        <div className="min-w-0">
                          <div className="text-sm font-semibold text-navy truncate">{connector.client_name}</div>
                          <div className="text-xs text-text-muted truncate">
                            {connector.scopes.join(", ")}
                          </div>
                        </div>
                        <StatusBadge status="active" />
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            </div>
          </div>
        </>
      )}
    </section>
  );
}
