import {readFile, stat} from "node:fs/promises";
import {record} from "./record.mjs";

try {
  if (process.argv.length !== 4 || !process.argv[3].endsWith(".webm")) {
    throw new Error("usage: node cli.mjs scenario.json output.webm");
  }
  const source = process.argv[2];
  const info = await stat(source);
  if (!info.isFile() || info.size > 65536) throw new Error("invalid scenario file");
  const scenario = JSON.parse(await readFile(source,"utf8"));
  console.log(JSON.stringify(await record(scenario,process.argv[3])));
} catch (err) {
  console.error(err.message);
  process.exitCode = 1;
}
