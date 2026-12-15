import { execSync } from "node:child_process";
import { test } from "@playwright/test";

test("cumple el contrato de SALE", () => {
  execSync("make conforme", { cwd: "..", stdio: "inherit" });
});
