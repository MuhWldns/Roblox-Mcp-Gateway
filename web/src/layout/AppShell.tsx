import { useState } from "react";
import { Link, NavLink, Outlet, useLoaderData, useLocation, useNavigate } from "react-router";
import { type MeResponse, logout } from "../api/client";
import BuildlyMark from "../components/BuildlyMark";

const sections = [
  { to: "/dashboard", label: "Dashboard", icon: "grid" },
  { to: "/setup", label: "Setup", icon: "spark" },
  { to: "/download", label: "Download", icon: "download" },
  { to: "/devices", label: "Devices", icon: "monitor" },
  { to: "/studios", label: "Studios", icon: "cube" },
  { to: "/connectors", label: "Connectors", icon: "link" },
  { to: "/license", label: "License", icon: "key" },
  { to: "/diagnostics", label: "Diagnostics", icon: "pulse" },
  { to: "/admin", label: "Admin", icon: "shield" },
] as const;

function NavIcon({ name }: { name: (typeof sections)[number]["icon"] }) {
  const common = {
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.7,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
  };
  const shapes = {
    grid: (
      <>
        <rect x="3.5" y="3.5" width="7" height="7" rx="1.4" />
        <rect x="13.5" y="3.5" width="7" height="7" rx="1.4" />
        <rect x="3.5" y="13.5" width="7" height="7" rx="1.4" />
        <rect x="13.5" y="13.5" width="7" height="7" rx="1.4" />
      </>
    ),
    spark: (
      <>
        <path d="m12 3 1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9L12 3Z" />
        <path d="m19 15 .8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8L19 15Z" />
      </>
    ),
    download: (
      <>
        <path d="M12 3v12m-5-5 5 5 5-5" />
        <path d="M5 16v4h14v-4" />
      </>
    ),
    monitor: (
      <>
        <rect x="3" y="4" width="18" height="13" rx="2" />
        <path d="M8 21h8m-4-4v4" />
      </>
    ),
    cube: (
      <>
        <path d="m12 3 9 5-9 5-9-5 9-5Z" />
        <path d="M3 8v8l9 5 9-5V8M12 13v8" />
      </>
    ),
    link: (
      <>
        <path d="M9.5 14.5 14.5 9.5" />
        <path d="M7.2 16.8 5.8 18.2a4 4 0 0 1-5.6-5.6l4-4a4 4 0 0 1 5.6 0" transform="translate(2 0)" />
        <path d="m16.8 7.2 1.4-1.4a4 4 0 0 1 5.6 5.6l-4 4a4 4 0 0 1-5.6 0" transform="translate(-2 0)" />
      </>
    ),
    key: (
      <>
        <circle cx="8" cy="15" r="4" />
        <path d="m11 12 8-8 2 2-2 2 2 2-3 3-2-2-2 2" />
      </>
    ),
    pulse: (
      <>
        <path d="M3 12h4l3-8 4 16 3-8h4" />
      </>
    ),
    shield: (
      <>
        <path d="M12 3 20 6v5c0 5-3.5 8-8 10-4.5-2-8-5-8-10V6l8-3Z" />
        <path d="m9 12 2 2 4-4" />
      </>
    ),
  };
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" {...common}>
      {shapes[name]}
    </svg>
  );
}

export default function AppShell() {
  const me = useLoaderData() as MeResponse;
  const navigate = useNavigate();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);

  async function signOut() {
    try {
      await logout();
    } finally {
      navigate("/login");
    }
  }

  return (
    <div className="buildly-shell">
      <header className="buildly-topbar">
        <Link className="buildly-brand" to="/dashboard" aria-label="Buildly dashboard">
          <BuildlyMark className="buildly-brand-mark" />
          <span className="buildly-brand-copy">
            <strong>Buildly</strong>
            <small>BY RBX ROYALE</small>
          </span>
        </Link>
        <div className="buildly-topbar-tools">
          <span className="buildly-user" data-testid="shell-user">
            Signed in as {me.display_name}
          </span>
          <button type="button" onClick={signOut} className="buildly-signout">
            Sign out
          </button>
          <button
            type="button"
            className="buildly-menu-toggle"
            aria-label={menuOpen ? "Close navigation menu" : "Open navigation menu"}
            aria-expanded={menuOpen}
            aria-controls="buildly-primary-nav"
            onClick={() => setMenuOpen((open) => !open)}
          >
            <span />
            <span />
            <span />
          </button>
        </div>
      </header>

      <div className="buildly-frame">
        <aside className={`buildly-sidebar${menuOpen ? " is-open" : ""}`}>
          <nav
            id="buildly-primary-nav"
            className="buildly-nav"
            data-testid="app-nav"
            aria-label="Dashboard sections"
          >
            <p className="buildly-nav-label">Workspace</p>
            {sections.map((section) => (
              <NavLink
                key={section.to}
                to={section.to}
                end={section.to === "/dashboard"}
                onClick={() => setMenuOpen(false)}
                className={({ isActive }) => `buildly-nav-link${isActive ? " is-active" : ""}`}
              >
                <NavIcon name={section.icon} />
                <span>{section.label}</span>
              </NavLink>
            ))}
            {location.pathname.startsWith("/admin") ? (
              <div className="buildly-admin-links" aria-label="Admin tools">
                <NavLink
                  to="/admin/metrics"
                  className={({ isActive }) =>
                    `buildly-nav-link buildly-nav-child${isActive ? " is-active" : ""}`
                  }
                  onClick={() => setMenuOpen(false)}
                >
                  Metrics
                </NavLink>
                <NavLink
                  to="/admin/transfer"
                  className={({ isActive }) =>
                    `buildly-nav-link buildly-nav-child${isActive ? " is-active" : ""}`
                  }
                  onClick={() => setMenuOpen(false)}
                >
                  Transfer a license slot
                </NavLink>
                <NavLink
                  to="/admin/recovery"
                  className={({ isActive }) =>
                    `buildly-nav-link buildly-nav-child${isActive ? " is-active" : ""}`
                  }
                  onClick={() => setMenuOpen(false)}
                >
                  Recover an account
                </NavLink>
              </div>
            ) : null}
          </nav>
          <div className="buildly-sidebar-footer">
            <div className="buildly-account">
              <span className="buildly-avatar" aria-hidden="true">
                {me.display_name.slice(0, 1).toUpperCase()}
              </span>
              <span className="buildly-account-name">Personal workspace</span>
            </div>
            <nav className="buildly-legal" aria-label="Legal">
              <Link to="/privacy">Privacy Policy</Link>
              <Link to="/terms">Terms of Service</Link>
            </nav>
          </div>
        </aside>

        <main className="buildly-main">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
