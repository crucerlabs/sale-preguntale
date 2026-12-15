// Las capturas de tu README: corre make capturas. Siembra datos que se vean bien y toma solo el marco de tu módulo.
import { expect, type Page, test } from "@playwright/test";
import { openMerchantScreen, payAmountInCobros } from "./sale";

const capture = (page: Page, name: string) =>
  page.locator("iframe").screenshot({ path: `../capturas/${name}.png`, animations: "disabled" });

test.describe.configure({ timeout: 180_000 });

test("capturas de las pantallas para el README", async ({ page, browser }) => {
  const owner = await (await browser.newContext()).newPage();
  for (const amount of ["185", "62.50", "340"]) await payAmountInCobros(page, amount);

  const panel = await openMerchantScreen(owner, "preguntale");
  await expect(panel.getByRole("button", { name: "Preguntar" })).toBeVisible();
  await capture(owner, "comercio");

  await panel.getByRole("button", { name: "¿Cuánto vendí esta semana?" }).click();
  await expect(panel.locator("#answer").getByText(/Llevas/)).toBeVisible({ timeout: 30_000 });
  await panel.getByText("Cómo lo calculé").first().click();
  await capture(owner, "respuesta");
});
