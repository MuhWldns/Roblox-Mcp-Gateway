import { useCallback, useEffect, useRef, useState } from "react";
import { Link, Navigate, useSearchParams } from "react-router";
import {
  type EnrollmentClaim,
  type MeResponse,
  ApiError,
  UnauthorizedError,
  approveEnrollment,
  getDevices,
  getEnrollmentClaim,
  getMe,
} from "../api/client";

const pollIntervalMs = 1500;
const pollLimit = 60;
// EnrollPage handles the device enrollment flow: Bridge generates a code,
// the user reviews the requesting device and explicitly approves it.
export default function EnrollPage() {
  const [searchParams] = useSearchParams();
  const urlCode = searchParams.get("code") ?? "";
  const [code, setCode] = useState(urlCode);
  const [claim, setClaim] = useState<EnrollmentClaim | null>(null);
  const [approved, setApproved] = useState(false);
  const [me, setMe] = useState<MeResponse | null>(null);
  const [denied, setDenied] = useState(false);
  const [licenseRequired, setLicenseRequired] = useState(false);
  const [expired, setExpired] = useState(false);
  const [connected, setConnected] = useState(false);
  const [timedOut, setTimedOut] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const pollTimer = useRef<number | null>(null);
  const loadClaim = useCallback(async (value: string) => {
    setBusy(true);
    setError(null);
    try {
      const pending = await getEnrollmentClaim(value);
      setClaim(pending);
    } catch (err) {
      if (err instanceof ApiError && err.status === 410) {
        setError("This pairing code has expired. Please start pairing again in Buildly Companion.");
      } else {
        setError("We couldn’t load this pairing code. Check the code in Buildly Companion and try again.");
      }
    } finally {
      setBusy(false);
    }
  }, []);

  const approve = useCallback(async () => {
    setBusy(true);
    setError(null);
    try {
      await approveEnrollment(code);
      setApproved(true);
    } catch (err) {
      if (err instanceof ApiError && err.status === 410) {
        setError("This pairing code has expired. Please start pairing again in Buildly Companion.");
      } else {
        setError("We couldn’t approve this computer. Check your connection and try again.");
      }
    } finally {
      setBusy(false);
    }
  }, [code]);

  useEffect(() => {
    if (urlCode !== "") {
      void loadClaim(urlCode);
    }
  }, [urlCode, loadClaim]);

  useEffect(() => {
    let cancelled = false;
    getMe()
      .then((profile) => {
        if (!cancelled) setMe(profile);
      })
      .catch((failure: unknown) => {
        if (failure instanceof UnauthorizedError && !cancelled) {
          setDenied(true);
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  // Approval and first binding are distinct server events. Poll claim status as
  // primary signal until Bridge finishes exchange. Avoid fetching /me during pending
  // status; fetch /me only when claim consumption or status change signals exchange completion.
  useEffect(() => {
    if (!approved || licenseRequired || expired || connected || timedOut) return;

    let cancelled = false;
    let attempts = 0;
    const pollCode = code.trim();

    const tick = async () => {
      if (cancelled) return;
      attempts += 1;

      try {
        if (pollCode === "") {
          const meResult = await getMe().catch((err) => {
            if (err instanceof UnauthorizedError && !cancelled) {
              setDenied(true);
            }
            return null;
          });
          if (cancelled) return;
          if (meResult) {
            setMe(meResult);
            if (meResult) return;
          }
        } else {
          let claimResult: EnrollmentClaim | null = null;
          let claimConsumed = false;

          try {
            claimResult = await getEnrollmentClaim(pollCode);
          } catch (claimErr) {
            if (cancelled) return;
            if (claimErr instanceof UnauthorizedError) {
              setDenied(true);
              if (pollTimer.current !== null) {
                window.clearTimeout(pollTimer.current);
                pollTimer.current = null;
              }
              return;
            }
            if (claimErr instanceof ApiError) {
              if (claimErr.status === 410) {
                setExpired(true);
                if (pollTimer.current !== null) {
                  window.clearTimeout(pollTimer.current);
                  pollTimer.current = null;
                }
                return;
              }
              if (claimErr.status === 404) {
                // 404: claim consumed upon successful bridge exchange.
                claimConsumed = true;
              }
            }
            // Other errors (e.g. network/500) are transient.
          }

          if (cancelled) return;

          if (claimResult && claimResult.status === "license_required") {
            setLicenseRequired(true);
            if (pollTimer.current !== null) {
              window.clearTimeout(pollTimer.current);
              pollTimer.current = null;
            }
            return;
          }

          const isPendingOrApproved =
            claimResult !== null && (claimResult.status === "pending" || claimResult.status === "approved");

          if (claimConsumed || (claimResult !== null && !isPendingOrApproved)) {
            try {
              const meResult = await getMe();
              if (cancelled) return;
              if (meResult) {
                setMe(meResult);
              }
            } catch (meErr) {
              if (cancelled) return;
              if (meErr instanceof UnauthorizedError) {
                setDenied(true);
                if (pollTimer.current !== null) {
                  window.clearTimeout(pollTimer.current);
                  pollTimer.current = null;
                }
                return;
              }
              // Transient me fetch failure
            }
            if (claimConsumed) {
              try {
                const devices = await getDevices();
                if (cancelled) return;
                if (devices.devices.some((device) => device.id === claim?.device_id && device.status === "active")) {
                  setConnected(true);
                  return;
                }
              } catch {
                // Inventory can lag exchange; keep polling until the bounded timeout.
              }
            }
          }
        }
      } catch {
        // Transient reads do not invalidate an approval already accepted.
      }

      if (cancelled) return;

      if (attempts >= pollLimit) {
        setTimedOut(true);
        if (pollTimer.current !== null) {
          window.clearTimeout(pollTimer.current);
          pollTimer.current = null;
        }
        return;
      }

      pollTimer.current = window.setTimeout(() => {
        void tick();
      }, pollIntervalMs);
    };

    pollTimer.current = window.setTimeout(() => {
      void tick();
    }, pollIntervalMs);

    return () => {
      cancelled = true;
      if (pollTimer.current !== null) {
        window.clearTimeout(pollTimer.current);
        pollTimer.current = null;
      }
    };
  }, [approved, licenseRequired, expired, connected, timedOut, code, claim]);

  if (denied) {
    return (
      <Navigate
        to={`/login?${new URLSearchParams({ next: `/enroll?${new URLSearchParams({ code })}` })}`}
        replace
      />
    );
  }
  if (me === null) {
    return (
      <p role="status" className="text-buildly-muted italic">
        Loading account…
      </p>
    );
  }

  return (
    <section data-testid="page-enroll" aria-labelledby="enroll-title" className="companion-pair">
      <h1 id="enroll-title" className="text-xl font-semibold text-navy mb-1">
        Connect this computer?
      </h1>
      <p className="text-text-secondary mb-2">Signed in as {me.display_name}</p>
      <p className="text-text-secondary mb-6">
        Check that the computer below is yours. Only approve it if you started this setup. Approve only a
        computer you recognize and started pairing.
      </p>
      <Link to="/setup" className="inline-flex min-h-11 items-center mb-4 underline">
        Back to setup
      </Link>

      {!approved ? (
        <>
          <form
            className="bg-white border border-border rounded-lg p-6 mb-5"
            onSubmit={(event) => {
              event.preventDefault();
              void loadClaim(code.trim());
            }}
          >
            <label htmlFor="enrollment-code" className="block text-sm font-semibold text-navy mb-1">
              Pairing code
            </label>
            <div className="flex flex-col sm:flex-row gap-3">
              <input
                id="enrollment-code"
                name="code"
                value={code}
                onChange={(event) => setCode(event.target.value)}
                placeholder="rkuc_…"
                autoComplete="off"
                className="min-w-0 flex-1 text-base text-navy bg-white border border-border rounded-md px-3 py-2 focus:outline-none focus:border-buildly-ink"
              />
              <button
                type="submit"
                disabled={busy || code.trim().length === 0}
                className="px-4 py-2 text-sm font-medium companion-action disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                Show computer
              </button>
            </div>
          </form>

          {error ? (
            <p
              role="alert"
              className="bg-error-bg text-red border border-red rounded-md px-4 py-3 text-sm font-medium mb-4"
            >
              {error}
            </p>
          ) : null}

          {claim !== null ? (
            <section
              aria-label="Computer requesting connection"
              className="bg-white border border-border rounded-lg p-6"
            >
              <h3 className="text-base font-semibold text-navy mb-4">Review this computer</h3>
              <dl className="grid grid-cols-[minmax(0,8rem)_minmax(0,1fr)] gap-x-4 gap-y-3 text-sm mb-5">
                <dt className="text-buildly-muted">Computer name</dt>
                <dd data-testid="device-hostname" className="text-navy font-semibold break-words">
                  {claim.hostname}
                </dd>
                <dt className="text-buildly-muted">Platform</dt>
                <dd data-testid="device-platform" className="text-navy break-words">
                  {claim.platform}
                </dd>
                <dt className="text-buildly-muted">Companion version</dt>
                <dd data-testid="device-bridge-version" className="text-navy break-words">
                  {claim.bridge_version}
                </dd>
                <dt className="text-buildly-muted">Request expires</dt>
                <dd data-testid="device-started-at" className="text-navy break-words">
                  {claim.expires_at.slice(0, 19).replace("T", " ")} UTC
                </dd>
              </dl>
              <button
                type="button"
                onClick={() => void approve()}
                disabled={busy}
                className="px-4 py-2 text-sm font-medium companion-action disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                Approve computer
              </button>
            </section>
          ) : null}
        </>
      ) : connected ? (
        <section data-testid="pairing-complete-status" aria-label="Computer connected" className="bg-white border border-border rounded-lg p-6">
          <h3 className="text-base font-semibold text-navy mb-2">Computer connected</h3>
          <p className="text-text-secondary mb-4">Buildly Companion finished connecting this computer.</p>
          <Link to="/setup" className="inline-flex min-h-11 items-center underline">Continue setup</Link>
        </section>
      ) : licenseRequired ? (
        <section
          data-testid="license-required-status"
          aria-label="License required"
          className="bg-white border border-border rounded-lg p-6"
        >
          <p role="alert" className="text-navy font-semibold mb-4">
            You don’t have a license. Please contact support to get a license.
          </p>
          <Link to="/setup" className="inline-flex min-h-11 items-center underline">
            Back to setup
          </Link>
        </section>
      ) : expired ? (
        <section
          data-testid="pairing-expired-status"
          aria-label="Pairing expired"
          className="bg-white border border-border rounded-lg p-6"
        >
          <p role="alert" className="text-navy font-semibold mb-4">
            This pairing code has expired. Please start pairing again in Buildly Companion.
          </p>
          <Link to="/setup" className="inline-flex min-h-11 items-center underline">
            Back to setup
          </Link>
        </section>
      ) : timedOut ? (
        <section data-testid="pairing-timeout-status" aria-label="Connection still pending" className="bg-white border border-border rounded-lg p-6">
          <p role="status" className="text-text-secondary mb-4">Buildly Companion hasn’t finished connecting yet. Check that it is still running, then start pairing again if needed.</p>
          <Link to="/setup" className="inline-flex min-h-11 items-center underline">Back to setup</Link>
        </section>
      ) : (
        <section
          data-testid="approval-status"
          aria-label="Computer connection approval result"
          className="bg-white border border-border rounded-lg p-6"
        >
          <h3 className="text-base font-semibold text-navy mb-2">Computer approved</h3>
          <p className="text-text-secondary mb-4">
            Keep Buildly Companion running on your computer to finish connecting.
          </p>
          <p role="status" className="text-buildly-muted italic">
            Waiting for your computer to finish connecting…
          </p>
          <Link
            to="/setup"
            className="inline-flex mt-5 min-h-11 items-center companion-action px-5 font-semibold"
          >
            Continue setup
          </Link>
        </section>
      )}
    </section>
  );
}
