# IbbyLabs kit

Version **1.4.2**. The shared design system for every IbbyLabs site, lifted from the
ibbylabs.dev v3 design: dark wall, color only from the light a project casts,
glass on the nav and controls only, Funnel Display with the system text face,
honest status, and a contact ending.

`index.html` is the specimen. Open it on a phone and use the picker to see each
project's accent.

## Files

- `fonts.css`: the Funnel faces and their metric-matched fallbacks. Loads from `../fonts/`.
- `tokens.css`: color, type, spacing, corners, glass, shadows, motion, focus, and the per-project presets.
- `components.css`: base styles, glass, nav bar with its phone menu, buttons, glass control, project row, status pill, card, status bars, contact close, footer.
  Added in 1.1.0, from the Uptime Tracker: notices, sticky toolbar with search, segmented filter with counts, scroll rows and chips,
  section head, select, panel, list rows with row-size day bars, icon buttons, sheet, facts grid, copy box, tabs, data table, tags,
  meta line, skeleton blocks, glossary, form fields (inputs, date and time, choice tiles, check rows), plain and danger buttons,
  reading layout with contents list, and footer site links.
- `status-strip.css` and `status-strip.js`: the bucketed, scrubbable status strip. Added in 1.4.0, see below.

## Using it in a project

Vendor a pinned copy. Never hotlink ibbylabs.dev, so a change to the site can't
break another project.

1. Copy `kit/`, `fonts/` and `images/ibbylabs-mark-60.png` into the project, keeping that layout.
2. Load the CSS in this order, then your own:

   ```html
   <meta name="color-scheme" content="dark" />
   <link rel="preload" href="./fonts/funnel-display-latin.woff2" as="font" type="font/woff2" crossorigin />
   <link rel="stylesheet" href="./kit/fonts.css" />
   <link rel="stylesheet" href="./kit/tokens.css" />
   <link rel="stylesheet" href="./kit/components.css" />
   <link rel="stylesheet" href="./app.css" />
   ```

3. Set the project on the root: `<html data-project="xrdb">`. That sets `--accent`
   and the light pair `--la` / `--lb`. Presets: `ibbylabs`, `xrdb`, `watchden`,
   `watchmuse`, `watchbridge`, `relay`, `uptime`, `subtranslate` (added in 1.3.0).
4. Build your own hero. Use the tokens; copy markup for the shared parts from `index.html`.
5. Note the kit version you copied in the project's README. To update, copy the
   new files over and check the specimen against your pages.

## Phone menu

Under 380px a nav bar button whose label sits in `<span class="btn-label">` drops to its icon; give that link an `aria-label` so it keeps a name. Buttons without a `.btn-label` keep their text (1.4.1).


Added in 1.2.0. Under 760px `.nav-links` hide, so every nav bar carries a menu button and a panel with the same links, inside `.nav-shell`:

```html
<button class="icon-btn tint nav-menu-btn" type="button" aria-expanded="false" aria-controls="nav-menu" aria-label="Menu">
  <svg class="i-open" aria-hidden="true"><use href="#i-menu"/></svg><svg class="i-shut" aria-hidden="true"><use href="#i-close"/></svg>
</button>
<!-- after </nav>, still inside .nav-shell -->
<div class="nav-menu" id="nav-menu" hidden><ul><li><a href="#projects">Projects</a></li></ul></div>
```

and this script once per page:

```js
(() => {
  const btn = document.querySelector(".nav-menu-btn");
  const menu = btn && document.getElementById(btn.getAttribute("aria-controls"));
  if (!menu) return;
  const set = (on) => {
    menu.hidden = !on;
    btn.setAttribute("aria-expanded", String(on));
    btn.setAttribute("aria-label", on ? "Close menu" : "Menu");
  };
  btn.addEventListener("click", () => set(menu.hidden));
  menu.addEventListener("click", (e) => { if (e.target.closest("a")) set(false); });
  document.addEventListener("click", (e) => { if (!menu.hidden && !e.target.closest(".nav-shell")) set(false); });
  addEventListener("keydown", (e) => { if (e.key === "Escape" && !menu.hidden) { set(false); btn.focus(); } });
  matchMedia("(min-width: 761px)").addEventListener("change", (m) => { if (m.matches) set(false); });
})();
```

## Status strip

Added in 1.4.0. A row of state bars over time that always fits its width. Items are grouped into as many bars as fit (4px minimum, 2px gap, 90 at most), and each bar shows its worst item: down, then degraded, recovering, maintenance, up, no data. Press and drag along it to scrub, tap a bar, or focus it and use the arrow keys, Home, End and Page Up/Down. Escape clears. A callout above the bars shows the range at rest and the selected bar while scrubbing.

The touch track is always at least 44px tall; set `--bar-h` on `.status-strip-track` to change the bar height inside it (36px by default, 1.4.1).

Load `status-strip.css` after `components.css`, then:

```js
import { createStatusStrip } from "./kit/status-strip.js";

const strip = createStatusStrip(document.getElementById("checks"), {
  items,                 // oldest first: { time, state, value?, end? }, any extra fields kept
  label: "Recent checks, oldest left, newest right",
  labels: {              // every key optional
    range: (startMs, endMs) => "18:00 to 18:08",
    state: (state) => "Down",
    count: (n) => `${n} checks`,
    value: (v) => (v ? `avg ${Math.round(v.avg)} ms` : ""),   // v is { min, max, avg } or null
    summary: (items) => `${items.length} checks`
  },
  minBarPx: 4, gapPx: 2, maxBars: 90,
  onSelect: (bucket) => {}  // { index, items, worst, state, counts, start, end, value } or null
});

strip.update({ items });  // a new items array clears the selection
strip.select(3);          // or null
strip.destroy();
```

`state` is one of `UP`, `DOWN`, `DEGRADED`, `RECOVERING`, `MAINTENANCE`, `UNKNOWN`; anything else reads as `UNKNOWN`. `bucketCount` and `bucketItems` are exported for server-side or test use. The strip is one `role="slider"` element whose value text names the selected bar, so screen readers get the same callout. With reduced motion the dimming does not animate.

## Rules that come with it

- Sheet titles wrap anywhere, so an unbroken name never pushes Close off the sheet (1.4.2).
- Buttons never run past their column (1.4.2): `.btn` and `.acts` links have `max-width: 100%` and wrap a long label onto more lines. For one line, add `.btn-one-line` and put the label in a `<span>`; it ends in an ellipsis. Keep the full name in `aria-label` when the visible label is shortened.

- Ink (`.btn-ink`) is the one primary button. The accent is for the light and glyph tiles, not for text or buttons.
- Glass goes on the nav bar and floating controls. Cards and rows stay opaque.
- The footer carries "Developed by IbbyLabs" with the iL mark, plus Discord, DM and Ko-fi through the `*.ibbylabs.dev` links.
- The scroll edge (`.edge`) needs one line of script to toggle `.on` once the page scrolls.
- Status shows only what the public Uptime Tracker feed publishes.
- The sticky toolbar is opaque, not glass, because rows scroll under it. Set `--toolbar-top` (and `--toolbar-top-sm` under 760px) to clear your nav bar.
- The sheet is markup and styles only. Your script handles focus, Escape, the scrim click and the scroll lock; the specimen shows one way. Give the sheet `tabindex="-1"`: a pointer open focuses the sheet itself, a keyboard open (click `detail === 0`) focuses Close, so the ring shows only for keyboard users.
- `.show-sm` and `.hide-sm` show or hide anything at the 760px phone break.
- Anything that scrolls sideways uses `.scroll-row`. It runs out to the screen edge with negative margins equal to the page gutter, keeps the gutter as padding and scroll-padding so the first item lines up with the page, lets the next item peek in, and fades only at the screen edge. Put it directly in a `.wrap` column; inside a padded box, set `--bleed` to that padding. A grid that only scrolls on phones can keep its own layout above 760px and switch to `.scroll-row` below.

Each project's accent is its color in the ibbylabs.dev projects list.
