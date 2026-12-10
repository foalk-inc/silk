import { createSignal } from "solid-js";

// tabindex lets keyboard users scroll a wide block; the group role lets the
// label name it. The button copies the block, and says for two seconds how
// that went.
export default function CodeBlock(props: { code: string; label: string }) {
  const [status, setStatus] = createSignal("Copy");
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(props.code);
      setStatus("Copied");
    } catch {
      setStatus("Copy failed");
    }
    setTimeout(() => setStatus("Copy"), 2000);
  };
  return (
    <div class="code-frame">
      <pre class="code-block" role="group" aria-label={props.label} tabindex="0">
        <code>{props.code}</code>
      </pre>
      <button type="button" class="copy-button" onClick={copy} aria-live="polite">
        {status()}
      </button>
    </div>
  );
}
