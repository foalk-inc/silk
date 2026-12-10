import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import { hmr } from "./hmr.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/hmr -udone ./udone -wasm udone-solid.wasm -json report.json`;

export default function Hmr() {
  return (
    <>
      <p>
        Both dev servers run the same React counter, each with its page open. Every run edits the
        component (a new word in its heading) and then the stylesheet (a new color), and times from
        the file write until the page shows the change. The counter is clicked to 1 first; if it
        still shows 1 after the edit, the page kept its state.
      </p>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">Edit</th>
            <th scope="col">Time to show</th>
            <th scope="col">Middle half</th>
            <th scope="col">State kept</th>
          </tr>
        </thead>
        <tbody>
          <For each={hmr.results}>
            {(r) => (
              <tr>
                <th scope="row">{r.tool === "vite" ? "Vite" : r.tool}</th>
                <td>{r.edit === "css" ? "Stylesheet" : "Component"}</td>
                <td>{r.ms.median.toFixed(0)} ms</td>
                <td>
                  {r.ms.p25.toFixed(0)}–{r.ms.p75.toFixed(0)} ms
                </td>
                <td>
                  {r.kept} of {r.runs}
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <p>
        Vite is faster here, and keeps React's state with Fast Refresh. udone reloads the page on
        a React edit, and notices edits by checking the files every 100 ms, which alone adds about
        50 ms. Both are being fixed:{" "}
        <a href="https://github.com/foalk-inc/udone/issues/76">#76</a> and{" "}
        <a href="https://github.com/foalk-inc/udone/issues/77">#77</a>. Solid edits in udone keep
        their state already; this benchmark does not measure them yet.
      </p>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/hmr</code>; these are its <code>-json</code> output at revision{" "}
        <code>{hmr.commit}</code>, with {hmr.versions.join(", ")}.
      </p>
    </>
  );
}
