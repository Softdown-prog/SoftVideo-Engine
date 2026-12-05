const keys = new Set([
  "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight",
  "w", "a", "s", "d", "Space", "Enter", "Escape",
  ...Array.from({length: 12}, (_, i) => "F" + (i + 1)),
]);

function object(value, allowed) {
  if (!value || typeof value !== "object" || Array.isArray(value) ||
      Object.keys(value).some(k => !allowed.includes(k))) {
    throw new Error("invalid scenario fields");
  }
}
function integer(value, min, max) {
  if (!Number.isSafeInteger(value) || value < min || value > max) {
    throw new Error("invalid numeric value");
  }
  return value;
}

export function validateScenario(s) {
  object(s, ["url", "width", "height", "duration_ms", "steps"]);
  // Phase 7A: only an operator-started, trusted local game is supported.
  if (typeof s.url !== "string" || s.url.length > 2048) throw new Error("invalid URL");
  const url = new URL(s.url);
  if (url.protocol !== "http:" || url.hostname !== "127.0.0.1" ||
      !url.port || url.username || url.password) throw new Error("capture requires a local IPv4 HTTP URL with explicit port");
  const width = integer(s.width, 320, 1280);
  const height = integer(s.height, 240, 1280);
  if (width * height > 921600 || width % 2 || height % 2) throw new Error("invalid viewport");
  const duration = integer(s.duration_ms, 1000, 60000);
  if (!Array.isArray(s.steps) || s.steps.length > 100) throw new Error("invalid steps");
  let total = 0;
  const steps = s.steps.map(step => {
    if (step?.type === "wait") {
      object(step, ["type", "ms"]);
      total += integer(step.ms, 1, 60000);
    } else if (step?.type === "hold") {
      object(step, ["type", "key", "ms"]);
      if (!keys.has(step.key)) throw new Error("invalid key");
      total += integer(step.ms, 1, 10000);
    } else if (step?.type === "click") {
      object(step, ["type", "x", "y"]);
      integer(step.x, 0, width - 1);
      integer(step.y, 0, height - 1);
    } else throw new Error("unknown step");
    return {...step};
  });
  if (total > duration) throw new Error("steps exceed recording duration");
  return {url: url.href, origin: url.origin, width, height, duration_ms: duration, steps};
}
