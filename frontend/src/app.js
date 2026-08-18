const state = {
  dashboard: null,
};

const metricsEl = document.querySelector("#metrics");
const generatedEl = document.querySelector("#generated-at");
const openEl = document.querySelector("#open-list");
const exceptionEl = document.querySelector("#exception-list");
const refreshButton = document.querySelector("#refresh");

refreshButton.addEventListener("click", () => {
  loadDashboard();
});

async function loadDashboard() {
  const response = await fetch("/api/dashboard");
  if (!response.ok) {
    throw new Error(`dashboard request failed: ${response.status}`);
  }
  state.dashboard = await response.json();
  render();
}

function render() {
  const dashboard = state.dashboard;
  if (!dashboard) {
    return;
  }
  generatedEl.textContent = `生成时间 ${new Date(dashboard.generated_at).toLocaleString()}`;
  renderMetrics(dashboard.metrics);
  renderList(openEl, dashboard.open);
  renderList(exceptionEl, dashboard.exceptions);
}

function renderMetrics(metrics) {
  const cards = [
    ["Total", metrics.total_shipments],
    ["Open", metrics.open_shipments],
    ["Packages", metrics.total_packages],
    ["Loaded", metrics.loaded_packages],
    ["Missing", metrics.missing_packages],
  ];
  metricsEl.innerHTML = cards.map(([label, value]) => `
    <div class="metric">
      <span>${escapeHtml(label)}</span>
      <strong>${Number(value || 0)}</strong>
    </div>
  `).join("");
}

function renderList(target, shipments) {
  if (!shipments || shipments.length === 0) {
    target.innerHTML = `<div class="item"><small>暂无记录</small></div>`;
    return;
  }
  target.innerHTML = shipments.map((shipment) => `
    <div class="item">
      <strong>${escapeHtml(shipment.id)} · ${escapeHtml(shipment.status)}</strong>
      <small>${escapeHtml(shipment.customer)} / ${escapeHtml(shipment.hub)} / ${escapeHtml(shipment.destination_zone)}</small>
    </div>
  `).join("");
}

function escapeHtml(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

loadDashboard().catch((error) => {
  generatedEl.textContent = error.message;
});
