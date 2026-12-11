// Cursor desktop must be configurable even when cursor-agent is native-only.
// All APIs are local fixtures: no certificate, live config or IDE is touched.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const assets = path.resolve(__dirname, "../assets");
const repo = path.resolve(__dirname, "../../..");
const before = new Set(["index.html", "aihub.html", "aihub.js", "app.css"]);
async function asset(name) {
  if (process.env.AIHUB_BEFORE_FIX && before.has(name)) {
    return execFileSync("git", ["show", "HEAD:internal/gui/assets/" + name], { cwd: repo, maxBuffer: 4 << 20 });
  }
  return fs.readFile(path.join(assets, name));
}
async function open(browser, { configured = true, adapter = { running: false }, lang = "zh", width = 1100, main = false, panel = false, fail = {}, holdStatus = false, holdMeta = false } = {}) {
  const context = await browser.newContext({ viewport: { width, height: 820 } });
  const page = await context.newPage();
  page.setDefaultTimeout(5000);
  page.setDefaultNavigationTimeout(60000);
  const posts = [], errors = [], poolPosts = [];
  let releaseStatus, releaseMeta;
  const statusGate = holdStatus ? new Promise((resolve) => { releaseStatus = resolve; }) : Promise.resolve();
  const metaGate = holdMeta ? new Promise((resolve) => { releaseMeta = resolve; }) : Promise.resolve();
  page.on("pageerror", (error) => errors.push(error.message));
  await page.route("**/*", async (route) => {
    const req = route.request(), url = new URL(req.url());
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs={lang:${JSON.stringify(lang)},theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window={};" });
    if (url.pathname === "/api/aihub") {
      await metaGate;
      if (fail.metadata) { fail.metadata--; return route.fulfill({ status: 400, body: "fixture metadata failure" }); }
      return route.fulfill({ json: { configured, gateway: "127.0.0.1:3435" } });
    }
    if (url.pathname === "/api/aihub/pool/discover") { poolPosts.push("discover"); return route.fulfill({ json: { models: ["capable", "fast"] } }); }
    if (url.pathname === "/api/aihub/pool/connect") { poolPosts.push("connect"); return route.fulfill({ json: { group: "group/aihub-auto" } }); }
    if (url.pathname.startsWith("/api/aihub/cursor/")) {
      const action = url.pathname.split("/").pop();
      posts.push(action);
      if (action === "status") await statusGate;
      if (fail[action]) { fail[action]--; return route.fulfill({ status: 400, body: action === "start" ? "the bundled Cursor adapter is missing; install the complete AiHub package" : "fixture failure" }); }
      if (action === "start") adapter = { integration: "disabled", ca: "missing" };
      if (action === "certificate") adapter = { integration: "disabled", ca: "ready" };
      if (action === "enable") adapter = { integration: "enabled", ca: "ready" };
      if (action === "disable") adapter = { integration: "disabled", ca: "ready" };
      if (action === "stop") adapter = { running: false };
      return route.fulfill({ json: adapter });
    }
    if (url.pathname === "/api/state") return route.fulfill({ json: { agents: [{ id: "cursor", name: "Cursor CLI", icon: "cursor", path: "~/.cursor/cli-config.json", fields: [{ key: "model", label: "model", value: "auto", options: [{ value: "auto" }] }] }], profiles: [], settings: { lang, theme: "light" } } });
    if (url.pathname === "/api/agents/cli") return route.fulfill({ json: { agents: {}, pending: false } });
    if (url.pathname === "/api/agents/install") return route.fulfill({ json: { agents: [], packageManager: "npm" } });
    if (url.pathname === "/api/providers") return route.fulfill({ json: { providers: [], gateway: { running: true } } });
    if (url.pathname === "/api/groups") return route.fulfill({ json: { groups: [] } });
    if (url.pathname === "/api/plugins") return route.fulfill({ json: { plugins: [] } });
    if (url.pathname === "/api/usage/quotas") return route.fulfill({ json: [] });
    if (url.pathname.startsWith("/api/")) return route.fulfill({ json: {} });
    const name = url.pathname === "/" ? "index.html" : url.pathname.slice(1);
    try {
      await route.fulfill({ body: await asset(name), contentType: { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(name)] });
    } catch { await route.fulfill({ status: 404 }); }
  });
  await page.goto("http://aihub.test/" + (main ? (panel ? "?mode=panel&view=agents" : "?view=agents") : "aihub.html#cursorSetup"));
  return { page, posts, errors, poolPosts, releaseStatus, releaseMeta, close: () => context.close() };
}
async function saveRouting(page) {
  await page.locator("#discover").click();
  await page.waitForFunction(() => !document.getElementById("modelChoices").disabled);
  await page.locator("#strong").selectOption("capable");
  await page.locator("#fast").selectOption("fast");
  await page.locator("#save").click();
  await page.waitForFunction(() => document.getElementById("routeStatus").textContent.includes("已保存"));
}
async function enabled(page, id, want) {
  await page.waitForFunction(([id, want]) => document.getElementById(id).disabled === !want, [id, want]);
  assert.equal(await page.locator("#" + id).isEnabled(), want, id);
}
for (const engine of process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"]) {
  test(`${engine}: AiHub Cursor desktop entry and recoverable setup`, async (t) => {
    const browser = await ({ chromium, webkit }[engine]).launch();
    t.after(() => browser.close());
    await t.test("Agents distinguishes desktop from CLI in every workbench language and width", async () => {
      for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) for (const width of [1100, 420]) {
        const env = await open(browser, { lang, width, main: true });
        try {
          const entry = env.page.locator("#aihubCursorEntry");
          await entry.waitFor();
          const expected = await env.page.evaluate(() => t("Cursor desktop"));
          assert.equal(await entry.locator(".name").textContent(), expected);
          assert.match(await entry.locator(".sub").textContent(), /Cursor CLI/);
          assert.equal(await entry.locator("a").getAttribute("href"), "/aihub.html#cursorSetup");
          await env.page.locator('.row.agent[data-id="cursor"] .ag-cant').waitFor();
          assert(await env.page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), `${lang} ${width}: horizontal overflow`);
          assert.deepEqual(env.posts, [], "listing Agents must not start or modify the adapter");
          await entry.locator("a").click();
          await env.page.locator("#cursorSetup").waitFor();
          assert.match(env.page.url(), /aihub\.html#cursorSetup$/);
          assert.deepEqual(env.errors, []);
        } finally { await env.close(); }
      }
    });
    await t.test("the panel keeps a compact desktop entry on Agents only in every language and width", async () => {
      for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) for (const width of [380, 420]) {
        const env = await open(browser, { main: true, panel: true, lang, width });
        try {
          const entry = env.page.locator("#aihubCursorEntry");
          await entry.waitFor();
          await env.page.locator("#agents .row.agent").waitFor();
          const list = await env.page.locator("#agents").boundingBox(), box = await entry.boundingBox();
          assert(box.y >= list.y + list.height - 1, `${lang} ${width}: keep existing agent controls before the desktop entry`);
          assert.equal(await entry.locator(".sub").isVisible(), false, `${lang} ${width}: keep the panel compact`);
          const name = await entry.locator(".name").boundingBox(), link = await entry.locator("a").boundingBox();
          assert(name.y < link.y + link.height && link.y < name.y + name.height, `${lang} ${width}: name and setup link share a row`);
          assert(await env.page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), `${lang} ${width}: horizontal overflow`);
          for (const tab of ["usage", "routing", "stats", "art"]) {
            await env.page.evaluate((tab) => { document.body.dataset.ptab = tab; }, tab);
            assert.equal(await entry.isVisible(), false, tab);
          }
          await env.page.evaluate(() => { document.body.dataset.ptab = "agents"; });
          assert.equal(await entry.isVisible(), true);
          const extraHeight = await env.page.evaluate(() => {
            const entry = document.getElementById("aihubCursorEntry"), extra = {};
            for (const tab of ["agents", "usage", "routing", "stats", "art"]) {
              document.body.dataset.ptab = tab;
              fit();
              const withEntry = fit.last;
              entry.style.display = "none";
              fit();
              extra[tab] = withEntry - fit.last;
              entry.style.display = "";
            }
            return extra;
          });
          assert(extraHeight.agents > 0, "Agents height includes the setup entry");
          for (const tab of ["usage", "routing", "stats", "art"]) assert.equal(extraHeight[tab], 0, `${tab}: no blank room for the hidden entry`);
          assert.deepEqual(env.posts, []);
          assert.deepEqual(env.errors, []);
        } finally { await env.close(); }
      }
    });
    await t.test("opening a configured page restores an already connected adapter", async () => {
      const env = await open(browser, { adapter: { integration: "enabled", ca: "ready" } });
      try {
        await enabled(env.page, "cursorDisable", true);
        await enabled(env.page, "cursorEnable", false);
        await enabled(env.page, "cursorStart", false);
        assert.match(await env.page.locator("#cursorStatus").textContent(), /已连接/);
        assert.deepEqual(env.posts, ["status"], "page open must only read state");
      } finally { await env.close(); }
    });
    await t.test("missing routing is explained before start", async () => {
      const env = await open(browser, { configured: false });
      try {
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").textContent.includes("保存自动路由"));
        await enabled(env.page, "cursorStart", false);
        assert.deepEqual(env.posts, ["status"]);
      } finally { await env.close(); }
    });
    await t.test("saving routing unlocks explicit setup and disconnects cleanly", async () => {
      const env = await open(browser, { configured: false });
      env.page.on("dialog", (dialog) => dialog.accept());
      try {
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").textContent.includes("保存自动路由"));
        await saveRouting(env.page);
        await enabled(env.page, "cursorStart", true);
        assert.deepEqual(env.poolPosts, ["discover", "connect"]);
        assert.deepEqual(env.posts, ["status"], "saving routing must not start the adapter");
        for (const [id, next] of [["cursorStart", "cursorCert"], ["cursorCert", "cursorEnable"], ["cursorEnable", "cursorDisable"], ["cursorDisable", "cursorEnable"], ["cursorStop", "cursorStart"]]) {
          await env.page.locator("#" + id).click();
          await enabled(env.page, next, true);
        }
        await enabled(env.page, "cursorCert", false);
        await enabled(env.page, "cursorEnable", false);
        await enabled(env.page, "cursorStop", false);
        assert.deepEqual(env.posts, ["status", "start", "certificate", "enable", "disable", "stop"]);
        assert.deepEqual(env.errors, []);
      } finally { await env.close(); }
    });
    await t.test("an invalid status remains unknown instead of enabling setup", async () => {
      for (const adapter of [{}, null, { integration: "unexpected", ca: "ready" }, { integration: "disabled", ca: "unexpected" }, { running: false, integration: "enabled", ca: "ready" }]) {
        const env = await open(browser, { adapter });
        try {
          await env.page.waitForFunction(() => document.getElementById("cursorStatus").dataset.error === "true");
          for (const id of ["cursorStart", "cursorCert", "cursorEnable", "cursorDisable", "cursorStop"]) await enabled(env.page, id, false);
          await enabled(env.page, "cursorRefresh", true);
          assert.deepEqual(env.posts, ["status"]);
          assert.deepEqual(env.errors, []);
        } finally { await env.close(); }
      }
    });
    await t.test("a late metadata read cannot undo routing saved on the same page", async () => {
      const env = await open(browser, { configured: false, holdMeta: true });
      try {
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").textContent.includes("保存自动路由"));
        await saveRouting(env.page);
        await enabled(env.page, "cursorStart", true);
        env.releaseMeta();
        await env.page.waitForFunction(() => document.getElementById("gateway").textContent === "http://127.0.0.1:3435");
        assert.equal(await env.page.locator("#configured").textContent(), "自动路由已配置");
        await enabled(env.page, "cursorStart", true);
        assert.deepEqual(env.posts, ["status"]);
      } finally { env.releaseMeta(); await env.close(); }
    });
    await t.test("a failed metadata read still allows adapter status and explicit recovery", async () => {
      const env = await open(browser, { configured: false, fail: { metadata: 1 } });
      try {
        await env.page.waitForFunction(() => document.getElementById("poolStatus").dataset.error === "true");
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").textContent.includes("保存自动路由"));
        await enabled(env.page, "cursorStart", false);
        await saveRouting(env.page);
        await enabled(env.page, "cursorStart", true);
        assert.deepEqual(env.posts, ["status"]);
        assert.deepEqual(env.errors, []);
      } finally { await env.close(); }
    });
    await t.test("metadata failure does not block disconnecting an already connected adapter", async () => {
      const env = await open(browser, { fail: { metadata: 1 }, adapter: { integration: "enabled", ca: "ready" } });
      try {
        await env.page.waitForFunction(() => document.getElementById("poolStatus").dataset.error === "true");
        await enabled(env.page, "cursorDisable", true);
        await enabled(env.page, "cursorStart", false);
        assert.deepEqual(env.posts, ["status"]);
        assert.deepEqual(env.errors, []);
      } finally { await env.close(); }
    });
    await t.test("startup stays unavailable while the initial adapter status is unknown", async () => {
      const env = await open(browser, { holdStatus: true });
      try {
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").textContent.includes("正在读取状态"));
        await enabled(env.page, "cursorStart", false);
        await enabled(env.page, "cursorRefresh", false);
        env.releaseStatus();
        await enabled(env.page, "cursorStart", true);
        assert.deepEqual(env.posts, ["status"]);
      } finally { env.releaseStatus(); await env.close(); }
    });
    await t.test("saving routing preserves an unreadable adapter state until refresh succeeds", async () => {
      const env = await open(browser, { configured: false, fail: { status: 1 } });
      try {
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").dataset.error === "true");
        await saveRouting(env.page);
        assert.equal(await env.page.locator("#cursorStatus").getAttribute("data-error"), "true");
        await enabled(env.page, "cursorStart", false);
        await env.page.locator("#cursorRefresh").click();
        await enabled(env.page, "cursorStart", true);
        assert.deepEqual(env.posts, ["status", "status"]);
      } finally { await env.close(); }
    });
    await t.test("a failed action followed by an unreadable status requires a refresh", async () => {
      const env = await open(browser, { adapter: { integration: "disabled", ca: "missing" }, fail: { certificate: 1 } });
      env.page.on("dialog", (dialog) => dialog.accept());
      try {
        await enabled(env.page, "cursorCert", true);
        await env.page.route("**/api/aihub/cursor/status", async (route) => {
          env.posts.push("status");
          await route.fulfill({ status: 400, body: "fixture status failure" });
        });
        await env.page.locator("#cursorCert").click();
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").dataset.error === "true");
        for (const id of ["cursorStart", "cursorCert", "cursorEnable", "cursorDisable", "cursorStop"]) await enabled(env.page, id, false);
        await enabled(env.page, "cursorRefresh", true);
        await env.page.unroute("**/api/aihub/cursor/status");
        await env.page.locator("#cursorRefresh").click();
        await enabled(env.page, "cursorCert", true);
        assert.deepEqual(env.posts, ["status", "certificate", "status", "status"]);
      } finally { await env.close(); }
    });
    await t.test("an untrusted certificate shows instructions and a stopped refresh clears them", async () => {
      const env = await open(browser, { adapter: { integration: "disabled", ca: "untrusted", ca_install_command: "fixture-trust-command" } });
      try {
        await enabled(env.page, "cursorCert", true);
        await enabled(env.page, "cursorEnable", false);
        assert.equal(await env.page.locator("#certCommand").isVisible(), true);
        assert.match(await env.page.locator("#certCommand").textContent(), /fixture-trust-command/);
        await env.page.route("**/api/aihub/cursor/status", async (route) => {
          env.posts.push("status");
          await route.fulfill({ json: { running: false } });
        });
        await env.page.locator("#cursorRefresh").click();
        await enabled(env.page, "cursorStart", true);
        assert.equal(await env.page.locator("#certCommand").isVisible(), false);
        assert.equal(await env.page.locator("#certCommand").textContent(), "");
        assert.deepEqual(env.posts, ["status", "status"]);
      } finally { await env.close(); }
    });
    await t.test("an unreadable refresh clears stale certificate instructions until recovery", async () => {
      const env = await open(browser, { adapter: { integration: "disabled", ca: "untrusted", ca_install_command: "fixture-trust-command" } });
      try {
        await enabled(env.page, "cursorCert", true);
        assert.equal(await env.page.locator("#certCommand").isVisible(), true);
        await env.page.route("**/api/aihub/cursor/status", async (route) => {
          env.posts.push("status");
          await route.fulfill({ json: {} });
        });
        await env.page.locator("#cursorRefresh").click();
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").dataset.error === "true");
        for (const id of ["cursorStart", "cursorCert", "cursorEnable", "cursorDisable", "cursorStop"]) await enabled(env.page, id, false);
        assert.equal(await env.page.locator("#certCommand").isVisible(), false);
        assert.equal(await env.page.locator("#certCommand").textContent(), "");
        await env.page.unroute("**/api/aihub/cursor/status");
        await env.page.locator("#cursorRefresh").click();
        await enabled(env.page, "cursorCert", true);
        assert.equal(await env.page.locator("#certCommand").isVisible(), true);
        assert.deepEqual(env.posts, ["status", "status", "status"]);
        assert.deepEqual(env.errors, []);
      } finally { await env.close(); }
    });
    await t.test("a failed certificate action restores controls from actual status", async () => {
      const env = await open(browser, { adapter: { integration: "disabled", ca: "missing" }, fail: { certificate: 1 } });
      env.page.on("dialog", (dialog) => dialog.accept());
      try {
        await enabled(env.page, "cursorCert", true);
        await env.page.locator("#cursorCert").click();
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").dataset.error === "true");
        await enabled(env.page, "cursorCert", true);
        await enabled(env.page, "cursorStop", true);
        await enabled(env.page, "cursorStart", false);
        await env.page.locator("#cursorCert").click();
        await enabled(env.page, "cursorEnable", true);
        assert.deepEqual(env.posts, ["status", "certificate", "status", "certificate"]);
      } finally { await env.close(); }
    });
    await t.test("failed startup has a Chinese recovery message and can be retried", async () => {
      const env = await open(browser, { fail: { start: 1 } });
      try {
        await enabled(env.page, "cursorStart", true);
        await env.page.locator("#cursorStart").click();
        await env.page.waitForFunction(() => document.getElementById("cursorStatus").textContent.includes("缺少 Cursor 适配器"));
        await enabled(env.page, "cursorStart", true);
        await env.page.locator("#cursorStart").click();
        await enabled(env.page, "cursorCert", true);
        assert.deepEqual(env.posts, ["status", "start", "status", "start"]);
      } finally { await env.close(); }
    });
    await t.test("cancelling certificate, disconnect or stop makes no changes", async () => {
      for (const [id, integration] of [["cursorCert", "disabled"], ["cursorDisable", "enabled"], ["cursorStop", "enabled"]]) {
        const env = await open(browser, { adapter: { integration, ca: "ready" } });
        try {
          await enabled(env.page, id, true);
          let warning;
          env.page.once("dialog", async (dialog) => { warning = dialog.message(); await dialog.dismiss(); });
          await env.page.locator("#" + id).click();
          assert.match(warning, id === "cursorCert" ? /证书/ : /保存工作/);
          await enabled(env.page, id, true);
          assert.deepEqual(env.posts, ["status"], id);
        } finally { await env.close(); }
      }
    });
    await t.test("connection requires confirmation; cancellation writes nothing", async () => {
      const env = await open(browser, { adapter: { integration: "disabled", ca: "ready" } });
      try {
        await enabled(env.page, "cursorEnable", true);
        env.page.once("dialog", (dialog) => dialog.dismiss());
        await env.page.locator("#cursorEnable").click();
        assert.deepEqual(env.posts, ["status"]);
        env.page.once("dialog", (dialog) => dialog.accept());
        await env.page.locator("#cursorEnable").click();
        await enabled(env.page, "cursorDisable", true);
        assert.deepEqual(env.posts, ["status", "enable"]);
      } finally { await env.close(); }
    });
  });
}
