import { createSignal } from "solid-js";
import Tabs from "../../components/Tabs.tsx";

type Way = { name: string; command: string };

const ways: readonly Way[] = [
  { name: "macOS / Linux", command: "curl -fsSL https://udone.dev/install.sh | sh" },
  { name: "Windows", command: "irm https://udone.dev/install.ps1 | iex" },
];

// Install shows the one-line installer for each system.
export default function Install() {
  const [current, setCurrent] = createSignal<Way>(ways[0]);
  return (
    <div class="install">
      <Tabs
        label="System"
        tone="dark"
        items={ways}
        current={current()}
        name={(way) => way.name}
        onSelect={setCurrent}
      />
      <pre class="install-command">
        <code>
          <span class="prompt">$ </span>
          {current().command}
        </code>
      </pre>
    </div>
  );
}
