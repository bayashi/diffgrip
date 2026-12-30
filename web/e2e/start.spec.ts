import { expect, saving, test } from "./app";

test("the first start opens an empty session", async ({ app, page }) => {
  await page.goto(app.url);

  const tabs = page.getByRole("navigation", { name: "Sessions" }).locator(".tab");
  await expect(tabs).toHaveCount(1);
  await expect(tabs).toHaveText(/^s[0-9a-f]{8}$/); // the ID, until the person gives a name
  const name = await tabs.innerText();

  await expect(page.getByRole("button", { name: "+Repo" })).toBeEnabled();
  await expect(page.getByRole("button", { name: "Comments (0)" })).toBeDisabled();
  await expect(page.getByText("Drop Repo Here")).toBeVisible();
  await expect(page.getByRole("heading", { name: `No repositories in ${name}` })).toBeVisible();
});

test("another start opens the last session", async ({ app, page }) => {
  await page.goto(app.url);
  const tabs = page.getByRole("navigation", { name: "Sessions" }).locator(".tab");
  await expect(tabs).toHaveCount(1);
  // The second one, because the first tab opens when the last session is not known.
  await page.getByRole("button", { name: "Session menu" }).click();
  await saving(page, "session", () => page.getByRole("button", { name: "+Session" }).click());
  await expect(tabs).toHaveCount(2);
  const names = await tabs.allInnerTexts();
  await expect(page).toHaveTitle(names[1]!);

  await page.goto("about:blank"); // an open page reports that it lost the app
  await app.stop();
  await app.start();
  await page.goto(app.url);
  await expect(tabs).toHaveText(names);
  await expect(page).toHaveTitle(names[1]!);
});

test("the settings start with their defaults", async ({ app, page }) => {
  await page.goto(app.url);
  await expect(page.getByRole("separator", { name: "Sidebar width" })).toHaveAttribute("aria-valuenow", "350");
  await page.getByRole("button", { name: "Settings" }).click();
  const settings = page.getByRole("dialog", { name: "Settings" });

  const sections = ["Diff", "Repository", "Behavior", "Open Editor", "Color Theme", "Font Size"];
  await expect(settings.getByRole("heading", { level: 3 })).toHaveText(sections.map((s) => new RegExp(`${s}$`)));
  for (const name of sections) {
    const fold = settings.getByRole("button", { name, exact: true });
    await expect(fold).toHaveAttribute("aria-expanded", "false");
    await fold.click();
  }

  await expect(settings.getByRole("button", { name: "Unified" })).toHaveAttribute("aria-pressed", "true");
  for (const [name, on] of [
    ["Ignore whitespace changes", false],
    ["Sticky headers", true],
    ["Show all files by default", false],
    ["Run git fetch with the reload button", false],
    ["Show spaces and tabs", false],
    ["Mark invisible characters", true],
    ['Show "Open in Editor" for binaries', false],
  ] as const)
    await expect(settings.getByRole("checkbox", { name }), name).toBeChecked({ checked: on });
  await expect(settings.getByRole("spinbutton", { name: "Commits shown without scrolling" })).toHaveValue("5");
  await expect(settings.getByRole("combobox", { name: "Tab Action Location" })).toHaveValue("left");
  await expect(settings.getByRole("combobox", { name: "Color Theme" })).toHaveValue("system");
  await expect(settings.getByRole("slider", { name: "Font Size" })).toHaveValue("14");
});

test("changed settings are kept after another start", async ({ app, page }) => {
  await page.goto(app.url);
  const settings = page.getByRole("dialog", { name: "Settings" });
  const open = async () => {
    await page.getByRole("button", { name: "Settings" }).click();
    for (const name of ["Behavior", "Color Theme"]) await settings.getByRole("button", { name, exact: true }).click();
  };
  const width = page.getByRole("separator", { name: "Sidebar width" });
  await expect(width).toHaveAttribute("aria-valuenow", "350");
  await saving(page, "sidebarWidth", () => width.press("ArrowRight"));
  await open();
  await saving(page, "tabAction", () => settings.getByRole("combobox", { name: "Tab Action Location" }).selectOption("Right"));
  await saving(page, "theme", () => settings.getByRole("combobox", { name: "Color Theme" }).selectOption("Dark"));

  await page.goto("about:blank");
  await app.stop();
  await app.start();
  await page.goto(app.url);
  await expect(width).toHaveAttribute("aria-valuenow", "370");
  await open();
  await expect(settings.getByRole("combobox", { name: "Tab Action Location" })).toHaveValue("right");
  await expect(settings.getByRole("combobox", { name: "Color Theme" })).toHaveValue("dark");
});
