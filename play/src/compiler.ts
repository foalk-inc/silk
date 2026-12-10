export type Framework = "react" | "solid" | "preact";

export type CompilerStatus = "loading-go" | "loading-solid" | "ready" | "error";

export type BuildRequest = {
  framework: Framework;
  entry?: string;
  files: Record<string, string>;
};

export type BuildResult = {
  ok: boolean;
  html?: string;
  compiled?: Record<string, string>;
  importMap?: string;
  error?: string;
};

export type CompileOutcome = {
  durationMs: number;
  result: BuildResult;
};

type WorkerMessage =
  | { type: "status"; status: CompilerStatus; error?: string }
  | { type: "result"; id: number; durationMs: number; result: BuildResult };

type PendingResolver = (outcome: CompileOutcome | null) => void;

export type PlaygroundCompiler = {
  compile: (req: BuildRequest) => Promise<CompileOutcome | null>;
  dispose: () => void;
};

export function createPlaygroundCompiler(
  onStatus?: (status: CompilerStatus, error?: string) => void,
): PlaygroundCompiler {
  const worker = new Worker(new URL("./compiler.worker.js", import.meta.url), {
    type: "module",
  });
  let nextId = 1;
  let latestId = 0;
  const pending = new Map<number, PendingResolver>();

  worker.onmessage = (event: MessageEvent<WorkerMessage>) => {
    const msg = event.data;
    if (msg.type === "status") {
      onStatus?.(msg.status, msg.error);
      return;
    }
    const resolve = pending.get(msg.id);
    if (!resolve) return;
    pending.delete(msg.id);
    if (msg.id !== latestId) {
      resolve(null);
      return;
    }
    resolve({ durationMs: msg.durationMs, result: msg.result });
  };

  worker.onerror = (event: ErrorEvent) => {
    const msg = event.message || "Compiler worker failed";
    onStatus?.("error", msg);
    for (const [id, resolve] of pending) {
      pending.delete(id);
      resolve({ durationMs: 0, result: { ok: false, error: msg } });
    }
  };

  return {
    compile(req: BuildRequest): Promise<CompileOutcome | null> {
      const id = nextId++;
      latestId = id;
      return new Promise((resolve) => {
        for (const [oldId, oldResolve] of pending) {
          if (oldId < id) {
            pending.delete(oldId);
            oldResolve(null);
          }
        }
        pending.set(id, resolve);
        worker.postMessage({ id, req });
      });
    },
    dispose() {
      worker.terminate();
      pending.clear();
    },
  };
}
