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
  } catch (error) { feedback("routeStatus", error.message, true); }
  finally { busy = false; $("save").disabled = false; $("poolUrl").disabled = false; $("poolKey").disabled = false; }
};
const cursorButtons = ["cursorStart", "cursorCert", "cursorEnable", "cursorDisable", "cursorStop", "cursorRefresh"];
let cursorBusy = false;
function cursorState(state) {
  const running = !!state.integration;
  $("cursorStart").disabled = running;
  $("cursorCert").disabled = !running;
  $("cursorEnable").disabled = !running || state.ca !== "ready" || state.integration === "enabled";
  $("cursorDisable").disabled = !running || state.integration === "disabled";
  $("cursorStop").disabled = !running;
  const labels = { enabled: "已连接", disabled: "未连接", degraded: "需要检查" };
  const caLabels = { ready: "已信任", missing: "尚未准备", untrusted: "等待信任", invalid: "需要修复" };
  feedback("cursorStatus", running
    ? "适配器运行中 · Cursor " + (labels[state.integration] || state.integration) + " · 证书：" + (caLabels[state.ca] || state.ca)
    : "适配器已停止。");
  $("certCommand").hidden = state.ca !== "untrusted" || !state.ca_install_command;
  $("certCommand").textContent = state.ca_install_command ? "如系统未完成信任，请执行以下命令后刷新状态：\n" + state.ca_install_command : "";
}
async function cursorAction(action) {
  if (cursorBusy) return;
  cursorBusy = true;
  cursorButtons.forEach((id) => { $(id).disabled = true; });
  feedback("cursorStatus", "正在" + ({ start: "启动适配器", certificate: "准备证书", enable: "连接 Cursor", disable: "断开 Cursor", stop: "停止适配器", status: "读取状态" }[action]) + "…");
  try { cursorState(await request("/cursor/" + action, {})); }
  catch (error) {
    feedback("cursorStatus", error.message, true);
    $("cursorStart").disabled = false;
    $("cursorRefresh").disabled = false;
  } finally {
    cursorBusy = false;
    $("cursorRefresh").disabled = false;
  }
}
for (const [id, action] of Object.entries({ cursorStart: "start", cursorCert: "certificate", cursorEnable: "enable", cursorDisable: "disable", cursorStop: "stop", cursorRefresh: "status" })) {
  $(id).onclick = () => cursorAction(action);
}
request("").then((meta) => {
  $("gateway").textContent = "http://" + meta.gateway;
  $("configured").textContent = meta.configured ? "自动路由已配置" : "尚未配置自动路由";
}).catch((error) => feedback("poolStatus", error.message, true));
