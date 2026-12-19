---
version: 1
slug: "web-src-routes-dashboard-tsx"
primary_target: "web/src/routes/Dashboard.tsx"
related_targets: ["web/src/layout/AppShell.tsx"]
---

## Surface brief

- **Scope:** Authenticated dashboard at `/dashboard` and its existing app-shell navigation.
- **Mode:** Operate.
- **Audience:** Solo Roblox developers managing a paired Windows PC, Studio session, and ChatGPT or Claude connection.
- **Job:** Understand whether the assistant has a valid route into an active Studio session, then take the next missing setup action.
- **Proof:** Device online state, active Studio session state, connector grant, matching `device_id`, and matching `studio_session_id` where bound. Trial data comes from the server-clock snapshot. Do not infer paid license state from the profile response.
- **Constraints:** Preserve API polling, auth redirect, navigation, accessibility, error/loading states, and usable compact layouts. Keep app-shell navigation familiar and scoped. No fabricated health or metrics.

## Direction contract

- **THESIS:** Show the actual connection path as an assembled island route; refuse the four-equal-KPI dashboard default.
- **OWN-WORLD:** Buildly's cloud-paper and ink-blue work surface uses sky-blue route structure, green island terrain, and amber only for the primary action and verified path segments. A custom stepped-island diagram connects the PC, Studio, and assistant; ordinary lists remain readable operational detail.
- **STORY:** The developer can see which links are verified, which are missing or mismatched, and the one action that advances setup. “Ready” requires an online PC, active session on that device, and active assistant grant bound to that same device and session. Ambiguous routes remain attention-needed.
- **FIRST VIEWPORT:** A workspace heading and setup link lead into a dominant connection panel with the isometric island path and one next action. A narrow side column contains trial status and direct links; paired-PC and authorized-assistant lists follow below and stack on mobile.
- **FORM:** Pulau Rakitan, first grounded candidate; seed: 5fce881792feed80.
- **FINISH:** unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
