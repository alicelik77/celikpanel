---
name: CelikPanel
description: Navy and white, a monochrome angular mark, Overpass typography and clearly inspectable product interfaces.
colors:
  paper: "#ffffff"
  paper-2: "#e9eff8"
  paper-3: "#dbe4f1"
  paper-lit: "#ffffff"
  rule: "#b4c2d8"
  rule-strong: "#7d8ea9"
  ink: "#0e1f3d"
  ink-2: "#2f4269"
  ink-3: "#55668a"
  board: "#0d2247"
  board-2: "#17356a"
  track: "#eef3fb"
  track-dim: "#6787bb"
  track-soft: "#b9cbe6"
  lamp-red: "#e04a3f"
  lamp-red-soft: "#ff9d94"
  lamp-amber: "#f5b301"
  lamp-green: "#35b877"
  lamp-off: "#22406f"
  red-ink: "#b3261e"
  amber-ink: "#8a6100"
  green-ink: "#1c7a45"
  lever: "#123a72"
  lever-fg: "#ffffff"
  lever-hover: "#0d2c58"
  panel-bg: "#f3f6fb"
  panel-surface-2: "#edf2f9"
  panel-surface-3: "#dfe7f2"
  panel-surface-subtle: "#f8fafd"
  panel-border: "#ccd6e6"
  panel-fg-subtle: "#4f5e7c"
  panel-scrim: "#081428"
  panel-warning-fg: "#140e00"
  panel-sidebar-heading: "#91aacd"
  panel-sidebar-hover: "#3064b2"
  panel-sidebar-border: "#4e74af"
  panel-dark-bg: "#060f1f"
  panel-dark-scrim: "#030a16"
  panel-dark-surface: "#142c54"
  panel-dark-surface-2: "#1e4078"
  panel-dark-surface-3: "#2a5391"
  panel-dark-surface-subtle: "#1a3764"
  panel-dark-border: "#5a87cd"
  panel-dark-border-strong: "#7d9fd6"
  panel-dark-fg-subtle: "#96afd2"
  panel-dark-primary: "#d2e2ff"
  panel-dark-primary-hover: "#ebf3ff"
  panel-dark-danger: "#f59188"
typography:
  display:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "clamp(2.65rem, 4.05vw, 4rem)"
    fontWeight: 750
    lineHeight: 1.07
    letterSpacing: "-0.035em"
  headline:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "clamp(1.9rem, 2.4vw, 2.75rem)"
    fontWeight: 700
    lineHeight: 1.16
    letterSpacing: "-0.025em"
  title:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "1.1875rem"
    fontWeight: 700
    lineHeight: 1.3
    letterSpacing: "-0.005em"
  lede:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "1.1875rem"
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: "normal"
  body:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "1.0625rem"
    fontWeight: 400
    lineHeight: 1.6
    letterSpacing: "normal"
    fontFeature: "'kern' 1, 'liga' 1"
  small:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.5
    letterSpacing: "normal"
  label:
    fontFamily: "Overpass, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 700
    lineHeight: 1.3
    letterSpacing: "0.08em"
  label-mono:
    fontFamily: "'Overpass Mono', 'SFMono-Regular', Consolas, 'Liberation Mono', monospace"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.3
    letterSpacing: "0.06em"
  code:
    fontFamily: "'Overpass Mono', 'SFMono-Regular', Consolas, 'Liberation Mono', monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: "normal"
  figure:
    fontFamily: "'Overpass Mono', 'SFMono-Regular', Consolas, 'Liberation Mono', monospace"
    fontSize: "1.0625rem"
    fontWeight: 700
    lineHeight: 1.4
    fontVariation: "tabular-nums"
rounded:
  mark: "3px"
  sm: "4px"
  md: "6px"
  panel-md: "0.25rem"
  panel-lg: "0.375rem"
  panel-2xl: "0.5rem"
spacing:
  hair: "0.5rem"
  tight: "0.75rem"
  base: "1rem"
  snug: "1.25rem"
  gap: "1.5rem"
  block: "2.5rem"
  band: "3.5rem"
  section-y: "clamp(3rem, 6vw, 5.5rem)"
  gutter: "1.25rem"
  measure: "66ch"
  container: "1180px"
components:
  button-primary:
    backgroundColor: "{colors.lever}"
    textColor: "{colors.lever-fg}"
    rounded: "{rounded.sm}"
    padding: "0.7rem 1.15rem"
    typography: "{typography.small}"
  button-primary-hover:
    backgroundColor: "{colors.lever-hover}"
    textColor: "{colors.lever-fg}"
  button-primary-on-board:
    backgroundColor: "{colors.track}"
    textColor: "{colors.board}"
    rounded: "{rounded.sm}"
    padding: "0.9rem 1.4rem"
  button-quiet:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    padding: "0.7rem 1.15rem"
  button-quiet-hover:
    backgroundColor: "{colors.paper-2}"
    textColor: "{colors.ink}"
  button-large:
    padding: "0.9rem 1.4rem"
    typography: "{typography.body}"
  language-switch-option:
    backgroundColor: "transparent"
    textColor: "{colors.ink-2}"
    padding: "0.5rem"
    size: "44px"
  language-switch-option-selected:
    backgroundColor: "{colors.paper-2}"
    textColor: "{colors.ink}"
  command-card:
    backgroundColor: "{colors.board}"
    textColor: "{colors.track}"
    rounded: "{rounded.md}"
    padding: "1rem"
    typography: "{typography.code}"
  copy-button:
    backgroundColor: "transparent"
    textColor: "{colors.track}"
    rounded: "{rounded.sm}"
    padding: "0.4rem 0.8rem"
    height: "44px"
  copy-button-copied:
    backgroundColor: "transparent"
    textColor: "{colors.lamp-green}"
  release-panel:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    padding: "1.5rem 0 0"
  table-scroll:
    backgroundColor: "{colors.paper-lit}"
    textColor: "{colors.ink}"
    width: "100%"
  compare-cell-ours:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    padding: "0.9rem 1rem"
  interlock-panel:
    backgroundColor: "{colors.board}"
    textColor: "{colors.track}"
    rounded: "{rounded.md}"
    padding: "1.5rem"
  mark-lock:
    backgroundColor: "{colors.red-ink}"
    rounded: "{rounded.mark}"
    size: "18px"
  mark-lock-on-board:
    backgroundColor: "{colors.lamp-red}"
    rounded: "{rounded.mark}"
    size: "18px"
  mark-free:
    backgroundColor: "transparent"
    rounded: "{rounded.mark}"
    size: "18px"
  usage-bar-track:
    backgroundColor: "{colors.panel-surface-2}"
    rounded: "{rounded.panel-md}"
    height: "0.5rem"
  usage-bar-fill:
    backgroundColor: "{colors.panel-fg-subtle}"
    rounded: "{rounded.panel-md}"
    height: "0.5rem"
  usage-bar-fill-alarm:
    backgroundColor: "{colors.red-ink}"
    rounded: "{rounded.panel-md}"
    height: "0.5rem"
  audit-field-pass:
    backgroundColor: "{colors.panel-surface-2}"
    textColor: "{colors.green-ink}"
    rounded: "{rounded.panel-lg}"
    padding: "0.75rem"
  audit-field-warning:
    backgroundColor: "{colors.panel-surface-2}"
    textColor: "{colors.amber-ink}"
    rounded: "{rounded.panel-lg}"
    padding: "0.75rem"
  audit-field-fail:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.red-ink}"
    rounded: "{rounded.panel-lg}"
    padding: "0.75rem"
  attention-row-failure:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    padding: "0.75rem 1rem"
  attention-row-warning:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    padding: "0.75rem 1rem"
  sidebar-item:
    backgroundColor: "transparent"
    textColor: "{colors.track-soft}"
    rounded: "{rounded.panel-lg}"
  sidebar-item-active:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.board}"
    rounded: "{rounded.panel-lg}"
  product-frame:
    backgroundColor: "{colors.paper-2}"
    rounded: "{rounded.md}"
    width: "100%"
  product-tab:
    backgroundColor: "transparent"
    textColor: "{colors.ink-3}"
    padding: "0 0.1rem 0.45rem"
    height: "48px"
  product-tab-selected:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
  panel-input:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.panel-lg}"
    padding: "0.5rem 0.75rem"
  brand-mark:
    textColor: "{colors.ink}"
    size: "36px"
---

# Design System: CelikPanel

## Overview

**Creative North Star: "The Signal Box"**

The retained identity is navy on white, legible Overpass type, precise rules and colour that communicates state. Its character is calm, direct and technically credible. The metaphor informs the product's careful operation model; it does not prescribe a railway diagram or a particular hero composition on every surface.

The public site now leads with the actual product interface and a stronger monochrome mark. This accepted implementation supersedes the former illustrated route-board homepage. Its page strategy, selected screens and technical-page split are scoped in `.impeccable/surfaces/celikpanel-net.md`. The shared visual system remains applicable to the operating panel without making the public site's spacing or storytelling mandatory there.

**Source authority.** The frontmatter is normative. Public-site primitives are extracted from `download-portal/assets/site.css`; its later homepage rules override earlier base declarations. Panel primitives retain their scoped `panel-` names, with semantic RGB-triplet source tokens in `web/src/index.css` and bindings in `web/tailwind.config.js`. `web/gallery/` is a capture harness, not a shipping product route. The `sky`, `forest` and `amber` alternative styles remain outside this identity; their existence and removal are separate product decisions.

**Key Characteristics:**
- Navy and white dominate; signal colours report state.
- A monochrome angular C and panel mark connects the public site, application and favicon.
- Overpass carries human language; Overpass Mono carries literal machine values.
- Ruled rows, clear hierarchy and modest corners keep dense information legible.
- Product screenshots are actual interface captures, with sample data explicitly identified.
- Layout and disclosure adapt to the task and viewport; navigation stays visible.

## Colors

White grounds, cool navy-tinted surfaces and navy text establish the identity. Existing primitive names remain stable even where their original metaphor is no longer the page composition.

### Primary

**Lever Navy** fills primary actions; **Lever Navy, Pressed** is their hover colour. White is the action face. The language selector now uses a pale neutral selected ground rather than the primary fill. The brand mark uses the current text colour, allowing navy on white and a light mark in the panel rail.

### Secondary

**Signal Green / Clear**, **Signal Yellow / Attention** and **Signal Red / Stop** are status marks and dark-ground accents for verified states. Soft red supports readable error text on navy. These colours are not brand accents or feature-category colours.

### Tertiary

**Green Ink**, **Amber Ink** and **Red Ink** are the readable status-text variants on light grounds. The panel's warning face supplies dark text when a true-yellow field carries words.

### Neutral

**Paper** and **Lit Paper** are white; the second and third paper tones separate bands and nested surfaces. **Ink**, **Ink, Second** and **Ink, Third** express heading/body, supporting text and metadata. **Hairline** and **Hairline, Strong** divide and enclose content. **Board Navy**, **Board Seam**, **Track**, **Track Soft** and **Track Dim** serve dark sections, commands and technical tables.

The `panel-` primitives apply only to the application: tinted page ground, white surfaces, denser borders, navy sidebar and the corresponding dark-theme surfaces. Keep the application's semantic mappings intact rather than substituting public-page tokens into its component CSS.

**The State Colour Rule.** Yellow, green and red communicate state and must have words, symbols or accessible names alongside them. Never use them for decoration or category identity.

**The No-Adjacency Rule.** Yellow and red never share an edge. Separate them with a gap or rule, rank failures above warnings, or express one state without its colour.

**The Two Yellows Rule.** Use Amber Ink for warning text on white and Signal Yellow for warning marks. A yellow mark is not a substitute for readable text.

## Typography

**Display / Body Font:** Overpass, with Segoe UI, Helvetica Neue, Arial and sans-serif fallbacks.

**Label / Mono Font:** Overpass Mono, with SFMono-Regular, Consolas, Liberation Mono and monospace fallbacks.

Both families are self-hosted with Latin and Latin Extended subsets and `font-display: swap`. Keep Turkish glyph support and the adjacent licence files. The alternative styles' Inter and Open Sans are not part of this identity.

### Hierarchy

The frontmatter display and headline roles describe the current landing-page headings. Its hero uses a heavier, tightly spaced display with a short balanced measure; technical-page headings retain their own responsive scale. Body and small text provide a stable reading rhythm, with muted supporting text under headings. The wordmark uses heavier Celik lettering and a lighter Panel suffix at the same size. Mono belongs to versions, commands, hashes, dates and measured values.

**Public site, datasheet (23 November 2026).** The site keeps the owner-chosen mock-up's own steps: 36px page heading (27px on a phone), 24px numbered section heading (22px), 15px table and specification text, 13–14.5px captions and notes, 12.5–13px mono labels; the lede and body use the ramp's 1.1875rem and 1.0625rem. Reason: a datasheet is denser than the panel, and the ramp's title (1.1875rem) is too close to body text to carry a numbered section.

**The Mono Means Measured Rule.** Use mono for literal machine values and code; use sans for explanatory prose. Sample values in product captures remain labelled as sample data.

**The Paired String Rule.** Maintain Turkish and English for visible text and accessible labels. The public site carries nine languages (see The public site). The account pages support explicit `data-en` and label attributes alongside its existing text-node map; dynamic product descriptions and release states use the current language as well.

## Layout

Public pages use a centred container with an observed maximum width of 1180px and 1.25rem side gutters. On the homepage, the hero and benefit sections pair a narrower text column with a wider product or content column. The hero ratio is 0.8 to 1.35 with a responsive gap; the trust and installation sections use their own near-equal two-column grids. Section spacing varies with content rather than following a single fixed section token. Technical evidence retains full-width tables and ruled sequences.

At 1100px the header and hero spacing tighten. At 900px the hero, benefits introduction and FAQ stack; the navigation wraps into a visible full-width row. At 640px navigation becomes two columns with every destination visible, the benefit list becomes one column, and trust, installation and footer groups stack. The small-screen header CTA still hides below 560px; the hero action remains available. Legacy 800px rules continue to serve technical-page grids. These are public-site breakpoints, not new requirements for the application's shell.

Product captures maintain their 1440:950 proportions. The enlarged view uses a native dialog limited to 94vw and 94dvh; below 640px its image remains 1100px wide inside a scrollable area so the actual UI can be inspected.

**The Scrollable Table Rule.** Preserve real table semantics for evidence that needs them. Wider tables use a named, focusable scroll region, visible small-screen scroll hint and sticky first column; the comparison table may become labelled blocks at its existing breakpoint.

## Elevation & Depth

The current homepage is flat. Product frames use a thin border, command surfaces have no shadow, and release details sit below a top rule without an enclosing card. A navy trust band provides tonal separation. The modal uses a navy translucent backdrop. This replaces the former page-wide prescription of exactly one illuminated board and one board shadow.

Technical tables retain scroll-edge shadows to communicate overflow, including the stronger edge on a scrolled sticky column. The legacy board-seat token remains in source for legacy board styling; it is not a default for new homepage components. The panel uses its existing tonal layers and restrained borders.

Buttons retain colour, background and border transitions at 160ms with the source easing curve. Screenshot selection is immediate; the homepage does not require the retired route-setting animation. Reduced-motion preferences retain the complete message without animated reveal.

## Shapes

Controls use modest corners, with slightly softer large frames and the preview dialog. The primitive radius scale is recorded above. Release information and ruled lists remain open on the page. The angular monochrome brand mark is one current-colour SVG path on a 32-unit viewBox; use the shared geometry from `web/src/components/BrandMark.tsx` and `download-portal/assets/favicon-v2.svg`, rather than redrawing it or adding signal lamps.

## Components

### Buttons and links

The primary button uses navy with a white face, a restrained radius and a darker hover fill. Public buttons have a minimum height of 46px. Quiet buttons retain an outline; text links underline their label and enlarge the underline on hover. Focus is a visible two-pixel outline with an offset, inverted to a light outline on dark surfaces. Copy controls have a minimum 44px height and show the result through their label plus a live announcement.

### Navigation and language selection

The header is sticky, opaque white, with a bottom rule and no backdrop blur. Its desktop minimum height is 88px. The monochrome mark and weighted wordmark anchor the left edge. Navigation links remain visible when the header wraps; mobile navigation does not depend on a hidden horizontal scroll area. Language buttons provide 44px targets, `aria-pressed` selection and a pale selected background. The footer now has grouped link columns, which wrap and stack at smaller widths.

### The public site (December 2026)

The home page is read by a person who runs or wants a hosting server, not only by a technician. It says what the product is, shows it, says what is free and how to install it; tables, measurements and limits in detail live on the Technical details page.

- **Surfaces:** wide flat bands of paper, tint and navy (`--navy`, `--band` in `site/assets/home.css`); navy is for the first screen and the "panel stops" drawing only. Overpass, large statements, no gradient, shadow, icon cards or movement.
- **Pictures:** parts of the real panel and of CelikDBManager with sample data, never drawn or painted over, one light set for both themes. Version numbers are taken out of the open page before the picture is taken, so that a picture does not age with them. On a phone only the first screen, the applications, the return of deleted mail, CelikDBManager and the "panel stops" drawing stay; every word stays, above all a limit or "optional".
- **Free:** the same words on every page: CelikPanel is free, no card needed. No page names a price, ties the word free to the beta or promises "always". The licence's conditions stand on the page about what is free, not on the home page.

**Nine languages (December 2026).** Turkish is the root of the site; English, German, French, Simplified Chinese, Arabic, Russian, Spanish and Portuguese each have a folder. The switch is a small menu in the header with a globe and the current language's own name, never a flag; on a phone it has its own strip above the brand, outside the folded menu, and it opens without JavaScript. No visitor is sent to another language: when the browser prefers another one that the page has, one closable line at the top says so in that language. Overpass covers Latin; Russian, Chinese and Arabic use the reader's own system fonts, with larger line heights for Chinese and Arabic headings and no letter spacing in Arabic. Write logical properties (`margin-inline-start`, not `margin-left`): the Arabic pages mirror from them, while commands and panel screens stay left to right. A link that opens in English from another language says so beside it.

### Product tabs and enlarged viewing

The product tabs are text controls with a strong navy underline on the selected tab. Roving tabindex, Left/Right arrows, Home and End expose the three views to keyboard users. The selected screenshot, description, accessible label and enlarged image follow the selected view and language. A bordered frame holds the capture; its caption explicitly distinguishes the real interface from its sample data. A separate labelled control opens the native dialog, with a visible close action and native Escape handling.

### Command and release information

The command is a navy surface with a ruled header, visible copy action and a native disclosure for inspecting the command. A separate disclosure contains the pinned release. Release identity sits below a top divider; commit and hash details are optional disclosure content. Loading, ready and failure remain honest signal states. Download actions are unavailable until the manifest resolves; no success colour should imply an unverified result.

### Technical tables

Operation-model, interlock and dated evidence tables live on the technical page. Retain row/column headers, readable mono figures, conditions and dates. Restrict technical-page table density to that reading task rather than using it as homepage decoration.

### Membership license controls

The account surface in `portal-membership/view.php` retains the navy and white Overpass styling from `download-portal/account/member.css`. License entries are open, ruled rows with identity and status beside the UTC expiry date; action links sit below. At the existing 640px breakpoint the rows stack into one column and form buttons fill the available width. The reviewed Turkish and English views cover desktop (1440px) and mobile (390px).

The summary states that a license lasts one year from creation. Each row offers password-confirmed key viewing with a copy action. Older keys that cannot be displayed show a short explanation and an explicit replacement action; there is no separate key-save task. New and replacement keys are stored automatically without changing the license expiry. The server / IP change form explains that the same key and expiry date are preserved. Key replacement remains a separate action with its own explanation and confirmation. Keep these choices distinct in labels and form headings. Revealed keys appear in a bordered white block with wrapping mono text and a copy-result status announcement.

### Panel components (existing scope)

The application rail stays navy in light and dark themes; its active item is light with navy text. The shared input uses a strong border, surface background, compact padding and a primary-colour focus border.

**Where a page belongs (alpha.98, D-037).** A page goes where its name says it is. Settings is only for choices made once that decide how the panel behaves (its address and HTTPS, its licence, its updates, the server's setup). Tools, the server's security and its maintenance belong under Server. The person's own things (their password and two-factor authentication) belong in the personal menu, under My account. Before adding a rail item or a Settings section, ask whether someone looking for it would look there; an old address is redirected, never left dead.

License access uses the existing navy and white panel controls in a focused page without management navigation. The installer creates the local administrator in the terminal without requiring a license. After authentication, every role waits for a positive server access decision before management pages mount. Only known missing, expired or invalid licenses show activation and renewal for the server administrator; reseller, customer and additional-user accounts see a message to contact their administrator. Unavailable session, readiness or license observations use the focused recovery page only on a load where nothing is mounted yet; over pages that are already mounted they keep the page and show the access hold instead (the shared dialogue, no dismissal, reason first, then that nobody needs to act and that the page continues where it was). Neither implies an activation requirement. Password change and sign-out remain accessible. Pasted keys, show/hide, localized errors and successful activation reuse the License panel. There is no Explore bypass. Authenticated management API requests are denied while locked; existing services and scheduled jobs continue independently. Every management request checks a shared verification valid for at most 60 seconds. Renewal is attempted after 45 seconds during authenticated use, with no idle polling. Explicit central rejection is persisted and locks access immediately; an outage cannot extend the 60-second deadline. The browser refreshes before that deadline to preserve the current page during successful renewals. The activation page offers a collapsed “Update CelikPanel” section only to administrators, reusing the signed update card and its existing operation tracker. Its exact update, version and readiness endpoints remain available to administrators while locked. The tracker continues through disconnects and reloads without granting management access or changing the license; other roles cannot access updates.

UsageBar stays navy until the recorded danger threshold, with no yellow range; print the value beside it. SecurityAuditCard gives a tinted field to failure while pass and warning share neutral surfaces and distinct symbols. Dashboard attention items rank failures above warnings with a divider and gap at the severity boundary. These panel-specific implementations retain the No-Adjacency Rule without imposing the public site's composition on operating screens.

### Status dots, row actions and component icons (alpha.94)

`StatusDot` in `web/src/components/ui.tsx` has four tones, always beside a word that says the same thing (the State Colour Rule): `success` for running, `danger` for a component that is installed but stopped or failed (its word is "Stopped" and is drawn in Red Ink), `idle` for not installed (a hollow ring in the third ink, so absence is not drawn like a fault) and `unknown` for not checked or not verified (solid third ink). The older `ok` prop maps to `success` and `unknown`.

Row action icons (restart, stop, start, repair) are neutral ink at rest and take their tone only under the pointer or the keyboard focus; a running row therefore never shows amber beside red (the No-Adjacency Rule), and Stop's red stays in its confirmation dialogue. Row actions share one outlined recipe; on a phone they are 44 px tall and their names are written. A page keeps one filled primary button; the ready bundles strip, row Install and Verify are outlined.

Component icons come from one map, `web/src/lib/componentIcons.tsx`, as Lucide line icons; a component without an entry takes its category's icon. The server's emoji `icon` field is kept in the API for older pages and is drawn nowhere. A row that is not installed keeps the muted tint.

### Ready bundle chips, row actions and versions (alpha.95)

Owner decision of 2026-10-17: every Components category shows the same ready bundles in the same order on every server; only the state on each chip changes. The strip is the label and then one chip per bundle, left-aligned and wrapping on a phone, each 44 px tall there. A chip says its state in words and in form, never by colour alone: installed and verified is a check mark and the name (accessible name "…, installed and verified"); a bundle a verified one contains reads "✓ Core Mail · included" only while it is itself installed and verified with no failed or running attempt of its own (otherwise "not verified" with its reason); installed but not verified is a grey `StatusDot` and "· not verified"; an offer is an outlined chip "Name · Install" ("· Add" for an add-on); a mail bundle started on its own reads "· n of m installed · Continue"; a bundle that cannot be installed is quiet muted text with its short reason ("phpMyAdmin · needs MariaDB") on a quiet button, whose press (keyboard or touch) says the full reason on a line under the chips. An installed chip opens its dialogue, where Repair (mail) or Verify (component bundles) lives; the strip carries no Repair link and no permanent hint sentence. While a bundle installs, its chip moves (D-033) and the other chips wait. A stale scan turns the whole strip into one muted line. The Dashboard card is a compact door: one summary line counted exactly as the chips are drawn, then only the lines that need a look.

Row actions (restart, stop, start, repair, delete) share one outlined icon button: the same size, the same border, neutral at rest, tone only under the pointer or the keyboard focus. Stop is Lucide `StopCircle`, a stop sign in a circle; an empty square read as a checkbox on the owner's screens.

Component names never break at their hyphen ("PHP-FPM"): requirement badges and chips render them through `KeepWords`. Navigation counts are plain muted numbers, not filled pills, and a count nobody took is still a dash.

The scan knows installed versions only for the multi-version runtimes (PHP-FPM, Node.js). The Components rows therefore have no desktop version column of dashes; a version is said as small mono text under the description wherever it is known. Reading installed package versions for every component is an open roadmap item. Browser mocks may show only versions the real scan produces.

**Since alpha.97 (D-036)** the scan also reads the installed package versions. The desktop version column returns only when at least one installed component on the page has a known version; its cell is the upstream short form in mono, muted ink (`fg-muted`, never a signal colour), with the full version as printed and "from the system package database" in its tooltip; "several versions" in muted text when a component's packages differ; an empty cell, never a dash, when unknown. On a phone the same text stays under the description. The multi-version runtimes keep their copies' versions (chips in the column). Every component page says the full version under its name and status, in mono, with its source on the next line in muted text; a kept reading says when it was read. Browser mocks give versions only through these fields, with sample strings labelled as such.

### Update notices and the update card (alpha.96)

Owner request of 2026-10-17 (D-035): the panel looks for a newer signed release by itself and says so calmly. An available update is not a problem and never takes a signal colour: the sidebar link under the version line is rail ink with a download icon and the words "Update available · version"; the Dashboard row is one line on the neutral surface at the top of the content, a primary-ink link "Review and update" and a muted "Remind me later"; the Settings item carries a small primary-ink dot and the words in its description line. It is never in "Needs attention". A check that failed or whose result is not known is said only inside the update card, with the neutral information mark.

The update card reads top-down: one status line (a green check mark only for "You are on the latest version", a primary download mark for a found version, the neutral information mark for a failed, skipped or switched-off check), at most one notice for an earlier attempt (neutral when it stopped before changing anything, the attention surface for a rolled-back or failed one), "Before you update" as a plain muted list (the alpha note is one of its lines, not a box), the readiness result (neutral surface; a ready server has a check mark, a busy one the attention surface) and one filled button, "Update to version". "Check for updates" is outlined; technical identity is in a collapsed "Technical details". Dialog footer controls are at least 44 px tall below `sm`.

### Remote state in the panel: checking, could not check, known

Rule of 2026-10-09: **no negative UI unless known.** Anything a panel screen reads from the server is drawn in one of three states, and the three never look alike. The components are `Checking`, `CouldNotCheck`, `RemoteGate` and `KnownEmpty` in `web/src/components/ui.tsx`; the reads go through `web/src/lib/remote.ts`. The sentences and the migration steps are in [the operation guidance](docs/OPERATION-GUIDANCE.md#no-negative-state-unless-it-is-known-checking-could-not-check-known-2026-10-09).

**Checking** is one quiet line: the 16px navy arc and one sentence in muted ink, with no surface, no border and no signal colour, because nothing has failed. The sentence names the one thing being read and ends with an ellipsis. It sits where the answer will sit, in a place whose height does not change when the answer arrives: a reserved line in a form, the least height of a card. A control that depends on the answer is already in its place, disabled, instead of appearing later. A list that already shows items while another of its reads is under way does not get a checking row that would come and go: the arc alone stands beside the list's count, labelled with the checking sentence. A page-sized spinner is not a checking state for a read that decides what the screen may say.

**Could not check** uses the attention surface, not the failure one: the Signal Yellow mark tint with an Amber Ink triangle, ink text and one outlined Retry. A read that failed is not a failure of the thing read, so it is never red. Its sentence says what could not be read, that this does not mean the thing is missing, and that nothing was changed. One notice per read. The notice is its own surface: where it takes the place of a section it stands by itself, because inside that section's card it is a box in a box (the dashboard's attention list, the DNS settings and the php.ini tab do this; the cards of the configuration-file editors still hold theirs). If an earlier answer exists it stays below the notice, which says when it was read; everything that removes or changes is disabled until the read succeeds.

**Known** is the only state that may show an empty state, a blocker, a disabled control with its reason, "off", "none" or a count. A count beside a tab is "…" while it is read and "–" when it could not be read. Literal values keep the mono face; "could not be checked" and "nothing yet" are words and stay in the sans face (The Mono Means Measured Rule).

**A change whose answer did not arrive** is none of the three. The screen says that it is not known whether the change was made, sends nothing a second time and reads the state again; a control that would repeat the change comes back only after a read that shows what happened. Eight changes carry an identity the server keeps (D-029): for those the same answer is asked for once more under that identity before anything is said, the notice says that it was asked again (never that nothing was sent a second time), and a change that was made while its one-time result reached nobody says what was made and what to do. A result that is not known, and a change that was made, stand on the attention surface, never the failure one. What became of something the person asked for is drawn where they are looking, or scrolled into view; on a card it stands before the steps that prepare the request. A count on a card or a navigation badge follows the same rule as a count beside a tab, except that a badge is simply absent until there is a number. In the dark theme the scrim of the access hold and of the reload notice is drawn at half strength: the page under it is already navy, and it has to stay readable.

Since the fourth batch that notice is one component, `ResultUnknown`, driven by `web/src/lib/lostAnswer.ts`. It uses the attention surface of could-not-check, never the failure one, and it is the one notice of this section that does not leave by itself: after the state has been read again it says at what time, and it stays until the person closes it or a later change is answered. While that read is on its way, and when it fails, every control that changes or removes is off. Its actions are an outlined "Check again", which only reads, and "Close", which appears only after a read. A form that sent the change may ask the state that was read again whether it shows the change (2026-10-10). When it does, the form is closed, and the notice becomes a plain confirmation: the neutral surface (`border-border-strong bg-surface-2`) with the green check mark, announced politely, offering only "Close". When it does not, the attention surface stays, the sentence says so, and what was typed stays in the form.

**A cause that is the owner's rule is not an alarm.** Where the server verified why something could not be read and the cause is a rule the server owner set (the site user is not listed in `/etc/cron.allow`), the screen says it on the neutral surface with the plain information mark and an outlined Retry, announced politely. The attention surface is for a read that failed without a known cause; there the server's own printed line follows the sentence in small type, the line itself in the mono face.

**A read that repeats** (a poll, auto-refresh) never announces itself. A tick that fails raises no toast: the earlier answer stays under one notice with the time it was read, and the next good answer removes the notice. The first read keeps the height the answer will take; a refresh leaves the content where it is and turns only the refresh icon. Where the usual answer's height depends on the width and the language (the DNSSEC card), the checking line is laid over that answer's own layout kept `invisible` and `aria-hidden`, with its control disabled; this is the one sanctioned use of hidden content, and it must never be a way to keep text in the page.

**Row actions on a phone.** A data table that is wider than the screen scrolls sideways inside its frame. What a row can do must not be the part that is off screen: the cell that holds a row's actions, and the header cell above it, carry `row-actions` (`web/src/index.css`). Below the `sm` width it is fixed to the table's trailing edge on an opaque ground (the card surface, or `--row-ground` set on the frame), with a hairline on its leading side instead of a shadow; the other columns scroll under it. Wider screens are unchanged. A column whose values are long and unbroken (a DNS value, a key) keeps a least width, so the table scrolls rather than squeezing the value to one character a line. A list of cards (backups, aliases) needs no such cell: its actions wrap under the row's text.

## Do's and Don'ts

### Do:

- **Do** keep navy and white dominant and reserve signal colours for state.
- **Do** reuse the monochrome brand geometry across the site and application.
- **Do** use actual interface captures and label sample data explicitly.
- **Do** preserve visible navigation, keyboard controls, focus indication and bilingual labels.
- **Do** keep source conditions and dates beside technical measurements.
- **Do** pair status colours and usage meters with readable words or numbers.
- **Do** keep panel tokens and alternative-style exceptions scoped to the application.
- **Do** self-host fonts and keep their licences and Turkish glyph coverage.
- **Do** draw "checking", "could not check" and "known" as three different things for anything a panel screen reads from the server.
- **Do** draw a panel button that cannot be used with no fill and a dashed outline in the colour of its own label, in both themes; the recessed fill is kept for a button that is working, with its spinner. A filled block with a legible label reads as a call to action, whatever its colour.

### Don't:

- **Don't** put yellow beside red or use signal colours as decoration.
- **Don't** present sample screenshots as live server evidence or measured customer outcomes.
- **Don't** restore the retired route-board hero as a global design requirement.
- **Don't** hide mobile navigation destinations behind an unannounced horizontal overflow.
- **Don't** turn the homepage into the technical evidence tables; use the technical route.
- **Don't** invent testimonials, customers, metrics or a production-readiness claim.
- **Don't** add shadows to the current homepage's command or release surfaces.
- **Don't** import alternative-style fonts or colours into CelikPanel's own identity.
- **Don't** draw an empty state, a blocker, "off", "none" or a zero before the server has answered or after a read failed, and don't colour a failed read as a failure of the thing it read.


### Recovery access during unavailable observations

The initial shell contains its own focused recovery page, outside the lazy update
tracker and screen catalogue. Preserve the navy/white typography and a readable
single column on desktop and mobile. Show the current reason and the access-check
and reload actions first. An authenticated administrator can then inspect the
exact saved operation ID, last verified observation and retained previous failure.
The saved browser record supplies identity only; it cannot assert a server outcome.
A failed read keeps the last verified result visibly historical. A verified terminal
result cannot be replaced by an older or contradictory observation. Missing records
remain unknown. These controls only read status; they never retry an update.

The early server mux permits existing authentication and bounded status reads while
Agent connection is unavailable. Ordinary management remains gated. This scope does
not provide a separate frontend binary or recovery authentication database; see
[the acceptance limits](docs/RECOVERY-ACCESS.md).
