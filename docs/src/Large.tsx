import { For } from "solid-js";
import { LoadTable } from "./Build.tsx";
import CodeBlock from "./components/CodeBlock.tsx";
import { buildLarge } from "./build.data.ts";
import { large } from "./large.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/large -udone ./udone -wasm udone-solid.wasm -json dev.json
go run ./bench/build -udone ./udone -wasm udone-solid.wasm -modules 1000 -json build.json`;

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(2)} s`;
}

export default function Large() {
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
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Components</th>
            <th scope="col">Start</th>
            <th scope="col">Server</th>
            <th scope="col">Page</th>
            <th scope="col">Total</th>
          </tr>
        </thead>
        <tbody>
          <For each={large.results}>
            {(r) => (
              <tr>
                <th scope="row">{r.tool === "vite" ? "Vite" : r.tool}</th>
                <td>{r.modules}</td>
                <td>{r.start}</td>
                <td>{seconds(r.serverMs.median)}</td>
                <td>{seconds(r.pageMs.median)}</td>
                <td>{seconds(r.totalMs.median)}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <p>
        Medians of {large.results[0]?.runs} starts each. At 100 components udone shows the page
        first. At 1000 Vite does, in a little over half udone's time: udone's server takes longer
        to start, and its page longer to render.
      </p>

      <h3>Production build of {buildLarge.modules} components</h3>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Build time</th>
            <th scope="col">Files written</th>
          </tr>
        </thead>
        <tbody>
          <For each={buildLarge.builds}>
            {(b) => (
              <tr>
                <th scope="row">{b.tool === "vite" ? "Vite" : b.tool}</th>
                <td>{seconds(b.medianMs)}</td>
                <td>{b.files}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <p>
        At this size udone takes over five times as long as Vite to build. Its output shows its
        first content later than Vite's on every network: about a fifth later over HTTP/2, over two
        thirds later over HTTP/1.1, and about half later on a returning visit. The load is tracked
        in{" "}
        <a href="https://github.com/foalk-inc/udone/issues/83">#83</a>.
      </p>
      <LoadTable report={buildLarge} />

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tools are <code>bench/large</code> and <code>bench/build</code>; these are their{" "}
        <code>-json</code> output at revision <code>{large.commit}</code>.
      </p>
    </>
  );
}
