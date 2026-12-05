import {readFile,stat} from "node:fs/promises";
import {recordFixed} from "./fixed-record.mjs";

try{
  if(process.argv.length!==4||!process.argv[3].endsWith(".webm"))throw new Error("usage: node fixed-cli.mjs scenario.json output.webm");
  const info=await stat(process.argv[2]);
  if(!info.isFile()||info.size>65536)throw new Error("invalid scenario file");
  const scenario=JSON.parse(await readFile(process.argv[2],"utf8"));
  console.log(JSON.stringify(await recordFixed(scenario,process.argv[3])));
}catch(err){console.error(err.message);process.exitCode=1;}
