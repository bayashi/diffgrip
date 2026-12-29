import fs from "node:fs";
import path from "node:path";

const src = path.join(import.meta.dirname, "..", "src");
const read = (...file) => fs.readFileSync(path.join(src, ...file), "utf8").replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, " "));
const palettes = (css) => new Map([...css.matchAll(/(--plt-[a-z0-9]+)\s*:\s*([^;]+);/g)].map((m) => [m[1], m[2]]));
const PLAIN = /^(#[0-9a-f]{6}|color-mix\(in srgb, #[0-9a-f]{6} \d+%, transparent\))$/;

const errors = [];
const known = palettes(read("themes", "light.css"));
const choices = [...read("theme.ts").matchAll(/\{ id: "([^"]+)"/g)].map((m) => m[1]).filter((id) => id !== "system");
const files = fs.readdirSync(path.join(src, "themes"));
for (const id of choices) if (!files.includes(`${id}.css`)) errors.push(`theme.ts: themes/${id}.css is missing`);
for (const file of files) {
  const id = path.basename(file, ".css");
  const css = read("themes", file);
  if (!choices.includes(id)) errors.push(`theme.ts: ${id} is missing`);
  if (id !== "light" && !css.includes(`:root[data-theme="${id}"] {`)) errors.push(`themes/${file}: the selector must be :root[data-theme="${id}"]`);
  if (!/color-scheme: (light|dark);/.test(css)) errors.push(`themes/${file}: color-scheme must be light or dark`);
  if (!read("style.css").includes(`@import "./themes/${file}";`)) errors.push(`style.css: @import of themes/${file} is missing`);
  const own = palettes(css);
  for (const name of known.keys()) if (!own.has(name)) errors.push(`themes/${file}: ${name} is missing`);
  for (const [name, value] of own) {
    if (!known.has(name)) errors.push(`themes/${file}: ${name} is not in light.css`);
    if (!PLAIN.test(value)) errors.push(`themes/${file}: ${name} must be #rrggbb or color-mix(in srgb, #rrggbb N%, transparent)`);
  }
}

const css = read("style.css");
const sizes = palettes(read("text.css"));
for (const [name, value] of sizes) if (!/^(calc\([\d.]+ \* var\(--u\)\)|1em)$/.test(value)) errors.push(`text.css: ${name} must be calc(N * var(--u)) or 1em`);
if (!css.includes('@import "./text.css";')) errors.push("style.css: @import of text.css is missing");
css.split("\n").forEach((line, i) => {
  const code = line.replace("light-dark(var(--shiki-light), var(--shiki-dark))", "");
  const color = /#[0-9a-f]{3,8}\b(?=[^{]*(;|$))|\b(rgba?|hsla?|oklch|light-dark)\(/i.exec(code);
  if (color) errors.push(`style.css:${i + 1}: use a palette instead of ${color[0]}`);
  const size = /\bfont(?:-size)?:[^;]*?([\d.]+(?:px|r?em|pt|%))(?=[\s/;])/.exec(line.replace(/\/\s*[\d.]+(px)?/g, "/"));
  if (size) errors.push(`style.css:${i + 1}: use a palette of text.css instead of ${size[1]}`);
});
const used = new Set([...css.matchAll(/var\((--plt-[a-z0-9]+)\)/g)].map((m) => m[1]));
for (const name of used) if (!known.has(name) && !sizes.has(name)) errors.push(`style.css: ${name} is not in ${name.startsWith("--plt-text") ? "text.css" : "light.css"}`);
for (const name of known.keys()) if (!used.has(name)) errors.push(`themes/light.css: ${name} is not used`);
for (const name of sizes.keys()) if (!used.has(name)) errors.push(`text.css: ${name} is not used`);

if (errors.length) {
  console.error(errors.join("\n"));
  process.exitCode = 1;
}
