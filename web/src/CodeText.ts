import type { ThemedToken } from "shiki/core";
import { h, type FunctionalComponent } from "vue";
import type { Line } from "./api";
import { seen } from "./seen";
import type { Mark } from "./words";

const SIGNS = { add: "+", del: "-", ctx: " " };

interface Part { text: string; style?: ThemedToken["htmlStyle"]; colored: boolean; changed: boolean }

function cut(parts: Part[], marks: Mark[]): Part[] {
  const edges = marks.flat();
  let at = 0;
  return parts.flatMap((p) => {
    const from = at;
    at += p.text.length;
    const stops = [from, ...edges.filter((e) => e > from && e < at), at];
    return stops.slice(1).map((to, i) => {
      const start = stops[i]!;
      return { ...p, text: p.text.slice(start - from, to - from), changed: marks.some((m) => m[0] <= start && start < m[1]) };
    });
  });
}

const CodeText: FunctionalComponent<{ line: Line; parts?: ThemedToken[]; marks?: Mark[] }> = ({ line, parts, marks }) => {
  const plain: Part[] = parts?.map((t) => ({ text: t.content, style: t.htmlStyle, colored: true, changed: false })) ?? [{ text: line.text, colored: false, changed: false }];
  const shown = marks?.length ? cut(plain, marks) : plain;
  return [
    h("span", { class: "sign" }, SIGNS[line.kind]),
    shown.map((p, i) => (p.colored || p.changed ? h("span", { key: i, class: { tok: p.colored, changed: p.changed }, style: p.style }, seen(p.text, true)) : seen(p.text, true))),
  ];
};
CodeText.props = ["line", "parts", "marks"];
export default CodeText;
