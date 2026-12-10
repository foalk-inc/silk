import type { JSX } from "@solidjs/web";

export default function StatusNote(props: { children: JSX.Element }) {
  return (
    <aside class="status-note" aria-label="Status">
      <strong class="status-note-label">Experimental</strong>
      <div>{props.children}</div>
    </aside>
  );
}
