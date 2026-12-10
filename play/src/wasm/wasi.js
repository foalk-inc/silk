// Minimal in-memory WASI snapshot_preview1 runtime for udone-solid.wasm.
// Re-reads memory.buffer on every call because WASM memory may grow.

const ERRNO_SUCCESS = 0;
const ERRNO_BADF = 8;
const ERRNO_INVAL = 28;
const ERRNO_NOSYS = 52;
const ERRNO_SPIPE = 70;

const FILETYPE_CHARACTER_DEVICE = 2;

class WasiExit extends Error {
  constructor(code) {
    super(`WASI exit ${code}`);
    this.code = code;
  }
}

export async function runWasi(module, args, stdinBytes) {
  const encoder = new TextEncoder();
  const encodedArgs = args.map((a) => encoder.encode(`${a}\0`));
  const stdin = stdinBytes instanceof Uint8Array ? stdinBytes : encoder.encode(String(stdinBytes ?? ""));
  let stdinOffset = 0;

  const stdoutChunks = [];
  const stderrChunks = [];
  let memory = null;

  const view = () => new DataView(memory.buffer);
  const bytes = () => new Uint8Array(memory.buffer);

  const wasi = {
    args_sizes_get(argcPtr, argvBufSizePtr) {
      const dv = view();
      let total = 0;
      for (const a of encodedArgs) total += a.length;
      dv.setUint32(argcPtr, encodedArgs.length, true);
      dv.setUint32(argvBufSizePtr, total, true);
      return ERRNO_SUCCESS;
    },

    args_get(argvPtr, argvBufPtr) {
      const dv = view();
      const mem = bytes();
      let buf = argvBufPtr;
      for (let i = 0; i < encodedArgs.length; i++) {
        dv.setUint32(argvPtr + i * 4, buf, true);
        mem.set(encodedArgs[i], buf);
        buf += encodedArgs[i].length;
      }
      return ERRNO_SUCCESS;
    },

    environ_sizes_get(countPtr, bufSizePtr) {
      const dv = view();
      dv.setUint32(countPtr, 0, true);
      dv.setUint32(bufSizePtr, 0, true);
      return ERRNO_SUCCESS;
    },

    environ_get() {
      return ERRNO_SUCCESS;
    },

    clock_res_get(_id, resPtr) {
      view().setBigUint64(resPtr, 1000000n, true);
      return ERRNO_SUCCESS;
    },

    clock_time_get(id, _precision, timePtr) {
      const nowNs =
        id === 0 ? BigInt(Date.now()) * 1_000_000n : BigInt(Math.floor(performance.now() * 1e6));
      view().setBigUint64(timePtr, nowNs, true);
      return ERRNO_SUCCESS;
    },

    random_get(bufPtr, bufLen) {
      const mem = bytes();
      for (let offset = 0; offset < bufLen; offset += 65536) {
        const end = Math.min(bufLen, offset + 65536);
        crypto.getRandomValues(mem.subarray(bufPtr + offset, bufPtr + end));
      }
      return ERRNO_SUCCESS;
    },

    fd_fdstat_get(fd, statPtr) {
      if (fd < 0 || fd > 2) return ERRNO_BADF;
      const dv = view();
      bytes().fill(0, statPtr, statPtr + 24);
      dv.setUint8(statPtr, FILETYPE_CHARACTER_DEVICE);
      return ERRNO_SUCCESS;
    },

    fd_fdstat_set_flags() {
      return ERRNO_SUCCESS;
    },

    fd_filestat_get(fd) {
      if (fd < 0 || fd > 2) return ERRNO_BADF;
      return ERRNO_NOSYS;
    },

    fd_prestat_get() {
      return ERRNO_BADF;
    },

    fd_prestat_dir_name() {
      return ERRNO_BADF;
    },

    fd_seek() {
      return ERRNO_SPIPE;
    },

    fd_tell() {
      return ERRNO_SPIPE;
    },

    fd_close(fd) {
      return fd >= 0 && fd <= 2 ? ERRNO_SUCCESS : ERRNO_BADF;
    },

    fd_read(fd, iovsPtr, iovsLen, nreadPtr) {
      if (fd !== 0) return ERRNO_BADF;
      const dv = view();
      const mem = bytes();
      let total = 0;
      for (let i = 0; i < iovsLen; i++) {
        const ptr = dv.getUint32(iovsPtr + i * 8, true);
        const len = dv.getUint32(iovsPtr + i * 8 + 4, true);
        const avail = Math.min(len, stdin.length - stdinOffset);
        if (avail > 0) {
          mem.set(stdin.subarray(stdinOffset, stdinOffset + avail), ptr);
          stdinOffset += avail;
          total += avail;
        }
        if (avail < len) break;
      }
      dv.setUint32(nreadPtr, total, true);
      return ERRNO_SUCCESS;
    },

    fd_write(fd, iovsPtr, iovsLen, nwrittenPtr) {
      if (fd !== 1 && fd !== 2) return ERRNO_BADF;
      const dv = view();
      const mem = bytes();
      const target = fd === 1 ? stdoutChunks : stderrChunks;
      let total = 0;
      for (let i = 0; i < iovsLen; i++) {
        const ptr = dv.getUint32(iovsPtr + i * 8, true);
        const len = dv.getUint32(iovsPtr + i * 8 + 4, true);
        if (len > 0) {
          target.push(mem.slice(ptr, ptr + len));
          total += len;
        }
      }
      dv.setUint32(nwrittenPtr, total, true);
      return ERRNO_SUCCESS;
    },

    fd_readdir() {
      return ERRNO_BADF;
    },

    path_open() {
      return ERRNO_NOSYS;
    },

    path_filestat_get() {
      return ERRNO_NOSYS;
    },

    poll_oneoff() {
      return ERRNO_NOSYS;
    },

    sched_yield() {
      return ERRNO_SUCCESS;
    },

    proc_exit(code) {
      throw new WasiExit(code);
    },
  };

  // Provide safe ENOSYS fallbacks for any other WASI imports the module might declare.
  const imports = { wasi_snapshot_preview1: {} };
  for (const desc of WebAssembly.Module.imports(module)) {
    if (desc.module === "wasi_snapshot_preview1") {
      imports.wasi_snapshot_preview1[desc.name] = wasi[desc.name] ?? (() => ERRNO_NOSYS);
    }
  }

  const instance = await WebAssembly.instantiate(module, imports);
  memory = instance.exports.memory;

  let code = 0;
  try {
    instance.exports._start();
  } catch (err) {
    if (err instanceof WasiExit) {
      code = err.code;
    } else {
      throw err;
    }
  }

  return {
    code,
    stdout: concatChunks(stdoutChunks),
    stderr: concatChunks(stderrChunks),
  };
}

function concatChunks(chunks) {
  let len = 0;
  for (const c of chunks) len += c.length;
  const out = new Uint8Array(len);
  let offset = 0;
  for (const c of chunks) {
    out.set(c, offset);
    offset += c.length;
  }
  return out;
}
