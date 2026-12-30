import { test as base, expect, type Page } from "@playwright/test";
import { execFile, spawn, type ChildProcess } from "node:child_process";
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { delimiter, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";

const binary = process.env.DIFFGRIP_BIN ?? fileURLToPath(new URL("../../out/e2e/diffgrip", import.meta.url));

const exec = promisify(execFile);

/** A diffgrip of its own, with an empty home folder, so that a test never sees the data of the person who runs it. */
export class App {
  url = "";
  output = ""; // of the last start, standard error too
  private process?: ChildProcess;
  private readonly bin: string;
  private readonly env: NodeJS.ProcessEnv;

  constructor(readonly home: string) {
    this.bin = join(home, "bin");
    this.env = { PATH: `${this.bin}${delimiter}${process.env.PATH}`, HOME: home }; // no XDG_*, which would point outside
  }

  /** Replaces the commands that open a browser, so that a test never opens a real one. */
  async prepare() {
    await mkdir(this.bin);
    for (const name of ["xdg-open", "open"]) await writeFile(join(this.bin, name), `#!/bin/sh\necho "$1" >> "$HOME/opened"\n`, { mode: 0o755 });
  }

  /** The addresses that diffgrip opened in the browser. */
  async opened() {
    const text = await readFile(join(this.home, "opened"), "utf8").catch(() => "");
    return text.split("\n").filter(Boolean);
  }

  /** Makes a repository with one commit. The changed files are not committed. */
  async repository(name: string, committed: Record<string, string>, changed: Record<string, string>) {
    const root = join(this.home, name);
    const write = async (files: Record<string, string>) => {
      for (const [path, text] of Object.entries(files)) {
        await mkdir(dirname(join(root, path)), { recursive: true });
        await writeFile(join(root, path), text);
      }
    };
    await mkdir(root);
    await this.git(root, "init", "--quiet", "--initial-branch=main");
    await write(committed);
    await this.git(root, "add", ".");
    await this.git(root, "commit", "--quiet", "--message=Start");
    await write(changed);
    return root;
  }

  async git(root: string, ...args: string[]) {
    await exec("git", ["-C", root, "-c", "user.name=E2E", "-c", "user.email=e2e@example.com", ...args], { env: this.env });
  }

  /** Calls the API that the page uses, to set up what a test needs. */
  async call<T>(method: string, path: string, body?: unknown) {
    const answer = await fetch(`${this.url}api/${path}`, { method, headers: { "Content-Type": "application/json" }, body: body === undefined ? undefined : JSON.stringify(body) });
    const text = await answer.text();
    if (!answer.ok) throw new Error(`${method} ${path}: ${answer.status} ${text}`);
    return (text ? JSON.parse(text) : undefined) as T;
  }

  /** Runs a command that ends by itself. */
  async run(...args: string[]) {
    return this.answer("", ...args);
  }

  /** The same, for a command that asks. */
  async answer(input: string, ...args: string[]) {
    const running = exec(binary, args, { cwd: this.home, env: this.env, timeout: 10_000 });
    running.child.stdin!.end(input);
    try {
      return { code: 0, ...(await running) };
    } catch (e) {
      const failed = e as { code?: unknown; stdout: string; stderr: string };
      if (typeof failed.code !== "number") throw e; // such as after the timeout
      return { code: failed.code, stdout: failed.stdout, stderr: failed.stderr };
    }
  }

  async start(args = ["--no-open", "--port", "0", "--port-mcp", "0"], cwd = this.home) {
    const child = spawn(binary, args, { cwd, env: this.env, stdio: ["ignore", "pipe", "pipe"] });
    this.process = child;
    this.output = "";
    this.url = await new Promise<string>((resolve, reject) => {
      const read = (data: Buffer) => {
        this.output += data;
        const found = /running at (http:\S+)/.exec(this.output);
        if (found) resolve(found[1]!);
      };
      child.stdout.on("data", read);
      child.stderr.on("data", read);
      child.on("error", reject);
      child.on("exit", (code) => reject(new Error(`diffgrip ended with ${code}:\n${this.output}`)));
    });
  }

  /** Returns the exit code, or null when the signal ended it. */
  async stop(signal: NodeJS.Signals = "SIGTERM") {
    const child = this.process;
    this.process = undefined;
    if (!child || child.exitCode !== null || child.signalCode !== null) return child?.exitCode;
    const ended = new Promise<number | null>((resolve) => child.once("exit", resolve));
    child.kill(signal);
    return ended;
  }
}

/** stopped is the same app before its first start. */
export const test = base.extend<{ stopped: App; app: App }>({
  stopped: async ({}, use) => {
    const home = await mkdtemp(join(tmpdir(), "diffgrip-e2e-"));
    const app = new App(home);
    try {
      await app.prepare();
      await use(app);
    } finally {
      await app.stop();
      await rm(home, { recursive: true, force: true });
    }
  },
  app: async ({ stopped }, use) => {
    await stopped.start();
    await use(stopped);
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

/** Does something that changes a setting, and waits until it is saved. The page also saves other settings by itself. */
export async function saving(page: Page, setting: string, change: () => Promise<unknown>) {
  const answer = page.waitForResponse((r) => r.url().endsWith("/api/settings") && r.request().method() === "PUT" && setting in r.request().postDataJSON());
  await change();
  expect((await answer).ok()).toBe(true);
}

export { expect };
