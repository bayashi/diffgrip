import { writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect, test, type App } from "./app";

/** Creates a session with the repository, and returns the function that comments on its cart.txt. */
async function sessionOf(app: App, name: string, root: string) {
  const { stdout } = await app.run("--no-open", "--name", name, root);
  const id = stdout.trim().split("#")[1]!;
  const [repo] = await app.call<{ id: string }[]>("GET", `sessions/${id}/repos`);
  const comment = (body: string, code: string) =>
    app.call("POST", `repos/${repo!.id}/comments?scope=uncommitted`, { path: "cart.txt", side: "new", startLine: 1, code: [code], body });
  return { id, repo: repo!.id, comment };
}

test("prune asks first, and removes only what it lists", async ({ app, page }) => {
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, {});
  const work = async (branch: string, line: string) => {
    await app.git(root, "switch", "--quiet", "--create", branch);
    await writeFile(join(root, "cart.txt"), `${line}\n`);
  };
  const kept = await sessionOf(app, "Kept", root);
  const old = await sessionOf(app, "Old", root);
  await work("done", "banana");
  await kept.comment("On a merged branch", "banana");
  await app.git(root, "commit", "--quiet", "--all", "--message=Done");
  await app.git(root, "switch", "--quiet", "main");
  await app.git(root, "merge", "--quiet", "--no-ff", "--message=Merge", "done");
  await work("open", "cherry");
  await app.git(root, "commit", "--quiet", "--all", "--message=Open");
  await writeFile(join(root, "cart.txt"), "melon\n");
  await kept.comment("On an open branch", "melon");
  await old.comment("In a removed session", "melon");
  await app.call("DELETE", `sessions/${old.id}`);

  for (const input of ["\n", "n\n"]) {
    const asked = await app.answer(input, "prune");
    expect(asked.stdout).toMatch(/merged +done +1 comment \(1 open\)/);
    expect(asked.stdout).toMatch(/Removed sessions\n +Old +1 comment \(1 open\)/);
    expect(asked.stdout).toContain("Remove 2 comments?"); // still 2 the second time
    expect(asked.stdout).toContain("Nothing removed.");
  }
  expect((await app.answer("y\n", "prune")).stdout).toContain("Removed 2 comments.");
  expect((await app.run("prune")).stdout).toMatch(/^No comments from /);

  await page.goto(`${app.url}#${kept.id}`);
  await expect(page.getByRole("button", { name: "Comments (1)" })).toBeEnabled();
  await expect(page.getByText("On an open branch")).toBeVisible();
});

test("prune finds deleted branches, and repositories that left their session", async ({ app, page }) => {
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, {});
  const other = await app.repository("blog", { "cart.txt": "red\n" }, { "cart.txt": "blue\n" });
  const shop = await sessionOf(app, "Shop", root);
  await app.git(root, "switch", "--quiet", "--create", "tried");
  await writeFile(join(root, "cart.txt"), "banana\n");
  await shop.comment("On a deleted branch", "banana");
  await app.git(root, "commit", "--quiet", "--all", "--message=Try");
  await app.git(root, "switch", "--quiet", "main");
  await app.git(root, "branch", "--quiet", "--delete", "--force", "tried");
  await writeFile(join(root, "cart.txt"), "melon\n");
  await shop.comment("On the default branch", "melon");
  const blog = await sessionOf(app, "Blog", other);
  await blog.comment("In a repository that left", "blue");
  await app.call("DELETE", `repos/${blog.repo}`);

  const { stdout } = await app.answer("y\n", "prune");
  expect(stdout).toMatch(/gone +tried +1 comment \(1 open\)/);
  expect(stdout).toContain(`Repositories that are no longer in their session\n  ${other} in Blog  1 comment (1 open)\n`);
  expect(stdout).toContain("Removed 2 comments.");
  expect((await app.run("prune")).stdout).toMatch(/^No comments from /);

  await page.goto(`${app.url}#${shop.id}`);
  await expect(page.getByRole("button", { name: "Comments (1)" })).toBeEnabled();
  await expect(page.getByText("On the default branch")).toBeVisible();
});
