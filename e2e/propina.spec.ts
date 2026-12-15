import { expect, test } from "@playwright/test";
import { expectFits, openCustomerScreen, openMerchantScreen, openTeamScreen, pay } from "./sale";

test("la propina que elige quien paga llega al comercio", async ({ page, browser }) => {
  const owner = await (await browser.newContext()).newPage();
  const settings = await openMerchantScreen(owner, "propina");
  await settings.getByLabel("Porcentajes que ofreces").fill("12, 18");
  await settings.getByRole("button", { name: "Guardar" }).click();
  await expect(settings.getByText("Guardado.")).toBeVisible();
  const before = Number((await settings.locator("#earned").innerText()).replace(/[$,]/g, ""));

  const bill = await openCustomerScreen(page, "propina");
  await bill.getByLabel("Total de la cuenta").fill("100");
  await bill.getByText("18%").click();
  await bill.getByRole("button", { name: "Seguir con $118.00" }).click();
  await expect(page.getByText("Cuenta con 18% de propina")).toBeVisible();
  await expect(page.getByText("$118.00", { exact: true })).toBeVisible();
  await pay(page);

  await expect(async () => {
    await owner.reload();
    const earned = owner.frameLocator("iframe").locator("#earned");
    await expect(earned).toHaveText(`$${(before + 18).toFixed(2)}`, { timeout: 1_000 });
  }).toPass({ timeout: 15_000 });
});

test("el equipo arma la cuenta en SALE Cobros", async ({ page }) => {
  const bill = await openTeamScreen(page, "propina");
  await expect(bill.getByRole("heading", { name: "Arma la cuenta" })).toBeVisible();
  await bill.getByLabel("Total de la cuenta").fill("250");
  await bill.getByRole("button", { name: "Seguir con $250.00" }).click();
  await expect(page).toHaveURL(/\/comercio\/cobrar\/[0-9a-f-]{36}/);
  await expect(page.getByText("$250.00", { exact: true })).toBeVisible();
});

test("las pantallas caben en celular, tablet y computadora", async ({ page }) => {
  await openMerchantScreen(page, "propina");
  await expectFits(page, "Porcentajes que ofreces");
  await openCustomerScreen(page, "propina");
  await expectFits(page, "Total de la cuenta");
  await openTeamScreen(page, "propina");
  await expectFits(page, "Total de la cuenta");
});
