import { expect, test } from "./app";

test("a session that an agent creates shows up in the open page", async ({ app, page }) => {
  await page.goto(app.url);
  const tabs = page.getByRole("navigation", { name: "Sessions" }).locator(".tab");
  await expect(tabs).toHaveCount(1);
  const first = await tabs.innerText();
  await expect(page).toHaveTitle(first);
  const root = await app.repository("shop", { "cart.txt": "apple\n" }, { "cart.txt": "banana\n" });

  await expect.poll(() => app.output).toContain("MCP server for AI agents: ");
  const [, server] = /MCP server for AI agents: (\S+)/.exec(app.output)!;
  const answer = await fetch(server!, {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json, text/event-stream" },
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: 1,
      method: "tools/call",
      params: { name: "create_session", arguments: { name: "Login fix", repositories: [root], show: "uncommitted" } },
    }),
  });
  expect(answer.ok).toBe(true);
  const { result } = (await answer.json()) as { result: { isError?: boolean; content: { text: string }[] } };
  expect(result.isError, result.content[0]!.text).toBeFalsy();
  const link = /http:\S+#s[0-9a-f]{8}/.exec(result.content[0]!.text)?.[0];
  expect(link?.split("#")[0]).toBe(app.url);

  await expect(tabs).toHaveCount(2); // without a reload
  await expect(tabs.getByText("Login fix", { exact: true })).toBeVisible();
  await expect(page).toHaveTitle(first); // the person is not moved to it
  await page.goto(link!);
  await expect(page).toHaveTitle("Login fix");
  await expect(page.getByRole("region", { name: "cart.txt" }).getByRole("row", { name: "banana" })).toBeVisible();
});
