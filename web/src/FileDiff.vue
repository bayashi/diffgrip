<script setup lang="ts">
import type { ThemedToken } from "shiki/core";
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from "vue";
import type { Comment, DiffFile, FileSizes, Hunk, Line, NewComment, Side, ReplyChange } from "./api";
import { isSvg } from "./binary";
import BinaryChange from "./BinaryChange.vue";
import CodeText from "./CodeText";
import { SeenText } from "./seen";
import CommentThread from "./CommentThread.vue";
import CopyButton from "./CopyButton.vue";
import DraftForm from "./DraftForm.vue";
import { cursor, drafts, setDraft } from "./drafts";
import { hasEditor } from "./editor";
import { highlight } from "./highlight";
import { useSlide } from "./slide";
import { splitRows, unifiedRows, type Row } from "./split";
import { changedWords, type Mark } from "./words";
import { lineKey, STEP, windows } from "./windows";
import type { FilePlace } from "./places";

const props = defineProps<{
  file: DiffFile;
  split: boolean;
  ignoreSpace: boolean;
  editBinary: boolean;
  comments: Comment[];
  draftId: string;
  submit: (c: NewComment) => Promise<boolean>;
  toText: (id: string) => Promise<string>;
  reply: (comment: string, change: ReplyChange) => Promise<boolean>;
  readWhole: () => Promise<DiffFile>;
  sizes: () => Promise<FileSizes>;
  imageUrl: (side: Side) => string;
  /** How it was before the person went to another session. Counts only at the start. */
  was?: FilePlace;
}>();
const emit = defineEmits<{
  viewed: [value: boolean];
  view: [];
  edit: [line: number];
  update: [id: string, change: { body?: string; status?: string }];
  remove: [id: string];
  problem: [e: unknown];
}>();

const firstChange = computed(() => {
  const lines = props.file.hunks[0]?.lines ?? [];
  const i = lines.findIndex((l) => l.kind !== "ctx");
  return lines.slice(Math.max(i, 0)).find((l) => l.new)?.new ?? lines.findLast((l) => l.new)?.new ?? 1;
});

const drawn = computed(() => (isSvg(props.file.path) || isSvg(props.file.oldPath ?? "")) && (!!props.file.hunks.length || !!props.file.tooLarge));

const LARGE = 1500;
const size = computed(() => props.file.hunks.reduce((n, h) => n + h.lines.length, 0));
const draft = computed(() => drafts[props.draftId]);
const open = ref(props.was?.open ?? ((!props.file.viewed && size.value <= LARGE) || !!draft.value));
watch(() => props.file.viewed, (v) => (open.value = !v));
const slide = useSlide();
let jumping = false;
watch(open, (v) => {
  if (!v) toStart();
  slide.turn(jumping);
});
/** Closing a file under its sticky header would otherwise leave the page somewhere in the files below. */
function toStart() {
  const box = root.value;
  const pane = box?.closest("main");
  if (!box || !pane || box.getBoundingClientRect().bottom <= Math.max(0, pane.getBoundingClientRect().top)) return;
  const head = box.querySelector(".file-head")!;
  // A narrow window scrolls the page instead of the pane.
  for (const scroller of [pane, document.documentElement]) scroller.scrollTop -= head.getBoundingClientRect().top - box.getBoundingClientRect().top - box.clientTop;
}

// More lines around the changes. The whole file is read again each time, not
// just the missing lines, because an agent may be editing it: lines from two
// reads might not fit together.
const WHOLE_LIMIT = 5000;
const whole = shallowRef(props.was?.whole);
const all = ref(props.was?.all ?? false);
// Unchanged lines to show, by old line number. Edits in the work tree do not
// move these numbers.
const extra = shallowRef(props.was?.extra ?? new Set<number>());
const expandable = computed(() => ["modified", "renamed"].includes(props.file.status) && !!props.file.hunks.length);
const expanded = computed(() => !!whole.value && expandable.value && (all.value || extra.value.size > 0));
const hunks = computed((): Hunk[] => {
  const lines = expanded.value && whole.value!.hunks.flatMap((h) => h.lines);
  return lines ? windows(lines, all.value ? "all" : extra.value, props.file.hunks) : props.file.hunks;
});
// A file that is new or gone has nothing to put on the other side.
const sides = computed(() => props.split && ["modified", "renamed"].includes(props.file.status));
const marks = computed(() => {
  const map = new Map<Line, Mark[]>();
  if (!near.value) return map;
  for (const { left, right } of hunks.value.flatMap(splitRows)) {
    if (!left || !right || left === right) continue;
    const words = changedWords(left.text, right.text, props.ignoreSpace);
    map.set(left, words.older).set(right, words.newer);
  }
  return map;
});
const columns = computed(() => (sides.value ? 4 : 3));
const rows = computed(() => hunks.value.map(sides.value ? splitRows : unifiedRows));
const digits = computed(() => String(Math.max(...hunks.value.flatMap((h) => h.lines.slice(-20).flatMap((l) => [l.old ?? 0, l.new ?? 0])), 0)).length);
const textSide = ref("");
const pickSide = (e: PointerEvent) => (textSide.value = (e.target as Element).closest("td.old") ? "from-old" : (e.target as Element).closest("td.new") ? "from-new" : "");
/** The unchanged lines hidden before each hunk, as old numbers, both ends included. */
const gaps = computed(() =>
  hunks.value.map((h, i) => {
    const first = h.lines[0];
    const from = (i ? (hunks.value[i - 1]!.lines.at(-1)?.old ?? 0) : 0) + 1;
    return expandable.value && first?.kind === "ctx" ? { from, to: first.old! - 1, size: first.old! - from } : { from, to: 0, size: 0 };
  }),
);
const below = computed(() => {
  const end = hunks.value.at(-1)?.lines.slice(-3) ?? [];
  if (!expandable.value || end.length < 3 || end.some((l) => l.kind !== "ctx")) return 0; // the file ends here
  const last = end.at(-1)!.old!;
  return whole.value?.hunks.at(-1)?.lines.at(-1)?.old === last ? 0 : last;
});

const readFor = shallowRef<DiffFile>(); // the props.file for which whole was read
let reads = 0;
let latest: Promise<void> | undefined;
function readFile(): Promise<void> {
  const file = props.file;
  const id = ++reads;
  latest = (async () => {
    let found: DiffFile | undefined;
    let error: unknown;
    try {
      found = await props.readWhole();
    } catch (e) {
      error = e;
    }
    if (id !== reads) return latest; // a newer read replaced this one
    whole.value = found;
    readFor.value = file;
    if (error && !(draft.value && !wanted.value)) emit("problem", error);
    if (error) onlyChanges();
    wanted.value = false;
  })();
  return latest;
}
const wanted = ref(false); // a person asked for more lines
function onlyChanges() {
  all.value = false;
  extra.value = new Set();
}
async function grow(from: number, to: number) {
  wanted.value = true;
  await readFile();
  if (!whole.value) return;
  selection.value = undefined;
  const more = new Set(extra.value);
  for (let n = Math.max(from, 1); n <= to; n++) more.add(n);
  extra.value = more;
}
async function toggleAll() {
  if (all.value) return onlyChanges();
  wanted.value = true;
  await readFile();
  if (!whole.value) return;
  if (whole.value.hunks.reduce((n, h) => n + h.lines.length, 0) > WHOLE_LIMIT) {
    emit("problem", new Error(`This file has more than ${WHOLE_LIMIT} lines. Choose View file to see all of it.`));
    return;
  }
  selection.value = undefined;
  all.value = true;
}
defineExpose({
  place: (): FilePlace => ({ open: open.value, all: all.value, extra: extra.value, whole: expanded.value ? whole.value : undefined }),
  async reveal() {
    jumping = true;
    open.value = true;
    await nextTick();
    jumping = false;
    root.value?.scrollIntoView();
  },
});

const root = ref<HTMLElement>();
const near = ref(false);
const tokens = shallowRef(new Map<string, { text: string; parts: ThemedToken[] }>());
/** Colors stay on lines that are still the same while new ones are worked out. */
const colored = (l: Line) => {
  const t = tokens.value.get(lineKey(l));
  return t?.text === l.text ? t.parts : undefined;
};
let observer: IntersectionObserver | undefined;
onMounted(() => {
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        near.value = true;
        observer?.disconnect();
      }
    },
    { root: root.value!.closest("main"), rootMargin: "800px" },
  );
  observer.observe(root.value!);
});
onBeforeUnmount(() => observer?.disconnect());

watch(
  [() => props.file.hash, whole, all, extra, open, near],
  async (_now, _before, onCleanup) => {
    let stale = false;
    onCleanup(() => (stale = true));
    if (!open.value || !near.value) return;
    try {
      const shown = hunks.value;
      const result = await Promise.all(shown.map((h) => highlight(props.file.path, h)));
      if (stale) return;
      tokens.value = new Map(shown.flatMap((h, i) => h.lines.flatMap((l, k) => (result[i]?.[k] ? [[lineKey(l), { text: l.text, parts: result[i]![k]! }] as const] : []))));
    } catch (e) {
      console.warn("Highlighting failed", props.file.path, e); // plain text stays readable
    }
  },
  { immediate: true },
);

const sideOf = (l: Line): Side => (l.kind === "del" ? "old" : "new");
const numberOn = (l: Line, side: Side) => (side === "old" ? l.old : l.new) ?? 0;

// Line selection stays on one side of one hunk. After it is made, the draft
// remembers the code, so that it can be found again when the lines move.
interface Range { hunk: number; side: Side; start: number; end: number }
const selection = ref<{ hunk: number; side: Side; from: number; to: number }>();
const dragging = ref(false);

const AROUND = 5;
function find(hs: Hunk[], at?: number): Range | undefined {
  const d = draft.value!;
  const same = (want: string[] = [], got: (string | undefined)[]) => {
    const i = want.findIndex((text, k) => text !== got[k]);
    return i < 0 ? want.length : i;
  };
  let best: Range | undefined;
  let most = -1;
  hs.forEach((h, hunk) => {
    const lines = h.lines.filter((l) => numberOn(l, d.side));
    lines.forEach((l, i) => {
      const start = numberOn(l, d.side);
      if ((at && start !== at) || !d.code.every((text, k) => lines[i + k]?.text === text)) return;
      const end = i + d.code.length;
      const alike =
        same(d.before, lines.slice(Math.max(0, i - AROUND), i).reverse().map((x) => x.text)) + same(d.after, lines.slice(end, end + AROUND).map((x) => x.text));
      if (best && (alike < most || (alike === most && Math.abs(start - d.startLine) >= Math.abs(best.start - d.startLine)))) return;
      most = alike;
      best = { hunk, side: d.side, start, end: start + d.code.length - 1 };
    });
  });
  return best;
}
// Short code, such as a single brace, can be on many lines. So the whole file
// decides where the draft belongs, and the form shows only if that line does.
const place = computed((): Range | undefined => {
  const d = draft.value;
  if (!d) return;
  if (!expandable.value) return find(hunks.value); // these lines are the whole file
  if (!whole.value) return find(hunks.value, d.startLine);
  if (readFor.value !== props.file) return find(hunks.value); // for the moment until the new read
  return home.value ? find(hunks.value, home.value) : undefined;
});
const home = computed(() => (draft.value && whole.value && readFor.value === props.file ? find(whole.value.hunks)?.start : undefined));
const range = computed((): Range | undefined => {
  const s = selection.value;
  return s ? { hunk: s.hunk, side: s.side, start: Math.min(s.from, s.to), end: Math.max(s.from, s.to) } : place.value;
});
const adrift = computed(() => !!draft.value?.body.trim() && !place.value && !selection.value && (!expandable.value || readFor.value === props.file));
watch(() => props.file.hash, () => {
  selection.value = undefined;
  dragging.value = false;
});
// A reload brings a new file object. Keep showing the same lines of it.
watch([() => props.file, () => !!draft.value], async () => {
  if (expandable.value && (expanded.value || draft.value)) await readFile();
  else if (!wanted.value) whole.value = readFor.value = undefined;
  // Follow the code, so that the comment is saved with its current line.
  if (draft.value && home.value && home.value !== draft.value.startLine) setDraft(props.draftId, { ...draft.value, startLine: home.value });
  if (draft.value && !place.value && !selection.value && !draft.value.body.trim()) setDraft(props.draftId);
}, { immediate: true });

function begin(hunk: number, l: Line, extend: boolean, side = sideOf(l)) {
  const r = range.value;
  if (extend && r && r.hunk === hunk && numberOn(l, r.side)) {
    const n = numberOn(l, r.side);
    selection.value = { hunk, side: r.side, from: n < r.start ? r.end : r.start, to: n };
  } else selection.value = { hunk, side, from: numberOn(l, side), to: numberOn(l, side) };
}
function write() {
  let r = range.value;
  dragging.value = false;
  if (!r) return;
  // Unchanged lines that were picked on the left belong to the new side.
  const { side, start, end: to } = r;
  const picked = hunks.value[r.hunk]!.lines.filter((l) => numberOn(l, side) >= start && numberOn(l, side) <= to);
  if (side === "old" && picked.length && picked.every((l) => l.kind === "ctx")) r = { hunk: r.hunk, side: "new", start: picked[0]!.new!, end: picked.at(-1)!.new! };
  const lines = hunks.value[r.hunk]!.lines.filter((l) => numberOn(l, r.side));
  const i = lines.findIndex((l) => numberOn(l, r.side) === r.start);
  const end = i + r.end - r.start + 1;
  const texts = (from: number, to: number) => lines.slice(Math.max(0, from), to).map((l) => l.text);
  cursor.key = props.draftId;
  cursor.at = draft.value?.body.length ?? 0;
  setDraft(props.draftId, { path: props.file.path, side: r.side, startLine: r.start, code: texts(i, end), before: texts(i - AROUND, i).reverse(), after: texts(end, end + AROUND), body: draft.value?.body ?? "" });
  selection.value = undefined;
}
function press(e: PointerEvent, hunk: number, l: Line, side?: Side) {
  if (e.button !== 0) return;
  (e.target as Element).releasePointerCapture?.(e.pointerId);
  begin(hunk, l, e.shiftKey, side);
  dragging.value = true;
  window.addEventListener("pointerup", write, { once: true });
}
function drag(hunk: number, row: Row) {
  const s = selection.value;
  if (!dragging.value || s?.hunk !== hunk) return;
  const n = row.lines.map((l) => numberOn(l, s.side)).find((x) => x);
  if (n) s.to = n;
}
function keyClick(e: MouseEvent, hunk: number, l: Line) {
  if (e.detail !== 0) return; // pointer clicks are handled above
  begin(hunk, l, e.shiftKey);
  write();
}
onBeforeUnmount(() => window.removeEventListener("pointerup", write));

const selected = (hunk: number, l: Line, side?: Side) => {
  const r = range.value;
  if (side && r?.side !== side) return false;
  const n = r && numberOn(l, r.side);
  return !!r && !!n && r.hunk === hunk && n >= r.start && n <= r.end;
};
const formAfter = (hunk: number, l: Line) => {
  const r = range.value;
  return !!draft.value && !!r && r.hunk === hunk && numberOn(l, r.side) === r.end;
};

const visible = computed(() => new Set(props.comments.length ? hunks.value.flatMap((h) => h.lines.flatMap((l) => [`old:${l.old}`, `new:${l.new}`])) : []));
const spot = (c: Comment) => (c.line ? `${c.side}:${c.line + c.endLine - c.startLine}` : "");
const placed = computed(() => {
  const map = new Map<string, Comment[]>();
  for (const c of props.comments) {
    const key = spot(c);
    if (!visible.value.has(key)) continue;
    map.set(key, [...(map.get(key) ?? []), c]);
  }
  return map;
});
const elsewhere = computed(() => props.comments.filter((c) => !visible.value.has(spot(c))));
const after = (l: Line) => [
  ...(l.old ? (placed.value.get(`old:${l.old}`) ?? []) : []),
  ...(l.new ? (placed.value.get(`new:${l.new}`) ?? []) : []),
];
</script>

<template>
  <section ref="root" class="file" :aria-label="file.path">
    <header class="file-head">
      <button class="toggle" :aria-expanded="open" @click="open = !open">
        <span class="fold-mark" aria-hidden="true">{{ open ? "▾" : "▸" }}</span>
        <span class="path"><template v-if="file.oldPath"><SeenText :text="file.oldPath" /> → </template><SeenText :text="file.path" /></span>
      </button>
      <CopyButton icon short label="Path" :text="() => file.path" />
      <button v-if="open && expandable" class="whole" :aria-pressed="all" :title="all ? 'Show only the changes' : 'Show the whole file'" :aria-label="all ? 'Show only the changes' : 'Show the whole file'" @click="toggleAll">
        <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path :d="all ? 'M12 3v6m-3-3 3 3 3-3M4 12h16M12 21v-6m-3 3 3-3 3 3' : 'M12 9V3m-3 3 3-3 3 3M4 12h16M12 15v6m-3-3 3 3 3-3'" />
        </svg>
      </button>
      <button v-if="!file.binary" class="open-file" @click="emit('view')">View file</button>
      <button v-if="hasEditor && file.status !== 'deleted' && (editBinary || !file.binary)" class="open-file" @click="emit('edit', firstChange)">Open in Editor</button>
      <span class="rest" @click="open = !open" />
      <span class="tag" :class="file.status">{{ file.status }}</span>
      <span class="stat"><span class="plus">+{{ file.additions }}</span> <span class="minus">−{{ file.deletions }}</span></span>
      <label class="viewed">
        <input type="checkbox" :checked="file.viewed" @change="emit('viewed', ($event.target as HTMLInputElement).checked)" />
        Viewed
      </label>
    </header>

    <div v-if="adrift" class="elsewhere">
      <p>The code for your unsaved comment has changed or is outside this diff. You can still finish and add it.</p>
      <DraftForm :id="draftId" :submit="submit" show-code />
    </div>
    <div v-if="elsewhere.length" class="elsewhere">
      <p>The code for these comments has changed or is outside this diff.</p>
      <CommentThread :to-text="toText" :reply="reply" :gone="file.status === 'deleted'"
        v-for="c in elsewhere" :key="c.id" :comment="c" show-code
        @update="(id, ch) => emit('update', id, ch)" @remove="emit('remove', $event)" @edit="emit('edit', $event)"
      />
    </div>

    <Transition :css="false" @enter="slide.enter" @leave="slide.leave">
      <div v-if="open">
        <p v-if="file.note" class="note">{{ file.note }}</p>
        <BinaryChange v-if="file.binary || drawn" :file="file" :sizes="sizes" :image-url="imageUrl" />
        <p v-if="file.tooLarge && !file.binary" class="note">This file is too large to show here. Choose View file to see it.</p>
        <p v-else-if="!file.binary && !file.hunks.length && !file.note" class="note">No content changes</p>
        <div v-else-if="file.hunks.length" class="scroll">
          <table :class="[{ dragging, split: sides }, sides && textSide]" :style="{ '--digits': Math.max(digits, 3) }" @pointerdown="pickSide">
            <colgroup v-if="sides"><col class="n" /><col /><col class="n" /><col /></colgroup>
            <tbody v-for="(h, hi) in hunks" :key="hi">
              <tr v-if="hi || gaps[hi]!.size || !expanded" class="hunk">
                <td v-if="gaps[hi]!.size" :colspan="sides ? 4 : 2" class="grow">
                  <button v-if="gaps[hi]!.size <= STEP" :title="`Show ${gaps[hi]!.size} hidden lines`" :aria-label="`Show ${gaps[hi]!.size} hidden lines`" @click="grow(gaps[hi]!.from, gaps[hi]!.to)">{{ hi ? "↕" : "↑" }}</button>
                  <template v-else>
                    <button v-if="hi" :title="`Show ${STEP} more lines below`" :aria-label="`Show ${STEP} more lines below line ${gaps[hi]!.from - 1}`" @click="grow(gaps[hi]!.from, gaps[hi]!.from + STEP - 1)">↓</button>
                    <button :title="`Show ${STEP} more lines above`" :aria-label="`Show ${STEP} more lines above line ${gaps[hi]!.to + 1}`" @click="grow(gaps[hi]!.to - STEP + 1, gaps[hi]!.to)">↑</button>
                  </template>
                  <span v-if="sides" class="at"><SeenText :text="h.header" /></span>
                </td>
                <td v-if="!sides || !gaps[hi]!.size" :colspan="gaps[hi]!.size ? 1 : columns"><SeenText :text="h.header" /></td>
              </tr>
              <template v-for="(row, ri) in rows[hi]" :key="ri">
                <tr v-if="!sides" :class="[row.lines[0]!.kind, { selected: selected(hi, row.lines[0]!) }]" @pointerenter="drag(hi, row)">
                  <td class="no">{{ row.lines[0]!.old }}</td>
                  <td class="no">
                    <button
                      :aria-label="`Comment on ${sideOf(row.lines[0]!)} line ${numberOn(row.lines[0]!, sideOf(row.lines[0]!))}`"
                      @pointerdown="press($event, hi, row.lines[0]!)" @click="keyClick($event, hi, row.lines[0]!)"
                    >{{ row.lines[0]!.new }}</button>
                  </td>
                  <td class="code"><CodeText :line="row.lines[0]!" :parts="colored(row.lines[0]!)" :marks="marks.get(row.lines[0]!)" /></td>
                </tr>
                <tr v-else @pointerenter="drag(hi, row)">
                  <template v-for="[side, l] in [['old', row.left], ['new', row.right]] as const" :key="side">
                    <template v-if="l">
                      <td class="no" :class="[side, l.kind, { selected: selected(hi, l, side) }]">
                        <button
                          :aria-label="`Comment on ${side} line ${numberOn(l, side)}`" :tabindex="side === 'old' && l.kind === 'ctx' ? -1 : undefined"
                          @pointerdown="press($event, hi, l, side)" @click="keyClick($event, hi, l)"
                        >{{ numberOn(l, side) }}</button>
                      </td>
                      <td class="code" :class="[side, l.kind, { selected: selected(hi, l, side) }]"><CodeText :line="l" :parts="colored(l)" :marks="marks.get(l)" /></td>
                    </template>
                    <td v-else colspan="2" class="blank" :class="side"></td>
                  </template>
                </tr>
                <tr v-if="row.lines.some((l) => after(l).length || formAfter(hi, l))" class="thread">
                  <td :colspan="columns">
                    <CommentThread :to-text="toText" :reply="reply" :gone="file.status === 'deleted'"
                      v-for="c in row.lines.flatMap(after)" :key="c.id" :comment="c"
                      @update="(id, ch) => emit('update', id, ch)" @remove="emit('remove', $event)" @edit="emit('edit', $event)"
                    />
                    <DraftForm v-if="row.lines.some((l) => formAfter(hi, l))" :id="draftId" :submit="submit" />
                  </td>
                </tr>
              </template>
            </tbody>
            <tbody v-if="below">
              <tr class="hunk">
                <td colspan="2" class="grow"><button :title="`Show ${STEP} more lines below`" :aria-label="`Show ${STEP} more lines below line ${below}`" @click="grow(below + 1, below + STEP)">↓</button></td>
                <td :colspan="columns - 2"></td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </Transition>
  </section>
</template>
