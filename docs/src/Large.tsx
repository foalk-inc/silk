import { LoadChart } from "./Build.tsx";
import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, GroupedBarChart } from "./components/BarChart.tsx";
import { buildLarge } from "./build.data.ts";
import { large } from "./large.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/large -udone ./udone -wasm udone-solid.wasm -json dev.json
go run ./bench/build -udone ./udone -wasm udone-solid.wasm -modules 1000 -json build.json`;

const rawData = "https://github.com/foalk-inc/udone/blob/main/docs/src/large.data.ts";

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(2)} s`;
}

export default function Large() {
  const modules = Array.from(new Set(large.results.map((r) => r.modules)));
  const findStart = (tool: string, modCount: number, start: string) =>
    large.results.find((r) => r.tool === tool && r.modules === modCount && r.start === start);

  return (
    <>
      <p>
        Generated React apps: a tree of components, each with its own state, four children each,
        the same source for both tools. Real apps differ in shape; these show how each tool scales
        with the number of modules.
      </p>

      <h3>Dev server: start to the first page</h3>
      <p>
        A new server each time, then the page in a fresh browser context, until the whole tree has
        rendered. Vite pre-bundles packages into <code>node_modules/.vite</code>: <em>first</em>{" "}
        starts without it, as a new clone has none, <em>again</em> with it. udone keeps nothing per
        app.
      </p>
      <GroupedBarChart
        title="Dev server start to first page"
        cue="Shorter is better"
        series={[
          { label: "First start", tone: "other" },
          { label: "With cache (again)", tone: "udone" },
        ]}
        rows={modules.flatMap((modCount) => {
          const udoneFirst = findStart("udone", modCount, "first");
          const udoneAgain = findStart("udone", modCount, "again");
          const viteFirst = findStart("vite", modCount, "first");
          const viteAgain = findStart("vite", modCount, "again");
          return [
            {
              label: `udone (${modCount})`,
              highlight: true,
              values: [udoneFirst?.totalMs.median ?? 0, udoneAgain?.totalMs.median ?? 0],
              details: [
                seconds(udoneFirst?.totalMs.median ?? 0),
                seconds(udoneAgain?.totalMs.median ?? 0),
              ],
            },
            {
              label: `Vite (${modCount})`,
              values: [viteFirst?.totalMs.median ?? 0, viteAgain?.totalMs.median ?? 0],
              details: [
                seconds(viteFirst?.totalMs.median ?? 0),
                seconds(viteAgain?.totalMs.median ?? 0),
              ],
            },
          ];
        })}
      />
      <p>Medians of {large.results[0]?.runs} starts each.</p>

      <h3>Production build of {buildLarge.modules} components</h3>
      <div class="chart-grid">
        <BarChart
          title="Build time"
          cue="Shorter is better"
          items={buildLarge.builds.map((b) => ({
            label: b.tool === "vite" ? "Vite" : b.tool,
            value: b.medianMs,
            highlight: b.tool === "udone",
            detail: seconds(b.medianMs),
          }))}
        />
        <BarChart
          title="Files written"
          cue="Fewer is better"
          items={buildLarge.builds.map((b) => ({
            label: b.tool === "vite" ? "Vite" : b.tool,
            value: b.files,
            highlight: b.tool === "udone",
            detail: `${b.files} files`,
          }))}
        />
      </div>
      <p>
        At this size udone is slower to build and its output loads several times slower than Vite's:
        over a thousand modules, each its own request. A returning visit helps little, as each of
        those files is still checked with the server. This is udone's weakest result, and
        it is being worked on in <a href="https://github.com/foalk-inc/udone/issues/83">#83</a>.
      </p>
      <LoadChart report={buildLarge} />

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tools are <code>bench/large</code> and <code>bench/build</code>; the{" "}
        <a href={rawData}>raw numbers on GitHub</a> are their <code>-json</code> output at revision{" "}
        <code>{large.commit}</code>.
      </p>
    </>
  );
}
