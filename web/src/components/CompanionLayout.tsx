import { Link } from "react-router";
import type { ReactNode } from "react";
import BuildlyMark from "./BuildlyMark";
import "./CompanionLayout.css";

export default function CompanionLayout({ children }: { children: ReactNode }) {
  return (
    <div className="companion-page">
      <header>
        <div>
          <Link to="/" className="companion-brand">
            <BuildlyMark className="size-9" />
            <span>
              Buildly<small>BY RBX ROYALE</small>
            </span>
          </Link>
          <nav aria-label="Workspace">
            <Link to="/dashboard">Dashboard</Link>
            <Link to="/setup">Setup</Link>
          </nav>
        </div>
      </header>
      <main>{children}</main>
      <footer>
        <div>
          <span>Buildly by RBX Royale</span>
          <nav aria-label="Legal">
            <Link to="/privacy">Privacy Policy</Link>
            <Link to="/terms">Terms of Service</Link>
          </nav>
        </div>
      </footer>
    </div>
  );
}
