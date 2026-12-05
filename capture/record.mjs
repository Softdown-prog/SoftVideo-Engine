import {chromium} from "playwright";
import {mkdtemp, rm, copyFile, stat} from "node:fs/promises";
import {constants} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {performance} from "node:perf_hooks";
import {validateScenario} from "./scenario.mjs";
import {gameContext,navigateGame} from "./context.mjs";

export async function record(scenario, output) {
  const s = validateScenario(scenario);
  const dir = await mkdtemp(join(tmpdir(), "softvideo-capture-"));
  let browser;
  try {
    browser = await chromium.launch({headless:true, timeout:15000});
    const size = {width:s.width, height:s.height};
    const {context,page}=await gameContext(browser,s,{recordVideo:{dir,size}});
    const video = page.video();
    if (!video) throw new Error("video recording unavailable");
    await navigateGame(page,s);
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
