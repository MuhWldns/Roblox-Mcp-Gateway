import { ApiError, UnauthorizedError } from "./api/client";

// Canonical UI reading of the single server-side admin gate: every
// administration preview and mutation answers 401 when the browser session is
// missing and 403 when the session user is not in ADMIN_USER_IDS. Pages must
// not invent their own role checks; they only render what the server decides.
export const adminAccessRequired = "Administrator access required.";
export const adminNoAccess = "You do not have administrator access.";

export type AdminLoadState = "denied" | "forbidden" | "notfound" | "failed";

export function adminLoadState(error: unknown): AdminLoadState {
  if (error instanceof UnauthorizedError) return "denied";
  if (error instanceof ApiError && error.status === 403) return "forbidden";
  if (error instanceof ApiError && error.status === 404) return "notfound";
  return "failed";
}
