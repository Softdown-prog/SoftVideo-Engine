import {chromium} from "playwright";
import {mkdtemp, rm, copyFile, stat} from "node:fs/promises";
import {constants} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {performance} from "node:perf_hooks";
import {validateScenario} from "./scenario.mjs";

export async function record(scenario, output) {
  const s = validateScenario(scenario);
  const dir = await mkdtemp(join(tmpdir(), "softvideo-capture-"));
  let browser;
  try {
    browser = await chromium.launch({headless:true, timeout:15000});
    const size = {width:s.width, height:s.height};
    const context = await browser.newContext({
      viewport:size, deviceScaleFactor:1, recordVideo:{dir,size},
      acceptDownloads:false, serviceWorkers:"block",
    });
    context.setDefaultTimeout(5000);
    context.setDefaultNavigationTimeout(15000);
    await context.route("**/*", async route => {
      let allowed = false;
      try { allowed = new URL(route.request().url()).origin === s.origin; } catch {}
      if (allowed) await route.continue();
      else await route.abort();
    });
    await context.routeWebSocket("**/*", ws => ws.close());
    const page = await context.newPage();
    context.on("page", other => {if (other !== page) void other.close().catch(() => {});});
    const video = page.video();
    if (!video) throw new Error("video recording unavailable");
    const response = await page.goto(s.url, {waitUntil:"load"});
    if (!response?.ok() || new URL(page.url()).origin !== s.origin) throw new Error("game navigation failed");
    const start = performance.now();
    for (const step of s.steps) {
      if (performance.now() - start > s.duration_ms + 5000) throw new Error("capture action budget exceeded");
      if (step.type === "wait") await page.waitForTimeout(step.ms);
      if (step.type === "click") await page.mouse.click(step.x, step.y);
      if (step.type === "hold") {
        await page.keyboard.down(step.key);
        try { await page.waitForTimeout(step.ms); }
        finally { await page.keyboard.up(step.key); }
      }
    }
    const remaining = s.duration_ms - (performance.now() - start);
    if (remaining > 0) await page.waitForTimeout(remaining);
    await context.close();
    const path = await video.path();
    const info = await stat(path);
    if (!info.isFile() || info.size === 0 || info.size > 256 * 1024 * 1024) throw new Error("invalid capture output");
    // Never overwrite an existing capture; operator chooses the output path.
    await copyFile(path, output, constants.COPYFILE_EXCL);
    return {bytes:info.size, width:s.width, height:s.height, requested_ms:s.duration_ms};
  } finally {
    try { if (browser) await browser.close(); }
    finally { await rm(dir,{recursive:true,force:true}); }
  }
}
