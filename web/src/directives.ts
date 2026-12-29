import type { Directive } from "vue";

export const vSelectText: Directive<HTMLInputElement> = { mounted: (el) => el.select() };

const closers = new WeakMap<Element, AbortController>();

export const vCloseMenu: Directive<HTMLElement, () => void> = {
  mounted(el, { value: close }) {
    const stop = new AbortController();
    closers.set(el, stop);
    window.addEventListener("keydown", (e) => e.key === "Escape" && close(), { signal: stop.signal });
    window.addEventListener("pointerdown", (e) => !el.parentElement?.contains(e.target as Node) && close(), { signal: stop.signal });
  },
  unmounted: (el) => closers.get(el)?.abort(),
};
