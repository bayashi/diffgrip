import { expect, test } from "./app";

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

test("another start opens the same session", async ({ app, page }) => {
  await page.goto(app.url);
  const tabs = page.getByRole("navigation", { name: "Sessions" }).locator(".tab");
  await expect(tabs).toHaveCount(1);
  const name = await tabs.innerText();

  await page.goto("about:blank"); // an open page reports that it lost the app
  await app.stop();
  await app.start();
  await page.goto(app.url);
  await expect(tabs).toHaveText([name]);
});

test("the settings start with their defaults", async ({ app, page }) => {
  await page.goto(app.url);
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
  await expect(settings.getByRole("combobox", { name: "Color Theme" })).toHaveValue("system");
  await expect(settings.getByRole("slider", { name: "Font Size" })).toHaveValue("14");
});
