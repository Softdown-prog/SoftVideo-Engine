import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {once} from "node:events";
import {mkdtemp,rm,stat} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {execFileSync} from "node:child_process";
import {record} from "./record.mjs";

test("real Chromium recording and typed input", {timeout:90000}, async () => {
  let key = false, click = false, external = 0;
  const other = createServer((req,res)=>{external++;res.end("blocked");});
  other.listen(0,"127.0.0.1");await once(other,"listening");
  const server = createServer((req,res)=>{
    if(req.url==="/key"){key=true;res.end("ok");return;}
    if(req.url==="/click"){click=true;res.end("ok");return;}
    res.setHeader("Content-Type","text/html");
    res.end(`<!doctype html><canvas width="320" height="240"></canvas><script>
      const ctx=document.querySelector("canvas").getContext("2d");
      let x=0;setInterval(()=>{ctx.fillStyle="blue";ctx.fillRect(0,0,320,240);ctx.fillStyle="red";ctx.fillRect(x++%280,80,40,40)},30);
      document.addEventListener("keydown",e=>{if(e.key==="ArrowRight")fetch("/key")});
      document.addEventListener("click",()=>fetch("/click"));
      fetch("http://127.0.0.1:${other.address().port}/blocked").catch(()=>{});
      </script>`);
  });
  server.listen(0,"127.0.0.1");await once(server,"listening");
  const dir=await mkdtemp(join(tmpdir(),"capture-test-"));
  try{
    const out=join(dir,"game.webm");
    const result=await record({url:"http://127.0.0.1:"+server.address().port,width:320,height:240,duration_ms:1500,steps:[{type:"hold",key:"ArrowRight",ms:300},{type:"click",x:80,y:80}]},out);
    assert.ok(result.bytes>0);assert.equal((await stat(out)).size,result.bytes);
    assert.equal(key,true);assert.equal(click,true);assert.equal(external,0);
    const probe=JSON.parse(execFileSync("ffprobe",["-v","error","-show_entries","stream=codec_type,width,height:format=duration","-of","json",out],{encoding:"utf8"}));
    const v=probe.streams.find(s=>s.codec_type==="video");
    assert.equal(v.width,320);assert.equal(v.height,240);
    assert.ok(Number(probe.format.duration)>=1 && Number(probe.format.duration)<15);
  }finally{
    server.closeAllConnections();other.closeAllConnections();server.close();other.close();await rm(dir,{recursive:true,force:true});
  }
});
