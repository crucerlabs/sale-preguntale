import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: ".",
  // Las capturas solo se toman con make capturas.
  testIgnore: process.env.CAPTURAS ? [] : ["capturas.spec.ts"],
  // El banco simulado acepta "el último cobro": dos pruebas a la vez se pisarían.
  workers: 1,
  forbidOnly: Boolean(process.env.CI),
  use: { ...devices["Pixel 7"], baseURL: "http://localhost:8781", trace: "retain-on-failure" },
  webServer: {
    command: "make run",
    cwd: "..",
    url: "http://localhost:8782/sale.module.json",
    timeout: 120_000,
    reuseExistingServer: true,
    gracefulShutdown: { signal: "SIGTERM", timeout: 5_000 },
  },
});
