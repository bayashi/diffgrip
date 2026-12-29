/** Lines of a file by number, both ends included. */
export interface LineRange { from: number; to: number }

/** Reads "12", "L12", "10-20" or "L10-L20". */
export function parseLines(text: string): LineRange | undefined {
  const m = /^\s*L?(\d{1,9})(?:\s*-\s*L?(\d{1,9}))?\s*$/i.exec(text);
  if (!m) return;
  const a = Math.max(1, Number(m[1]));
  const b = Math.max(1, Number(m[2] ?? m[1]));
  return { from: Math.min(a, b), to: Math.max(a, b) };
}
export const linesText = ({ from, to }: LineRange) => (to > from ? `L${from}-L${to}` : `L${from}`);
