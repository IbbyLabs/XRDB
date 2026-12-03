// IbbyLabs kit 1.4.2: status strip. A bucketed, scrubbable bar chart of states over time. No dependencies.

const SEVERITY = { UNKNOWN: 0, UP: 1, MAINTENANCE: 2, RECOVERING: 3, DEGRADED: 4, DOWN: 5 };
const STATE_LABELS = { UP: "Up", DOWN: "Down", DEGRADED: "Degraded", RECOVERING: "Recovering", MAINTENANCE: "Maintenance", UNKNOWN: "No data" };

export function normalizeState(state) {
  const key = String(state ?? "").toUpperCase();
  return key in SEVERITY ? key : "UNKNOWN";
}

const toMs = (t) => (t instanceof Date ? t.getTime() : typeof t === "number" ? t : Date.parse(String(t ?? "")));

// Bars that fit `widthPx`, never more than the items or `maxBars`.
export function bucketCount(itemCount, widthPx, { minBarPx = 4, gapPx = 2, maxBars = 90 } = {}) {
  if (!itemCount) return 0;
  const fit = Number.isFinite(widthPx) && widthPx > 0
    ? Math.max(1, Math.floor((widthPx + gapPx) / (minBarPx + gapPx)))
    : maxBars;
  return Math.min(itemCount, fit, maxBars);
}

// Splits items, oldest first, into `count` contiguous buckets of near-equal size.
// A bucket's state is its worst item's state: DOWN > DEGRADED > RECOVERING > MAINTENANCE > UP > UNKNOWN.
export function bucketItems(items, count) {
  const list = Array.isArray(items) ? items : [];
  const n = Math.min(Math.max(0, count | 0), list.length);
  const buckets = [];
  for (let i = 0; i < n; i += 1) {
    const from = Math.floor((i * list.length) / n);
    const to = Math.floor(((i + 1) * list.length) / n);
    const members = list.slice(from, to);
    let worst = members[0];
    const counts = {};
    const values = [];
    for (const item of members) {
      const state = normalizeState(item?.state);
      counts[state] = (counts[state] ?? 0) + 1;
      if (SEVERITY[state] > SEVERITY[normalizeState(worst?.state)]) worst = item;
      if (typeof item?.value === "number" && Number.isFinite(item.value)) values.push(item.value);
    }
    const last = members[members.length - 1];
    buckets.push({
      index: i,
      from,
      items: members,
      worst,
      state: normalizeState(worst?.state),
      counts,
      start: toMs(members[0]?.time),
      end: toMs(last?.end ?? last?.time),
      value: values.length
        ? { min: Math.min(...values), max: Math.max(...values), avg: values.reduce((a, b) => a + b, 0) / values.length }
        : null
    });
  }
  return buckets;
}

const defaultTime = (ms) => (Number.isFinite(ms)
  ? new Date(ms).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
  : "");

const DEFAULT_LABELS = {
  range: (start, end) => (start === end || !Number.isFinite(end) ? defaultTime(start) : `${defaultTime(start)} to ${defaultTime(end)}`),
  state: (state) => STATE_LABELS[state] ?? state,
  value: (value) => (value ? String(Math.round(value.avg)) : ""),
  count: (n) => (n === 1 ? "1 item" : `${n} items`),
  summary: (items) => (items.length === 1 ? "1 item" : `${items.length} items`)
};

function el(tag, className, parent) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (parent) parent.appendChild(node);
  return node;
}

// createStatusStrip(root, options) renders into `root` and returns { update, select, destroy }.
// options: items, label, labels { range, state, value, count, summary }, minBarPx, gapPx, maxBars, onSelect(bucket|null).
export function createStatusStrip(root, options = {}) {
  let opts = { minBarPx: 4, gapPx: 2, maxBars: 90, label: "Status over time", ...options };
  let labels = { ...DEFAULT_LABELS, ...opts.labels };
  let items = Array.isArray(opts.items) ? opts.items : [];
  let buckets = [];
  let selected = null;
  let width = 0;
  let scrub = null;

  root.classList.add("status-strip");
  root.replaceChildren();
  const callout = el("div", "status-strip-callout", root);
  const calloutTime = el("span", "status-strip-callout-time", callout);
  const calloutState = el("span", "status-strip-callout-state", callout);
  const calloutMeta = el("span", "status-strip-callout-meta", callout);
  callout.setAttribute("aria-hidden", "true");
  const track = el("div", "status-strip-track", root);
  track.setAttribute("role", "slider");
  track.tabIndex = 0;

  const bucketText = (b) => [labels.range(b.start, b.end), labels.state(b.state), labels.count(b.items.length), labels.value(b.value)]
    .filter(Boolean).join(", ");

  function paintCallout() {
    const b = selected == null ? null : buckets[selected];
    root.classList.toggle("has-selection", Boolean(b));
    if (!b) {
      calloutTime.textContent = labels.summary(items);
      calloutState.textContent = "";
      calloutState.removeAttribute("data-state");
      calloutMeta.textContent = "";
      callout.style.removeProperty("--x");
      return;
    }
    calloutTime.textContent = labels.range(b.start, b.end);
    calloutState.textContent = labels.state(b.state);
    calloutState.dataset.state = b.state;
    calloutMeta.textContent = [labels.count(b.items.length), labels.value(b.value)].filter(Boolean).join(" · ");
    const bar = track.children[selected];
    const center = bar ? bar.offsetLeft + bar.offsetWidth / 2 : 0;
    const max = Math.max(0, track.clientWidth - callout.offsetWidth);
    callout.style.setProperty("--x", `${Math.min(max, Math.max(0, center - callout.offsetWidth / 2))}px`);
  }

  function paintAria() {
    track.setAttribute("aria-label", opts.label);
    track.setAttribute("aria-valuemin", "1");
    track.setAttribute("aria-valuemax", String(Math.max(1, buckets.length)));
    track.setAttribute("aria-valuenow", String(selected == null ? buckets.length : selected + 1));
    track.setAttribute("aria-valuetext", selected == null ? labels.summary(items) : bucketText(buckets[selected]));
  }

  function render() {
    const count = bucketCount(items.length, width, opts);
    const keepFrom = selected == null ? null : buckets[selected]?.from;
    buckets = bucketItems(items, count);
    track.style.setProperty("--n", String(Math.max(1, buckets.length)));
    track.style.setProperty("--gap", `${opts.gapPx}px`);
    track.replaceChildren(...buckets.map((b) => {
      const bar = document.createElement("span");
      bar.className = "status-strip-bar";
      bar.dataset.state = b.state;
      return bar;
    }));
    selected = keepFrom == null ? null : Math.max(0, buckets.findIndex((b) => keepFrom >= b.from && keepFrom < b.from + b.items.length));
    paintSelection(keepFrom != null);
  }

  function paintSelection(notify = true) {
    [...track.children].forEach((bar, i) => bar.classList.toggle("is-selected", i === selected));
    paintCallout();
    paintAria();
    if (notify) opts.onSelect?.(selected == null ? null : buckets[selected]);
  }

  function select(index) {
    const next = index == null || !buckets.length ? null : Math.min(buckets.length - 1, Math.max(0, index));
    if (next === selected) return;
    selected = next;
    paintSelection();
  }

  const indexAt = (clientX) => {
    const rect = track.getBoundingClientRect();
    return Math.floor(((clientX - rect.left) / Math.max(1, rect.width)) * buckets.length);
  };

  function onPointerDown(e) {
    if (!buckets.length || (e.pointerType === "mouse" && e.button !== 0)) return;
    const index = Math.min(buckets.length - 1, Math.max(0, indexAt(e.clientX)));
    scrub = { id: e.pointerId, startIndex: index, wasSelected: index === selected, moved: false };
    track.setPointerCapture?.(e.pointerId);
    select(index);
  }
  function onPointerMove(e) {
    if (!scrub || e.pointerId !== scrub.id) return;
    const index = indexAt(e.clientX);
    if (index !== scrub.startIndex) scrub.moved = true;
    select(index);
  }
  function onPointerUp(e) {
    if (!scrub || e.pointerId !== scrub.id) return;
    if (e.type === "pointerup" && !scrub.moved && scrub.wasSelected) select(null);
    scrub = null;
  }
  function onKeyDown(e) {
    if (!buckets.length) return;
    const step = { ArrowLeft: -1, ArrowRight: 1, ArrowDown: -1, ArrowUp: 1 }[e.key];
    const from = selected ?? buckets.length;
    let next;
    if (step) next = selected == null ? buckets.length - 1 : from + step;
    else if (e.key === "PageUp" || e.key === "PageDown") next = from + (e.key === "PageUp" ? 1 : -1) * Math.max(1, Math.round(buckets.length / 10));
    else if (e.key === "Home") next = 0;
    else if (e.key === "End") next = buckets.length - 1;
    else if (e.key === "Escape" && selected != null) next = null;
    else return;
    e.preventDefault();
    select(next);
  }

  track.addEventListener("pointerdown", onPointerDown);
  track.addEventListener("pointermove", onPointerMove);
  track.addEventListener("pointerup", onPointerUp);
  track.addEventListener("pointercancel", onPointerUp);
  track.addEventListener("keydown", onKeyDown);

  const measure = () => {
    const next = track.clientWidth;
    if (next === width) return;
    width = next;
    render();
  };
  const observer = typeof ResizeObserver === "function" ? new ResizeObserver(measure) : null;
  observer?.observe(track);
  width = track.clientWidth;
  render();

  return {
    update(nextOptions = {}) {
      const itemsChanged = "items" in nextOptions && nextOptions.items !== items;
      opts = { ...opts, ...nextOptions };
      labels = { ...DEFAULT_LABELS, ...opts.labels };
      if (itemsChanged) {
        items = Array.isArray(nextOptions.items) ? nextOptions.items : [];
        selected = null;
        render();
        opts.onSelect?.(null);
      } else {
        render();
      }
    },
    select,
    get buckets() { return buckets; },
    get selected() { return selected == null ? null : buckets[selected]; },
    destroy() {
      observer?.disconnect();
      track.removeEventListener("pointerdown", onPointerDown);
      track.removeEventListener("pointermove", onPointerMove);
      track.removeEventListener("pointerup", onPointerUp);
      track.removeEventListener("pointercancel", onPointerUp);
      track.removeEventListener("keydown", onKeyDown);
      root.replaceChildren();
      root.classList.remove("status-strip", "has-selection");
    }
  };
}
