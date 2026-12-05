import test from "node:test";
import assert from "node:assert/strict";
import {portraitProject} from "./pipeline.mjs";
import {engineToken} from "./engine-client.mjs";

const id="0123456789abcdef0123456789abcdef";
test("portrait project is bounded by captured duration",()=>{
  const asset={id,probe:{streams:[{codec_type:"video"}],format:{duration:"1.234"}}};
  const p=portraitProject(asset,2000);
  assert.equal(p.width,720);assert.equal(p.height,1280);assert.equal(p.fps,30);
  assert.deepEqual(p.clips,[{media_id:id,start_ms:0,duration_ms:1233}]);
  assert.equal(portraitProject({...asset,probe:{streams:[{codec_type:"video",duration:"2"}],format:{duration:"3"}}},1000).clips[0].duration_ms,1000);
  for(const a of [{...asset,id:"../x"},{id,probe:{streams:[{codec_type:"audio"}]}},{id,probe:{streams:[{codec_type:"video"}],format:{duration:"N/A"}}}])assert.throws(()=>portraitProject(a,1000));
  assert.throws(()=>engineToken("bad"));
});
