import {readFile,stat} from "node:fs/promises";
import {captureAndSubmit} from "./pipeline.mjs";

try {
  if (process.argv.length!==4 || !process.argv[3].endsWith(".webm")) throw new Error("usage: node pipeline-cli.mjs scenario.json output.webm");
  const input=process.argv[2];
  const info=await stat(input);
  if (!info.isFile() || info.size>65536) throw new Error("invalid scenario file");
  const scenario=JSON.parse(await readFile(input,"utf8"));
  const result=await captureAndSubmit(scenario,process.argv[3],{onImported:id=>console.error("imported media: "+id)});
  console.log(JSON.stringify(result));
} catch(err) {
  console.error(err.message);
  process.exitCode=1;
}
