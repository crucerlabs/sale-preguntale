// Las capturas de tu README: corre make capturas. Siembra datos que se vean bien y toma solo el marco de tu módulo.
import { expect, type Page, test } from "@playwright/test";
import { openCustomerScreen, openMerchantScreen, openTeamScreen } from "./sale";

const capture = (page: Page, name: string) =>
  page.locator("iframe").screenshot({ path: `../capturas/${name}.png`, animations: "disabled" });

test("capturas de las pantallas para el README", async ({ page }) => {
  const settings = await openMerchantScreen(page, "propina");
  await settings.getByLabel("Porcentajes que ofreces").fill("10, 15, 20");
  await settings.getByRole("button", { name: "Guardar" }).click();
  await expect(settings.getByText("Guardado.")).toBeVisible();
  await capture(page, "comercio");

  const bill = await openCustomerScreen(page, "propina");
  await bill.getByLabel("Total de la cuenta").fill("350");
  await bill.getByText("15%").click();
  await expect(bill.getByRole("button", { name: "Seguir con $402.50" })).toBeVisible();
  await capture(page, "cliente");

  const team = await openTeamScreen(page, "propina");
  await team.getByLabel("Total de la cuenta").fill("520");
  await expect(team.getByRole("button", { name: "Seguir con $520.00" })).toBeVisible();
  await capture(page, "equipo");
});
