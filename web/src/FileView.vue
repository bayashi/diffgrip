<script setup lang="ts">
import type { ThemedToken } from "shiki/core";
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, triggerRef, watch } from "vue";
import { api, type FilePart, type Line, type Pair, type Scope } from "./api";
import CopyButton from "./CopyButton.vue";
import { hasEditor } from "./editor";
import { errorText } from "./errors";
import { highlightLines, type Colors } from "./highlight";
import { isSvg } from "./binary";
import RenderedMarkdown from "./RenderedMarkdown.vue";
import RenderedSvg from "./RenderedSvg.vue";
import { isMarkdown, rendering } from "./render";
import { linesText, parseLines, type LineRange } from "./lines";
import type { ViewerPlace } from "./places";
import { row as rowSize } from "./text";

// The parent gives every file its own key, so the file does not change while this is open.
const props = defineProps<{
  repo: string;
  scope: Scope;
  /** The branch or commit that the content is from. Empty for the working directory. */
  at?: string;
  pair?: Pair;
  path: string;
  editBinary: boolean;
  oldPath?: string;
  /** Changes when the file should be read again. */
  stamp: unknown;
  chosen?: LineRange;
  /** Where it was before the person went to another session. Counts only at the start. */
  was?: ViewerPlace;
}>();
const emit = defineEmits<{ close: []; open: [path: string]; choose: [lines?: LineRange]; edit: [line: number] }>();

const BUFFER = 80; // rows above and below the screen
const CHUNK = 200; // rows
const KEEP = 5; // chunks to keep on each side of the screen

interface Chunk { lines: Line[]; parts?: ThemedToken[][] }
const chunks = shallowRef(new Map<number, Chunk>());
const colors = new Map<number, Colors>(); // chunk → how colors go on after it
const info = shallowRef<Omit<FilePart, "lines" | "start">>();
const error = ref("");

const scroller = ref<HTMLElement>();
const top = ref(0);
const height = ref(0);

// Long lines wrap, so rows differ in height. A row counts as ROW high until it
// was on the page once. Only what is higher than that is kept.
let ROW = rowSize.value; // pixels of a row that does not wrap
const extra = new Map<number, Map<number, number>>(); // chunk → row → pixels above ROW
const sums = new Map<number, number>(); // chunk → all of its extra pixels
const measured = ref(0); // changes with the two above
const extraOf = (n: number) => extra.get(Math.floor(n / CHUNK))?.get(n) ?? 0;
function setExtra(n: number, px: number) {
  const i = Math.floor(n / CHUNK);
  const rows = extra.get(i) ?? new Map<number, number>();
  sums.set(i, (sums.get(i) ?? 0) + px - (rows.get(n) ?? 0));
  if (px) rows.set(n, px);
  else rows.delete(n);
  extra.set(i, rows);
}
function offsetOf(n: number) {
  void measured.value;
  const chunk = Math.floor(n / CHUNK);
  let y = n * ROW;
  for (const [i, px] of sums) if (i < chunk) y += px;
  for (const [row, px] of extra.get(chunk) ?? []) if (row < n) y += px;
  return y;
}
function rowAt(y: number) {
  void measured.value;
  let i = 0;
  for (const end = Math.ceil((info.value?.total ?? 0) / CHUNK); i < end; i++) {
    const px = CHUNK * ROW + (sums.get(i) ?? 0);
    if (y < px) break;
    y -= px;
  }
  let n = i * CHUNK;
  if (!sums.get(i)) return n + Math.floor(y / ROW);
  for (; n < (i + 1) * CHUNK - 1; n++) {
    y -= ROW + extraOf(n);
    if (y < 0) break;
  }
  return n;
}
const first = computed(() => Math.max(0, rowAt(top.value) - BUFFER));
const last = computed(() => Math.min(info.value?.total ?? Infinity, rowAt(top.value + height.value) + 1 + BUFFER));
const rows = computed(() => {
  const list: { n: number; line?: Line; parts?: ThemedToken[] }[] = [];
  if (!info.value) return list;
  for (let n = first.value; n < last.value; n++) {
    const c = chunks.value.get(Math.floor(n / CHUNK));
    list.push({ n, line: c?.lines[n % CHUNK], parts: c?.parts?.[n % CHUNK] });
  }
  return list;
});
/** Both numbers are useful only when the two sides differ. */
const twoSides = computed(() => ["modified", "renamed"].includes(info.value?.status ?? ""));
// The rendered file has only the new side.
const canRender = computed(() => (isMarkdown(props.path) || isSvg(props.path)) && !(info.value && (info.value.status === "deleted" || info.value.binary || info.value.tooLarge || !info.value.total)));
const rendered = ref<{ top: () => number }>();
if (props.was) rendering.value = props.was.rendered !== undefined;
const digits = computed(() => String(info.value?.total ?? 0).length);

let closed = false;
let stale = false; // something may have edited the file
let busy = false;
async function load() {
  if (busy) return;
  busy = true;
  try {
    for (;;) {
      const from = Math.floor(first.value / CHUNK);
      const to = Math.floor(Math.max(first.value, last.value - 1) / CHUNK);
      const need: number[] = [];
      for (let i = from; i <= to; i++) if (stale || !chunks.value.has(i)) need.push(i);
      if (!need.length || (info.value && !info.value.total && !stale)) break;
      stale = false;
      const start = need[0]!;
      const count = Math.min(need.at(-1)! - start + 1, 10);
      const { lines, start: at, ...rest } = await api.lines(props.repo, props.scope, props.path, props.oldPath, start * CHUNK, count * CHUNK, props.pair);
      if (closed) return;
      if (rest.version !== info.value?.version) {
        chunks.value.clear();
        colors.clear();
      }
      info.value = rest;
      error.value = "";
      if (at === start * CHUNK)
        for (let i = 0; i * CHUNK < lines.length; i++) {
          if (!chunks.value.has(start + i)) chunks.value.set(start + i, { lines: lines.slice(i * CHUNK, (i + 1) * CHUNK) });
        }
      for (const i of chunks.value.keys()) if (i < from - KEEP || i > to + KEEP) chunks.value.delete(i);
      triggerRef(chunks);
      if (!rest.total) break;
      // A file that became shorter moves the screen. Let the browser do that first.
      if (at !== start * CHUNK) {
        await new Promise(requestAnimationFrame);
        measure();
      }
    }
  } catch (e) {
    if (closed) return;
    error.value = errorText(e);
  } finally {
    busy = false;
  }
  void paint();
}

let painting = false;
/** Colors the loaded chunks in order, because each one goes on from the one before it. */
async function paint() {
  if (painting) return;
  painting = true;
  try {
    for (;;) {
      const next = [...chunks.value].filter(([, c]) => !c.parts).sort(([a], [b]) => a - b)[0];
      if (!next || closed) break;
      const [i, c] = next;
      const result = await highlightLines(props.path, c.lines, colors.get(i - 1));
      if (!result) break; // unknown language
      if (chunks.value.get(i) !== c) continue; // replaced meanwhile
      c.parts = result.tokens;
      colors.set(i, result.after);
      triggerRef(chunks);
      await new Promise((done) => setTimeout(done)); // keep scrolling smooth
    }
  } catch (e) {
    console.warn("Highlighting failed", props.path, e); // plain text stays readable
  } finally {
    painting = false;
  }
}

const drawn = ref<HTMLElement>();
let width = 0;
let fitting = false;
let again = false;
/** Fits once more when rows were drawn meanwhile, because the screen has its right place only after a fit. */
async function fit() {
  again = true;
  if (fitting) return;
  fitting = true;
  while (again) {
    again = false;
    await fitRows();
  }
  fitting = false;
}
/** Reads the heights of the drawn rows. The row at the top of the screen, or the end of the file, stays where it is. */
async function fitRows() {
  const box = scroller.value;
  if (!box || !drawn.value) return;
  const at = rowAt(box.scrollTop);
  const inside = box.scrollTop - offsetOf(at);
  const atEnd = at > 0 && box.scrollTop + box.clientHeight >= box.scrollHeight - 1;
  let changed = false;
  if (box.clientWidth !== width) {
    width = box.clientWidth;
    changed = extra.size > 0;
    extra.clear();
    sums.clear();
  }
  for (const el of drawn.value.children as HTMLCollectionOf<HTMLElement>) {
    if (el.dataset.row === undefined) continue; // not loaded yet
    const n = Number(el.dataset.row);
    const px = el.offsetHeight - ROW;
    if (px === extraOf(n)) continue;
    setExtra(n, px);
    changed = true;
  }
  if (!changed) return;
  measured.value++;
  await nextTick();
  const to = aim !== undefined ? aimAt(aim) : atEnd ? offsetOf(info.value?.total ?? 0) - box.clientHeight : offsetOf(at) + Math.min(inside, ROW + extraOf(at) - 1);
  if (Math.abs(box.scrollTop - to) >= 1) box.scrollTop = to;
  measure();
}

const numberOf = (l?: Line) => (twoSides.value ? l?.new : (l?.new ?? l?.old)) || 0;
const isChosen = (l?: Line) => !!marked.value && numberOf(l) >= marked.value.from && numberOf(l) <= marked.value.to;
let aim: number | undefined; // row to keep in sight until the person scrolls
/** Where the screen starts when a row is a third of the way down. */
function aimAt(row: number) {
  const free = offsetOf(info.value?.total ?? 0) - height.value;
  return Math.max(0, Math.min(free, offsetOf(row) - Math.floor(height.value / 3)));
}
let jumps = 0;
async function jump(to: LineRange) {
  const id = ++jumps;
  rendering.value = false; // it has no line numbers
  const find = (line: number) => api.lines(props.repo, props.scope, props.path, props.oldPath, 0, 1, props.pair, line);
  try {
    const [a, b] = await Promise.all([find(to.from), to.to > to.from ? find(to.to) : undefined]);
    if (closed || id !== jumps || !scroller.value) return false;
    if (numberOf(a.lines[0]) !== to.from) {
      emit("choose", undefined);
      return false;
    }
    emit("choose", { from: to.from, to: b ? numberOf(b.lines[0]) : to.to }); // a range ends at the last line
    aim = a.start;
    scroller.value.scrollTop = aimAt(a.start);
    measure();
    return true;
  } catch (e) {
    if (!closed) error.value = errorText(e);
    return false;
  }
}
function place(): ViewerPlace {
  const y = scroller.value?.scrollTop ?? 0;
  const row = rowAt(y);
  return { row, inside: y - offsetOf(row), rendered: rendered.value?.top() };
}
defineExpose({ jump, place });
const release = () => (aim = undefined);
const dragged = ref<LineRange>();
const marked = computed(() => dragged.value ?? props.chosen);
let drag: AbortController | undefined;
function pick(e: PointerEvent, l?: Line) {
  const n = numberOf(l);
  if (!n || e.button) return;
  jumps++;
  const c = props.chosen;
  const extend = e.shiftKey && !!c;
  const anchor = extend ? (n < c.from ? c.to : c.from) : n;
  const range = (to: number) => ({ from: Math.min(anchor, to), to: Math.max(anchor, to) });
  let moved = false;
  dragged.value = range(n);
  drag?.abort();
  drag = new AbortController();
  const on = { signal: drag.signal };
  const end = () => {
    drag?.abort();
    dragged.value = undefined;
  };
  window.addEventListener("pointermove", (m) => {
    const row = document.elementFromPoint(m.clientX, m.clientY)?.closest<HTMLElement>(".row")?.dataset.row;
    const to = row === undefined ? 0 : numberOf(chunks.value.get(Math.floor(Number(row) / CHUNK))?.lines[Number(row) % CHUNK]);
    if (!to || (to === n && !moved)) return;
    moved = true;
    dragged.value = range(to);
  }, on);
  window.addEventListener("pointerup", () => {
    const to = dragged.value;
    end();
    emit("choose", !moved && !extend && c?.from === n && c.to === n ? undefined : to);
  }, on);
  window.addEventListener("pointercancel", end, on);
  window.addEventListener("keydown", (k) => k.key === "Escape" && end(), on);
}
onBeforeUnmount(() => drag?.abort());
function edit() {
  let line = props.chosen?.from ?? 0;
  const total = info.value?.total ?? 0;
  for (let n = rowAt(top.value); !line && n < total; n++) {
    const l = chunks.value.get(Math.floor(n / CHUNK))?.lines[n % CHUNK];
    if (!l) break;
    line = l.new ?? 0;
  }
  emit("edit", line || 1);
}
const wanted = ref("");
async function go() {
  const to = parseLines(wanted.value);
  if (!to || !(await jump(to))) return; // the number stays, to be corrected
  wanted.value = "";
  scroller.value?.focus({ preventScroll: true });
}
watch(rows, () => void fit(), { flush: "post" });
watch(rowSize, async (px) => {
  const at = rowAt(top.value);
  ROW = px;
  extra.clear();
  sums.clear();
  measured.value++;
  await nextTick();
  if (scroller.value) scroller.value.scrollTop = aim === undefined ? offsetOf(at) : aimAt(aim);
  measure();
  void fit();
});

function measure() {
  if (!scroller.value) return;
  top.value = scroller.value.scrollTop;
  height.value = scroller.value.clientHeight;
}
let resizes: ResizeObserver | undefined;
onMounted(() => {
  measure();
  resizes = new ResizeObserver(() => {
    measure();
    void fit();
  });
  resizes.observe(scroller.value!);
  scroller.value!.focus({ preventScroll: true }); // the arrow and Page keys scroll
  const { was } = props;
  void load().then(async () => {
    if (!info.value?.total) return;
    if (was) {
      await nextTick(); // the rows give it its height
      if (scroller.value) scroller.value.scrollTop = offsetOf(was.row) + was.inside;
      measure();
    } else if (props.chosen) void jump(props.chosen);
  });
});
onBeforeUnmount(() => {
  closed = true;
  resizes?.disconnect();
});
watch([first, last], () => void load());
watch(() => props.stamp, () => {
  stale = true;
  void load();
});
</script>

<template>
  <section class="viewer" :aria-label="path">
    <header class="file-head">
      <button class="back" @click="emit('close')">&lt; Back</button>
      <span class="path"><template v-if="oldPath">{{ oldPath }} → </template>{{ path }}<template v-if="marked">:{{ linesText(marked) }}</template></span>
      <form v-if="info?.total" @submit.prevent="go">
        <input v-model="wanted" class="go" placeholder="Go to line" aria-label="Go to line" title="A line or a range, such as 120 or 120-135" pattern="\s*[Ll]?\d{1,9}(\s*-\s*[Ll]?\d{1,9})?\s*" autocomplete="off" spellcheck="false" />
      </form>
      <CopyButton icon short label="Path" :text="() => path" />
      <button v-if="hasEditor && info && info.status !== 'deleted' && (editBinary || !info.binary)" class="open-file" @click="edit">Open in Editor</button>
      <label v-if="canRender" class="to-render"><input v-model="rendering" type="checkbox" /> Render</label>
      <span class="space" />
      <!-- The changes of a file that is too large are not known. -->
      <span v-if="info && (info.status || !info.tooLarge)" class="tag" :class="info.status">{{ info.status ?? (info.ignored ? "ignored" : "unchanged") }}</span>
      <span v-if="at && !info?.ignored" class="stat">at <span :class="{ ref: scope === 'branch' }">{{ at }}</span></span>
      <span v-if="info?.total && !twoSides" class="stat">{{ info.total.toLocaleString("en-US") }} {{ info.total === 1 ? "line" : "lines" }}</span>
    </header>
    <div v-if="error" class="error" role="alert"><strong>Could not load this file</strong><p>{{ error }}</p></div>
    <p v-if="info?.note" class="note">{{ info.note }}</p>
    <p v-if="info?.binary" class="note">Binary file</p>
    <p v-else-if="info?.tooLarge" class="note">This file is larger than 50 MB.</p>
    <p v-else-if="info && !info.total" class="note">Empty file</p>
    <div class="content">
    <!-- Hidden but still laid out under the rendered file, because the height of its rows is measured. -->
    <div ref="scroller" class="lines" :class="{ covered: canRender && rendering }" tabindex="0" @scroll.passive="measure" @wheel.passive="release" @pointerdown="release" @keydown="release">
      <div v-if="info?.total" class="all-rows" :style="{ height: `${offsetOf(info.total)}px`, '--digits': digits }">
        <div ref="drawn" :style="{ transform: `translateY(${offsetOf(first)}px)` }">
          <div v-for="r in rows" :key="r.n" class="row" :class="[r.line?.kind, { chosen: isChosen(r.line) }]" :data-row="r.line && r.n" :style="r.line ? undefined : { height: `${ROW + extraOf(r.n)}px` }">
            <span v-if="twoSides" class="num">{{ r.line?.old }}</span>
            <span class="num pick" @mousedown.prevent @pointerdown="pick($event, r.line)">{{ numberOf(r.line) || "" }}</span>
            <span class="code"><span class="sign">{{ r.line?.kind === "add" ? "+" : r.line?.kind === "del" ? "-" : " " }}</span><template
                v-if="r.parts"
              ><span v-for="(t, i) in r.parts" :key="i" class="tok" :style="t.htmlStyle">{{ t.content }}</span></template
              ><template v-else>{{ r.line?.text }}</template></span>
          </div>
        </div>
      </div>
    </div>
    <RenderedSvg v-if="canRender && rendering && isSvg(path)" ref="rendered" :repo="repo" :scope="scope" :pair="pair" :path="path" :version="info?.version" :was="was?.rendered" />
    <RenderedMarkdown v-else-if="canRender && rendering" ref="rendered" :repo="repo" :scope="scope" :pair="pair" :path="path" :stamp="stamp" :was="was?.rendered" @open="emit('open', $event)" />
    </div>
  </section>
</template>
