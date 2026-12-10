import { For, Show } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import { build, type BuildReport, type Metric, type PageLoad } from "./build.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/build -udone ./udone -wasm udone-solid.wasm -json report.json`;

function metric(report: PageLoad, name: string): Metric {
  const found = report.metrics.find((m) => m.name === name);
  if (!found) throw new Error(`build benchmark ${report.protocol} ${report.rttMs} ms has no ${name}`);
  return found;
}

function percent(n: number): string {
  return `${n > 0 ? "+" : n < 0 ? "−" : ""}${Math.abs(n).toFixed(0)}%`;
}

function network(report: PageLoad): string {
  if (report.rttMs === 0 && report.mbps === 0) return "No emulation";
  const network = `${report.protocol === "h2" ? "HTTP/2" : "HTTP/1.1"}, ${report.rttMs} ms`;
  return report.repeat ? `${network}, returning visit` : network;
}

function value(m: Metric, side: "a" | "b"): string {
  const n = m[side].median;
  return m.unit === "" ? n.toFixed(0) : `${n.toFixed(0)} ${m.unit}`;
}

export default function Build() {
  return (
    <>
      <p>
        The same React counter built for production by udone and by Vite, then loaded in headless
        Chrome. udone's output loads its packages from a CDN; here they come from the same local
        server as the pages, so neither side has a CDN the other lacks. Every file is served
        gzipped, as hosts and CDNs do. The server reads and compresses every file before the first
        load, so neither adds to a load's time. Over HTTP/2 it allows 128 requests at once on a
        connection, as CloudFront and nginx do.
      </p>

      <h3>The build</h3>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Build time</th>
            <th scope="col">Spread</th>
            <th scope="col">Files written</th>
            <th scope="col">Bytes written</th>
          </tr>
        </thead>
        <tbody>
          <For each={build.builds}>
            {(b) => (
              <tr>
                <th scope="row">{b.tool === "vite" ? "Vite" : b.tool}</th>
                <td>{(b.medianMs / 1000).toFixed(2)} s</td>
                <td>±{b.cv.toFixed(0)}%</td>
                <td>{b.files}</td>
                <td>{(b.bytes / 1000).toFixed(0)} kB</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <p>
        Medians of {build.builds[0]?.runs} builds after one not counted. udone writes only the app's
        own files; React and React DOM stay on the CDN, so they are not in its bytes.
      </p>

      <h3>Loading what each wrote</h3>
      <p>
        Vite's output is a few files. udone's is the app's code and the packages as published, with{" "}
        <code>modulepreload</code> links, in more requests. For this app Vite's loads faster:
        React ships as CommonJS, which udone loads through a wrapper and unminified. On a returning
        visit both load almost everything from the browser's cache, and Vite's is still faster.
      </p>
      <LoadTable report={build} />

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/build</code>; these are its <code>-json</code> output at revision{" "}
        <code>{build.commit}</code>, with {build.versions.join(", ")}.
      </p>
    </>
  );
}

/** The page loads of one run of bench/build: Vite against udone, per network. */
export function LoadTable(props: { readonly report: BuildReport }) {
  return (
    <>
      <table>
        <thead>
          <tr>
            <th scope="col">Network</th>
            <th scope="col">Vite</th>
            <th scope="col">udone</th>
            <th scope="col">udone against Vite</th>
            <th scope="col">Requests</th>
            <th scope="col">Transferred</th>
          </tr>
        </thead>
        <tbody>
          <For each={props.report.pageLoads}>
            {(report) => {
              if (report.metrics.length === 0) {
                return (
                  <tr>
                    <th scope="row">{network(report)}</th>
                    <td colspan="5">
                      Every load of {Object.keys(report.stalled).join(" and ")} hung for over 10 s,
                      so there is nothing to compare
                    </td>
                  </tr>
                );
              }
              const ready = metric(report, "ready");
              const requests = metric(report, "requests");
              const bytes = metric(report, "transferred");
              return (
                <tr>
                  <th scope="row">{network(report)}</th>
                  <td>{value(ready, "a")}</td>
                  <td>{value(ready, "b")}</td>
                  <td>{percent(ready.change)}</td>
                  <td>
                    {value(requests, "a")} / {value(requests, "b")}
                  </td>
                  <td>
                    {value(bytes, "a")} / {value(bytes, "b")}
                  </td>
                </tr>
              );
            }}
          </For>
        </tbody>
      </table>
      <p>
        First content: the median of {props.report.pageLoads[0]?.runs} loads each, in fresh browser
        contexts with caches off, the two tools alternating.
        <Show when={props.report.pageLoads.some((p) => p.repeat)}>
          {" "}The returning visit loads the page again in a context that has loaded it once, with
          the cache on and the headers of a static host and a CDN. Files whose names carry their
          hash, Vite's and udone's, are kept for a year, and so are udone's packages, whose URLs
          name their versions. The rest, such as the page, is checked with the server.
        </Show>
        <Show when={props.report.pageLoads.some((p) => Object.values(p.stalled).some((n) => n > 0))}>
          {" "}Some loads hung for over 10 s and are left out of the medians.
        </Show>
      </p>
      <p>
        To emulate a network, Chrome has to watch every request, and that adds time to each. An
        output that makes more requests, as udone's does, pays it more often.
      </p>
    </>
  );
}
