const providerEl = document.getElementById("provider");
const modelEl = document.getElementById("model");
const messagesEl = document.getElementById("messages");
const form = document.getElementById("form");
const input = document.getElementById("input");
const statusEl = document.getElementById("status");

const sessionId = crypto.randomUUID();
const history = [];
const modelsByProvider = {};

function addMessage(role, content, meta) {
  const div = document.createElement("div");
  div.className = `msg ${role}`;
  div.textContent = content;
  if (meta) {
    const m = document.createElement("span");
    m.textContent = meta;
    div.appendChild(m);
  }
  messagesEl.appendChild(div);
  messagesEl.scrollTop = messagesEl.scrollHeight;
}

async function loadProviders() {
  const res = await fetch("/api/providers");
  const data = await res.json();
  providerEl.innerHTML = "";
  for (const item of data.items) {
    modelsByProvider[item.id] = item.model;
    const opt = document.createElement("option");
    opt.value = item.id;
    opt.textContent = `${item.label}${item.configured ? "" : " (sem chave)"}`;
    if (item.id === data.default) opt.selected = true;
    providerEl.appendChild(opt);
  }
  modelEl.placeholder = modelsByProvider[providerEl.value] || "";
}

providerEl.addEventListener("change", () => {
  modelEl.placeholder = modelsByProvider[providerEl.value] || "";
});

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  const content = input.value.trim();
  if (!content) return;
  input.value = "";
  history.push({ role: "user", content });
  addMessage("user", content);
  statusEl.textContent = "Gerando...";
  form.querySelector("button").disabled = true;
  try {
    const res = await fetch("/api/chat", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        provider: providerEl.value,
        model: modelEl.value.trim(),
        sessionId,
        messages: history,
      }),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || res.statusText);
    history.push({ role: "assistant", content: data.content });
    addMessage(
      "assistant",
      data.content,
      `${data.provider} · ${data.model} · ${data.latencyMs} ms · tokens ${data.usage?.totalTokens ?? 0}${data.traceId ? " · trace " + data.traceId.slice(0, 8) : ""}`
    );
    statusEl.textContent = data.traceId ? `Langfuse trace: ${data.traceId}` : "Resposta sem Langfuse (chaves vazias).";
  } catch (err) {
    addMessage("assistant", `Erro: ${err.message}`);
    statusEl.textContent = err.message;
  } finally {
    form.querySelector("button").disabled = false;
    input.focus();
  }
});

loadProviders().catch((err) => {
  statusEl.textContent = "Não foi possível carregar provedores: " + err.message;
});
