import { For } from "solid-js";
import Icon from "./Icon.tsx";
import type { IconName } from "./Icon.tsx";

export type Feature = { icon: IconName; title: string; body: string };

// FeatureGrid lays out feature cards, columns many to a row on wide screens.
export default function FeatureGrid(props: { items: readonly Feature[]; columns: 3 | 4 }) {
  return (
    <ul class={`features features-${props.columns}`}>
      <For each={props.items}>
        {(feature) => (
          <li class="feature">
            <Icon name={feature.icon} />
            <h3>{feature.title}</h3>
            <p>{feature.body}</p>
          </li>
        )}
      </For>
    </ul>
  );
}
