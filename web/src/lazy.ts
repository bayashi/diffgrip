import { computed, onBeforeUnmount, reactive, shallowReactive, type Directive } from "vue";
import type { Diff, DiffFile } from "./api";
import { errorText } from "./errors";

// Up to these, all files are on the page, so that the browser can search them.
const MANY_FILES = 300;
const MANY_ROWS = 10_000;
const FOLDED = 1500; // FileDiff starts closed above this

const rowsOf = (f: DiffFile) => f.later ?? f.hunks.reduce((n, h) => n + h.lines.length + 1, 0);

export interface SavedLazy { seen: string[]; bodies: Map<string, DiffFile> }
export type LazyFiles = ReturnType<typeof useLazyFiles>;

/** Draws the files of a large diff only when the person gets near them. */
export function useLazyFiles(diff: () => Diff | undefined, read: (f: DiffFile) => Promise<DiffFile>) {
  const seen = reactive(new Set<string>()); // paths
  const bodies = shallowReactive(new Map<string, DiffFile>()); // path → the last read lines of a "later" file
  const errors = shallowReactive(new Map<string, string>());
  const reading = new Map<string, { hash: string; done: Promise<void> }>();
  let place = 0; // counts moves to another diff

  const large = computed(() => {
    const files = diff()?.files ?? [];
    return files.length > MANY_FILES || files.reduce((n, f) => n + rowsOf(f), 0) > MANY_ROWS;
  });

  // The same object for the same file, because FileDiff reads again for a new one.
  const whole = new WeakMap<DiffFile, DiffFile>();
  /** The file with its lines, or undefined when it is not time to draw it. */
  function ready(f: DiffFile, all: boolean): DiffFile | undefined {
    if (!all && !seen.has(f.path)) return;
    if (!f.later) return f;
    const body = bodies.get(f.path);
    if (body?.hash !== f.hash) return body; // the old lines stay until the new ones are here
    let file = whole.get(f);
    if (!file) whole.set(f, (file = { ...body, viewed: f.viewed }));
    return file;
  }

  function load(f: DiffFile): Promise<void> {
    if (!f.later || bodies.get(f.path)?.hash === f.hash) return Promise.resolve();
    const now = reading.get(f.path);
    if (now?.hash === f.hash) return now.done;
    const at = place;
    const done = read(f)
      .then((body) => {
        if (at !== place || reading.get(f.path)?.done !== done) return;
        // An edit since the diff was read gives another hash. The next reload has it too.
        bodies.set(f.path, { ...body, hash: f.hash, viewed: f.viewed });
        errors.delete(f.path);
      })
      .catch((e) => {
        if (at === place) errors.set(f.path, errorText(e));
      })
      .finally(() => {
        if (reading.get(f.path)?.done === done) reading.delete(f.path);
      });
    reading.set(f.path, { hash: f.hash, done });
    return done;
  }
  const see = (path: string) => {
    seen.add(path);
    const f = diff()?.files.find((x) => x.path === path);
    return f ? load(f) : Promise.resolve();
  };

  const paths = new WeakMap<Element, string>();
  // scrollMargin: the pane scrolls, or the page in a narrow window.
  const observer = new IntersectionObserver(
    (entries) => {
      for (const e of entries) if (e.isIntersecting) void see(paths.get(e.target)!);
    },
    { rootMargin: "800px", scrollMargin: "800px" } as IntersectionObserverInit,
  );
  onBeforeUnmount(() => observer.disconnect());
  const vNear: Directive<HTMLElement, string> = {
    mounted(el, { value }) {
      paths.set(el, value);
      observer.observe(el);
    },
    beforeUnmount: (el) => observer.unobserve(el),
  };

  /** For another diff. */
  function reset() {
    place++;
    seen.clear();
    bodies.clear();
    errors.clear();
    reading.clear();
  }

  return {
    large,
    ready,
    see,
    vNear,
    error: (f: DiffFile) => errors.get(f.path),
    /** About what the file will have, so that the scrollbar moves little. */
    rows: (f: DiffFile) => (f.viewed || rowsOf(f) > FOLDED ? 0 : rowsOf(f)),
    reset,
    save: (): SavedLazy => ({ seen: [...seen], bodies: new Map(bodies) }),
    restore(s: SavedLazy) {
      reset();
      for (const p of s.seen) seen.add(p);
      for (const [p, f] of s.bodies) bodies.set(p, f);
    },
    /** After the same diff was read again. */
    refresh() {
      for (const f of diff()?.files ?? []) if (seen.has(f.path)) void load(f);
    },
  };
}
