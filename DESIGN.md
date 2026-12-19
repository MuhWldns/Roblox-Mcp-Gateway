---
name: Buildly
description: A welcoming maker workspace for connecting AI assistants to Roblox Studio.
colors:
  ink: "#142544"
  sky: "#dceeff"
  amber: "#ffc34f"
  green: "#68b778"
  muted: "#526984"
  line: "#bfd4e5"
  paper: "#f8fbff"
typography:
  display:
    fontFamily: "Figtree, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "clamp(54px, 6vw, 78px)"
    fontWeight: 850
    lineHeight: 0.94
    letterSpacing: "-0.04em"
  body:
    fontFamily: "Figtree, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.58
  label:
    fontFamily: "Figtree, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "13px"
    fontWeight: 700
    lineHeight: 1.2
rounded:
  sm: "7px"
  md: "9px"
  lg: "13px"
  xl: "24px"
spacing:
  sm: "8px"
  md: "16px"
  lg: "24px"
  xl: "42px"
components:
  button-primary:
    backgroundColor: "{colors.amber}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "14px 20px"
  card:
    backgroundColor: "#ffffff"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "20px"
---

# Design System: Buildly

## Overview
**Creative North Star: "Pulau Rakitan"**

Buildly treats the connection between an AI assistant, the Windows Companion, and Roblox Studio as a small world assembled in view. The landing page's isometric island makes the route legible through place, labels, and connecting paths; the dashboard carries that world into a practical workspace.

Cloud paper, inky blue type, sky construction lines, amber actions, and layered greens give the product a friendly maker character while keeping operational information readable. The interface uses clear structures and useful proof to explain the connection.

**Key Characteristics:**
- An illustrated island is the signature explanation of the product.
- Amber marks the primary action and active route details.
- Compact labels and calm blue surfaces keep setup information scannable.

## Colors
The palette pairs cloud-blue surfaces and dark ink with amber action cues and restrained greens.
### Primary
- **Builder Ink** (#142544): Headlines, primary text, and navigation identity.
- **Cloud Sky** (#dceeff): Selected navigation and cool emphasis surfaces.
- **Assembly Amber** (#ffc34f): Setup actions and highlighted route details.
- **Island Green** (#68b778): Illustrative island foliage.
### Neutral
- **Cloud Paper** (#f8fbff): Main page canvas.
- **Workshop Muted** (#526984): Supporting text and captions.
- **Blueprint Line** (#bfd4e5): Borders and construction outlines.

## Typography
**Display / Body / Label Fonts:** Figtree with system sans-serif fallbacks. Its close-set bold headlines give the maker identity energy while compact labels remain easy to scan.
### Hierarchy
- **Display** (850, responsive 54–78px, 0.94 line height, -0.04em tracking): Landing headline.
- **Body** (400, 16px, 1.58 line height): Explanatory and supporting copy.
- **Label** (700, 13px, 1.2 line height): Connection and navigation labels.

## Layout
The public header and content align to a centered maximum width of 1320px. The landing page leads with left-aligned copy and gives the island illustration broad horizontal space. The dashboard uses a two-column overview and two-column detail grid, collapsing to one column at 760px; the shell navigation becomes a drawer at that width. Keep page padding fluid and preserve readable labels on narrow screens.

## Elevation & Depth
Depth is restrained and grounded: the island uses a soft downward shadow; amber actions use a short, firm offset; white connection labels and panels use light blue-gray shadows. Avoid large floating-card stacks.

## Shapes
Controls use crisp rounded corners (7–9px); connection labels and panels use slightly softer corners (11–13px), while the diagram container can reach 24px. Borders are thin and cool blue. The island's geometric facets provide the primary non-rectangular forms.

## Components
**Primary action.** Amber fill, dark ink text, bold compact type, and a grounded lower shadow; landing actions use generous 14px 20px padding and lift slightly on hover.

**Connection labels.** White, bordered compact labels sit directly over the island diagram. Active or focused labels gain a warm amber tint and stronger outline.

**Dashboard panels.** White surfaces with thin sky-blue borders and 11px corners organize route status, license, devices, and assistant details. Status chips use green for ready and amber for pending.

**Navigation.** The top bar and sidebar use pale paper-blue surfaces, compact Figtree labels, and a sky-blue active row with a small amber marker. Keyboard focus has a visible blue outline.

## Do's and Don'ts
### Do:
- **Do** use amber for the primary setup action and active route emphasis.
- **Do** keep the AI → Companion → Studio path clear in the island diagram.
- **Do** preserve visible keyboard focus and reduced-motion behavior.
### Don't:
- **Don't** replace the connection illustration with generic card rows.
- **Don't** use color alone to communicate route or connection status.
- **Don't** add heavy shadows that compete with the assembled island.
