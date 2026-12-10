import { For, Show } from "solid-js";

export interface BarItem {
  readonly label: string;
  readonly value: number;
  readonly highlight?: boolean;
  readonly detail?: string;
}

export interface SeriesMeta {
  readonly label: string;
  readonly tone?: "udone" | "other" | "alt";
}

export interface GroupedRow {
  readonly label: string;
  readonly highlight?: boolean;
  readonly values: readonly [number, number];
  readonly details?: readonly [string, string];
}

export interface SegmentMeta {
  readonly label: string;
  readonly colorVar: string;
}

export interface StackedRow {
  readonly label: string;
  readonly highlight?: boolean;
  readonly values: readonly number[];
  readonly detail?: string;
}

export interface BadgeItem {
  readonly label: string;
  readonly value: string;
  readonly highlight?: boolean;
}

function pct(value: number, max: number): string {
  if (value <= 0 || max <= 0) return "0%";
  return `${Math.min((value / max) * 100, 100).toFixed(2)}%`;
}

export function BarChart(props: {
  readonly title: string;
  readonly cue: string;
  readonly items: readonly BarItem[];
}) {
  const max = () => Math.max(...props.items.map((i) => i.value), 0);

  return (
    <section class="chart-card" aria-label={props.title}>
      <header class="chart-head">
        <h4 class="chart-title">{props.title}</h4>
        <span class="chart-cue">{props.cue}</span>
      </header>
      <div class="chart-rows">
        <For each={props.items}>
          {(item) => {
            const label = item.detail ? `${item.label}: ${item.detail}` : item.label;
            return (
              <div
                class={["chart-row", { "is-udone": Boolean(item.highlight) }]}
                title={label}
                aria-label={label}
              >
                <span class="chart-label">{item.label}</span>
                <div class="chart-track">
                  <div
                    class={["chart-bar", { "is-zero": item.value <= 0 }]}
                    style={{ width: pct(item.value, max()) }}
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

export function GroupedBarChart(props: {
  readonly title: string;
  readonly cue: string;
  readonly series: readonly [SeriesMeta, SeriesMeta];
  readonly rows: readonly GroupedRow[];
}) {
  const max = () =>
    Math.max(...props.rows.flatMap((r) => [r.values[0], r.values[1]]), 0);

  const toneClass = (tone?: "udone" | "other" | "alt") =>
    tone === "udone" ? "tone-udone" : tone === "alt" ? "tone-alt" : "tone-other";

  return (
    <section class="chart-card" aria-label={props.title}>
      <header class="chart-head">
        <h4 class="chart-title">{props.title}</h4>
        <span class="chart-cue">{props.cue}</span>
      </header>
      <div class="chart-legend" aria-hidden="true">
        <For each={props.series}>
          {(s) => (
            <span class="chart-legend-item">
              <span class={`chart-swatch ${toneClass(s.tone)}`} />
              {s.label}
            </span>
          )}
        </For>
      </div>
      <div class="chart-rows">
        <For each={props.rows}>
          {(row) => {
            const summary = row.details
              ? `${row.label} — ${props.series[0].label}: ${row.details[0]}, ${props.series[1].label}: ${row.details[1]}`
              : row.label;
            return (
              <div
                class={["chart-row", "chart-row-grouped", { "is-udone": Boolean(row.highlight) }]}
                title={summary}
                aria-label={summary}
              >
                <span class="chart-label">{row.label}</span>
                <div class="chart-bars-pair">
                  <div class="chart-track chart-track-thin">
                    <div
                      class={["chart-bar", toneClass(props.series[0].tone), { "is-zero": row.values[0] <= 0 }]}
                      style={{ width: pct(row.values[0], max()) }}
                    />
                  </div>
                  <div class="chart-track chart-track-thin">
                    <div
                      class={["chart-bar", toneClass(props.series[1].tone), { "is-zero": row.values[1] <= 0 }]}
                      style={{ width: pct(row.values[1], max()) }}
                    />
                  </div>
                </div>
              </div>
            );
          }}
        </For>
      </div>
    </section>
  );
}

export function StackedBarChart(props: {
  readonly title: string;
  readonly cue: string;
  readonly segments: readonly SegmentMeta[];
  readonly rows: readonly StackedRow[];
}) {
  const max = () =>
    Math.max(
      ...props.rows.map((r) => r.values.reduce((sum, v) => sum + v, 0)),
      0,
    );

  return (
    <section class="chart-card" aria-label={props.title}>
      <header class="chart-head">
        <h4 class="chart-title">{props.title}</h4>
        <span class="chart-cue">{props.cue}</span>
      </header>
      <div class="chart-legend" aria-hidden="true">
        <For each={props.segments}>
          {(seg) => (
            <span class="chart-legend-item">
              <span class="chart-swatch" style={{ background: `var(${seg.colorVar})` }} />
              {seg.label}
            </span>
          )}
        </For>
      </div>
      <div class="chart-rows">
        <For each={props.rows}>
          {(row) => {
            const label = row.detail ? `${row.label}: ${row.detail}` : row.label;
            return (
              <div
                class={["chart-row", { "is-udone": Boolean(row.highlight) }]}
                title={label}
                aria-label={label}
              >
                <span class="chart-label">{row.label}</span>
                <div class="chart-track chart-track-stacked">
                  <For each={row.values}>
                    {(val, idx) => (
                      <Show when={val > 0}>
                        <div
                          class="chart-seg"
                          style={{
                            width: pct(val, max()),
                            background: `var(${props.segments[idx()]?.colorVar ?? "--chart-other"})`,
                          }}
                        />
                      </Show>
                    )}
                  </For>
                </div>
              </div>
            );
          }}
        </For>
      </div>
    </section>
  );
}

export function ChartBadges(props: {
  readonly title?: string;
  readonly items: readonly BadgeItem[];
}) {
  return (
    <div class="chart-badges" aria-label={props.title}>
      <For each={props.items}>
        {(item) => (
          <div class={["chart-badge", { "is-udone": Boolean(item.highlight) }]}>
            <span class="chart-badge-label">{item.label}</span>
            <span class="chart-badge-value">{item.value}</span>
          </div>
        )}
      </For>
    </div>
  );
}
