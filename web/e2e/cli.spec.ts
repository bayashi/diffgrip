import { writeFile } from "node:fs/promises";
import { createServer, type AddressInfo } from "node:net";
import { join } from "node:path";
import { expect, saving, test } from "./app";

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

test("a start with a repository without uncommitted changes opens its branch", async ({ stopped: app, page }) => {
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, {});
  await app.git(root, "switch", "--quiet", "--create", "feature");
  await writeFile(join(root, "cart.txt"), "banana\n");
  await app.git(root, "commit", "--quiet", "--all", "--message=Change");
  await app.start(["--port", "0", "--port-mcp", "0", root]);

  await expect.poll(() => app.opened()).toHaveLength(1);
  await page.goto((await app.opened())[0]!);
  await expect(page.getByRole("button", { name: "Branch", exact: true })).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("button", { name: "Uncommitted" })).toHaveAttribute("aria-pressed", "false");
  await expect(page.getByRole("region", { name: "cart.txt" }).getByRole("row", { name: "banana" })).toBeVisible();
});

test("a repository given while diffgrip runs goes to the running app", async ({ app, page }) => {
  await page.goto(app.url);
  const tabs = page.getByRole("navigation", { name: "Sessions" }).locator(".tab");
  await expect(tabs).toHaveCount(1);
  const shop = await app.repository("shop", { "cart.txt": "apple\n" }, { "cart.txt": "banana\n" });
  const blog = await app.repository("blog", { "post.txt": "red\n" }, { "post.txt": "blue\n" });

  const quiet = await app.run("--no-open", "--name", "From an agent", shop);
  expect(quiet.stdout).toMatch(new RegExp(`^${app.url}#s[0-9a-f]{8}\n$`)); // only the address, for scripts
  await expect(tabs).toHaveCount(2); // without a reload
  expect(await app.opened()).toEqual([]);

  const loud = await app.run("--name", "From a person", blog);
  const link = loud.stdout.trim().split("\n").at(-1)!;
  expect(link.split("#")[0]).toBe(app.url);
  await expect(tabs).toHaveCount(3);
  await expect.poll(() => app.opened()).toEqual([link]);

  await tabs.getByText("From an agent", { exact: true }).click();
  await expect(page.getByRole("region", { name: "cart.txt" }).getByRole("row", { name: "banana" })).toBeVisible();
});

test("ports that are in use do not stop the start", async ({ stopped: app, page }) => {
  const other = createServer();
  await new Promise<void>((resolve) => other.listen(0, "127.0.0.1", resolve));
  try {
    const { port } = other.address() as AddressInfo;
    await app.start(["--no-open", "--port", `${port}`, "--port-mcp", `${port}`]);

    const used = Number(new URL(app.url).port);
    expect(used).toBeGreaterThan(port);
    expect(used).toBeLessThan(port + 10);
    await expect.poll(() => app.output).toContain(`AI agents cannot connect: port ${port} is in use.`);
    await page.goto(app.url);
    await expect(page.getByRole("button", { name: "+Repo" })).toBeEnabled();
  } finally {
    other.close();
  }
});

test("Ctrl+C ends diffgrip while a page is open", async ({ app, browser }) => {
  const other = await browser.newPage(); // page would report that it lost the app
  const listening = other.waitForResponse((r) => r.url().endsWith("/api/events"));
  await other.goto(app.url);
  await listening;

  expect(await app.stop("SIGINT")).toBe(0); // 1 when the connection of the page held it up
  await other.close();
});

test("a start with a repository works after diffgrip was killed", async ({ app, page }) => {
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, { "cart.txt": "banana\n" });
  await app.stop("SIGKILL");
  await app.start(["--port", "0", "--port-mcp", "0", "--name", "Login fix", root]);

  await expect.poll(() => app.opened()).toHaveLength(1);
  const [address] = await app.opened();
  expect(address!.split("#")[0]).toBe(app.url);
  await page.goto(address!);
  await expect(page.getByRole("navigation", { name: "Sessions" }).locator(".tab")).toHaveCount(2); // the first one is still there
  await expect(page).toHaveTitle("Login fix");
  await expect(page.getByRole("region", { name: "cart.txt" }).getByRole("row", { name: "banana" })).toBeVisible();
});

test("a session made while diffgrip does not run opens at the next start", async ({ app, page }) => {
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, { "cart.txt": "banana\n" });
  await saving(page, "session", () => page.goto(app.url)); // so that another session is the last one
  await page.goto("about:blank");
  await app.stop();

  const made = await app.run("--no-open", "--name", "Login fix", root); // it ends, so it did not start the app
  expect(made.stdout).toBe("");
  expect(made.stderr).toContain("diffgrip is not running.");

  await app.start();
  await page.goto(app.url);
  await expect(page.getByRole("navigation", { name: "Sessions" }).locator(".tab")).toHaveCount(2);
  await expect(page).toHaveTitle("Login fix");
  await expect(page.getByRole("region", { name: "cart.txt" }).getByRole("row", { name: "banana" })).toBeVisible();
  expect(await app.opened()).toEqual([]); // --no-open, both times
});

test("a wrong command creates no session", async ({ stopped: app, page }) => {
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, {});
  expect((await app.run("--no-open", "--name", "Taken", root)).code).toBe(0);
  const refuse = async (reason: string, ...args: string[]) => {
    const { code, stdout, stderr } = await app.run(...args);
    expect({ code, stdout }, args.join(" ")).toEqual({ code: 1, stdout: "" });
    expect(stderr).toContain(reason);
  };

  await refuse('a session named "Taken" already exists', "--no-open", "--name", "Taken", root);
  await refuse("This folder does not exist.", "--no-open", root, "missing"); // the other one is fine
  await refuse("This folder is not a Git repository.", "--no-open", root, app.home);
  await refuse("--name needs a repository", "--name", "Alone");
  await refuse("have no effect here", "--no-open", "--port", "0", root);
  await app.start();
  await refuse("diffgrip is already running", "--port", "0", root);

  await page.goto(app.url);
  await expect(page.getByRole("navigation", { name: "Sessions" }).locator(".tab")).toHaveText(["Taken"]);
});
