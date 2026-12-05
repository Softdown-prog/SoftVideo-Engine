import {chromium} from "playwright";
import {mkdtemp,rm,writeFile} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {performance} from "node:perf_hooks";
import {gameContext,navigateGame} from "./context.mjs";
import {FPS,frameSchedule,frameTime} from "./frame-schedule.mjs";
import {encodeFrames,MAX_CAPTURE_BYTES} from "./frame-encode.mjs";

export async function recordFixed(scenario,output){
  const {scenario:s,events,count}=frameSchedule(scenario);
  const dir=await mkdtemp(join(tmpdir(),"softvideo-fixed-"));
  const started=performance.now();
  let browser;
  try{
    browser=await chromium.launch({headless:true,timeout:15000});
    const {context,page}=await gameContext(browser,s);
    // Install and pause before loading the trusted page. Startup code must
    // not require virtual timers to complete its load event.
    const epoch=new Date("2026-01-01T00:00:00Z");
    await page.clock.install({time:epoch});
    await page.clock.pauseAt(new Date(epoch.getTime()+1000));
    await navigateGame(page,s);
    const cdp=await context.newCDPSession(page);
    let now=0,index=0,total=0;
    const advance=async t=>{
      if(t>now){await page.clock.runFor(t-now);now=t;}
    };
    for(let i=0;i<count;i++){
      if(performance.now()-started>180000)throw new Error("fixed capture time budget exceeded");
      const target=frameTime(i);
      while(index<events.length&&events[index].at<=target){
        const e=events[index++];
        await advance(e.at);
        if(e.type==="down")await page.keyboard.down(e.key);
        else if(e.type==="up")await page.keyboard.up(e.key);
        else await page.mouse.click(e.x,e.y);
      }
      await advance(target);
      // CDP avoids screenshot waits that depend on a paused animation clock.
      const shot=await cdp.send("Page.captureScreenshot",{format:"jpeg",quality:85,fromSurface:true,captureBeyondViewport:false});
      const data=Buffer.from(shot.data,"base64");
      total+=data.length;
      if(!data.length||total>MAX_CAPTURE_BYTES)throw new Error("fixed capture frame budget exceeded");
      await writeFile(join(dir,String(i).padStart(6,"0")+".jpg"),data,{flag:"wx",mode:0o600});
    }
    await context.close();
    await browser.close();browser=undefined;
    const bytes=await encodeFrames(dir,count,output);
    return {bytes,width:s.width,height:s.height,requested_ms:s.duration_ms,frames:count,fps:FPS,mode:"fixed"};
  }finally{
    try{if(browser)await browser.close();}
    finally{await rm(dir,{recursive:true,force:true});}
  }
}
