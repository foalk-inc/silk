import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import { footprint } from "./footprint.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/footprint -udone ./udone -wasm udone-solid.wasm -json report.json`;

const names: Record<string, string> = {
  udone: "udone",
  "vite+npm": "Vite, npm",
};

function megabytes(bytes: number): string {
  return `${(bytes / 1e6).toFixed(bytes < 1e7 ? 1 : 0)} MB`;
}

export default function Footprint() {
  return (
    <>
      <p>
        What each tool puts on the machine for the same React counter: the tool itself, and the
        app's packages once installed. For udone the tool is its binary and the Solid compiler
        next to it; the packages go to its cache, shared by every app, and run only in the
        browser. For Vite the tool is the <code>node</code> binary, and the packages are what npm
        installs into the app's <code>node_modules</code>, Vite among them.
      </p>
      <table>
        <thead>
          <tr>
            <th scope="col">Tool</th>
            <th scope="col">The tool</th>
            <th scope="col">Packages</th>
            <th scope="col">Files installed</th>
            <th scope="col">Size installed</th>
            <th scope="col">In the app</th>
            <th scope="col">Install scripts</th>
          </tr>
        </thead>
        <tbody>
          <For each={footprint.tools}>
            {(t) => (
              <tr>
                <th scope="row">{names[t.name] ?? t.name}</th>
                <td>{megabytes(t.toolBytes)}</td>
                <td>{t.packages}</td>
                <td>{t.installFiles}</td>
                <td>{megabytes(t.installBytes)}</td>
                <td>{t.inApp ? "yes" : "no"}</td>
                <td>{t.installScripts.length === 0 ? "none" : t.installScripts.join(", ")}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <p>
        Packages are counted from the lockfile, <code>js.lock</code> or{" "}
        <code>package-lock.json</code>, and files and bytes from the folder the install wrote:
        udone's package tree in its cache, or <code>node_modules</code>. npm runs with{" "}
        <code>--ignore-scripts</code>, as in the other benchmarks, so an install script is named
        when the lockfile marks one, not run, and whether or not this platform installs the package:
        fsevents is for macOS. The tool column leaves out what Vite's row also needs from Node,
        such as npm itself.
      </p>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/footprint</code>; these are its <code>-json</code> output at
        revision <code>{footprint.commit}</code>, with {footprint.versions.join(", ")}.
      </p>
    </>
  );
}
