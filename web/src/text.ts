import { ref } from "vue";

/** Pixels of the body text. The rest is in proportion. */
export const sizes = [10, 11, 12, 13, 14, 15, 16, 17, 18];
const USUAL = 14;
const KEY = "diffgrip.size"; // public/theme.js reads it before the first paint

/** Height of a line of code in pixels, the same as --row in style.css. */
export const row = ref(20);

export function applySize(size: number) {
  if (!(size >= sizes[0]! && size <= sizes.at(-1)!)) size = USUAL; // config.json can have any number
  row.value = Math.round((20 * size) / USUAL);
  document.documentElement.style.setProperty("--size", `${size}px`);
  try {
    localStorage.setItem(KEY, String(size));
  } catch {
    // the next start may flash
  }
}
