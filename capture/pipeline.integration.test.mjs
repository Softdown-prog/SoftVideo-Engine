import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {once} from "node:events";
import {spawn,execFileSync} from "node:child_process";
import {mkdtemp,rm,writeFile,stat} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {setTimeout as delay} from "node:timers/promises";
import {captureAndSubmit} from "./pipeline.mjs";

const binary=process.env.SOFTVIDEO_TEST_ENGINE;
test("Chromium capture reaches authenticated real Go engine", {skip:!binary,timeout:120000},async()=>{
  const dir=await mkdtemp(join(tmpdir(),"softvideo-pipeline-test-"));
  const token="a".repeat(64);
  const child=spawn(binary,[],{env:{...process.env,SOFTVIDEO_API_TOKEN:token,SOFTVIDEO_READ_TOKEN:"",SOFTVIDEO_MEDIA_DIR:join(dir,"media"),SOFTVIDEO_JOBS_DIR:join(dir,"jobs")},stdio:"ignore"});
  let childError;
  child.on("error",err=>{childError=err});
  const server=createServer((req,res)=>{
    res.setHeader("Content-Type","text/html");
    res.end('<canvas width="320" height="240"></canvas><script>const c=document.querySelector("canvas").getContext("2d");let x=0;setInterval(()=>{c.fillStyle="blue";c.fillRect(0,0,320,240);c.fillStyle="red";c.fillRect(x++%280,50,40,40)},20)</script>');
  });
  const headers={Authorization:"Bearer "+token};
  const get=path=>fetch("http://127.0.0.1:8080"+path,{headers,redirect:"error",signal:AbortSignal.timeout(2000)});
  try{
    server.listen(0,"127.0.0.1");await once(server,"listening");
    let ready=false;
    for(let i=0;i<100;i++){
      if(childError||child.exitCode!==null)throw new Error("test engine exited");
      try{const res=await get("/health");ready=res.ok;await res.body?.cancel();if(ready)break;}catch{}
      await delay(100);
    }
    assert.ok(ready,"engine did not start");
    const capturePath=join(dir,"game.webm");
    let imported;
    const result=await captureAndSubmit({url:"http://127.0.0.1:"+server.address().port,width:320,height:240,duration_ms:1500,steps:[{type:"hold",key:"ArrowRight",ms:300}]},capturePath,{token,onImported:id=>{imported=id}});
    assert.equal(result.media_id,imported);
    assert.ok((await stat(capturePath)).size>0);
    let job;
    for(let i=0;i<150;i++){
      const res=await get("/v1/jobs/"+result.job_id);assert.equal(res.status,200);
      job=await res.json();
      if(job.status==="succeeded"||job.status==="failed"||job.status==="cancelled")break;
      await delay(200);
    }
    assert.equal(job?.status,"succeeded",JSON.stringify(job));
    const res=await get("/v1/jobs/"+result.job_id+"/output");assert.equal(res.status,200);
    const mp4=join(dir,"result.mp4");await writeFile(mp4,Buffer.from(await res.arrayBuffer()));
    const probe=JSON.parse(execFileSync("ffprobe",["-v","error","-show_entries","stream=codec_type,codec_name,width,height:format=duration","-of","json",mp4],{encoding:"utf8",timeout:10000}));
    const video=probe.streams.find(s=>s.codec_type==="video");
    assert.equal(video.codec_name,"h264");assert.equal(video.width,720);assert.equal(video.height,1280);
    assert.ok(Number(probe.format.duration)>=1 && Number(probe.format.duration)<=1.6);
  }finally{
    server.closeAllConnections();server.close();
    if(child.pid&&child.exitCode===null&&child.signalCode===null){
      child.kill("SIGTERM");
      await Promise.race([once(child,"exit"),delay(5000)]);
      if(child.exitCode===null&&child.signalCode===null){child.kill("SIGKILL");await once(child,"exit");}
    }
    await rm(dir,{recursive:true,force:true});
  }
});
