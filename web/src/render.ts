import { ref } from "vue";

/** Whether Markdown and SVG files show rendered. It stays from file to file until the page is reloaded. */
export const rendering = ref(false);

export const isMarkdown = (path: string) => /\.(md|markdown|mdc)$/i.test(path);

/** The path in the repository that a link or an image in a file means, or undefined for one outside. */
export function resolve(from: string, link: string): string | undefined {
  let to = link.replace(/[?#].*$/s, "");
  try {
    to = decodeURIComponent(to);
  } catch {
    // a % that is part of the name
  }
  const parts = to.startsWith("/") ? [] : from.split("/").slice(0, -1);
  for (const part of to.split("/")) {
    if (part === "..") {
      if (!parts.length) return undefined;
      parts.pop();
    } else if (part && part !== ".") parts.push(part);
  }
  return parts.join("/") || undefined;
}
