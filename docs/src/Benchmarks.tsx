import { For, Show } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import Build from "./Build.tsx";
import Footprint from "./Footprint.tsx";
import Hmr from "./Hmr.tsx";
import Large from "./Large.tsx";
import Worktrees from "./Worktrees.tsx";
import { worktrees } from "./worktrees.data.ts";
import { results, type Metric, type Report } from "./benchmarks.data.ts";

const reproduce = `udone build -cdn https://127.0.0.1:8443/npm/ -out dist site
go run ./bench/pageload -dist dist -tree <cache>/trees/<lock id> -json report.json`;

function metric(report: Report, name: string): Metric {
  const found = report.metrics.find((m) => m.name === name);
  if (!found) throw new Error(`benchmark ${report.protocol} ${report.rttMs} ms has no ${name}`);
  return found;
}

function percent(n: number): string {
  return `${n > 0 ? "+" : n < 0 ? "−" : ""}${Math.abs(n).toFixed(0)}%`;
}

function network(report: Report): string {
  if (report.rttMs === 0 && report.mbps === 0) return "No emulation (loopback)";
  const bandwidth = report.mbps === 0 ? "unlimited" : `${report.mbps} Mbit/s`;
  const network = `${report.protocol === "h2" ? "HTTP/2" : "HTTP/1.1"}, ${report.rttMs} ms round trip, ${bandwidth}`;
  return report.repeat ? `${network}, returning visit` : network;
}

export default function Benchmarks() {
  return (
    <>
      <p>
        Measured by the <a href="https://github.com/foalk-inc/udone/blob/main/.github/workflows/bench.yml">Bench workflow</a>{" "}
        on a GitHub Actions runner ({worktrees.machine}); each section names the revision it
        measured. A shared runner is not a quiet machine: read the numbers as reference
        values, and the spreads shown as how much to trust them.
      </p>

      <h2>A new git worktree</h2>
      <Worktrees />

      <h2>What installing brings, against Vite</h2>
      <Footprint />

      <h2>A production build, against Vite</h2>
      <Build />

      <h2>Edits in the dev server, against Vite</h2>
      <Hmr />

      <h2>Large apps, against Vite</h2>
      <Large />

      <h2>What modulepreload does</h2>
      <p>
        Time until the page shows its first content, and until its largest paint, for the same
        build of this site with and without the <code>modulepreload</code> links that{" "}
        <code>build</code> writes. Lower is better. Each row is the median of {results[0]?.runs}{" "}
        loads, each in a fresh browser context with caches off; the interval is the 95% range of
        the change, so a change whose interval includes 0 is not a result. The returning visit
        loads the page again after a first load, with the cache on: the site's own files are
        checked with the server, and the packages, whose URLs name their versions, are kept.
      </p>

      <For each={results}>
        {(report) => (
          <section>
            <h3>{network(report)}</h3>
            <table>
              <thead>
                <tr>
                  <th scope="col">Measure</th>
                  <th scope="col">Without</th>
                  <th scope="col">With</th>
                  <th scope="col">Change</th>
                </tr>
              </thead>
              <tbody>
                <For each={report.rttMs === 0 ? ["ready", "lcp"] : ["ready", "lcp", "roundTrips"]}>
                  {(name) => {
                    const m = metric(report, name);
                    return (
                      <tr>
                        <th scope="row">{label[name]}</th>
                        <td>{m.plain.median.toFixed(0)} {m.unit}</td>
                        <td>{m.preload.median.toFixed(0)} {m.unit}</td>
                        <td>
                          {percent(m.change)} ({percent(m.low)} to {percent(m.high)})
                        </td>
                      </tr>
                    );
                  }}
                </For>
              </tbody>
            </table>
            <Show when={Object.values(report.stalled).some((n) => n > 0)}>
              <p>
                Loads that hung for over 10 s and are not in the medians: without{" "}
                {report.stalled.plain ?? 0}, with {report.stalled.preload ?? 0}, of {report.runs}.
                They happen only while Chrome emulates the network, with many requests at once:
                150 loads with the same delay made by the server instead, and 150 with none, had no
                hang. They are few against the 40 loads, so counting them as slow would move
                a median by about one step between neighbouring runs.
              </p>
            </Show>
          </section>
        )}
      </For>

      <h3>What this is not</h3>
      <ul>
        <li>
          A lab, not your users: headless {results[0]?.browser} on a Linux runner, packages
          served from the same machine, network speed and delay emulated by the browser.
        </li>
        <li>
          The cache is empty on every load but the returning visit's, which has the cache of
          exactly one earlier load of the same build.
        </li>
        <li>One app, this site. Another with a deeper or shallower import graph moves the numbers.</li>
      </ul>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/pageload</code> in the repository, and the numbers above are its{" "}
        <code>-json</code> output, taken at revision <code>{results[0]?.commit}</code>.
      </p>
    </>
  );
}

const label: Record<string, string> = {
  ready: "First content",
  lcp: "Largest paint",
  roundTrips: "Round trips in a row",
};
