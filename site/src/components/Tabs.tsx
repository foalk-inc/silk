import { For } from "solid-js";

type TabsProps<T> = {
  label: string;
  items: readonly T[];
  current: T;
  name: (item: T) => string;
  onSelect: (item: T) => void;
  // dark sits on an ink surface, light on the page.
  tone: "light" | "dark";
};

// Tabs is a row of pill tabs.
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
    </div>
  );
}
