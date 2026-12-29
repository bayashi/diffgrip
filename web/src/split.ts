import type { Hunk, Line } from "./api";

/** Unified has one line in it, split has up to two. */
export interface Row {
  lines: Line[];
  left?: Line;
  right?: Line;
}

export const unifiedRows = (h: Hunk): Row[] => h.lines.map((l) => ({ lines: [l] }));

export function splitRows(h: Hunk): Row[] {
  const rows: Row[] = [];
  let dels: Line[] = [];
  let adds: Line[] = [];
  const flush = () => {
    for (let i = 0; i < Math.max(dels.length, adds.length); i++) {
      const [left, right] = [dels[i], adds[i]];
      rows.push({ left, right, lines: [left, right].filter((l) => !!l) });
    }
    dels = [];
    adds = [];
  };
  for (const l of h.lines) {
    if (l.kind === "ctx") {
      flush();
      rows.push({ left: l, right: l, lines: [l] });
    } else if (l.kind === "add") adds.push(l);
    else {
      if (adds.length) flush();
      dels.push(l);
    }
  }
  flush();
  return rows;
}
