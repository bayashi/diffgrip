import { expect, test } from "./app";

test("a start with a repository opens its diff in a new session", async ({ stopped: app, page }) => {
  const root = await app.repository("shop", { "src/cart.txt": "apple\n" }, { "src/cart.txt": "apple\nbanana\n", "new.txt": "cherry\n" });
  await app.start(["--port", "0", "--port-mcp", "0", "--name", "Login fix", "."], root);

  await expect.poll(() => app.opened()).toEqual([expect.stringMatching(/#s[0-9a-f]{8}$/)]);
  const [address] = await app.opened();
  expect(address!.split("#")[0]).toBe(app.url);
  await page.goto(address!);

  await expect(page.getByRole("navigation", { name: "Sessions" }).locator(".tab")).toHaveText(["Login fix"]);
  await expect(page.getByRole("button", { name: "Uncommitted" })).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("region", { name: "src/cart.txt" }).getByRole("row", { name: "banana" })).toBeVisible();
  await expect(page.getByRole("region", { name: "new.txt" }).getByRole("row", { name: "cherry" })).toBeVisible();
});
