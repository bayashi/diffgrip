import { test as base, expect } from "@playwright/test";
import { spawn, type ChildProcess } from "node:child_process";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const binary = process.env.DIFFGRIP_BIN ?? fileURLToPath(new URL("../../out/e2e/diffgrip", import.meta.url));

/** A diffgrip of its own, with an empty home folder, so that a test never sees the data of the person who runs it. */
export class App {
  url = "";
  private process?: ChildProcess;

  constructor(readonly home: string) {}

  async start() {
    const child = spawn(binary, ["--no-open", "--port", "0", "--port-mcp", "0"], {
      cwd: this.home,
      env: { PATH: process.env.PATH, HOME: this.home }, // no XDG_*, which would point outside
      stdio: ["ignore", "pipe", "pipe"],
    });
    this.process = child;
    let output = "";
    this.url = await new Promise<string>((resolve, reject) => {
      const read = (data: Buffer) => {
        output += data;
        const found = /running at (http:\S+)/.exec(output);
        if (found) resolve(found[1]!);
      };
      child.stdout.on("data", read);
      child.stderr.on("data", read);
      child.on("error", reject);
      child.on("exit", (code) => reject(new Error(`diffgrip ended with ${code}:\n${output}`)));
    });
  }

  async stop() {
    const child = this.process;
    this.process = undefined;
    if (!child || child.exitCode !== null || child.signalCode !== null) return;
    const ended = new Promise((resolve) => child.once("exit", resolve));
    child.kill();
    await ended;
  }
}

export const test = base.extend<{ app: App }>({
  app: async ({}, use) => {
    const home = await mkdtemp(join(tmpdir(), "diffgrip-e2e-"));
    const app = new App(home);
    try {
      await app.start();
      await use(app);
    } finally {
      await app.stop();
      await rm(home, { recursive: true, force: true });
    }
  },
  // Every test also checks that the page has no errors and stays off the network.
  page: async ({ page }, use) => {
    const problems: string[] = [];
    page.on("pageerror", (e) => problems.push(`error: ${e.message}`));
    // The Content-Security-Policy stops most requests to other hosts, and only the console tells.
    page.on("console", (m) => m.type() === "error" && problems.push(`console: ${m.text()}`));
    page.on("request", (r) => {
      const { protocol, hostname } = new URL(r.url());
      if (protocol.startsWith("http") && hostname !== "127.0.0.1") problems.push(`request: ${r.url()}`);
    });
    await use(page);
    expect(problems).toEqual([]);
  },
});

export { expect };
