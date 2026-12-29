import createPurify from "dompurify";
import { Marked } from "marked";
import { highlightLines } from "./highlight";
import { resolve } from "./render";

// Files come from anywhere, so HTML in them keeps only what is for text. Without
// style, and class only for the language of code, it cannot look like a part of diffgrip.
const TAGS = "a abbr b blockquote br caption center cite code dd del details div dl dt em h1 h2 h3 h4 h5 h6 hr i img input ins kbd li mark ol p picture pre q s samp small span strong sub summary sup table tbody td tfoot th thead tr u ul var".split(" ");
const ATTRIBUTES = "align alt checked class colspan height href id name open rowspan src start title type width".split(" ");

const marked = new Marked({ gfm: true, async: false });
const purify = createPurify(window);
const ALIASES: Record<string, string> = { javascript: "js", shell: "sh", console: "sh", "c++": "cpp", "c#": "cs" };
const elsewhere = (link: string) => /^([a-z][a-z0-9+.-]*:|\/\/)/i.test(link);

/** The settings at the start of a file show as code, as the text would become a heading. */
const frontMatter = (text: string) => text.replace(/^\uFEFF?---[ \t]*\r?\n([\s\S]*?)\r?\n---[ \t]*(?:\r?\n|$)/, "~~~~~~yaml\n$1\n~~~~~~\n\n");

/** As GitHub makes them, for links such as #install. */
const slug = (text: string) => text.trim().toLowerCase().replace(/[^\p{L}\p{M}\p{N}\s_-]/gu, "").replace(/\s/g, "-");

export function render(text: string, path: string, imageUrl: (path: string) => string): DocumentFragment {
  // This belongs to a document that loads nothing until the page takes it over.
  const page = purify.sanitize(marked.parse(frontMatter(text)) as string, { ALLOWED_TAGS: TAGS, ALLOWED_ATTR: ATTRIBUTES, ALLOW_DATA_ATTR: false, ALLOW_ARIA_ATTR: false, RETURN_DOM_FRAGMENT: true })!;
  for (const el of page.querySelectorAll("[class]")) if (!el.matches("code") || !/^language-\S+$/.test(el.className)) el.removeAttribute("class");
  for (const el of page.querySelectorAll("[id], a[name]")) {
    el.setAttribute("data-anchor", el.id || el.getAttribute("name")!);
    el.removeAttribute("id");
  }
  for (const el of page.querySelectorAll("[name]")) el.removeAttribute("name");
  const seen = new Map<string, number>();
  for (const h of page.querySelectorAll("h1, h2, h3, h4, h5, h6")) {
    const name = slug(h.textContent ?? "");
    const n = seen.get(name) ?? 0;
    seen.set(name, n + 1);
    if (!h.hasAttribute("data-anchor")) h.setAttribute("data-anchor", n ? `${name}-${n}` : name);
  }
  for (const box of page.querySelectorAll("input")) {
    if (box.type !== "checkbox") box.remove();
    box.disabled = true;
  }
  for (const img of page.querySelectorAll("img")) {
    const src = img.getAttribute("src") ?? "";
    if (src.startsWith("data:")) continue;
    const file = elsewhere(src) ? undefined : resolve(path, src);
    if (file) {
      img.src = imageUrl(file);
      continue;
    }
    img.removeAttribute("src"); // diffgrip does not use the network, so only the text shows
    img.title = `Not loaded: ${src}`;
  }
  for (const a of page.querySelectorAll<HTMLAnchorElement>("a[href]")) {
    if (!elsewhere(a.getAttribute("href")!)) continue;
    a.target = "_blank";
    a.rel = "noopener noreferrer";
  }
  // A wide table scrolls by itself.
  for (const table of page.querySelectorAll("table")) {
    const box = page.ownerDocument.createElement("div");
    box.className = "wide";
    table.replaceWith(box);
    box.append(table);
  }
  return page;
}

export async function colorCode(page: ParentNode) {
  for (const code of page.querySelectorAll<HTMLElement>("pre > code[class]")) {
    const text = code.textContent ?? "";
    if (text.length > 100_000) continue;
    const lang = code.className.slice("language-".length).toLowerCase();
    const lines = text.replace(/\n$/, "").split("\n").map((l, i) => ({ kind: "ctx" as const, old: i + 1, new: i + 1, text: l }));
    const tokens = (await highlightLines(`x.${ALIASES[lang] ?? lang}`, lines))?.tokens;
    if (!tokens || !code.isConnected) continue;
    code.replaceChildren(...tokens.flatMap((line) => [...line.map((t) => {
      const span = document.createElement("span");
      span.className = "tok";
      for (const [name, value] of Object.entries(t.htmlStyle ?? {})) span.style.setProperty(name, value);
      span.textContent = t.content;
      return span;
    }), "\n"]));
  }
}
