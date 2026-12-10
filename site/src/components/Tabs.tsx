import { For } from "solid-js";
import type { JSX } from "@solidjs/web";

type TabsProps<T> = {
  label: string;
  items: readonly T[];
  current: T;
  name: (item: T) => string;
  onSelect: (item: T) => void;
  // dark sits on a lacquer surface, light on the page.
  tone: "light" | "dark";
  children?: JSX.Element;
};

// Tabs is a row of pill tabs. Anything passed as children follows them, at
// the end of the row.
export default function Tabs<T>(props: TabsProps<T>) {
  return (
    <div class={`tabs tabs-${props.tone}`} role="tablist" aria-label={props.label}>
      <For each={props.items}>
        {(item) => (
          <button
            type="button"
            role="tab"
            class="tab"
            aria-selected={props.current === item ? "true" : "false"}
            onClick={() => props.onSelect(item)}
          >
            {props.name(item)}
          </button>
        )}
      </For>
      {props.children}
    </div>
  );
}
