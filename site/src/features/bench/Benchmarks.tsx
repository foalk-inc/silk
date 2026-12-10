import { For } from "solid-js";
import { bench, type Row } from "./bench.data.ts";

const page = "https://docs.udone.dev/benchmarks";
const workflow = "https://github.com/foalk-inc/udone/blob/main/.github/workflows/bench.yml";

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(2)} s`;
}

function disk(bytes: number): string {
  return bytes < 1e6
    ? `${Math.round(bytes / 1000)} kB`
    : `${(bytes / 1e6).toFixed(bytes < 1e7 ? 1 : 0)} MB`;
}

function pct(value: number, max: number): string {
  if (value <= 0 || max <= 0) return "0%";
  return `${Math.min((value / max) * 100, 100).toFixed(2)}%`;
}

function MetricCard(props: {
  readonly title: string;
  readonly cue: string;
  readonly value: (row: Row) => number;
  readonly format: (row: Row) => string;
}) {
  const max = () => Math.max(...bench.rows.map(props.value), 0);

  return (
    <section class="bench-card" aria-label={props.title}>
      <header class="bench-head">
        <h3 class="bench-title">{props.title}</h3>
        <span class="bench-cue">{props.cue}</span>
      </header>
      <div class="bench-rows">
        <For each={bench.rows}>
          {(row) => {
            const label = `${row.tool}: ${props.format(row)}`;
            const val = props.value(row);
            return (
              <div
                class={["bench-row", { "is-udone": row.tool === "udone" }]}
                title={label}
                aria-label={label}
              >
                <span class="bench-label">{row.tool}</span>
                <div class="bench-track">
                  <div
                    class={["bench-bar", { "is-zero": val <= 0 }]}
                    style={{ width: pct(val, max()) }}
                  />
                </div>
              </div>
            );
          }}
        </For>
      </div>
    </section>
  );
}

export default function Benchmarks() {
  return (
    <>
      <div class="bench-charts">
        <MetricCard
          title="First page (warm cache)"
          cue="Shorter is better"
          value={(r) => r.warmMs}
          format={(r) => seconds(r.warmMs)}
        />
        <MetricCard
          title="Disk per worktree"
          cue="Smaller is better"
          value={(r) => r.bytes}
          format={(r) => disk(r.bytes)}
        />
        <MetricCard
          title={`${bench.worktrees} worktrees at once`}
          cue="Shorter is better"
          value={(r) => r.atOnceMs}
          format={(r) => seconds(r.atOnceMs)}
        />
      </div>
      <p class="bench-note">
        Medians on a GitHub Actions runner ({bench.machine}), {bench.date}.{" "}
        <a href={page}>All benchmark graphs, including browser playgrounds</a> ·{" "}
        <a href={workflow}>Raw numbers and workflow on GitHub</a>
      </p>
    </>
  );
}
