import { For } from "solid-js";
import { bench } from "./bench.data.ts";

const page = "https://docs.udone.dev/benchmarks";

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(2)} s`;
}

function disk(bytes: number): string {
  return bytes < 1e6 ? `${Math.round(bytes / 1000)} kB` : `${(bytes / 1e6).toFixed(bytes < 1e7 ? 1 : 0)} MB`;
}

export default function Benchmarks() {
  return (
    <>
      <div class="bench-scroll">
        <table class="bench-table">
          <thead>
            <tr>
              <th scope="col">Tool</th>
              <th scope="col">First page, warm cache</th>
              <th scope="col">First page, cold cache</th>
              <th scope="col">Disk per worktree</th>
              <th scope="col">{bench.worktrees} worktrees at once</th>
            </tr>
          </thead>
          <tbody>
            <For each={bench.rows}>
              {(row) => (
                <tr>
                  <th scope="row">{row.tool}</th>
                  <td>{seconds(row.warmMs)}</td>
                  <td>{seconds(row.coldMs)}</td>
                  <td>{disk(row.bytes)}</td>
                  <td>{seconds(row.atOnceMs)}</td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </div>
      <p class="bench-note">
        Medians on a GitHub Actions runner ({bench.machine}), {bench.date}. A cold udone cache
        fetches packages while the server starts, so its first page is the slowest. A build's{" "}
        <code>modulepreload</code> links take its page load from {seconds(bench.preload.plainMs)} to{" "}
        {seconds(bench.preload.preloadMs)} at a {bench.preload.rttMs} ms round trip.{" "}
        A production build of the same app takes {seconds(bench.build.udoneMs)} against Vite's{" "}
        {seconds(bench.build.viteMs)}, but Vite's bundle loads faster: {seconds(bench.build.viteLoadMs)}{" "}
        against {seconds(bench.build.udoneLoadMs)} at a {bench.build.rttMs} ms round trip, and{" "}
        {seconds(bench.build.viteRepeatMs)} against {seconds(bench.build.udoneRepeatMs)} on a
        returning visit.{" "}
        udone and its compiler take {disk(bench.footprint.udoneToolBytes)}, and the app's packages{" "}
        {disk(bench.footprint.udoneInstallBytes)} in a cache shared by every app; Vite needs Node
        ({disk(bench.footprint.viteToolBytes)}) and, with npm, {disk(bench.footprint.viteInstallBytes)}{" "}
        of <code>node_modules</code> in the app.{" "}
        <a href={page}>Every number, and how it is measured</a>
      </p>
    </>
  );
}
