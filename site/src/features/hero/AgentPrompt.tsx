import { createSignal } from "solid-js";

const prompt = "Set up a new app with https://udone.dev";

// AgentPrompt is the instructions to paste into a coding agent, with a button
// that copies them.
export default function AgentPrompt() {
  const [label, setLabel] = createSignal("Copy");
  const copy = () =>
    navigator.clipboard.writeText(prompt).then(
      () => setLabel("Copied"),
      () => setLabel("Copy failed"),
    );
  return (
    <div class="agent">
      <h2 class="agent-title">Or let your agent do it</h2>
      <div class="agent-box">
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
