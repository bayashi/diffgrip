import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "e2e",
  outputDir: "../out/e2e/results",
  fullyParallel: true, // every test has its own app and home folder
  forbidOnly: !!process.env.CI,
  timeout: 20_000,
  reporter: "list",
  use: { trace: "retain-on-failure" },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});
