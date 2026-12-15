// Los ayudantes vienen con el kit, junto con la versión de SALE con la que se prueban.
import { expect, type Page } from "@playwright/test";

export * from "../kit/e2e/sale";

const BOARD = "http://localhost:8780";

/** Cobra un monto desde SALE Cobros en un QR del comercio de ejemplo: un pago que no propuso el módulo. */
export async function payAmountInCobros(page: Page, amount: string) {
  const login = await page.request.post("/api/merchant/login", {
    data: { email: "dueno@ejemplo.mx", password: "desarrollo" },
  });
  expect(login.ok()).toBe(true);
  const { qrs } = await (await page.request.get("/api/merchant/qrs")).json();
  const point = qrs[0];
  if (!point) throw new Error("El comercio de ejemplo no tiene QR.");
  await page.addInitScript(() => sessionStorage.setItem("cobros-en-el-navegador", ""));
  await page.goto(`/comercio/cobrar/monto?qr=${point.id}`);
  const amountInput = page.getByLabel("Monto en pesos");
  if (await amountInput.isEnabled()) await amountInput.fill(amount);
  await page.getByRole("button", { name: /Seguir/ }).click();
  await page.getByRole("button", { name: "Enseñar QR de CoDi" }).click();
  await expect(page.locator('svg[aria-label="QR de CoDi del cobro"]')).toBeVisible();
  expect((await page.request.post(`${BOARD}/pagar-qr`)).ok()).toBe(true);
  await expect(page.getByRole("heading", { name: "Ya te pagaron" })).toBeVisible({
    timeout: 15_000,
  });
}
