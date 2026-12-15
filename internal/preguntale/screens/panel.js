import { attempt, call, pesos, ready } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const count = new Intl.NumberFormat("es-MX");
const day = new Intl.DateTimeFormat("es-MX", { day: "numeric", month: "long", year: "numeric" });
const dayFormat = new Intl.DateTimeFormat("es-MX", {
  day: "numeric",
  month: "short",
  year: "numeric",
  timeZone: "UTC",
});
// Steps keep what the model sent, even a date it got wrong.
const shortDay = (text) => {
  const date = new Date(`${text}T00:00:00Z`);
  return Number.isNaN(date.getTime()) ? String(text) : dayFormat.format(date);
};
const COULD_NOT = "Ahora no puedo contestar. Intenta en un rato.";

const groupings = {
  dia: "por día",
  dia_semana: "por día de la semana",
  hora: "por hora",
  caja: "por caja",
  semana: "por semana",
  mes: "por mes",
};

/** Each step in the owner's words, without tool names. */
function describe({ tool, input = {}, failed }) {
  const range = (from, to) =>
    from === to ? `del ${shortDay(from)}` : `del ${shortDay(from)} al ${shortDay(to)}`;
  const text = {
    resumen: () => "Revisé desde cuándo tengo tus cobros y tus cajas.",
    ventas: () =>
      `Sumé tus ventas ${range(input.desde, input.hasta)}${groupings[input.agrupar] ? `, ${groupings[input.agrupar]}` : ""}${input.caja ? `, en ${input.caja}` : ""}.`,
    comparar: () =>
      `Comparé ${range(input.a_desde, input.a_hasta)} con ${range(input.b_desde, input.b_hasta)}.`,
    clientes_que_regresan: () =>
      `Conté cuántas personas regresaron ${range(input.desde, input.hasta)}, sin saber quiénes son.`,
    calcular: () => `Hice la cuenta ${input.expresion}.`,
  }[tool];
  const said = text ? text() : "Consulté tus cobros.";
  return failed ? `${said} No salió y lo intenté de otra forma.` : said;
}

function render(question) {
  const view = find("#answer-template").content.cloneNode(true);
  view.querySelector(".asked").textContent = question.question;
  view.querySelector(".said").textContent = question.answer;
  const unverified = view.querySelector(".unverified");
  unverified.hidden = question.unverified.length === 0;
  unverified.textContent = `No pude comprobar: ${question.unverified.join(", ")}. Tómalo con cuidado.`;
  const steps = view.querySelector(".steps");
  for (const step of question.steps ?? []) {
    const item = document.createElement("li");
    item.textContent = describe(step);
    steps.append(item);
  }
  return view;
}

function show(overview) {
  const hasPayments = overview.payments > 0;
  find("#empty").hidden = hasPayments;
  find("#coverage").hidden = !hasPayments;
  find("#cannot-answer").hidden = !hasPayments || overview.can_answer;
  const canAsk = hasPayments && overview.can_answer;
  find("#ask").hidden = !canAsk;
  find("#suggestions").hidden = !canAsk || overview.left_today === 0;
  find("#left").textContent =
    overview.left_today === 0
      ? "Ya hiciste las preguntas de hoy. Mañana sigo."
      : overview.left_today === 1
        ? "Te queda 1 pregunta hoy."
        : `Te quedan ${overview.left_today} preguntas hoy.`;
  if (hasPayments) {
    const noun = overview.payments === 1 ? "cobro" : "cobros";
    find("#coverage-count").textContent =
      `Llevo ${count.format(overview.payments)} ${noun} desde el ${day.format(new Date(overview.since))}.`;
  }
  const test = find("#coverage-test");
  test.hidden = overview.test_amount_cents === 0;
  test.textContent = `En la cuenta de prueba cada cobro cuenta como ${pesos(overview.test_amount_cents)}.`;

  // The answer on screen is not repeated below it.
  const recent = (overview.recent ?? []).filter((question) => question.id !== shown);
  find("#recent").hidden = recent.length === 0;
  find("#recent-list").replaceChildren(
    ...recent.map((question) => {
      const item = document.createElement("details");
      item.className = "card";
      const summary = document.createElement("summary");
      summary.textContent = question.question;
      item.append(summary, render(question));
      item.querySelector(".asked").remove();
      return item;
    }),
  );
}

async function load() {
  find("#retry").hidden = false;
  show(await call("GET", "panel/overview"));
  find("#retry").hidden = true;
}

/** The server ends each wait after a few seconds; keep waiting until it answers. */
async function waitFor(id) {
  for (;;) {
    const question = await call("GET", `panel/questions/${id}`);
    if (question.status === "answered") return question;
    if (question.status === "failed") throw new Error(COULD_NOT);
  }
}

let shown = "";

async function ask(text) {
  find("#answer").hidden = true;
  find("#thinking").hidden = false;
  try {
    const { id } = await call("POST", "panel/questions", { question: text });
    const question = await waitFor(id);
    find("#answer").replaceChildren(render(question));
    shown = question.id;
    find("#answer").hidden = false;
    find("#question").value = "";
  } finally {
    find("#thinking").hidden = true;
    // A failed question also counts toward the day.
    await call("GET", "panel/overview").then(show, () => {});
  }
}

find("#ask").addEventListener("submit", (event) => {
  event.preventDefault();
  const text = find("#question").value.trim();
  if (text) attempt(() => ask(text));
});
for (const suggestion of find("#suggestions").querySelectorAll("button")) {
  suggestion.addEventListener("click", () => {
    find("#question").value = suggestion.textContent;
    attempt(() => ask(suggestion.textContent));
  });
}
find("#retry").addEventListener("click", () => attempt(load));

await attempt(load);
ready();
