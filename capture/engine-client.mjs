import {createReadStream} from "node:fs";
import {stat} from "node:fs/promises";

const base = "http://127.0.0.1:8080";
const validID = id => typeof id === "string" && /^[a-f0-9]{32}$/.test(id);

export function engineToken(token = process.env.SOFTVIDEO_API_TOKEN ?? "") {
  if (token !== "" && !/^[a-f0-9]{64}$/.test(token)) throw new Error("invalid engine token");
  return token;
}

async function jsonRequest(path, {method="GET", body, contentType, length, token, timeout=10000, expected=200}) {
  const headers = {};
  if (token) headers.Authorization = "Bearer " + token;
  if (contentType) headers["Content-Type"] = contentType;
  if (length !== undefined) headers["Content-Length"] = String(length);
  const res = await fetch(base + path, {
    method, body, headers, redirect:"error",
    signal:AbortSignal.timeout(timeout), ...(body instanceof Object && typeof body.pipe === "function" ? {duplex:"half"} : {}),
  });
  if (res.status !== expected) {
    await res.body?.cancel();
    throw new Error("engine rejected request: HTTP " + res.status);
  }
  if (!res.body) throw new Error("empty engine response");
  const reader = res.body.getReader();
  const chunks = [];
  let size = 0;
  try {
    for (;;) {
      const {done,value} = await reader.read();
      if (done) break;
      size += value.byteLength;
      if (size > 2 * 1024 * 1024) throw new Error("engine response too large");
      chunks.push(value);
    }
  } finally {
    await reader.cancel();
    reader.releaseLock();
  }
  return JSON.parse(Buffer.concat(chunks).toString("utf8"));
}

export async function importCapture(path, token) {
  token = engineToken(token);
  const info = await stat(path);
  if (!info.isFile() || info.size < 1 || info.size > 256 * 1024 * 1024) throw new Error("invalid capture file");
  const stream = createReadStream(path);
  try {
    const asset = await jsonRequest("/v1/media", {method:"POST",body:stream,contentType:"video/webm",length:info.size,token,timeout:120000,expected:201});
    if (!validID(asset.id)) throw new Error("invalid imported asset ID");
    return asset;
  } finally {
    stream.destroy();
  }
}

export async function submitRender(project, token) {
  const job = await jsonRequest("/v1/jobs", {method:"POST",body:JSON.stringify(project),contentType:"application/json",token:engineToken(token),expected:202});
  if (!validID(job.id)) throw new Error("invalid render job ID");
  return job;
}
