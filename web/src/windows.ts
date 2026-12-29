import type { Hunk, Line } from "./api";

export const STEP = 20;
const CONTEXT = 3; // what Git shows around a change

export const lineKey = (l: Line) => `${l.old ?? 0}:${l.new ?? 0}`;

/** shown holds old line numbers. */
export function windows(lines: Line[], shown: Set<number> | "all", git: Hunk[]): Hunk[] {
  const near = new Uint8Array(lines.length);
  lines.forEach((l, i) => {
    if (l.kind !== "ctx") near.fill(1, Math.max(0, i - CONTEXT), i + CONTEXT + 1);
  });
  // Git's headers name the function around a change.
  const names = new Map(git.map((h) => [h.lines[0] && lineKey(h.lines[0]), h.header.replace(/^@@.*?@@/, "")]));
  const parts: Line[][] = [];
  let open = false;
  lines.forEach((l, i) => {
    const show = shown === "all" || near[i] || shown.has(l.old ?? 0);
    if (show && !open) parts.push([]);
    if (show) parts.at(-1)!.push(l);
    open = !!show;
  });
  return parts.map((part) => {
    const span = (side: "old" | "new") => {
      const numbers = part.flatMap((l) => l[side] || []);
      return `${numbers[0] ?? 0},${numbers.length}`;
    };
    return { header: `@@ -${span("old")} +${span("new")} @@${names.get(lineKey(part[0]!)) ?? ""}`, lines: part };
  });
}
