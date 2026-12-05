import test from "node:test";
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {once} from "node:events";
import {mkdtemp,rm} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {execFileSync} from "node:child_process";
import {frameSchedule,frameTime} from "./frame-schedule.mjs";
import {recordFixed} from "./fixed-record.mjs";

const base={url:"http://127.0.0.1:8081",width:320,height:240,duration_ms:1000,steps:[{type:"hold",key:"ArrowRight",ms:500},{type:"click",x:10,y:10}]};
test("fixed schedule uses exactly 30 frames per second",()=>{
  const s=frameSchedule(base);
  assert.equal(s.count,30);
  assert.deepEqual(s.events,[{at:0,type:"down",key:"ArrowRight"},{at:500,type:"up",key:"ArrowRight"},{at:500,type:"click",x:10,y:10}]);
  assert.equal(frameTime(0),33);assert.equal(frameTime(29),1000);
  assert.throws(()=>frameSchedule({...base,duration_ms:31000}));
  assert.throws(()=>frameSchedule({...base,duration_ms:1001}));
});

test("real fixed-clock Chromium capture advances animation and encodes 30 frames",{timeout:120000},async()=>{
  const server=createServer((req,res)=>{
    res.setHeader("Content-Type","text/html");
    res.end('<style>body{margin:0}</style><canvas width="320" height="240"></canvas><script>const c=document.querySelector("canvas").getContext("2d");let held=false;document.addEventListener("keydown",()=>held=true);document.addEventListener("keyup",()=>held=false);function draw(){c.fillStyle=held?"red":"blue";c.fillRect(0,0,320,240);requestAnimationFrame(draw)}draw()</script>');
  });
  server.listen(0,"127.0.0.1");await once(server,"listening");
  const dir=await mkdtemp(join(tmpdir(),"fixed-test-"));
  try{
    const out=join(dir,"game.webm");
    const result=await recordFixed({...base,url:"http://127.0.0.1:"+server.address().port},out);
    assert.equal(result.frames,30);assert.equal(result.fps,30);
    const probe=JSON.parse(execFileSync("ffprobe",["-v","error","-count_frames","-show_entries","stream=codec_type,nb_read_frames,width,height,r_frame_rate:format=duration","-of","json",out],{encoding:"utf8",timeout:15000}));
    const v=probe.streams.find(x=>x.codec_type==="video");
    assert.equal(Number(v.nb_read_frames),30);assert.equal(v.width,320);assert.equal(v.height,240);assert.equal(v.r_frame_rate,"30/1");
    assert.ok(Math.abs(Number(probe.format.duration)-1)<0.05);
    const raw=execFileSync("ffmpeg",["-v","error","-i",out,"-vf","scale=2:2","-pix_fmt","rgb24","-f","rawvideo","-threads","1","-"],{timeout:15000});
    assert.equal(raw.length,30*12);
    assert.ok(raw[5*12]>180 && raw[5*12+2]<80,"key-held frame is not red");
    assert.ok(raw[25*12]<80 && raw[25*12+2]>180,"released-key frame is not blue");
  }finally{server.closeAllConnections();server.close();await rm(dir,{recursive:true,force:true});}
});
