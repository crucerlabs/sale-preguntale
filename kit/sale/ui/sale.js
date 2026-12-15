// Lo que toda pantalla necesita para hablar con SALE y con su propio servidor.

/** Permiso de un solo propósito que da SALE. Nunca se guarda ni se interpreta. */
const pass = location.hash.slice(1);
// Así no queda en el historial ni se copia junto con la dirección.
history.replaceState(null, "", location.pathname + location.search);
const NO_CONNECTION = "No hay conexión. Intenta otra vez.";

const tellSale = (message) => parent.postMessage(message, document.body.dataset.saleOrigin);

/** Avisa que la pantalla ya se puede usar. Sin él, SALE avisa que no carga: qué ofrece en cada pantalla, en kit/contract/screens.md. */
export const ready = () => tellSale({ type: "sale:ready" });

const formatter = new Intl.NumberFormat("es-MX", { style: "currency", currency: "MXN" });
export const pesos = (cents) => formatter.format(cents / 100);
export const toCents = (text) => Math.round(Number(text) * 100);

/** Llama al servidor del módulo con el pase. Un Blob, como una foto, va tal cual; lo demás, en JSON. Un error trae un mensaje para la persona y su status. */
export async function call(method, path, body) {
  const isFile = body instanceof Blob;
  const response = await fetch(path, {
    method,
    headers: {
      Authorization: `Bearer ${pass}`,
      "Content-Type": isFile ? body.type : "application/json",
    },
    body: isFile ? body : body && JSON.stringify(body),
    // Una foto tarda más en subir desde un celular.
    signal: AbortSignal.timeout(isFile ? 60_000 : 20_000),
  }).catch(() => {
    throw new Error(NO_CONNECTION);
  });
  if (response.status === 204) return null;
  const reply = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(reply.error ?? "Algo salió mal. Intenta otra vez.");
    throw Object.assign(error, { status: response.status });
  }
  return reply;
}

/** Manda el pedido al servidor del módulo y le pasa a SALE la propuesta que resulte. */
export async function propose(path, order) {
  const { proposal_id: proposalId } = await call("POST", path, {
    install_id: new URLSearchParams(location.search).get("install_id"),
    ...order,
  });
  tellSale({ type: "sale:proposal", proposalId });
}

/** Bloquea la pantalla mientras dura la acción, para que un doble toque no la repita, y enseña lo que falle en #problem. */
export async function attempt(action) {
  const problem = document.querySelector("#problem");
  problem.hidden = true;
  document.body.inert = true;
  try {
    await action();
  } catch (error) {
    problem.textContent = error.message;
    problem.hidden = false;
    problem.scrollIntoView({ block: "nearest" });
  }
  document.body.inert = false;
}
