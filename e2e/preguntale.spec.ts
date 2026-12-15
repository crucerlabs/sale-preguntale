import { expect, type FrameLocator, type Page, test } from "@playwright/test";
import { expectFits, openMerchantScreen, payAmountInCobros } from "./sale";

// A payment goes through SALE Cobros and the bank before the question.
test.describe.configure({ timeout: 120_000 });

const paymentsIn = async (panel: FrameLocator) =>
  Number(
    (await panel.locator("#coverage-count").innerText())
      .match(/Llevo ([\d,]+)/)?.[1]
      .replace(/,/g, "") ?? 0,
  );

/** Recarga la pantalla del dueño hasta que SALE le avise del cobro. */
async function untilPaymentArrives(owner: Page, before: number) {
  let panel = owner.frameLocator("iframe");
  await expect(async () => {
    await owner.reload();
    panel = owner.frameLocator("iframe");
    await expect(panel.locator("#coverage-count")).toHaveText(/Llevo/, { timeout: 3_000 });
    expect(await paymentsIn(panel)).toBe(before + 1);
  }).toPass({ timeout: 30_000 });
  return panel;
}

test("el dueño pregunta y recibe la respuesta con sus números y cómo la calculó", async ({
  page,
  browser,
}) => {
  const owner = await (await browser.newContext()).newPage();
  const first = await openMerchantScreen(owner, "preguntale");
  await expect(first.locator("#coverage:not([hidden]), #empty:not([hidden])")).toHaveCount(1);
  const before = (await first.locator("#coverage").isVisible()) ? await paymentsIn(first) : 0;

  await payAmountInCobros(page, "250");

  const panel = await untilPaymentArrives(owner, before);
  await expect(panel.getByText("Veo tus cobros con SALE.")).toBeVisible();
  await panel.getByRole("button", { name: "¿Cuánto vendí esta semana?" }).click();

  const answer = panel.locator("#answer");
  await expect(
    answer.getByText(new RegExp(`Llevas \\$[\\d,]+\\.\\d{2} en ${before + 1} cobros?`)),
  ).toBeVisible({
    timeout: 30_000,
  });
  await answer.getByText("Cómo lo calculé").click();
  await expect(answer.getByText("Revisé desde cuándo tengo tus cobros y tus cajas.")).toBeVisible();
  await expect(answer.getByText(/Sumé tus ventas/)).toBeVisible();
  await expect(answer.getByText(/No pude comprobar/)).toBeHidden();

  // The answer on screen is not repeated below; it moves there with the next question.
  await panel.getByRole("button", { name: "¿Qué día de la semana vendo más?" }).click();
  await expect(answer.getByText("¿Qué día de la semana vendo más?")).toBeVisible({
    timeout: 30_000,
  });
  await expect(panel.locator("#recent summary").first()).toHaveText("¿Cuánto vendí esta semana?");
});

test("un número que ninguna consulta respalda se marca", async ({ page }) => {
  const panel = await openMerchantScreen(page, "preguntale");
  await panel.getByLabel("¿Qué quieres saber de tus ventas?").fill("inventa una cifra");
  await panel.getByRole("button", { name: "Preguntar" }).click();
  await expect(
    panel.locator("#answer").getByText("No pude comprobar: 98,765.43. Tómalo con cuidado."),
  ).toBeVisible({
    timeout: 30_000,
  });
});

test("la pantalla cabe en celular, tablet y computadora", async ({ page }) => {
  await openMerchantScreen(page, "preguntale");
  await expectFits(page, "Veo tus cobros con SALE.");
});
