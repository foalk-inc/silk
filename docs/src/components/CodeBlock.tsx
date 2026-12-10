// tabindex lets keyboard users scroll a wide block; the group role lets the
// label name it.
export default function CodeBlock(props: { code: string; label: string }) {
  return (
    <pre class="code-block" role="group" aria-label={props.label} tabindex="0">
      <code>{props.code}</code>
    </pre>
  );
}
