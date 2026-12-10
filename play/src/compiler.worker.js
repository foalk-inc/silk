import "./wasm/wasm_exec.js";
import { runWasi } from "./wasm/wasi.js";

const encoder = new TextEncoder();
const decoder = new TextDecoder();

let goReadyPromise = null;
let solidModulePromise = null;

async function fetchWasmBytes(url) {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`Failed to fetch ${url}: ${res.status} ${res.statusText}`);
  return res;
}

async function ensureGoWasm() {
  if (globalThis.__udone) return globalThis.__udone;
  if (goReadyPromise) return goReadyPromise;

  goReadyPromise = (async () => {
    postMessage({ type: "status", status: "loading-go" });
    const go = new globalThis.Go();
    const ready = new Promise((resolve) => {
      globalThis.__udoneReady = resolve;
    });

    const url = new URL("./wasm/udone.wasm", import.meta.url);
    const res = await fetchWasmBytes(url);
    const contentType = res.headers.get("content-type") || "";
    let instantiated;
    if (typeof WebAssembly.instantiateStreaming === "function" && contentType.includes("application/wasm")) {
      instantiated = await WebAssembly.instantiateStreaming(res, go.importObject);
    } else {
      const buf = await res.arrayBuffer();
      instantiated = await WebAssembly.instantiate(buf, go.importObject);
    }

    go.run(instantiated.instance).catch((err) => {
      postMessage({ type: "status", status: "error", error: String(err) });
    });
    await ready;
    postMessage({ type: "status", status: "ready" });
    return globalThis.__udone;
  })();

  return goReadyPromise;
}

async function ensureSolidWasm() {
  if (solidModulePromise) return solidModulePromise;

  solidModulePromise = (async () => {
    postMessage({ type: "status", status: "loading-solid" });
    const url = new URL("./wasm/udone-solid.wasm", import.meta.url);
    const res = await fetchWasmBytes(url);
    const contentType = res.headers.get("content-type") || "";
    let mod;
    if (typeof WebAssembly.compileStreaming === "function" && contentType.includes("application/wasm")) {
      mod = await WebAssembly.compileStreaming(res);
    } else {
      const buf = await res.arrayBuffer();
      mod = await WebAssembly.compile(buf);
    }
    postMessage({ type: "status", status: "ready" });
    return mod;
  })();

  return solidModulePromise;
}

function isSolidSource(name) {
  return name.endsWith(".tsx") || name.endsWith(".jsx");
}

function concatBytes(parts) {
  let len = 0;
  for (const p of parts) len += p.length;
  const out = new Uint8Array(len);
  let offset = 0;
  for (const p of parts) {
    out.set(p, offset);
    offset += p.length;
  }
  return out;
}

function findByte(buf, byte, start) {
  for (let i = start; i < buf.length; i++) {
    if (buf[i] === byte) return i;
  }
  return -1;
}

async function precompileSolid(files) {
  const entries = Object.entries(files)
    .filter(([name]) => isSolidSource(name))
    .sort(([a], [b]) => a.localeCompare(b));
  if (entries.length === 0) return {};

  const mod = await ensureSolidWasm();
  const chunks = [];
  for (const [name, source] of entries) {
    const body = encoder.encode(source);
    const header = encoder.encode(`${name}\t${body.length}\tproduction\n`);
    chunks.push(header, body);
  }

  const { code, stdout, stderr } = await runWasi(mod, ["udone-solid", "serve"], concatBytes(chunks));
  if (code !== 0) {
    const msg = decoder.decode(stderr).trim() || `udone-solid exited with code ${code}`;
    throw new Error(msg);
  }

  const out = {};
  let offset = 0;
  for (const [name] of entries) {
    const nl = findByte(stdout, 10, offset);
    if (nl < 0) throw new Error(`Malformed udone-solid response for ${name}`);
    const header = decoder.decode(stdout.subarray(offset, nl));
    const tab = header.indexOf("\t");
    if (tab < 0) throw new Error(`Malformed udone-solid header: ${header}`);
    const status = header.slice(0, tab);
    const len = Number.parseInt(header.slice(tab + 1), 10);
    if (!Number.isFinite(len) || len < 0) {
      throw new Error(`Invalid udone-solid length: ${header}`);
    }
    const bodyStart = nl + 1;
    const bodyEnd = bodyStart + len;
    const body = decoder.decode(stdout.subarray(bodyStart, bodyEnd));
    offset = bodyEnd;
    if (status !== "ok") {
      throw new Error(`${name}: ${body}`);
    }
    out[name] = body;
  }
  return out;
}

onmessage = async (event) => {
  const { id, req } = event.data;
  const started = performance.now();
  try {
    const udone = await ensureGoWasm();
    let payload = req;
    if (req.framework === "solid") {
      const precompiled = await precompileSolid(req.files || {});
      payload = { ...req, precompiled };
    }
    const raw = udone.build(JSON.stringify(payload));
    const result = JSON.parse(raw);
    postMessage({
      id,
      type: "result",
      durationMs: Math.round(performance.now() - started),
      result,
    });
  } catch (err) {
    postMessage({
      id,
      type: "result",
      durationMs: Math.round(performance.now() - started),
      result: { ok: false, error: String((err && err.message) || err) },
    });
  }
};

// Warm up udone.wasm immediately on worker startup.
ensureGoWasm().catch((err) => {
  postMessage({ type: "status", status: "error", error: String(err) });
});
