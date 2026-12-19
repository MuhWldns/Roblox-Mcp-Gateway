import { useEffect, useState } from "react";
import { Link, Navigate } from "react-router";
import {
  getDownloadMetadata,
  getMeSnapshot,
  type DownloadMetadata,
  type MeSnapshot,
  UnauthorizedError,
} from "../api/client";

// DownloadHero is the public download page that displays the current
// Bridge release version, download link, and setup instructions.
export default function DownloadHero() {
  const [metadata, setMetadata] = useState<DownloadMetadata | null>(null);
  const [snapshot, setSnapshot] = useState<MeSnapshot | null>(null);
  const [denied, setDenied] = useState(false);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    getMeSnapshot()
      .then(async (current) => {
        const release = await getDownloadMetadata();
        if (!cancelled) {
          setSnapshot(current);
          setMetadata(release);
        }
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        if (error instanceof UnauthorizedError) {
          setDenied(true);
        } else {
          setFailed(true);
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  if (denied) {
    return <Navigate to="/login?next=%2Fdownload" replace />;
  }
  if (failed)
    return <p role="alert">Release metadata unavailable right now. Please reload the page to try again.</p>;
  if (!snapshot || !metadata) return <p role="status">Loading release info…</p>;
  return (
    <section aria-labelledby="download-hero-title" className="companion-release">
      <div className="companion-intro">
        <div>
          <h1 id="download-hero-title">Download Buildly Companion</h1>
          <p>Run Companion on your computer to connect ChatGPT or Claude to your Studio project.</p>
          <p className="companion-account">Signed in as {snapshot.me.display_name}</p>
        </div>
        <div className="companion-file">
          <svg width="56" height="48" viewBox="0 0 56 48" aria-hidden="true">
            <path fill="#78bada" d="m2 15 24-13 25 13-25 14Z" />
            <path fill="#37658e" d="m2 15 24 14v17L2 32Z" />
            <path fill="#579acc" d="M26 29 51 15v17L26 46Z" />
            <path fill="#ffc34f" d="m15 8 9-5 25 14-9 5v9l-5 3V20Z" />
          </svg>
          <div className="companion-binary">
            <strong>{metadata.filename}</strong>
            <p>
              Windows x64 · v<span data-testid="bridge-version">{metadata.version}</span> ·{" "}
              {(metadata.size_bytes / 1048576).toFixed(1)} MB
            </p>
          </div>
          <a className="companion-action" data-testid="download-link" href="/api/v1/bridge/download">
            <svg
              width="19"
              height="19"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth="2"
              aria-hidden="true"
            >
              <path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4" />
            </svg>
            Download for Windows (.exe)
          </a>
          <div className="companion-integrity">
            SHA-256 <code data-testid="bridge-checksum">{metadata.sha256}</code>
          </div>
          <p>No admin rights required. Runs per user and only makes outbound connections.</p>
          <Link to="/setup">Already running Companion? Continue setup</Link>
        </div>
      </div>
      <section aria-labelledby="companion-guide" className="companion-guide">
        <div>
          <h2 id="companion-guide">Set up Buildly for your project</h2>
          <p>Connect your computer, open Studio, then connect your AI assistant.</p>
          <a href="#chatgpt-setup-title">Jump to the ChatGPT walkthrough</a>
        </div>
        <ol>
          <li>
            <h3>Run Companion</h3>
            <p>
              Open the downloaded file on your Windows PC. Follow the setup prompts and keep Companion
              running. If it cannot find the Studio MCP launcher, it will ask for the path to mcp.bat.
            </p>
          </li>
          <li>
            <h3>Approve your computer</h3>
            <p>
              In the browser window that opens, sign in to Buildly if prompted. Check the computer name and
              approve it only if you started the setup.
            </p>
          </li>
          <li>
            <h3>Open your project</h3>
            <p>
              Open your project in Studio on the same computer. Keep Companion running and check the Studios
              page to see whether your project is detected.
            </p>
          </li>
          <li>
            <h3>Connect your AI assistant</h3>
            <p>
              Follow the ChatGPT walkthrough below to add Buildly, approve access, and use it in a new chat.
            </p>
          </li>
        </ol>
      </section>
      <section aria-labelledby="chatgpt-setup-title">
        <h2 id="chatgpt-setup-title">Connect Buildly to ChatGPT</h2>
        <p>
          Use ChatGPT in your browser. Custom MCP connections appear as apps or connectors, not the old
          ChatGPT plugins. Menu names and availability can vary by plan and workspace.
        </p>
        <ol>
          <li>
            <h3>Turn on Developer mode</h3>
            Open ChatGPT, click your profile, then open <strong>
              Settings → Apps → Advanced settings
            </strong>{" "}
            and enable <strong>Developer mode</strong>. If your interface says <strong>Connectors</strong>{" "}
            instead of Apps, look there. If the option is missing, check whether your plan supports it or ask
            your workspace administrator to enable access.
          </li>
          <li>
            <h3>Create a Buildly app</h3>
            Return to <strong>Settings → Apps</strong> and choose <strong>Create</strong> to add a custom app
            or connector. Enter <strong>Buildly</strong> as the name and paste this into the{" "}
            <strong>MCP server URL</strong> field:
            <code>{`${window.location.origin}/mcp`}</code>
            <p>
              Keep <strong>/mcp</strong> at the end. Do not use the download page URL or a localhost address.
              Choose <strong>OAuth</strong> if authentication is requested.
            </p>
          </li>
          <li>
            <h3>Connect and approve access</h3>
            Submit the form and choose <strong>Connect</strong> if prompted. On the Buildly authorization
            page, sign in with the same account you used to approve this computer. Review the requested
            permissions, approve access, and return to ChatGPT to finish connecting.
          </li>
          <li>
            <h3>Select Buildly in a new chat</h3>
            Start a new chat, open the <strong>+</strong> or tools menu beside the message box, and select{" "}
            <strong>Buildly</strong> from your apps. Keep Companion running and your Studio project open. Try:{" "}
            <q>
              Use Buildly to inspect my open Studio project and describe its structure without changing
              anything.
            </q>{" "}
            Review any tool approval prompts before continuing.
          </li>
        </ol>
        <p>
          Connected but Studio is unavailable? Check that your computer is online on the Devices page and your
          project appears on the Studios page. If several projects are open, select the intended target on the
          Connectors page, then try again.
        </p>
      </section>
    </section>
  );
}
