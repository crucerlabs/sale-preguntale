import { attempt, call, pesos, ready } from "./ui/sale.js";

const find = (selector) => document.querySelector(selector);
const form = find("form");
const { percents } = form.elements;

async function load() {
  find("#retry").hidden = false;
  const settings = await call("GET", "settings/percents");
  find("#earned").textContent = pesos(settings.earned_cents);
  percents.value = settings.percents.join(", ");
  form.hidden = false;
  find("#retry").hidden = true;
}

async function save() {
  find("#saved").hidden = true;
  await call("PUT", "settings/percents", { percents: percents.value.split(",").map(Number) });
  find("#saved").hidden = false;
  find("#saved").scrollIntoView({ block: "nearest" });
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  attempt(save);
});
find("#retry").addEventListener("click", () => attempt(load));

await attempt(load);
ready();
