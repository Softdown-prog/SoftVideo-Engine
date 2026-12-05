import {record} from "./record.mjs";
import {engineToken, importCapture, submitRender} from "./engine-client.mjs";
import {validateScenario} from "./scenario.mjs";

export function portraitProject(asset, requestedMS) {
  if (typeof asset?.id !== "string" || !/^[a-f0-9]{32}$/.test(asset.id)) throw new Error("invalid asset ID");
  const video = asset.probe?.streams?.find(s=>s.codec_type==="video");
  if (!video) throw new Error("capture has no video");
  const streamDuration = Number(video.duration);
  const seconds = Number.isFinite(streamDuration) && streamDuration>0 ? streamDuration : Number(asset.probe?.format?.duration);
  if (!Number.isFinite(seconds) || seconds<=0 || !Number.isSafeInteger(requestedMS) || requestedMS<1000 || requestedMS>60000) throw new Error("capture duration unavailable");
  // Round down to complete 30 FPS frames; never intentionally request beyond the measured duration.
  const frames = Math.floor(Math.min(seconds*1000,requestedMS)*30/1000);
  if (frames<1) throw new Error("capture too short");
  return {version:1,width:720,height:1280,fps:30,audio_mode:"mute",clips:[{media_id:asset.id,start_ms:0,duration_ms:Math.floor(frames*1000/30)}]};
}

export async function captureAndSubmit(scenario, output, {token=engineToken(),onImported=()=>{}}={}) {
  token=engineToken(token);
  validateScenario(scenario);
  const capture = await record(scenario,output);
  const asset = await importCapture(output,token);
  // Report the persistent asset before submitting, so failed submissions are recoverable.
  onImported(asset.id);
  const project = portraitProject(asset,capture.requested_ms);
  const job = await submitRender(project,token);
  return {capture,media_id:asset.id,job_id:job.id,status:job.status,project};
}
