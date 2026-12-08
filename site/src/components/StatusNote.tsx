import type { JSX } from "solid-js";

// StatusNote calls out what is not done yet, so no page overstates silk.
export default function StatusNote(props: { children: JSX.Element }) {
  return (
    <aside class="status-note" aria-label="Status">
      <strong class="status-note-label">Experimental</strong>
      <div>{props.children}</div>
    </aside>
  );
}
