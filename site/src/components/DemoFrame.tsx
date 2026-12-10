import { createSignal, For } from "solid-js";

const repo = "https://github.com/foalk-inc/udone/tree/main/demos";

const demos = [
  { id: "react", name: "React", note: "React 19, run as npm publishes it" },
  { id: "solid", name: "Solid", note: "Solid 2.0, compiled inside udone" },
  { id: "preact", name: "Preact", note: "Preact, straight from the CDN" },
] as const;

// DemoFrame shows the same app built three ways, live, in a browser frame.
export default function DemoFrame() {
  const [current, setCurrent] = createSignal<(typeof demos)[number]>(demos[0]);
  return (
    <div class="demo">
      <div class="demo-tabs" role="tablist" aria-label="Framework">
        <For each={demos}>
          {(demo) => (
            <button
              type="button"
              role="tab"
              class={`demo-tab demo-tab-${demo.id}`}
              aria-selected={current() === demo}
              onClick={() => setCurrent(demo)}
            >
              {demo.name}
            </button>
          )}
        </For>
      </div>
      <figure class="browser">
        <div class="window-bar">
          <span aria-hidden="true" />
          <span aria-hidden="true" />
          <span aria-hidden="true" />
          <p class="address">udone.dev/demo/{current().id}/</p>
        </div>
        <iframe src={`/demo/${current().id}/`} title={`The task app in ${current().name}`} loading="lazy" />
      </figure>
      <p class="demo-caption">
        {current().note}. <a href={`/demo/${current().id}/`}>Open it</a> ·{" "}
        <a href={`${repo}/${current().id}`}>Source</a>
      </p>
    </div>
  );
}
