/** All but "system" have a file in themes/. */
export const themes = [
  { id: "system", name: "System" },
  { id: "light", name: "Light" },
  { id: "dark", name: "Dark" },
] as const satisfies { id: string; name: string }[];
export type Theme = (typeof themes)[number]["id"];

const KEY = "diffgrip.theme"; // public/theme.js reads it before the first paint
const dark = matchMedia("(prefers-color-scheme: dark)");
let chosen: Theme = "system";

function paint() {
  document.documentElement.dataset.theme = chosen === "system" ? (dark.matches ? "dark" : "light") : chosen;
}
dark.addEventListener("change", paint);

export function applyTheme(theme: Theme) {
  chosen = themes.some((t) => t.id === theme) ? theme : "system"; // config.json can have any name
  paint();
  try {
    localStorage.setItem(KEY, chosen);
  } catch {
    // the next start may flash
  }
}
