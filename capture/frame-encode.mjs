import {execFile} from "node:child_process";
import {promisify} from "node:util";
import {join} from "node:path";
import {stat,copyFile} from "node:fs/promises";
import {constants} from "node:fs";
import {FPS} from "./frame-schedule.mjs";

const exec=promisify(execFile);
export const MAX_CAPTURE_BYTES=256*1024*1024;

export async function encodeFrames(dir,count,output){
  const target=join(dir,"fixed.webm");
  await exec("ffmpeg",["-nostdin","-v","error","-framerate",String(FPS),"-start_number","0","-i",join(dir,"%06d.jpg"),"-frames:v",String(count),"-an","-c:v","libvpx","-threads","1","-deadline","good","-cpu-used","4","-crf","12","-b:v","2M","-pix_fmt","yuv420p","-fs",String(MAX_CAPTURE_BYTES),target],{timeout:120000,maxBuffer:65536});
  const info=await stat(target);
  if(info.size<=0||info.size>=MAX_CAPTURE_BYTES)throw new Error("invalid fixed capture size");
  const {stdout}=await exec("ffprobe",["-v","error","-select_streams","v:0","-count_frames","-show_entries","stream=nb_read_frames,r_frame_rate","-of","json",target],{timeout:30000,maxBuffer:65536});
  const stream=JSON.parse(stdout).streams?.[0];
  if(Number(stream?.nb_read_frames)!==count||stream.r_frame_rate!==FPS+"/1")throw new Error("fixed capture frame count mismatch");
  await copyFile(target,output,constants.COPYFILE_EXCL);
  return info.size;
}
