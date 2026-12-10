import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import { worktrees, type Single } from "./worktrees.data.ts";

const reproduce = `go build -o udone ./serve
go run ./bench/worktree -udone ./udone -wasm udone-solid.wasm -n 15 -json report.json`;

const names: Record<string, string> = {
  udone: "udone",
  "vite+npm": "Vite, npm",
  "vite+pnpm": "Vite, pnpm",
  "vite+bun": "Vite, Bun",
};

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(1)} s`;
}

function megabytes(bytes: number): string {
  return bytes < 5e4 ? "0 MB" : `${(bytes / 1e6).toFixed(bytes < 1e7 ? 1 : 0)} MB`;
}

function find(cache: string, tool: string): Single {
  const found = worktrees.single.find((s) => s.cache === cache && s.tool === tool);
  if (!found) throw new Error(`benchmark has no ${tool} with a ${cache} cache`);
  return found;
}

function times(slow: number, fast: number): string {
  return `${(slow / fast).toFixed(1)}×`;
}

export default function Worktrees() {
  const tools = worktrees.single.filter((s) => s.cache === "warm").map((s) => s.tool);
  return (
    <>
      <p>
        Reference numbers, not a precise measurement. What a new git worktree costs before its page shows: <code>git worktree add</code>, the
        install, the dev server, and the first content in a browser. The app is the same React
        counter, committed with its lockfile, in udone and in Vite 8 under npm, pnpm and Bun.
        Tables show the median of {worktrees.single[0]?.runs} runs; <em>cold</em> means the tool's
        cache is empty, <em>warm</em> that another worktree has filled it.
      </p>

      <h3>Time to the first page</h3>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Cold cache</th>
            <th scope="col">Warm cache</th>
            <th scope="col">Warm, against udone</th>
            <th scope="col">Spread of warm</th>
          </tr>
        </thead>
        <tbody>
          <For each={tools}>
            {(tool) => (
              <tr>
                <th scope="row">{names[tool]}</th>
                <td>{seconds(find("cold", tool).median.totalMs)}</td>
                <td>{seconds(find("warm", tool).median.totalMs)}</td>
                <td>
                  {tool === "udone"
                    ? "—"
                    : times(find("warm", tool).median.totalMs, find("warm", "udone").median.totalMs)}
                </td>
                <td>±{find("warm", tool).totalCV.toFixed(0)}%</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>

      <h3>Where the time goes, with a warm cache</h3>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Checkout</th>
            <th scope="col">Install</th>
            <th scope="col">Dev server</th>
            <th scope="col">First content</th>
          </tr>
        </thead>
        <tbody>
          <For each={tools}>
            {(tool) => {
              const m = find("warm", tool).median;
              return (
                <tr>
                  <th scope="row">{names[tool]}</th>
                  <td>{seconds(m.checkoutMs)}</td>
                  <td>{m.installMs === 0 ? "none" : seconds(m.installMs)}</td>
                  <td>{seconds(m.serverMs)}</td>
                  <td>{seconds(m.pageMs)}</td>
                </tr>
              );
            }}
          </For>
        </tbody>
      </table>

      <h3>What a worktree adds to the disk</h3>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Files</th>
            <th scope="col">Disk</th>
            <th scope="col">Shared cache</th>
            <th scope="col">{worktrees.atOnce[0]?.worktrees} at once</th>
          </tr>
        </thead>
        <tbody>
          <For each={worktrees.atOnce}>
            {(m) => (
              <tr>
                <th scope="row">{names[m.tool]}</th>
                <td>{find("warm", m.tool).median.files}</td>
                <td>{megabytes(find("warm", m.tool).median.bytes)}</td>
                <td>{megabytes(m.cacheBytes)}</td>
                <td>{seconds(m.totalMs)}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <p>
        A file that is a hard link into a cache counts as no disk, and a file with two names counts
        once. The last column makes that many worktrees together, {worktrees.atOnce[0]?.runs} times;
        git cannot add worktrees at the same time, so those adds go one by one for every tool.
      </p>

      <h3>What this is not</h3>
      <ul>
        <li>
          One machine ({worktrees.machine}) and one OS. Hard links, junctions and file systems
          behave differently elsewhere.
        </li>
        <li>
          The real npm registry and jsDelivr, so a cold cache depends on the network of the day.
          Totals vary from run to run by 20% to 60% (the spread column is the standard deviation
          over the mean), so read the ratios as roughly 2× to 4×, not as exact. An earlier pass of 7
          runs on the same machine had warm Vite with pnpm and Bun at 3.3 and 3.7 s against 1.7 s
          for udone.
        </li>
        <li>
          React with no Tailwind. A cold udone cache fills while the server runs, so its server
          step includes the downloads that an install does for the others.
        </li>
        <li>
          All Vite rows run the same <code>node</code> and <code>vite</code>; only the install
          differs. Production builds are not compared here.
        </li>
        <li>First content is the first element in the page's root, with no network emulation.</li>
      </ul>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/worktree</code> in the repository, and these numbers are its{" "}
        <code>-json</code> output from {worktrees.date}, taken at revision{" "}
        <code>{worktrees.commit}</code> with {worktrees.versions.join(", ")}.
      </p>
    </>
  );
}
