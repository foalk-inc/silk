import { createSignal } from "solid-js";

// CopyButton copies text, and says for two seconds how that went. It sits on
// an ink surface.
export default function CopyButton(props: { text: string }) {
  const [label, setLabel] = createSignal("Copy");
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(props.text);
      setLabel("Copied");
    } catch {
      setLabel("Copy failed");
    }
    setTimeout(() => setLabel("Copy"), 2000);
  };
  return (
    <button type="button" class="copy-button" onClick={copy} aria-live="polite">
      {label()}
    </button>
  );
}
