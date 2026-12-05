import test from "node:test";
import assert from "node:assert/strict";
import {validateScenario} from "./scenario.mjs";

const base = {url:"http://127.0.0.1:8081/game",width:1280,height:720,duration_ms:2000,steps:[{type:"hold",key:"ArrowRight",ms:1000},{type:"click",x:10,y:20}]};
test("valid typed scenario", () => {
  assert.equal(validateScenario(base).origin,"http://127.0.0.1:8081");
});
test("reject unsafe and out of budget scenarios", () => {
  for (const patch of [
    {url:"https://example.com"}, {url:"http://localhost:8081"}, {url:"http://127.0.0.1:8081@evil.test"}, {url:"file:///etc/passwd"},
    {width:1281},{height:1280},{duration_ms:60001},{steps:[{type:"eval",code:"alert(1)"}]},
    {steps:[{type:"hold",key:"Alt+F4",ms:100}]},{steps:[{type:"wait",ms:2001}]},
    {steps:[{type:"click",x:1280,y:0}]},{steps:Array(101).fill({type:"wait",ms:1})},
    {args:["--no-sandbox"]},
  ]) assert.throws(()=>validateScenario({...base,...patch}));
});
