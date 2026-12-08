// CodeBlock shows commands or file contents as written. label names the block
// for screen readers.
export default function CodeBlock(props: { code: string; label?: string }) {
  return (
    <pre class="code-block" aria-label={props.label} tabindex="0">
      <code>{props.code}</code>
    </pre>
  );
}
