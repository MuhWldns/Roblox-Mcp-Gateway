import { useEffect, useState } from "react";
import { Link, NavLink, Outlet, useLoaderData, useLocation, useNavigate } from "react-router";
import { type MeResponse, logout } from "../api/client";

const sections = [
  { to: "/dashboard", label: "Dashboard" },
  { to: "/setup", label: "Setup" },
  { to: "/download", label: "Download" },
  { to: "/devices", label: "Devices" },
  { to: "/studios", label: "Studios" },
  { to: "/connectors", label: "Connectors" },
  { to: "/license", label: "License" },
  { to: "/diagnostics", label: "Diagnostics" },
  { to: "/admin", label: "Admin" },
] as const;

const groups = [
  { title: "Workspace", items: ["/dashboard", "/devices", "/studios", "/connectors"] },
  { title: "Account", items: ["/setup", "/download", "/license", "/diagnostics"] },
  { title: "System", items: ["/admin"] },
] as const;

function linkClass({ isActive }: { isActive: boolean }) {
  return `group flex items-center gap-3 rounded-md px-3 min-h-[40px] py-2 text-sm transition-colors mb-0.5 no-underline ${
    isActive
      ? "bg-white/10 font-semibold text-white shadow-[inset_2px_0_0_var(--color-red)]"
      : "font-medium text-white/65 hover:bg-white/5 hover:text-white"
  }`;
}

export default function AppShell() {
  const me = useLoaderData() as MeResponse;
  const navigate = useNavigate();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);

  // Close the mobile menu on every successful route change so the panel
  // never traps the visitor on a stale selection.
  useEffect(() => {
    setMenuOpen(false);
  }, [location.pathname]);
  async function signOut() {
    try {
      await logout();
    } finally {
      navigate("/login");
    }
  }

  const current =
    sections.find((section) => location.pathname === section.to || location.pathname.startsWith(`${section.to}/`))?.label ??
    "Console";

  const renderGroups = (minHeight: string) => (
    <>
      {groups.map((group) => (
        <div key={group.title} className="mb-4 last:mb-0">
          <p className="mb-1.5 px-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-white/40">
            {group.title}
          </p>
          <ul className="list-none p-0 m-0">
            {sections
              .filter((section) => (group.items as readonly string[]).includes(section.to))
              .map((section) => (
                <li key={section.to}>
                  <NavLink to={section.to} className={linkClass} style={{ minHeight }}>
                    {section.label}
                  </NavLink>
                </li>
              ))}
          </ul>
        </div>
      ))}
    </>
  );

  return (
    <div className="min-h-screen bg-surface text-navy md:pl-[264px]">
      <a href="#main-content" className="skip-link">Skip to content</a>
      {/* Console rail */}
      <aside className="bg-console text-white flex flex-col fixed top-0 left-0 bottom-0 w-[264px] overflow-y-auto z-10 border-r border-white/10 max-md:static max-md:w-full max-md:border-r-0 max-md:border-b max-md:border-white/10 max-md:overflow-visible">
        <div className="px-5 pt-6 pb-5 border-b border-white/10 mb-4 max-md:hidden">
          <div className="flex items-center gap-2.5">
            <div aria-hidden="true" className="w-8 h-8 rounded-[9px] bg-red flex items-center justify-center font-bold text-white text-[15px] shrink-0">
              B
            </div>
            <div className="min-w-0">
              <h1 className="text-[17px] font-bold text-white tracking-tight leading-none m-0">Buildly</h1>
              <span className="block text-[10px] font-semibold text-white/50 uppercase tracking-[0.14em] mt-1">By RBX Royale</span>
            </div>
          </div>
          <p className="m-0 mt-4 flex items-center gap-2 text-xs text-white/55">
            <span aria-hidden="true" className="inline-block h-1.5 w-1.5 rounded-full bg-success" />
            Creator control room
          </p>
        </div>
        {/* Desktop navigation: grouped console rail. */}
        <nav className="flex-1 px-3 max-md:hidden" data-testid="app-nav" aria-label="Dashboard sections">
          {renderGroups("40px")}
        </nav>
        <div className="px-5 pt-4 pb-5 border-t border-white/10 shrink-0 max-md:hidden">
          <p className="m-0 mb-2 truncate text-xs text-white/55" aria-label={`Signed in as ${me.display_name}`}>
            {me.display_name}
          </p>
          <nav aria-label="Legal" className="flex flex-col gap-1 text-[12px]">
            <a href="https://discord.gg/B6mgc4JF4" target="_blank" rel="noreferrer" className="text-[#8ea1e1] hover:text-white font-medium hover:underline hover:underline-offset-4 whitespace-nowrap inline-flex items-center min-h-[28px]">
              Discord Community &amp; Support →
            </a>
            <div className="flex gap-4">
              <Link to="/privacy" className="text-white/50 hover:text-white hover:underline hover:underline-offset-4 whitespace-nowrap inline-flex items-center min-h-[28px]">Privacy Policy</Link>
              <Link to="/terms" className="text-white/50 hover:text-white hover:underline hover:underline-offset-4 whitespace-nowrap inline-flex items-center min-h-[28px]">Terms of Service</Link>
            </div>
          </nav>
        </div>
        {/* Mobile navigation: compact menu bar with an inline expanding panel. */}
        <div className="hidden max-md:block">
          <div className="flex items-center justify-between gap-3 px-4 py-2">
            <div className="flex items-center gap-2 min-w-0">
              <div aria-hidden="true" className="w-7 h-7 rounded-lg bg-red flex items-center justify-center font-bold text-white text-sm shrink-0">
                B
              </div>
              <span className="text-sm font-bold text-white tracking-tight truncate">Buildly</span>
            </div>
            <button
              type="button"
              aria-expanded={menuOpen}
              aria-controls="mobile-app-nav"
              onClick={() => setMenuOpen((open) => !open)}
              className="inline-flex items-center justify-center gap-2 min-h-[40px] min-w-[40px] px-3 rounded-md border border-white/20 text-sm font-semibold text-white hover:bg-white/10 transition-colors"
            >
              <span aria-hidden="true">{menuOpen ? "✕" : "☰"}</span>
              Menu
            </button>
          </div>
          {menuOpen ? (
            <div id="mobile-app-nav" className="border-t border-white/10 px-2 py-3">
              <nav data-testid="app-nav-mobile" aria-label="Dashboard sections">
                {renderGroups("44px")}
              </nav>
              <nav aria-label="Legal" className="flex flex-col gap-1 px-3 pt-2 text-[12px]">
                <a href="https://discord.gg/B6mgc4JF4" target="_blank" rel="noreferrer" className="text-[#8ea1e1] hover:text-white font-medium hover:underline hover:underline-offset-4 whitespace-nowrap inline-flex items-center min-h-[36px]">
                  Discord Community &amp; Support →
                </a>
                <div className="flex gap-4">
                  <Link to="/privacy" className="text-white/50 hover:text-white hover:underline hover:underline-offset-4 whitespace-nowrap inline-flex items-center min-h-[36px]">Privacy Policy</Link>
                  <Link to="/terms" className="text-white/50 hover:text-white hover:underline hover:underline-offset-4 whitespace-nowrap inline-flex items-center min-h-[36px]">Terms of Service</Link>
                </div>
              </nav>
            </div>
          ) : null}
        </div>
      </aside>
      {/* Operational header */}
      <header className="bg-white/95 border-b border-border flex items-center justify-between px-8 max-md:px-4 gap-3 sticky top-0 z-10 min-h-[60px] backdrop-blur-none">
        <p className="m-0 min-w-0 truncate text-[13px] text-text-secondary" aria-live="off">
          <span className="font-semibold text-navy">{current}</span>
          <span aria-hidden="true" className="mx-2 text-border">/</span>
          <span className="truncate">Buildly console</span>
        </p>
        <div className="flex items-center gap-3 shrink-0">
          <span className="text-[13px] text-text-secondary truncate max-w-[50vw]" data-testid="shell-user">
            Signed in as {me.display_name}
          </span>
          <button
            type="button"
            onClick={signOut}
            className="text-[13px] font-semibold px-4 min-h-[36px] inline-flex items-center border border-border rounded-md text-navy bg-white hover:bg-surface-alt hover:border-text-muted transition-colors cursor-pointer shrink-0"
          >
            Sign out
          </button>
        </div>
      </header>

      {/* Content */}
      <main id="main-content" tabIndex={-1} className="py-8 px-8 max-w-[1200px] w-full max-md:px-4 max-md:py-6 outline-none">
        <Outlet />
      </main>
    </div>
  );
}
