import { h, ref, type FunctionalComponent, type VNode } from "vue";

// Characters that show nothing, or that change the order in which text shows.
// With these, code can look different from what runs.
// Not here: U+200C and U+200D, which emoji, Persian and Hindi need, and the first
// variation selector after a character, which picks a form of it. More than one
// in a row has no such use, and can carry hidden data.
const UNSEEN = /(?:[\u00AD\u034F\u061C\u115F\u1160\u17B4\u17B5\u180E\u200B\u200E\u200F\u2028-\u202E\u2060-\u206F\u3164\uFEFF\uFFA0\uFFF9-\uFFFB\u{E0000}-\u{E007F}]|(?<=[\uFE00-\uFE0F\u{E0100}-\u{E01EF}])[\uFE00-\uFE0F\u{E0100}-\u{E01EF}])+/gu;
const MANY = 3;

/** The setting "Mark invisible characters". */
export const marking = ref(true);
/** The setting "Show spaces and tabs". It is for code only, not for names. */
export const spacing = ref(false);

function nameOf(run: string, what: string): string {
  const all = [...run];
  if (all.length > MANY) return `${all.length.toLocaleString("en-US")} ${what}`;
  return all.map((c) => `U+${c.codePointAt(0)!.toString(16).toUpperCase().padStart(4, "0")}`).join(" ");
}

/** Text for a tooltip, which cannot have elements. */
export const seenText = (text: string) => (marking.value ? text.replace(UNSEEN, (run) => `[${nameOf(run, "invisible characters")}]`) : text);

// The last part is spaces that look like a usual one or are wider, such as U+00A0 and U+3000.
const SPACES = /( +)|(\t)|([\u00A0\u1680\u2000-\u200A\u202F\u205F\u3000]+)/gu;

function spaced(text: string): (string | VNode)[] {
  const parts: (string | VNode)[] = [];
  let at = 0;
  for (const m of text.matchAll(SPACES)) {
    if (m.index > at) parts.push(text.slice(at, m.index));
    const [run, usual, tab] = m;
    parts.push(usual || tab ? h("span", { class: tab ? "shown-tab" : "shown-space" }, run) : h("span", { class: "odd-space", title: nameOf(run, "spaces") }, run));
    at = m.index + run.length;
  }
  if (at < text.length) parts.push(text.slice(at));
  return parts;
}

/** Each run becomes a red box with its name in a tooltip. The characters stay in the box, so copied text is as in the file. */
export function seen(text: string, code = false): string | (string | VNode)[] {
  const plain = (s: string) => (code && spacing.value ? spaced(s) : [s]);
  if (!marking.value || text.search(UNSEEN) < 0) return code && spacing.value ? spaced(text) : text;
  const parts: (string | VNode)[] = [];
  let at = 0;
  for (const m of text.matchAll(UNSEEN)) {
    if (m.index > at) parts.push(...plain(text.slice(at, m.index)));
    parts.push(h("span", { class: "unseen-char", title: nameOf(m[0], "invisible characters") }, m[0]));
    at = m.index + m[0].length;
  }
  if (at < text.length) parts.push(...plain(text.slice(at)));
  return parts;
}

export const SeenText: FunctionalComponent<{ text: string; /** Not a name. */ code?: boolean }> = ({ text, code }) => seen(text, code);
SeenText.props = { text: { type: String, required: true }, code: Boolean };
