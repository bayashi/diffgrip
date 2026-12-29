/** A part of a line, from one index up to another. */
export type Mark = [from: number, to: number];

// Japanese has no spaces, so a word also ends where the kind of letter changes.
const WORDS = /\p{sc=Han}+|\p{sc=Hiragana}+|[\p{sc=Katakana}ー]+|(?:(?![\p{sc=Han}\p{sc=Hiragana}\p{sc=Katakana}ー])[\p{L}\p{M}\p{N}_])+|\s+|./gsu;
const MAX_CELLS = 40_000; // about 200 words changed on both sides
const ALIKE = 0.5;
const solid = (s: string) => s.replace(/\s+/g, "").length;

/** Lines that have little in common get no marks: almost everything would be marked. */
export function changedWords(older: string, newer: string, ignoreSpace: boolean): { older: Mark[]; newer: Mark[] } {
  const none = { older: [], newer: [] };
  const a = older.match(WORDS) ?? [];
  const b = newer.match(WORDS) ?? [];
  const same = (x: string, y: string) => x === y || (ignoreSpace && !x.trim() && !y.trim());
  const keptA = new Uint8Array(a.length);
  const keptB = new Uint8Array(b.length);
  let start = 0;
  let endA = a.length;
  let endB = b.length;
  while (start < endA && start < endB && same(a[start]!, b[start]!)) keptA[start] = keptB[start++] = 1;
  while (endA > start && endB > start && same(a[endA - 1]!, b[endB - 1]!)) keptA[--endA] = keptB[--endB] = 1;

  // The longest common run of words in what is left. Very long lines skip this,
  // so everything between their equal ends is marked.
  const n = endA - start;
  const m = endB - start;
  if (n && m && n * m <= MAX_CELLS) {
    const w = m + 1;
    const best = new Uint32Array((n + 1) * w);
    for (let i = n - 1; i >= 0; i--)
      for (let j = m - 1; j >= 0; j--)
        best[i * w + j] = same(a[start + i]!, b[start + j]!) ? best[(i + 1) * w + j + 1]! + 1 : Math.max(best[(i + 1) * w + j]!, best[i * w + j + 1]!);
    for (let i = 0, j = 0; i < n && j < m; ) {
      if (same(a[start + i]!, b[start + j]!)) keptA[start + i++] = keptB[start + j++] = 1;
      else if (best[(i + 1) * w + j]! >= best[i * w + j + 1]!) i++;
      else j++;
    }
  }

  const common = a.reduce((sum, word, i) => sum + (keptA[i] ? solid(word) : 0), 0);
  const shorter = Math.min(solid(older), solid(newer));
  if (!shorter || common < shorter * ALIKE) return none;
  return { older: marks(a, keptA, ignoreSpace), newer: marks(b, keptB, ignoreSpace) };
}

function marks(words: string[], kept: Uint8Array, ignoreSpace: boolean): Mark[] {
  const found: Mark[] = [];
  let at = 0;
  words.forEach((word, i) => {
    const space = !word.trim();
    // A space between two changed words belongs to them.
    const between = space && i > 0 && i < words.length - 1 && !kept[i - 1] && !kept[i + 1];
    if (between || (!kept[i] && !(space && ignoreSpace))) {
      const last = found.at(-1);
      if (last?.[1] === at) last[1] += word.length;
      else found.push([at, at + word.length]);
    }
    at += word.length;
  });
  return found;
}
