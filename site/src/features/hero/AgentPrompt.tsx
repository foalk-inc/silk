import { createSignal } from "solid-js";

const prompt = "Set up a new app with https://udone.dev";

// AgentPrompt is the instructions to paste into a coding agent, with a button
// that copies them.
export default function AgentPrompt() {
  const [label, setLabel] = createSignal("Copy");
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(prompt);
      setLabel("Copied");
    } catch {
      setLabel("Copy failed");
    }
    setTimeout(() => setLabel("Copy"), 2000);
  };
  return (
    <div class="start">
      <h2 class="start-title">Let your agent do it</h2>
      <div class="start-box">
        <div class="agent-bar">
          <p>Paste this into any coding agent.</p>
          <button type="button" class="agent-copy" onClick={copy} aria-live="polite">
            {label()}
          </button>
        </div>
        <pre class="agent-prompt">
          <code>{prompt}</code>
        </pre>
      </div>
    </div>
  );
}
