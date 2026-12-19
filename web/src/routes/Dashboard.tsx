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
import "./Dashboard.css";

type ConnectionStep = "ready" | "blocked" | "waiting";

function matchingStudio(connector: ConnectorView, studios: StudioView[]) {
  if (connector.studio_session_id) {
    return studios.find((studio) => studio.id === connector.studio_session_id);
  }
  const candidates = studios.filter((studio) => studio.device_id === connector.device_id);
  return candidates.length === 1 ? candidates[0] : undefined;
}

function IslandRoute({ pc, studio, ai }: { pc: ConnectionStep; studio: ConnectionStep; ai: ConnectionStep }) {
  return (
    <div className="db-island" aria-label={`Connection path: PC ${pc}, Studio ${studio}, AI ${ai}`}>
      <svg viewBox="0 0 600 280" role="img" aria-labelledby="island-title island-desc">
        <title id="island-title">Your connection route</title>
        <desc id="island-desc">
          A stepped island connects your PC, active Studio session, and AI assistant in order.
        </desc>
        <defs>
          <linearGradient id="island-top" x2="0" y2="1">
            <stop stopColor="#a8d9ab" />
            <stop offset="1" stopColor="#73ba89" />
          </linearGradient>
          <filter id="island-shadow" x="-.2" y="-.3" width="1.5" height="1.7">
            <feGaussianBlur stdDeviation="9" />
          </filter>
        </defs>
        <ellipse
          cx="300"
          cy="235"
          rx="205"
          ry="19"
          fill="#9cb8c8"
          opacity=".28"
          filter="url(#island-shadow)"
        />
        <path
          d="m65 151 119-69 115 40 119-43 116 67-121 71-119-40-115 41z"
          fill="url(#island-top)"
          stroke="#579b72"
          strokeWidth="2"
        />
        <path d="m65 151 114 67v27L65 176z" fill="#5a9d77" />
        <path d="m179 218 115-41v26l-115 42z" fill="#438a6c" />
        <path d="m294 177 119 40v26l-119-40z" fill="#397e69" />
        <path d="m413 217 121-71v29l-121 68z" fill="#36765f" />
        <path d="M143 145 236 99l48 17-96 47z" fill="#c3e2ae" opacity=".55" />
        <path
          d="M202 146h68v-29h64v30h64v-27h64"
          fill="none"
          stroke="#f8fbff"
          strokeWidth="7"
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeDasharray="5 8"
          opacity=".9"
        />
        {pc === "ready" && (
          <path
            d="M202 146h68v-29h64"
            fill="none"
            stroke="#f3ad43"
            strokeWidth="3"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeDasharray="5 8"
          />
        )}
        {studio === "ready" && (
          <path
            d="M334 117v30h64"
            fill="none"
            stroke="#f3ad43"
            strokeWidth="3"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeDasharray="5 8"
          />
        )}
        {ai === "ready" && (
          <path
            d="M398 147v-27h64"
            fill="none"
            stroke="#f3ad43"
            strokeWidth="3"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeDasharray="5 8"
          />
        )}
        {[
          { x: 202, y: 146, label: "PC", state: pc, index: 0 },
          { x: 334, y: 117, label: "Studio", state: studio, index: 1 },
          { x: 462, y: 149, label: "AI", state: ai, index: 2 },
        ].map((node) => (
          <g key={node.label} transform={`translate(${node.x} ${node.y})`}>
            <circle
              r="18"
              fill={node.state === "ready" ? "#dff3e4" : "#f8fbff"}
              stroke={node.state === "ready" ? "#4d9a6e" : "#9bb4c8"}
              strokeWidth="2"
            />
            <text
              y="5"
              textAnchor="middle"
              fontFamily="var(--font-buildly),sans-serif"
              fontSize={node.state === "ready" ? "16" : "13"}
              fontWeight="700"
              fill={node.state === "ready" ? "#28704e" : "#142544"}
            >
              {node.state === "ready" ? "✓" : node.index + 1}
            </text>
            <text
              y="57"
              textAnchor="middle"
              fontFamily="var(--font-buildly),sans-serif"
              fontSize="14"
              fontWeight="700"
              fill="#142544"
            >
              {node.label}
            </text>
          </g>
        ))}
        <g transform="translate(118 124)">
          <rect
            x="-14"
            y="-15"
            width="27"
            height="22"
            rx="3"
            fill="#dceeff"
            stroke="#527da2"
            strokeWidth="2"
          />
          <path
            d="M-18 10h34m-22 0 2 5h7l2-5"
            fill="none"
            stroke="#527da2"
            strokeWidth="2"
            strokeLinecap="round"
          />
        </g>
        <g transform="translate(334 66)">
          <path d="M-19 0 0-17 19 0v25h-38z" fill="#fff4d7" stroke="#ab7740" strokeWidth="2" />
          <path d="M-23 0 0-21 23 0" fill="none" stroke="#ab7740" strokeWidth="3" />
          <rect x="-4" y="10" width="8" height="15" fill="#cf9955" />
        </g>
        <g transform="translate(515 112)">
          <path d="M-13-10h25v21h-25z" fill="#e6ddfb" stroke="#655596" strokeWidth="2" />
          <path d="M-6-4h12M-6 1h9M-6 6h12" stroke="#655596" strokeWidth="2" strokeLinecap="round" />
        </g>
        <path
          d="M98 117 120 95 139 108M477 122l20-13 21 9"
          fill="none"
          stroke="#477e67"
          strokeWidth="3"
          strokeLinecap="round"
        />
        <circle cx="120" cy="95" r="5" fill="#477e67" />
        <circle cx="497" cy="109" r="5" fill="#477e67" />
      </svg>
      <div className="db-island-legend" aria-hidden="true">
        <span>
          <i className="db-key-ready" />
          Verified
        </span>
        <span>
          <i className="db-key-wait" />
          Needs a step
        </span>
      </div>
    </div>
  );
}

export default function Dashboard() {
  const [devices, setDevices] = useState<DeviceView[] | null>(null);
  const [studios, setStudios] = useState<StudioView[] | null>(null);
  const [connectors, setConnectors] = useState<ConnectorView[] | null>(null);
  const [meSnapshot, setMeSnapshot] = useState<MeSnapshot | null>(null);
  const [denied, setDenied] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [retryCount, setRetryCount] = useState(0);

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
  }, [retryCount]);

  if (denied) return <Navigate to="/login?next=%2Fdashboard" replace />;

  const activeDevices = devices?.filter((device) => device.status === "active") ?? [];
  const onlineDevices = activeDevices.filter((device) => device.online);
  const activeStudios = studios?.filter((studio) => studio.status === "active" && !studio.ended_at) ?? [];
  const activeConnectors = connectors?.filter((connector) => !connector.revoked_at) ?? [];
  const linkedStudio = activeStudios.find((studio) =>
    onlineDevices.some((device) => device.id === studio.device_id),
  );
  const routeConnector = activeConnectors.find((connector) => {
    const device = onlineDevices.find((candidate) => candidate.id === connector.device_id);
    const studio = matchingStudio(connector, activeStudios);
    const sessionsOnDevice = activeStudios.filter((candidate) => candidate.device_id === connector.device_id);
    return Boolean(
      device &&
        studio &&
        studio.device_id === device.id &&
        (!connector.studio_session_id
          ? sessionsOnDevice.length === 1
          : connector.studio_session_id === studio.id),
    );
  });
  const pcStep: ConnectionStep = onlineDevices.length
    ? "ready"
    : activeDevices.length
      ? "blocked"
      : "waiting";
  const studioStep: ConnectionStep = linkedStudio ? "ready" : onlineDevices.length ? "blocked" : "waiting";
  const aiStep: ConnectionStep = routeConnector
    ? "ready"
    : activeConnectors.length
      ? "blocked"
      : linkedStudio
        ? "waiting"
        : "waiting";
  const allReady = Boolean(routeConnector && linkedStudio);
  const nextAction = !activeDevices.length
    ? {
        title: "Connect your PC",
        body: "Download Buildly Companion, then pair your PC to begin.",
        to: "/download",
        label: "Download Companion",
      }
    : !onlineDevices.length
      ? {
          title: "Bring your PC online",
          body: "Start Buildly Companion on a paired computer to continue.",
          to: "/devices",
          label: "View computers",
        }
      : !linkedStudio
        ? {
            title: "Open a Studio session",
            body: "Open your project in Roblox Studio on an online PC.",
            to: "/studios",
            label: "View Studio sessions",
          }
        : !activeConnectors.length
          ? {
              title: "Connect an AI assistant",
              body: "Authorize ChatGPT or Claude for this device and Studio session.",
              to: "/connectors",
              label: "Connect assistant",
            }
          : !routeConnector
            ? {
                title: "Check the assistant route",
                body: "Your active connector does not match an online PC and active Studio session.",
                to: "/connectors",
                label: "Review connectors",
              }
            : {
                title: "Your route is ready",
                body: "An active assistant, online PC, and Studio session are linked.",
                to: "/connectors",
                label: "View connector",
              };
  const trial = meSnapshot?.me.trial;
  const trialDays = trial?.active && meSnapshot ? trialDaysRemaining(trial.ends_at, meSnapshot.clock) : null;

  return (
    <section className="dashboard" aria-labelledby="dashboard-title" data-testid="page-dashboard">
      <header className="db-header">
        <div>
          <h2 id="dashboard-title">Your workspace</h2>
          <p>See how your PC, Studio project, and AI assistant are connected.</p>
        </div>
        <div className="db-header-actions">
          <Link className="db-button db-button-primary" to="/setup">
            Setup guide
          </Link>
        </div>
      </header>

      {error && (
        <div className="db-error" role="alert">
          {devices ? "Could not refresh dashboard data. Showing the last loaded status." : error}
        </div>
      )}
      {loading && !devices ? (
        <div className="db-loading" role="status">
          <span className="db-loading-mark" aria-hidden="true" />
          Loading your workspace…
        </div>
      ) : null}
      {!devices && error ? (
        <div className="db-load-failure">
          <p>We couldn’t load your workspace yet. Check your connection, then try again.</p>
          <button
            type="button"
            className="db-button db-button-primary"
            onClick={() => {
              setError("");
              setLoading(true);
              setRetryCount((count) => count + 1);
            }}
          >
            Retry
          </button>
        </div>
      ) : null}
      {devices ? (
        <>
          <div className="db-overview">
            <div className="db-route-panel">
              <div className="db-panel-heading">
                <div>
                  <h3>Connection path</h3>
                  <p>
                    {allReady
                      ? "Your assistant is linked to an active Studio session."
                      : "Follow the path to connect your assistant to Studio."}
                  </p>
                </div>
                <span className={`db-route-status ${allReady ? "is-ready" : "is-pending"}`}>
                  <i /> {allReady ? "Ready" : "Setup needed"}
                </span>
              </div>
              <IslandRoute pc={pcStep} studio={studioStep} ai={aiStep} />
              <div className="db-next-step" aria-live="polite">
                <div className="db-next-copy">
                  <h4>{nextAction.title}</h4>
                  <p>{nextAction.body}</p>
                </div>
                <Link className="db-button db-button-primary" to={nextAction.to}>
                  {nextAction.label}
                  <span aria-hidden="true">→</span>
                </Link>
              </div>
            </div>
            <aside className="db-aside">
              <section className="db-side-section" aria-labelledby="db-license-title">
                <div className="db-side-title">
                  <h3 id="db-license-title">License</h3>
                  <Link to="/license">Details</Link>
                </div>
                {trial?.active && trialDays !== null ? (
                  <div className="db-license-state">
                    <span className="db-state-dot is-green" />
                    Free trial active
                    <p>
                      {trialDays} {trialDays === 1 ? "day" : "days"} remaining · ends{" "}
                      {trial.ends_at.slice(0, 10)}
                    </p>
                  </div>
                ) : trial ? (
                  <div className="db-license-state">
                    <span className="db-state-dot is-amber" />
                    Free trial ended<p>Ended {trial.ends_at.slice(0, 10)}</p>
                  </div>
                ) : (
                  <div className="db-license-state">
                    <span className="db-state-dot is-blue" />
                    License details<p>Review access and device slots.</p>
                  </div>
                )}
              </section>
              <section className="db-side-section" aria-labelledby="db-activity-title">
                <div className="db-side-title">
                  <h3 id="db-activity-title">Workspace links</h3>
                </div>
                <ul className="db-link-list">
                  <li>
                    <Link to="/devices">
                      <span className="db-link-glyph">PC</span>
                      <span>
                        Computers
                        <small>
                          {onlineDevices.length} online of {activeDevices.length} paired
                        </small>
                      </span>
                      <b aria-hidden="true">→</b>
                    </Link>
                  </li>
                  <li>
                    <Link to="/studios">
                      <span className="db-link-glyph">RB</span>
                      <span>
                        Studio sessions<small>{activeStudios.length} active</small>
                      </span>
                      <b aria-hidden="true">→</b>
                    </Link>
                  </li>
                  <li>
                    <Link to="/connectors">
                      <span className="db-link-glyph">AI</span>
                      <span>
                        AI connectors<small>{activeConnectors.length} authorized</small>
                      </span>
                      <b aria-hidden="true">→</b>
                    </Link>
                  </li>
                </ul>
              </section>
            </aside>
          </div>
          <div className="db-details">
            <section className="db-detail-section" aria-labelledby="db-computers-title">
              <div className="db-section-heading">
                <div>
                  <h3 id="db-computers-title">Connected computers</h3>
                  <p>Paired PCs available to your workspace.</p>
                </div>
                <Link to="/devices">
                  All computers <span aria-hidden="true">→</span>
                </Link>
              </div>
              {!activeDevices.length ? (
                <div className="db-empty">
                  No computers paired yet. <Link to="/download">Download Companion</Link> to connect your PC.
                </div>
              ) : (
                <ul className="db-device-list">
                  {activeDevices.slice(0, 5).map((device) => (
                    <li key={device.id}>
                      <div className="db-device-icon" aria-hidden="true">
                        PC
                      </div>
                      <div className="db-device-copy">
                        <strong>{device.name}</strong>
                        <span>
                          {device.hostname || "Unknown host"} · {device.platform || "Windows"}
                        </span>
                      </div>
                      <StatusBadge status={device.online ? "online" : "offline"} />
                    </li>
                  ))}
                </ul>
              )}
            </section>
            <section className="db-detail-section" aria-labelledby="db-assistants-title">
              <div className="db-section-heading">
                <div>
                  <h3 id="db-assistants-title">Authorized assistants</h3>
                  <p>AI clients allowed to reach your Studio.</p>
                </div>
                <Link to="/connectors">
                  Manage <span aria-hidden="true">→</span>
                </Link>
              </div>
              {!activeConnectors.length ? (
                <div className="db-empty">
                  No assistant authorized yet. <Link to="/connectors">Connect ChatGPT or Claude</Link> when
                  your PC is ready.
                </div>
              ) : (
                <ul className="db-device-list">
                  {activeConnectors.slice(0, 5).map((connector) => {
                    const matching = matchingStudio(connector, activeStudios);
                    const deviceMatches = onlineDevices.some((device) => device.id === connector.device_id);
                    const matched =
                      deviceMatches &&
                      Boolean(matching) &&
                      matching?.device_id === connector.device_id &&
                      (!connector.studio_session_id || connector.studio_session_id === matching?.id);
                    return (
                      <li key={connector.id}>
                        <div className="db-assistant-icon" aria-hidden="true">
                          AI
                        </div>
                        <div className="db-device-copy">
                          <strong>{connector.client_name}</strong>
                          <span>
                            {matching && matched ? "Linked to active Studio" : "Route needs attention"} ·{" "}
                            {connector.scopes.join(", ")}
                          </span>
                        </div>
                        <span className={`db-connection-tag ${matched ? "is-green" : "is-amber"}`}>
                          {matched ? "Linked" : "Check route"}
                        </span>
                      </li>
                    );
                  })}
                </ul>
              )}
            </section>
          </div>
        </>
      ) : null}
    </section>
  );
}
