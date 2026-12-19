import { useEffect, useState } from "react";
import { Link } from "react-router";
import { getMe } from "../api/client";
import BuildlyMark from "../components/BuildlyMark";
import Metadata from "../components/Metadata";
import styles from "./Home.module.css";

const steps = [
  { title: "Sign in to Buildly", body: "Use your account to manage your PC and AI connections." },
  {
    title: "Connect your PC",
    body: "Download and run Buildly Companion on your Windows PC, then approve the pairing code.",
  },
  { title: "Open your Studio project", body: "Keep Roblox Studio open on the project you want to work on." },
  {
    title: "Bring in your assistant",
    body: "Connect ChatGPT or Claude, then ask it to explore your project.",
  },
];

function IslandDiagram() {
  const [active, setActive] = useState("companion");
  const choose = (key: string) => setActive(key);
  return (
    <div className={styles.diagram} aria-label="Connection assembly diagram">
      <svg className={styles.island} viewBox="200 100 720 350" aria-labelledby="island-title island-desc">
        <title id="island-title">
          A world assembled from your AI assistant, Buildly Companion, and Roblox Studio
        </title>
        <desc id="island-desc">
          A floating green block island with a cottage, three trees, an amber block, and a blue block. Dotted
          paths connect it to the assistant, Companion, and Studio.
        </desc>
        <defs>
          <linearGradient id="isleTop" x2="0.15" y2="1">
            <stop stopColor="#9bd38a" />
            <stop offset="1" stopColor="#65b878" />
          </linearGradient>
          <linearGradient id="skyField" x2="0" y2="1">
            <stop stopColor="#e6f4ff" />
            <stop offset="1" stopColor="#f8fcff" />
          </linearGradient>
          <filter id="isleShadow" x="-.2" y="-.3" width="1.4" height="1.8">
            <feGaussianBlur stdDeviation="13" />
          </filter>
        </defs>
        <rect x="200" y="100" width="720" height="350" rx="22" fill="url(#skyField)" />
        <ellipse cx="563" cy="396" rx="270" ry="25" fill="#89aeca" opacity=".25" filter="url(#isleShadow)" />
        <g className={`${styles.route} ${active === "assistant" ? styles.routeActive : ""}`}>
          <path d="M220 178h115l105 78" />
          <path d="M220 178h115l105 78" className={styles.dash} />
        </g>
        <g className={`${styles.route} ${active === "companion" ? styles.routeActive : ""}`}>
          <path d="M561 110v97" />
          <path d="M561 110v97" className={styles.dash} />
        </g>
        <g className={`${styles.route} ${active === "studio" ? styles.routeActive : ""}`}>
          <path d="M905 178H795l-95 78" />
          <path d="M905 178H795l-95 78" className={styles.dash} />
        </g>
        <g className={styles.world}>
          <path d="m273 294 193-123 236 7 196 119-197 121-230-7z" fill="url(#isleTop)" />
          <path d="m273 294 198 117v28L273 323z" fill="#4a986d" />
          <path d="m471 411 230 7 197-121v28L701 446l-230-7z" fill="#377b61" />
          <path d="m319 286 110-70 100 4-111 70z" fill="#b7df91" opacity=".58" />
          <g className={active === "studio" ? styles.pieceActive : ""}>
            <path d="m447 249 29-13 14 9v54h-43z" fill="#b98258" />
            <path d="m476 236 14 9v54l-14 2z" fill="#976747" />
            <path d="m438 249 30-31 31 31-23-4-14 4z" fill="#df7855" />
            <path d="m468 218 31 31-23-4-8-9z" fill="#bd5e48" />
            <path d="m438 249 30-31v10l-29 29z" fill="#ef9870" />
            <path d="M460 275h12v26h-12z" fill="#f6d48c" />
            <path d="M450 256h10v11h-10z" fill="#c9edff" />
            <path d="M450 256h10v3h-10z" fill="#edfaff" />
          </g>
          <g className={styles.tree}>
            <path d="M367 280v-42" stroke="#74583f" strokeWidth="11" />
            <path d="m338 244 29-42 29 42-29 21z" fill="#3a8a5c" />
            <path d="m367 202 29 42-29 21z" fill="#28714f" />
            <path d="m341 225 26-40 26 40-26 21z" fill="#65af70" />
            <path d="m367 185 26 40-26 21z" fill="#438e5e" />
          </g>
          <g className={styles.tree}>
            <path d="M616 274v-43" stroke="#74583f" strokeWidth="11" />
            <path d="m585 238 31-43 31 43-31 22z" fill="#347f59" />
            <path d="m616 195 31 43-31 22z" fill="#266c4c" />
            <path d="m588 218 28-42 28 42-28 22z" fill="#73b775" />
            <path d="m616 176 28 42-28 22z" fill="#4c9d64" />
          </g>
          <g className={styles.tree}>
            <path d="M754 307v-38" stroke="#74583f" strokeWidth="10" />
            <path d="m726 273 28-39 28 39-28 21z" fill="#388459" />
            <path d="m754 234 28 39-28 21z" fill="#2c704f" />
            <path d="m729 254 25-38 25 38-25 19z" fill="#82c47a" />
            <path d="m754 216 25 38-25 19z" fill="#549d63" />
          </g>
          <g className={active === "assistant" ? styles.pieceActive : ""}>
            <path d="M328 298h47v43h-47z" fill="#f3ad43" />
            <path d="m328 298 22-14 47 1-22 13z" fill="#ffd57b" />
            <path d="m375 298 22-13v43l-22 13z" fill="#d68e2f" />
          </g>
          <g className={active === "companion" ? styles.pieceActive : ""}>
            <path d="M784 309h42v41h-42z" fill="#63a8d4" />
            <path d="m784 309 20-13h42l-20 13z" fill="#a1d8f0" />
            <path d="m826 309 20-13v41l-20 13z" fill="#4784ae" />
          </g>
          <g fill="#d8c18a" opacity=".8">
            <path d="m499 345 9-6 10 5-9 7z" />
            <path d="m713 340 8-6 10 4-8 7z" />
          </g>
          <g fill="#e7f0c5">
            <circle cx="415" cy="335" r="3" />
            <circle cx="548" cy="360" r="3" />
            <circle cx="673" cy="321" r="3" />
            <circle cx="737" cy="357" r="3" />
            <circle cx="392" cy="380" r="3" />
            <circle cx="430" cy="360" r="2" />
            <circle cx="680" cy="371" r="2" />
          </g>
          <g fill="#fff0c4">
            <path d="m529 326 2-5 2 5 5 2-5 2-2 5-2-5-5-2z" />
            <path d="m657 344 2-4 2 4 4 2-4 2-2 4-2-4-4-2z" />
          </g>
          <g fill="#d9c08c">
            <path d="m518 387 7-8 8 9-8 5z" />
            <path d="m726 387 7-8 8 9-8 5z" />
          </g>
          <g fill="none" stroke="#d9efb5" strokeWidth="2" strokeLinecap="round">
            <path d="m564 376 1-7m0 7 4-5m-4 5-4-4" />
            <path d="m632 370 1-7m0 7 4-5m-4 5-4-4" />
          </g>
        </g>
      </svg>
      <button
        type="button"
        className={`${styles.connection} ${styles.assistant} ${active === "assistant" ? styles.connectionActive : ""}`}
        onClick={() => choose("assistant")}
        onFocus={() => choose("assistant")}
        aria-pressed={active === "assistant"}
      >
        <b>AI assistant</b>
        <span>ChatGPT or Claude</span>
      </button>
      <button
        type="button"
        className={`${styles.connection} ${styles.companion} ${active === "companion" ? styles.connectionActive : ""}`}
        onClick={() => choose("companion")}
        onFocus={() => choose("companion")}
        aria-pressed={active === "companion"}
      >
        <b>Buildly Companion</b>
        <span>Secure bridge on your PC</span>
      </button>
      <button
        type="button"
        className={`${styles.connection} ${styles.studio} ${active === "studio" ? styles.connectionActive : ""}`}
        onClick={() => choose("studio")}
        onFocus={() => choose("studio")}
        aria-pressed={active === "studio"}
      >
        <b>Roblox Studio</b>
        <span>On your Windows PC</span>
      </button>
    </div>
  );
}

export default function Home() {
  const [signedIn, setSignedIn] = useState(false);
  useEffect(() => {
    let cancelled = false;
    getMe()
      .then(() => {
        if (!cancelled) setSignedIn(true);
      })
      .catch(() => {
        if (!cancelled) setSignedIn(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);
  const actionHref = signedIn ? "/dashboard" : "/setup";
  const actionLabel = signedIn ? "Open dashboard" : "Start setup";
  return (
    <>
      <Metadata
        title="Buildly by RBX Royale — Bring your ideas to Studio, with AI"
        description="Connect ChatGPT or Claude to Roblox Studio on your Windows PC with Buildly Companion."
      />
      <div className={styles.page}>
        <header className={styles.header}>
          <div className={styles.navInner}>
            <Link to="/" className={styles.brand} aria-label="Buildly by RBX Royale home">
              <BuildlyMark className={styles.brandMark} />
              <span>
                Buildly<small>BY RBX ROYALE</small>
              </span>
            </Link>
            <nav className={styles.nav} aria-label="Main navigation">
              <a href="#how">How it works</a>
              {signedIn ? (
                <Link className={styles.signin} to="/dashboard">
                  Dashboard
                </Link>
              ) : (
                <Link className={styles.signin} to="/login">
                  Sign in
                </Link>
              )}
              <Link className={styles.navCta} to={actionHref}>
                {actionLabel}
                <span aria-hidden="true">↗</span>
              </Link>
            </nav>
          </div>
        </header>
        <main>
          <section className={styles.hero}>
            <div className={styles.heroCopy}>
              <h1 className={styles.heroTitle}>
                Make your next
                <br className={styles.desktopBreak} /> world, together.
              </h1>
              <p>
                Bring <strong>ChatGPT or Claude</strong> into Roblox Studio. Buildly connects your assistant
                to the project open on your Windows PC.
              </p>
              <div className={styles.heroActions}>
                <Link className={styles.primary} to={actionHref}>
                  {actionLabel}
                  <span aria-hidden="true">↗</span>
                </Link>
                <a className={styles.secondary} href="#how">
                  See how it works <span aria-hidden="true">↓</span>
                </a>
              </div>
            </div>
            <IslandDiagram />
            <div className={styles.caption}>
              <strong>One secure bridge. Your whole creative world.</strong>
              <span>Windows · Roblox Studio · ChatGPT or Claude</span>
            </div>
          </section>
          <section id="how" className={styles.instructions} aria-labelledby="how-title">
            <div className={styles.instructionIntro}>
              <h2 id="how-title">
                A little setup.
                <br />A whole new way to build.
              </h2>
              <p>
                Your PC stays yours. Buildly Companion makes an outbound secure connection, so Studio can meet
                your assistant without opening your computer to the internet.
              </p>
              <p>
                You’ll need a Windows PC with Studio and access to custom apps or connectors in ChatGPT or
                Claude. Start with a read-only request to explore your project before making changes.
              </p>
              <Link to="/download" className={styles.textLink}>
                Get Buildly Companion <span aria-hidden="true">→</span>
              </Link>
            </div>
            <ol className={styles.steps}>
              {steps.map((step, i) => (
                <li key={step.title}>
                  <span className={styles.stepIndex}>0{i + 1}</span>
                  <div>
                    <h3>{step.title}</h3>
                    <p>{step.body}</p>
                  </div>
                </li>
              ))}
            </ol>
          </section>
        </main>
        <footer className={styles.footer}>
          <Link to="/" className={styles.footerBrand}>
            <BuildlyMark className={styles.footerMark} />
            Buildly by RBX Royale
          </Link>
          <span>Bring your ideas to Studio, with AI.</span>
          <nav aria-label="Legal">
            <Link to="/privacy">Privacy Policy</Link>
            <Link to="/terms">Terms of Service</Link>
          </nav>
        </footer>
      </div>
    </>
  );
}
