// Runs before the first paint, so that the page does not flash in another theme
// or text size. src/theme.ts and src/text.ts keep the stored values.
(() => {
  let theme = "system";
  try {
    const size = localStorage.getItem("diffgrip.size");
    if (/^1[0-8]$/.test(size)) document.documentElement.style.setProperty("--size", `${size}px`);
    theme = localStorage.getItem("diffgrip.theme") || theme;
  } catch {
    // the settings from the server still apply
  }
  if (theme === "system") theme = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  document.documentElement.dataset.theme = theme;
})();
