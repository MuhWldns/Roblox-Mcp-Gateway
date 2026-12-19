import { useEffect, useState } from "react";
import { Link, Navigate } from "react-router";
import { getAdminUsers, type AdminUser } from "../api/client";
import { adminLoadState } from "../adminAccess";
import AdminNoAccess from "../components/AdminNoAccess";

// Admin is the privileged-tools index. The tools themselves gate on the
// server: every preview and mutation answers 403 for non-administrators, so
// the links stay visible and each screen renders an explicit no-access state.
export default function Admin() {
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [next, setNext] = useState("");
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState("");
  const [denied, setDenied] = useState(false);
  const [forbidden, setForbidden] = useState(false);
  async function load(after = "") {
    setBusy(true); setError("");
    try {
      const page = await getAdminUsers(after);
      setUsers(previous => after ? [...previous, ...page.users] : page.users);
      setNext(page.next);
      setForbidden(false);
    } catch (err) {
      const state = adminLoadState(err);
      if (state === "denied") setDenied(true);
      else if (state === "forbidden") { setForbidden(true); setError(""); }
      else setError("Could not load users. Try again.");
    } finally { setBusy(false); }
  }
  useEffect(() => { void load(); }, []);
  if (denied) return <Navigate to="/login" replace />;
  if (forbidden) return (
    <section data-testid="page-admin" aria-labelledby="admin-title" className="animate-[pageEnter_200ms_ease]">
      <h2 id="admin-title" className="m-0 mb-1 text-[1.65rem] font-bold leading-tight tracking-[-0.02em] text-navy">Admin</h2>
      <div className="mt-4 max-w-2xl">
        <AdminNoAccess testId="page-admin-forbidden" />
      </div>
    </section>
  );
  return (
    <section data-testid="page-admin" aria-labelledby="admin-title" className="animate-[pageEnter_200ms_ease]">
      <div className="border-b border-border pb-5 mb-6">
        <div className="min-w-0 max-w-[70ch]">
          <h2 id="admin-title" className="m-0 mb-1 text-[1.65rem] font-bold leading-tight tracking-[-0.02em] text-navy">Admin</h2>
          <p className="m-0 text-sm text-text-secondary">
            Select a user, review the action, and confirm. Audit details and state
            checks are handled automatically—no support-case paperwork required.
          </p>
        </div>
      </div>
      <div className="grid grid-cols-1 lg:grid-cols-[minmax(0,7fr)_minmax(0,5fr)] gap-4 items-start">
        <section aria-labelledby="admin-users-title" className="panel console-panel overflow-hidden">
          <div className="flex items-center justify-between gap-4 border-b border-border px-5 pt-4 pb-3">
            <h3 id="admin-users-title" className="m-0 text-base font-semibold text-navy">Users</h3>
            <span className="font-mono text-xs tabular-nums text-text-muted" aria-label={`${users.length} users listed`}>
              {users.length} listed
            </span>
          </div>
          {error && <div role="alert" className="mx-5 mt-4 flex items-center justify-between gap-4 rounded-md border border-red bg-error-bg px-4 py-3 text-sm font-medium text-red"><span>{error}</span><button type="button" onClick={() => void load(next)} className="underline">Retry</button></div>}
          {!busy && !error && users.length === 0 && <p className="px-5 py-6 text-sm text-text-secondary">No registered users yet.</p>}
          {users.length > 0 && (
            <ul className="list-none p-0 m-0 divide-y divide-border">
              {users.map(user => <li key={user.id} className="px-5 py-4 flex flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-4">
                  <div className="min-w-0">
                    <strong className="block truncate text-sm text-navy">{user.display_name || "Unnamed account"}</strong>
                    <p className="text-xs text-text-muted break-all m-0 mt-0.5">Roblox ID: {user.subject || "Unavailable"} · {user.id}</p>
                  </div>
                  <div className="flex flex-wrap gap-x-4 gap-y-2 text-[13px] font-semibold">
                    <Link to={`/admin/extension?user_id=${encodeURIComponent(user.id)}`} className="text-navy hover:text-red">Extend trial</Link>
                    <Link to={`/admin/transfer?user_id=${encodeURIComponent(user.id)}`} className="text-navy hover:text-red">Transfer slot</Link>
                    <Link to={`/admin/recovery?user_id=${encodeURIComponent(user.id)}`} className="text-red hover:underline">Revoke access</Link>
                  </div>
                </div>
              </li>)}
            </ul>
          )}
          <div className="px-5 py-4 border-t border-border">
            {busy && <p role="status" className="m-0 text-sm italic text-text-muted">Loading users…</p>}
            {!busy && next && <button type="button" onClick={() => void load(next)} className="inline-flex min-h-10 items-center rounded-md border border-border bg-white px-4 text-sm font-semibold text-navy hover:bg-surface-alt">Load more users</button>}
          </div>
        </section>
        <section aria-labelledby="admin-operations-title" className="panel console-panel p-5">
          <h3 id="admin-operations-title" className="m-0 mb-1 text-base font-semibold text-navy">Operations</h3>
          <p className="m-0 mb-4 text-[13px] text-text-secondary">User actions above prefill the account. Live gateway load opens below in its own Operations context.</p>
          <Link to="/admin/metrics" className="inline-flex min-h-10 items-center rounded-md bg-navy px-4 text-sm font-semibold text-white no-underline hover:bg-navy-light">Open live metrics</Link>
        </section>
      </div>
    </section>
  );
}
