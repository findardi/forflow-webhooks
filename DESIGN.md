---
name: Forflow
description: Webhook delivery dashboard drawn as a quiet Braun instrument panel.
colors:
  key: "#237a45"
  key-press: "#1b6237"
  ground: "#f3f3f1"
  panel: "#ffffff"
  panel-sunk: "#f7f7f5"
  rule: "#e2e2df"
  rule-soft: "#eeeeeb"
  field: "#cfcfca"
  ink: "#2b2b2b"
  ink-2: "#5e5e5a"
  ink-3: "#6f6f6b"
  grille: "#c9c9c4"
  error: "#a23b12"
  error-dot: "#e0662a"
typography:
  headline:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "30px"
    fontWeight: 600
    lineHeight: 1.2
  title:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "18px"
    fontWeight: 600
  body:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Hanken Grotesk, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 600
    letterSpacing: "0.08em"
  mono:
    fontFamily: "JetBrains Mono, ui-monospace, monospace"
    fontSize: "13px"
    fontWeight: 400
rounded:
  control: "6px"
  panel: "10px"
spacing:
  page: "40px"
  gutter: "24px"
  panel-x: "28px"
  list-x: "22px"
  mobile: "16px"
components:
  button-key:
    backgroundColor: "{colors.key}"
    textColor: "{colors.panel}"
    rounded: "{rounded.control}"
    height: "42px"
    padding: "0 18px"
  button-key-hover:
    backgroundColor: "{colors.key-press}"
  button-ghost:
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    height: "42px"
    padding: "0 18px"
  button-ghost-hover:
    backgroundColor: "{colors.panel-sunk}"
  field:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    height: "42px"
    padding: "0 12px"
  panel:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.panel}"
---

# Design System: Forflow

## Overview

**Creative North Star: "Braun Panel, less colour"**

A quiet instrument face after Dieter Rams' Braun product graphics: matte gray ground, white panels, graphite type, and one green key. Dense enough to see every application at once, calm enough to read as equipment rather than marketing.

**Key Characteristics:**
- One coloured element per screen: the primary action.
- Flat white panels on warm gray, separated by 1px rules.
- Small uppercase labels name panels and table columns.
- A dot grille is the only ornament.

## Colors

Graphite and warm grays, with a single green key and an orange error signal.

### Primary
- **Key Green** (`key`): the one primary action per screen (e.g. "Add endpoint"). Darkens to **Key Pressed** (`key-press`) on hover. Also the native `accent-color`.

### Neutral
- **Matte Ground** (`ground`): page background and the selected list row.
- **Panel White** (`panel`): panels, fields. **Sunk Panel** (`panel-sunk`): row and ghost-button hover.
- **Warm Rule** (`rule`): panel borders and section dividers. **Soft Rule** (`rule-soft`): row dividers inside lists and tables. **Field Stroke** (`field`): input borders.
- **Graphite** (`ink`): text, ghost-button stroke, focus ring. **Graphite 2** (`ink-2`): labels, metadata, secondary nav. **Graphite 3** (`ink-3`): placeholders, field hover stroke.
- **Grille Dot** (`grille`): the dot grille and scrollbar thumb.

### Signal
- **Error Rust** (`error`) text with an **Error Dot** (`error-dot`) 8px circle before it; also the invalid-field border.

### Named Rules
**The One Key Rule.** Green appears on exactly one control per screen, the primary action. "Create" holds the key on the Applications overview; "Add endpoint" and "Send message…" hold it on their sections. Nothing else is green.

## Typography

**Body Font:** Hanken Grotesk (with system-ui), weights 400/500/600.
**Mono Font:** JetBrains Mono (13px, ligatures off).

**Character:** A plain grotesk doing all the talking; mono only where the characters themselves are the data.

### Hierarchy
- **Headline** (600, 30px, 1.2; 24px under 800px): the selected record's name.
- **Title** (600, 18px): wordmark.
- **Body** (400, 15px, 1.5): everything else; 600 marks current nav and selected row.
- **Label** (600, 12px, 0.08em, uppercase, Graphite 2): panel headers and table column headers.
- **Mono** (400, 13px): URLs, IDs, and signing secrets only.

### Named Rules
**The Mono-Is-Data Rule.** JetBrains Mono is used for URLs, IDs, and signing secrets, and nothing else.
**The UTC Rule.** Dates render in UTC and say so ("Created (UTC)", "… UTC"). Counts and times use tabular numerals.

## Layout

App shell: a 248px white domain rail (sticky, full height, 1px Warm Rule right) beside the content column. The rail's 64px wordmark row lines up with the content's 64px breadcrumb bar, so one rule runs across the top. Content padded 28px 40px 40px, max 1240px, centered in the space beside the rail; the breadcrumb aligns to the same left edge. Panels pad 28px horizontally. Fields and their button sit in one row with a 10px gap.

Under 800px: the rail stacks on top (56px wordmark row, then the switcher and a wrapping row of sections), the breadcrumb hides, content pads 16px, and field rows stack vertically.

## Elevation & Depth

Flat. No shadows. Depth comes from tone (white panel on matte ground) and 1px rules.

## Shapes

Modest rounding: 10px on panels, 6px on controls. Borders are always 1px. Error dots are full circles.

## Components

### Buttons
- **Shape:** 42px tall, 6px radius, 600 15px text, 18px side padding.
- **Key:** green fill, white text; the one primary action.
- **Ghost:** 1px graphite stroke, transparent; Sunk Panel on hover.
- **Danger:** Error Rust fill, white text, darkens to `#872f0c` on hover. Only at the last step of a delete, never as a resting control. Disabled shows `not-allowed`.
- **States:** press nudges down 1px (80ms); disabled drops to 0.6 opacity with a progress cursor. Transitions are off under reduced motion.

### Icon buttons and tooltips
- **Icon button** (`.icon-btn`): authored 1.5px-stroke SVG, 18px. Quiet: 32px square, Graphite 2, Matte Ground and Graphite on hover or while its panel is open. Ghost (`.ghost`): 42px square with the 1px graphite stroke, beside 42px fields and in headers. Always an `aria-label`.
- **Tooltip** (`data-tip`): Graphite fill, white 500 13px text, 6px radius, 6px above the control; fades in on hover and keyboard focus (120ms). `.tip-end` right-aligns it at a row's right edge.
- **Copy feedback:** the copy icon turns to a check and the tooltip reads "Copied" for 1.5s; a visually hidden live region announces it.
- **Icons in use:** copy, check, trash (delete), circular arrow (rotate secret), eye (view attempts). Commit and cancel steps (Danger Delete, Cancel, Done) stay text.

### Inputs / Fields
- **Style:** 42px, 1px Field Stroke, white, 6px radius. Hover strokes Graphite 3; invalid strokes Error Rust.
- **Focus:** 2px graphite outline, 2px offset (global focus-visible).
- **Error:** plain-words message under the field with the orange dot.

### Cards / Containers
- **Panel:** white, 1px Warm Rule, 10px radius, no shadow. Header row carries a Label and a count.

### Lists and Tables
- Rows divided by Soft Rule; hover Sunk Panel. Table headers are Labels; the date column right-aligns.
- Selected list row: Matte Ground fill, name in 600. No side bar.

### Navigation
- **Domain rail:** inside an environment, an "Environment" Label and the environment switcher come first, then two sections: "Applications" (with count), which opens that environment's overview, and "API keys" (with count on its page). Under 800px they form a wrapping row, hidden while an application is open. On `/environments` the rail holds only "Environments" (with count). With an application open, a Soft Rule and an "Application" Label introduce the switcher, then the sections: Endpoints (with count) and Messages; on a delivery, an indented "Delivery" item with the mono short ID sits under Messages, which stays Graphite. Items are 36px, 6px radius, Graphite 2; hover Sunk Panel; current Matte Ground fill and Graphite 600. No side bar.
- **Switcher:** a native disclosure drawn as a 42px field with the environment or application name in 600 and a 1.5px-stroke chevron that turns on open. It opens in place to a 1px-ruled list (name, mono short ID) ending in "All environments" or "All applications". It closes after every navigation. Under 800px both switchers stack without Labels.
- **Breadcrumb:** Environments / environment / application / section / Delivery short ID; on an environment's overview, Environments / environment. Links in Graphite 2, separators in Grille Dot, current item Graphite 600.
- **Sections** live in the URL (`?tab=messages`, `&endpoint=` for the filter). A delivery opened from a filtered list carries `?endpoint=`, so the rail, breadcrumb, and "Back to messages" return to the same filter.
- **Routes:** everything lives under `/environments/{envId}/applications`, except `/environments/{envId}/api-keys`. `/` opens the first environment, or `/environments` when there is none.
- **Overview:** `/environments` and `/environments/{envId}/applications` share one panel (`#lib/Overview.svelte`): the headline, a one-line intro, the "New environment" or "New application" field with the key "Create", and a table of Name (600 link), ID, Created (UTC).

### Composer
- **Send message:** the Messages tab opens on what was delivered. A green "Send message…" key in the toolbar opens a Sunk Panel strip: a "Send message" Label and note, an "API key" password field (mono, `ff_…`, focused first while empty) with a hint linking to API keys, then a "Payload" mono JSON textarea prefilled with a sample, the key "Send message", a ghost Cancel, and a "Ctrl + Enter sends" hint. Escape cancels. On success the strip closes, focus returns to the trigger, and the toolbar says "Sent" with the short ID. The key stays in the field for the page's life (never stored or sent back by the server); errors mark the field they belong to (key: missing, 401, 404 other environment; payload: invalid JSON, null, 400).
- **Payload rows:** one-line mono summary truncated with an ellipsis; a native disclosure expands the pretty-printed JSON in a 1px-ruled block.
- **Delivery status:** a word, capitalized, never a coloured pill. Pending and Processing Graphite 2, Succeeded Graphite, Canceled Graphite 3, Failed Error Rust with the orange dot. Under 800px it moves under the payload line. No delivery shows a Graphite 3 dash. Styles are global (`.status` in `app.css`).
- **View attempts:** the last column of a delivery row holds a quiet eye icon button (tooltip "View attempts") linking to the delivery page. It keeps its column under 800px. Rows without a delivery leave it empty.
- **All endpoints view:** one row per delivery with an Endpoint column (mono, ellipsis); under 800px the URL joins the status under the payload line.

### Delivery page
- `/applications/{id}/deliveries/{deliveryId}`, inside the app shell. Header: "Delivery" headline, mono full ID and created date; a ghost "Back to messages" on the right (above the title under 800px).
- **Facts strip:** Labels over values in one wrapping row: Status, Endpoint (mono, takes the spare width), Attempts, then a status-dependent cell: "Next attempt (UTC)" for a pending delivery already tried, "Queued, not sent yet", "Sending now", or "Settled (UTC)" once final.
- **Payload:** Label with the mono short message ID, then the same one-line disclosure as message rows; the open JSON sits on Sunk Panel.
- **Attempts table:** newest first, columns #, Result, Time (UTC) with seconds. Result is "HTTP 200" in Graphite, or a failure in Error Rust with the orange dot (`.fail`): "HTTP 500", "Timed out", "DNS lookup failed", "Connection refused", "Invalid request", "Network error". No attempts shows the grille with a status-specific sentence.

### Dot Grille
- Radial dots (1.6px, Grille Dot) on an 8px pitch. Used only as the empty-state and error-page mark, decorative (`aria-hidden`).

### Signing secret
- **Reveal:** after "Add endpoint", a Sunk Panel strip under the add form; after a rotation, the same block inside that endpoint's row expansion. It shows a Label ("Endpoint added" or "Secret rotated"), the endpoint URL in mono (strip only; the row already shows it), and the `whsec_` secret in a read-only mono field, focused and selected, with a ghost copy icon (tooltip "Copy secret") beside it. A note says it is shown once (and, after a rotation, that the previous secret keeps signing for 24 hours). A quiet "Done" text button dismisses it and returns focus to the trigger. Escape does not dismiss it, and a reload does not bring it back.
- **Rotate:** a quiet rotate icon button (tooltip "Rotate secret") sits before the delete icon in the endpoint row, inline at every width. It expands that row in place: the row and a full-width cell under it turn Sunk Panel with no rule between them, holding a Label, the 24-hour overlap in plain words, a ghost "Rotate secret" commit, and a quiet Cancel. Escape cancels. No green: "Add endpoint" keeps the key.

### API keys
- `/environments/{envId}/api-keys`: headline, one-line intro, then a create row: "New API key" name field, "Expires after" native select (Choose…, 7/30/90/120 days; custom 1.5px chevron, placeholder in Graphite 3), and the key "Create key". Both are required; the error names the field.
- **Reveal:** after create, a Sunk Panel strip: "Key created" Label, the name in 600 with "Expires … UTC", the `ff_` key in a read-only mono field (focused, selected) with a ghost copy icon (tooltip "Copy key"), a shown-once note, and a quiet "Done" that returns focus to the name field.
- **Table:** Name (600, not a link), ID, Created (UTC), Expires (UTC). An expired key shows "Expired" with the orange dot before its date (stacked above it under 800px). Under 800px ID and Created hide.
- **Revoke:** the endpoint-row pattern: a quiet trash icon (tooltip "Revoke key…") arms the row; Danger "Revoke" and Cancel; Escape cancels.

### Destructive actions
- **Endpoint row:** a quiet trash icon button (tooltip "Delete") arms the row (Matte Ground fill). Above 800px the action cell reserves the armed pair's width so columns never shift. Confirm (Danger) appears to its left and Cancel takes the trigger's spot, so a double click cancels. Escape cancels.
- **Environment row:** on `/environments`, a quiet trash icon (tooltip "Delete…") ends each row. It expands the row in place like Rotate: Sunk Panel row and full-width cell with a "Delete environment" Label, a note that its applications and endpoints go with it, pending deliveries are canceled and history stays, then the exact-name field, the Danger "Delete environment" (enabled on a match) and a ghost Cancel. Escape cancels; one row open at a time.
- **Application:** a ghost trash icon (tooltip "Delete application…") sits beside the ghost copy-ID icon in the header. It opens a Sunk Panel strip under the header that names what goes with it (endpoint count) and asks for the exact name before the Danger button enables. The server checks the name too.

## Do's and Don'ts

### Do:
- **Do** give each screen exactly one green key, and make it the primary action.
- **Do** separate surfaces with 1px rules and tone, not shadows.
- **Do** set URLs and IDs in mono, everything else in Hanken Grotesk.
- **Do** show dates in UTC, labelled as such.
- **Do** pair every error with the orange dot and plain wording beside the field.

### Don't:
- **Don't** use green for links, status, selection, or decoration.
- **Don't** add ornament beyond the dot grille, and don't use the grille outside empty or error states.
- **Don't** add drop shadows or radii other than 10px and 6px.
