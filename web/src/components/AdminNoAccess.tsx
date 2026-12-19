import { Link } from "react-router";
import { adminNoAccess } from "../adminAccess";

// AdminNoAccess is the dedicated no-access state for the privileged admin
// forms. The server is the only admin gate: a 403 preview means the session
// user is not an administrator, so there is nothing to retry — the panel
// names the cause and routes back to the operator's own workspace.
export default function AdminNoAccess({ testId }: { testId: string }) {
  return (
    <div className="panel console-panel p-6">
      <p role="alert" data-testid={testId} className="m-0 text-sm font-semibold text-red">
        {adminNoAccess}
      </p>
      <p className="mb-5 mt-2 text-sm text-text-secondary">
        This preview is limited to administrators. Continue in your own
        workspace, or ask an administrator to run this action.
      </p>
      <Link
        to="/dashboard"
        className="inline-flex min-h-10 items-center rounded-md bg-navy px-4 text-sm font-semibold text-white no-underline hover:bg-navy-light"
      >
        Back to dashboard
      </Link>
    </div>
  );
}
