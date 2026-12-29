const TIME = 180; // milliseconds

export function useSlide() {
  let moving: HTMLElement | undefined;
  let skip = false;
  let from: number | undefined; // height where a move was turned around

  function run(el: HTMLElement, opening: boolean, done: () => void) {
    const start = from;
    from = undefined;
    if (skip || matchMedia("(prefers-reduced-motion: reduce)").matches) {
      skip = false;
      return done();
    }
    // What is below the screen does not count, or a long box would rush by.
    const { top, height } = el.getBoundingClientRect();
    const seen = Math.min(height, Math.max(0, innerHeight - top));
    const heights = opening ? [start ?? 0, seen] : [Math.min(start ?? seen, seen), 0];
    moving = el;
    el.style.overflow = "hidden";
    const move = el.animate({ height: heights.map((h) => `${h}px`) }, { duration: TIME, easing: "ease-out" });
    move.onfinish = move.oncancel = () => {
      if (moving === el) moving = undefined;
      el.style.overflow = "";
      done();
    };
  }
  return {
    enter: (el: Element, done: () => void) => run(el as HTMLElement, true, done),
    leave: (el: Element, done: () => void) => run(el as HTMLElement, false, done),
    /** Call it before the box changes. at once: no movement, for a jump that needs the final height. */
    turn(atOnce: boolean) {
      from = moving?.offsetHeight;
      skip = atOnce;
    },
  };
}
