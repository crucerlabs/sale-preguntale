// Lo que hacen las personas en SALE antes y después de tu pantalla. Lo tuyo va en tus pruebas.
import { expect, type Page } from "@playwright/test";

const BOARD = "http://localhost:8780";
let counter = 0;

/** El QR que SALE le da al módulo en el comercio de ejemplo. */
const qrOf = (module: string) => `ejemploqr${module}`;

/** SALE da de alta el módulo unos segundos después de que contesta: una página abierta antes no lo muestra hasta recargarla. */
async function waitUntil(isReady: () => Promise<boolean>) {
  await expect.poll(isReady, { timeout: 30_000 }).toBe(true);
}

/** El QR del comercio de ejemplo que abre el módulo. */
export async function openCustomerScreen(page: Page, module: string) {
  const qr = qrOf(module);
  await waitUntil(async () => {
    const response = await page.request.get(`/api/q/${qr}`);
    return response.ok() && (await response.json()).module !== "";
  });
  await page.goto(`/p/q/${qr}`);
  counter += 1;
  const phone = `55${String(Date.now()).slice(-5)}${String(counter).padStart(3, "0")}`;
  await page.getByLabel("Tu número de celular").fill(phone);
  await page.getByRole("button", { name: "Continuar" }).click();
  return page.frameLocator("iframe");
}

/** Confirma lo que propuso el módulo y lo acepta en el banco simulado. */
export async function pay(page: Page) {
  await page.getByRole("button", { name: "Mandar el cobro a mi banco" }).click();
  await expect(page.getByRole("heading", { name: "Acepta en la app de tu banco" })).toBeVisible();
  const response = await page.request.post(`${BOARD}/pagar-push`);
  expect(response.ok()).toBe(true);
  await expect(page.getByRole("heading", { name: /Ya pagaste/ })).toBeVisible({ timeout: 15_000 });
}

async function signInAsOwner(page: Page) {
  // Cinco entradas fallidas bloquean la cuenta; las correctas no cuentan.
  const response = await page.request.post("/api/merchant/login", {
    data: { email: "dueno@ejemplo.mx", password: "desarrollo" },
  });
  expect(response.ok()).toBe(true);
}

/** Entra como el dueño del comercio de ejemplo a la configuración del módulo. */
export async function openMerchantScreen(page: Page, module: string) {
  await signInAsOwner(page);
  await waitUntil(async () => {
    const response = await page.request.get("/api/merchant/modules");
    const modules: { id: string; installed: boolean }[] = response.ok()
      ? (await response.json()).modules
      : [];
    return modules.some((one) => one.id === module && one.installed);
  });
  await page.goto(`/panel/modulos/${module}`);
  return page.frameLocator("iframe");
}

/** Entra a SALE Cobros como el dueño, que también cobra, y arma la cuenta con el módulo en su QR de ejemplo. */
export async function openTeamScreen(page: Page, module: string) {
  await signInAsOwner(page);
  let point: { id: string } | undefined;
  await waitUntil(async () => {
    const response = await page.request.get("/api/merchant/qrs");
    const qrs: { id: string; slug: string; team_modules: string[] }[] = response.ok()
      ? (await response.json()).qrs
      : [];
    point = qrs.find((one) => one.slug === qrOf(module) && one.team_modules.includes(module));
    return point !== undefined;
  });
  // En una pestaña, SALE Cobros pide instalarla primero; las pruebas la usan ahí.
  await page.addInitScript(() => sessionStorage.setItem("cobros-en-el-navegador", ""));
  await page.goto(`/comercio/cobrar/modulo/${module}?qr=${point?.id}`);
  return page.frameLocator("iframe");
}

/** Abre sin marco la pantalla que está enseñando SALE y comprueba que nada se salga por un lado, del celular a la computadora. */
export async function expectFits(page: Page, loaded: string) {
  const url = await page.locator("iframe").getAttribute("src");
  await page.goto(String(url));
  await expect(page.getByText(loaded)).toBeVisible();
  for (const width of [320, 360, 820, 1280, 1440]) {
    await page.setViewportSize({ width, height: 800 });
    const content = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(content, `a ${width} px`).toBeLessThanOrEqual(width);
  }
}
