import { createEffect, createMemo, createSignal, For, onCleanup, Show } from "solid-js";
import { createPlaygroundCompiler, type CompilerStatus, type Framework, type PlaygroundCompiler } from "./compiler.ts";
import Editor from "./Editor.tsx";
import { highlightCode } from "./highlight.ts";
import { presets, type PresetId } from "./presets.ts";
import { decodeShareHash, encodeShareHash } from "./share.ts";

type InspectorTab = "preview" | "output" | "importmap";

type ConsoleEntry = {
  id: number;
  level: "log" | "info" | "warn" | "error";
  text: string;
};

const frameworks: { id: Framework; label: string }[] = [
  { id: "react", label: "React" },
  { id: "solid", label: "Solid" },
  { id: "preact", label: "Preact" },
];

const presetIds: { id: PresetId; label: string }[] = [
  { id: "tasks", label: "Tasks" },
  { id: "counter", label: "Counter" },
];

export default function App() {
  const [framework, setFramework] = createSignal<Framework>("react");
  const [presetId, setPresetId] = createSignal<PresetId>("tasks");
  const [files, setFiles] = createSignal<Record<string, string>>({ ...presets.react.tasks.files });
  const [activeFile, setActiveFile] = createSignal("main.tsx");
  const [inspector, setInspector] = createSignal<InspectorTab>("preview");

  const [status, setStatus] = createSignal<CompilerStatus>("loading-go");
  const [previewHTML, setPreviewHTML] = createSignal("");
  const [compiledFiles, setCompiledFiles] = createSignal<Record<string, string>>({});
  const [importMapText, setImportMapText] = createSignal("");
  const [compileError, setCompileError] = createSignal<string | null>(null);
  const [runtimeError, setRuntimeError] = createSignal<string | null>(null);
  const [durationMs, setDurationMs] = createSignal<number | null>(null);

  const [consoleEntries, setConsoleEntries] = createSignal<ConsoleEntry[]>([]);
  const [consoleOpen, setConsoleOpen] = createSignal(false);
  const [addingFile, setAddingFile] = createSignal(false);
  const [newFileName, setNewFileName] = createSignal("");
  const [newFileError, setNewFileError] = createSignal<string | null>(null);
  const [shareLabel, setShareLabel] = createSignal("Share");

  let iframeRef: HTMLIFrameElement | undefined;
  let newFileInputRef: HTMLInputElement | undefined;
  let compiler: PlaygroundCompiler | undefined;
  let debounceTimer: number | undefined;
  let nextConsoleId = 1;

  const fileList = createMemo(() => {
    const names = Object.keys(files());
    return names.sort((a, b) => {
      if (a === "main.tsx") return -1;
      if (b === "main.tsx") return 1;
      return a.localeCompare(b);
    });
  });

  const activeContent = createMemo(() => files()[activeFile()] ?? "");

  const outputCode = createMemo(() => {
    const map = compiledFiles();
    const cur = activeFile();
    if (cur in map) return map[cur];
    const firstKey = Object.keys(map)[0];
    return firstKey ? map[firstKey] : "// Select a .tsx, .ts, or .js file to inspect its compiled output.";
  });

  const outputHTML = createMemo(() => highlightCode(outputCode(), "output.js"));

  const runCompile = async (fw: Framework, currentFiles: Record<string, string>) => {
    if (!compiler) return;
    const outcome = await compiler.compile({
      framework: fw,
      entry: "main.tsx",
      files: currentFiles,
    });
    if (!outcome) return; // superseded by a newer edit
    setDurationMs(outcome.durationMs);
    if (!outcome.result.ok) {
      setCompileError(outcome.result.error || "Compilation failed");
      return;
    }
    setCompileError(null);
    setRuntimeError(null);
    setConsoleEntries([]);
    setCompiledFiles(outcome.result.compiled ?? {});
    setImportMapText(outcome.result.importMap ?? "");
    setPreviewHTML(outcome.result.html ?? "");
  };

  const scheduleCompile = (fw: Framework, currentFiles: Record<string, string>, immediate = false) => {
    if (debounceTimer !== undefined) {
      window.clearTimeout(debounceTimer);
      debounceTimer = undefined;
    }
    if (immediate) {
      void runCompile(fw, currentFiles);
      return;
    }
    debounceTimer = window.setTimeout(() => {
      debounceTimer = undefined;
      void runCompile(fw, currentFiles);
    }, 250);
  };

  compiler = createPlaygroundCompiler((nextStatus, err) => {
    setStatus(nextStatus);
    if (err) setCompileError(err);
  });

  const onMessage = (event: MessageEvent) => {
    if (!iframeRef || event.source !== iframeRef.contentWindow) return;
    const data = event.data;
    if (!data || data.source !== "udone-play") return;
    if (data.type === "ready") {
      setRuntimeError(null);
    } else if (data.type === "error") {
      setRuntimeError(String(data.message || "Runtime error"));
    } else if (data.type === "console") {
      const level = data.level === "warn" || data.level === "error" || data.level === "info" ? data.level : "log";
      const text = Array.isArray(data.args) ? data.args.join(" ") : String(data.args ?? "");
      setConsoleEntries((prev) => [...prev.slice(-99), { id: nextConsoleId++, level, text }]);
    }
  };
  window.addEventListener("message", onMessage);

  onCleanup(() => {
    window.removeEventListener("message", onMessage);
    if (debounceTimer !== undefined) window.clearTimeout(debounceTimer);
    compiler?.dispose();
  });

  void (async () => {
    const shared = await decodeShareHash(window.location.hash);
    if (shared) {
      setFramework(shared.framework);
      setFiles(shared.files);
      setActiveFile(shared.active ?? (shared.files["main.tsx"] ? "main.tsx" : Object.keys(shared.files)[0]));
      scheduleCompile(shared.framework, shared.files, true);
    } else {
      scheduleCompile(framework(), files(), true);
    }
  })();

  createEffect(
    () => addingFile(),
    (open) => {
      if (open) newFileInputRef?.focus();
    },
  );

  const switchFramework = (fw: Framework) => {
    if (fw === framework()) return;
    const nextFiles = { ...presets[fw][presetId()].files };
    setFramework(fw);
    setFiles(nextFiles);
    setActiveFile("main.tsx");
    scheduleCompile(fw, nextFiles, true);
  };

  const switchPreset = (id: PresetId) => {
    const nextFiles = { ...presets[framework()][id].files };
    setPresetId(id);
    setFiles(nextFiles);
    setActiveFile("main.tsx");
    scheduleCompile(framework(), nextFiles, true);
  };

  const resetFiles = () => {
    const nextFiles = { ...presets[framework()][presetId()].files };
    setFiles(nextFiles);
    setActiveFile("main.tsx");
    window.history.replaceState(null, "", window.location.pathname + window.location.search);
    scheduleCompile(framework(), nextFiles, true);
  };

  const updateActiveCode = (next: string) => {
    const name = activeFile();
    const updated = { ...files(), [name]: next };
    setFiles(updated);
    scheduleCompile(framework(), updated, false);
  };

  const startAddFile = () => {
    setAddingFile(true);
    setNewFileName("");
    setNewFileError(null);
  };

  const commitAddFile = (e: SubmitEvent) => {
    e.preventDefault();
    const raw = newFileName().trim().replace(/^\/+/, "");
    if (!raw) {
      setAddingFile(false);
      return;
    }
    if (!/^[A-Za-z0-9_.-]+$/.test(raw) || raw.includes("..")) {
      setNewFileError("Use letters, numbers, ., -, _");
      return;
    }
    const name = /\.(tsx|ts|jsx|js|css)$/.test(raw) ? raw : `${raw}.tsx`;
    if (name in files()) {
      setNewFileError("File already exists");
      return;
    }
    const starter = name.endsWith(".css")
      ? `/* ${name} */\n`
      : `export function Component() {\n  return <div>${name}</div>;\n}\n`;
    const updated = { ...files(), [name]: starter };
    setFiles(updated);
    setActiveFile(name);
    setAddingFile(false);
    setNewFileError(null);
    scheduleCompile(framework(), updated, true);
  };

  const removeFile = (name: string, e: MouseEvent) => {
    e.stopPropagation();
    if (name === "main.tsx") return;
    const updated = { ...files() };
    delete updated[name];
    setFiles(updated);
    if (activeFile() === name) {
      setActiveFile("main.tsx");
    }
    scheduleCompile(framework(), updated, true);
  };

  const share = async () => {
    const hash = await encodeShareHash({
      framework: framework(),
      files: files(),
      active: activeFile(),
    });
    const url = `${window.location.origin}${window.location.pathname}${hash}`;
    window.history.replaceState(null, "", hash);
    try {
      await navigator.clipboard.writeText(url);
      setShareLabel("Copied");
    } catch {
      setShareLabel("URL updated");
    }
    window.setTimeout(() => setShareLabel("Share"), 1800);
  };

  const statusText = createMemo(() => {
    switch (status()) {
      case "loading-go":
        return "Loading udone.wasm…";
      case "loading-solid":
        return "Loading udone-solid.wasm…";
      case "error":
        return "Compiler error";
      case "ready": {
        const engine = framework() === "solid" ? "udone-solid.wasm + esbuild" : "udone.wasm (esbuild)";
        const ms = durationMs();
        return ms === null ? engine : `Compiled in ${ms} ms · ${engine}`;
      }
    }
  });

  const activeError = createMemo(() => compileError() ?? runtimeError());

  return (
    <div class="workbench">
      <header class="topbar">
        <div class="topbar-left">
          <a class="brand" href="https://udone.dev/" title="udone.dev">
            <img class="brand-logo" src="/logo.svg" alt="udone" width="1299" height="484" />
          </a>
          <span class="pill">Playground</span>
          <div class="tabs-light" role="tablist" aria-label="Framework">
            <For each={frameworks}>
              {(fw) => (
                <button
                  type="button"
                  role="tab"
                  class="tab"
                  aria-selected={framework() === fw.id ? "true" : "false"}
                  onClick={() => switchFramework(fw.id)}
                >
                  {fw.label}
                </button>
              )}
            </For>
          </div>
          <label class="preset-picker">
            <span class="sr-only">Preset</span>
            <select
              aria-label="Preset"
              value={presetId()}
              onChange={(e) => switchPreset(e.currentTarget.value as PresetId)}
            >
              <For each={presetIds}>
                {(p) => <option value={p.id}>{p.label}</option>}
              </For>
            </select>
          </label>
        </div>
        <div class="topbar-right">
          <button type="button" class="tool-btn" onClick={() => void share()}>
            {shareLabel()}
          </button>
          <button type="button" class="tool-btn" onClick={resetFiles}>
            Reset
          </button>
          <a class="nav-link" href="https://docs.udone.dev/">Docs</a>
          <a class="nav-link" href="https://github.com/foalk-inc/udone">GitHub</a>
        </div>
      </header>

      <main class="split">
        <section class="pane pane-editor" aria-label="Editor">
          <div class="pane-bar">
            <div class="file-tabs" role="tablist" aria-label="Files">
              <For each={fileList()}>
                {(name) => (
                  <div
                    role="tab"
                    tabindex={0}
                    class="file-tab"
                    aria-selected={activeFile() === name ? "true" : "false"}
                    onClick={() => setActiveFile(name)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter" || e.key === " ") {
                        e.preventDefault();
                        setActiveFile(name);
                      }
                    }}
                  >
                    <span>{name}</span>
                    <Show when={name !== "main.tsx"}>
                      <button
                        type="button"
                        class="file-close"
                        aria-label={`Remove ${name}`}
                        onClick={(e) => removeFile(name, e)}
                      >
                        ×
                      </button>
                    </Show>
                  </div>
                )}
              </For>
              <Show
                when={addingFile()}
                fallback={
                  <button
                    type="button"
                    class="file-add"
                    title="Add file"
                    aria-label="Add file"
                    onClick={startAddFile}
                  >
                    +
                  </button>
                }
              >
                <form class="file-add-form" onSubmit={commitAddFile}>
                  <input
                    ref={(el) => {
                      newFileInputRef = el;
                    }}
                    type="text"
                    class="file-add-input"
                    placeholder="Component.tsx"
                    value={newFileName()}
                    onInput={(e) => {
                      setNewFileName(e.currentTarget.value);
                      setNewFileError(null);
                    }}
                    onKeyDown={(e) => {
                      if (e.key === "Escape") {
                        setAddingFile(false);
                        setNewFileError(null);
                      }
                    }}
                  />
                  <button type="submit" class="file-add-ok">Add</button>
                </form>
              </Show>
            </div>
            <Show when={newFileError()}>
              {(err) => <span class="file-error">{err()}</span>}
            </Show>
          </div>

          <Editor
            filename={activeFile()}
            value={activeContent()}
            onChange={updateActiveCode}
            onRun={() => scheduleCompile(framework(), files(), true)}
          />

          <div class="status-bar">
            <span class={`status-dot status-${status()}`} aria-hidden="true" />
            <span>{statusText()}</span>
            <span class="status-hint">Ctrl/Cmd+Enter to run</span>
          </div>
        </section>

        <section class="pane pane-preview" aria-label="Preview and Output">
          <div class="pane-bar pane-bar-light">
            <div class="tabs-light tabs-compact" role="tablist" aria-label="View">
              <button
                type="button"
                role="tab"
                class="tab"
                aria-selected={inspector() === "preview" ? "true" : "false"}
                onClick={() => setInspector("preview")}
              >
                Preview
              </button>
              <button
                type="button"
                role="tab"
                class="tab"
                aria-selected={inspector() === "output" ? "true" : "false"}
                onClick={() => setInspector("output")}
              >
                Output
              </button>
              <button
                type="button"
                role="tab"
                class="tab"
                aria-selected={inspector() === "importmap" ? "true" : "false"}
                onClick={() => setInspector("importmap")}
              >
                Import Map
              </button>
            </div>
            <span class="sandbox-badge" title="Executed in an isolated null-origin iframe">
              sandbox="allow-scripts"
            </span>
          </div>

          <div class="preview-body">
            <Show when={inspector() === "preview"}>
              <div class="preview-stage">
                <iframe
                  ref={(el) => {
                    iframeRef = el;
                  }}
                  class="preview-frame"
                  sandbox="allow-scripts"
                  title="Playground preview"
                  srcdoc={previewHTML()}
                />
                <Show when={activeError()}>
                  {(err) => (
                    <pre class="error-overlay" role="alert">
                      {err()}
                    </pre>
                  )}
                </Show>
              </div>
              <div class="console-drawer">
                <div class="console-header">
                  <button
                    type="button"
                    class="console-toggle"
                    aria-expanded={consoleOpen() ? "true" : "false"}
                    onClick={() => setConsoleOpen((v) => !v)}
                  >
                    Console ({consoleEntries().length})
                  </button>
                  <Show when={consoleEntries().length > 0}>
                    <button
                      type="button"
                      class="console-clear"
                      onClick={() => setConsoleEntries([])}
                    >
                      Clear
                    </button>
                  </Show>
                </div>
                <Show when={consoleOpen()}>
                  <div class="console-list">
                    <Show
                      when={consoleEntries().length > 0}
                      fallback={<p class="console-empty">No console output.</p>}
                    >
                      <For each={consoleEntries()}>
                        {(entry) => (
                          <div class={`console-line console-${entry.level}`}>
                            <span class="console-level">{entry.level}</span>
                            <span>{entry.text}</span>
                          </div>
                        )}
                      </For>
                    </Show>
                  </div>
                </Show>
              </div>
            </Show>

            <Show when={inspector() === "output"}>
              <pre class="inspector-code">
                <code innerHTML={outputHTML()} />
              </pre>
            </Show>

            <Show when={inspector() === "importmap"}>
              <pre class="inspector-code">
                <code>{importMapText()}</code>
              </pre>
            </Show>
          </div>
        </section>
      </main>
    </div>
  );
}
