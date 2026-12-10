import { createSignal, For } from "solid-js";

const ways = [
  { id: "unix", name: "macOS / Linux", command: "curl -fsSL https://udone.dev/install.sh | sh" },
  { id: "windows", name: "Windows", command: "irm https://udone.dev/install.ps1 | iex" },
] as const;

// InstallTabs shows the one-line installer for each system.
export default function InstallTabs() {
  const [current, setCurrent] = createSignal<(typeof ways)[number]>(ways[0]);
  return (
    <div class="install">
      <div class="install-tabs" role="tablist" aria-label="System">
        <For each={ways}>
          {(way) => (
            <button type="button" role="tab" aria-selected={current() === way} onClick={() => setCurrent(way)}>
              {way.name}
            </button>
          )}
        </For>
        <span class="install-soon">with the first release</span>
      </div>
      <pre class="install-command">
        <code>
          <span class="prompt">$ </span>
          {current().command}
        </code>
      </pre>
    </div>
  );
}
