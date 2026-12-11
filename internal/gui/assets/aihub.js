"use strict";
const $ = (id) => document.getElementById(id);
// The Windows workbench is frameless; keep its native window actions when
// navigating to this independent page. The browser version has its own frame.
if (!window.bootPrefs?.web && /Windows/i.test(navigator.userAgent)) {
  document.body.classList.add("hub-desktop");
  $("hubWindowButtons").hidden = false;
  const runtime = import("/wails/runtime.js").catch(() => null);
  const actions = { min: (w) => w.Minimise(), max: (w) => w.ToggleMaximise(), close: (w) => w.Close() };
  $("hubWindowButtons").onclick = (event) => {
    const button = event.target.closest("button[data-window]");
    if (button) runtime.then((api) => api && actions[button.dataset.window](api.Window));
  };
  window.magpieCaption = (maximized) => {
    const button = $("hubWindowButtons").querySelector('[data-window="max"]');
    button.title = maximized ? "还原窗口" : "最大化";
    button.setAttribute("aria-label", button.title);
  };
  window.magpieCaption(!!window.magpieMaximised);
  document.querySelector(".hub-top").ondblclick = (event) => {
    if (!event.target.closest("a,button")) runtime.then((api) => api?.Window.ToggleMaximise());
  };
}
let discovered = false;
let busy = false;
function feedback(id, message, error = false) {
  $(id).textContent = message;
  $(id).dataset.error = String(error);
}
async function request(path, body) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 90000);
  try {
    const response = await fetch("/api/aihub" + path, {
      method: body === undefined ? "GET" : "POST",
      headers: { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal
    });
    const text = await response.text();
    if (!response.ok) throw new Error(text.trim() || "请求失败，请重试。");
    return text ? JSON.parse(text) : {};
  } finally { clearTimeout(timer); }
}
function setup() {
  return { url: $("poolUrl").value.trim(), key: $("poolKey").value,
    strong: $("strong").value, fast: $("fast").value, classifier: $("classifier").value };
}
function invalidate() {
  discovered = false;
  $("modelChoices").disabled = true;
  feedback("routeStatus", "地址或密钥已变化，请重新读取模型。");
}
$("poolUrl").addEventListener("input", invalidate);
$("poolKey").addEventListener("input", invalidate);
function fillSelect(id, models, placeholder) {
  const select = $(id);
  select.replaceChildren(new Option(placeholder, ""));
  for (const model of models) select.add(new Option(model, model));
}
$("discover").onclick = async () => {
  if (busy || !$("poolUrl").reportValidity()) return;
  busy = true;
  $("discover").disabled = true;
  $("poolUrl").disabled = true;
  $("poolKey").disabled = true;
  $("modelChoices").disabled = true;
  feedback("poolStatus", "正在读取模型列表…");
  try {
    const pool = await request("/pool/discover", { url: $("poolUrl").value.trim(), key: $("poolKey").value });
    fillSelect("strong", pool.models, "选择高能力模型");
    fillSelect("fast", pool.models, "选择经济模型");
    fillSelect("classifier", pool.models, "跟随经济模型");
    discovered = true;
    $("modelChoices").disabled = false;
    feedback("poolStatus", "已读取 " + pool.models.length + " 个模型。请选择不同的模型职责。");
    feedback("routeStatus", "");
    $("strong").focus();
  } catch (error) {
    discovered = false;
    feedback("poolStatus", error.message, true);
  } finally { busy = false; $("discover").disabled = false; $("poolUrl").disabled = false; $("poolKey").disabled = false; }
};
$("poolForm").onsubmit = async (event) => {
  event.preventDefault();
  if (busy || !discovered) return;
  if ($("strong").value === $("fast").value) {
    feedback("routeStatus", "请选择两个不同的模型，分别承担高能力和经济职责。", true);
    return;
  }
  busy = true;
  $("save").disabled = true;
  $("poolUrl").disabled = true;
  $("poolKey").disabled = true;
  feedback("routeStatus", "正在保存模型池与路由规则…");
  try {
    const pool = await request("/pool/connect", setup());
    feedback("routeStatus", "已保存 " + pool.group + "。现在可以在 Agents 页面选择 AiHub Auto。");
    $("configured").textContent = "自动路由已配置";
    cursorConfigured = true;
    if (cursorSnapshot && !cursorBusy) cursorState(cursorSnapshot);
    else cursorControls();
  } catch (error) { feedback("routeStatus", error.message, true); }
  finally { busy = false; $("save").disabled = false; $("poolUrl").disabled = false; $("poolKey").disabled = false; }
};
// Only the setup page reads adapter state; the Agents entry never starts it.
let cursorBusy = false;
let cursorConfigured = false;
let cursorSnapshot = null;
function cursorControls() {
  const running = !!cursorSnapshot?.integration;
  const unknown = cursorSnapshot === null;
  $("cursorStart").disabled = cursorBusy || !cursorConfigured || unknown || running;
  $("cursorStart").title = cursorConfigured ? "" : "请先保存上方自动路由。";
  $("cursorCert").disabled = cursorBusy || unknown || !running;
  $("cursorEnable").disabled = cursorBusy || unknown || !running || cursorSnapshot.ca !== "ready" || cursorSnapshot.integration === "enabled";
  $("cursorDisable").disabled = cursorBusy || unknown || !running || cursorSnapshot.integration === "disabled";
  $("cursorStop").disabled = cursorBusy || unknown || !running;
  $("cursorRefresh").disabled = cursorBusy;
  if (unknown) {
    $("certCommand").hidden = true;
    $("certCommand").textContent = "";
  }
}
function cursorState(state) {
  const stopped = state?.running === false && !state.integration;
  const running = state?.running !== false && ["enabled", "disabled", "degraded"].includes(state?.integration) && ["ready", "missing", "untrusted", "invalid"].includes(state?.ca);
  if (!stopped && !running) throw new Error("无法识别 Cursor 适配器状态，请刷新状态后重试。");
  cursorSnapshot = state;
  const labels = { enabled: "已连接", disabled: "未连接", degraded: "需要检查" };
  const caLabels = { ready: "已信任", missing: "尚未准备", untrusted: "等待信任", invalid: "需要修复" };
  feedback("cursorStatus", running
    ? "适配器运行中 · Cursor " + (labels[state.integration] || state.integration) + " · 证书：" + (caLabels[state.ca] || state.ca)
    : cursorConfigured ? "适配器尚未启动，点击“启动适配器”继续。" : "请先在上方连接模型池并保存自动路由，再启动 Cursor 适配器。");
  $("certCommand").hidden = state.ca !== "untrusted" || !state.ca_install_command;
  $("certCommand").textContent = state.ca_install_command ? "如系统未完成信任，请执行以下命令后刷新状态：\n" + state.ca_install_command : "";
  cursorControls();
}
function cursorError(error) {
  const messages = {
    "save an AiHub Auto routing group first": "请先连接模型池并保存上方自动路由，再启动适配器。",
    "port 3436 is occupied; close the other adapter first": "端口 3436 已被占用，请关闭其他 Cursor 适配器后重试。",
    "the bundled Cursor adapter is missing; install the complete AiHub package": "缺少 Cursor 适配器，请重新安装完整的 AiHub 软件包，确保 engines 文件夹与 AiHub.exe 在一起。",
    "start AiHub's Cursor adapter first": "请先启动 Cursor 适配器。",
    "Cursor adapter has exited; start it again": "Cursor 适配器已退出，请重新启动。",
    "Cursor adapter is not responding": "Cursor 适配器没有响应，请刷新状态或重新启动。"
  };
  if (error.name === "AbortError") return "请求超时，请刷新状态后重试。";
  return messages[error.message] || error.message;
}
async function cursorAction(action) {
  if (cursorBusy) return;
  if (["enable", "disable", "stop"].includes(action) && !window.confirm("此操作可能重启 Cursor。请先保存工作，再确认继续。")) return;
  if (action === "certificate" && !window.confirm("此操作将生成并尝试信任 AiHub 的本地代理证书，可能出现系统授权提示。是否继续？")) return;
  cursorBusy = true;
  cursorControls();
  feedback("cursorStatus", "正在" + ({ start: "启动适配器", certificate: "准备证书", enable: "连接 Cursor", disable: "断开 Cursor", stop: "停止适配器", status: "读取状态" }[action]) + "…");
  try { cursorState(await request("/cursor/" + action, {})); }
  catch (error) {
    // A failed action can still have changed the adapter. Read its real state
    // before enabling controls, without repeating a certificate or IDE action.
    if (action !== "status") {
      try { cursorState(await request("/cursor/status", {})); }
      catch { cursorSnapshot = null; }
    } else cursorSnapshot = null;
    feedback("cursorStatus", cursorError(error) + " 可点击“刷新状态”后重试。", true);
  } finally {
    cursorBusy = false;
    cursorControls();
  }
}
for (const [id, action] of Object.entries({ cursorStart: "start", cursorCert: "certificate", cursorEnable: "enable", cursorDisable: "disable", cursorStop: "stop", cursorRefresh: "status" })) {
  $(id).onclick = () => cursorAction(action);
}
request("").then((meta) => {
  $("gateway").textContent = "http://" + meta.gateway;
  // A response begun before Save must not undo that explicit configuration.
  cursorConfigured = cursorConfigured || !!meta.configured;
  $("configured").textContent = cursorConfigured ? "自动路由已配置" : "尚未配置自动路由";
  if (cursorSnapshot && !cursorBusy) cursorState(cursorSnapshot);
  else cursorControls();
}).catch((error) => feedback("poolStatus", error.message, true));
// An unreadable routing indicator must not prevent status or disconnect.
cursorAction("status");
