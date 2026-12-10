import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import StatusNote from "./components/StatusNote.tsx";

const usage = `go run ./serve -wasm <udone-solid.wasm> [flags] dev|install|update|tidy|build|new DIR`;

const commands = [
  {
    name: "new DIR",
    body: "Writes an app from the template -template names into DIR, which must be missing or empty, then runs tidy on it: the packages its files import are declared at their newest versions, locked and recorded. Needs -cache.",
  },
  {
    name: "dev",
    body: "Starts the dev server. Needs js.lock and never rewrites it; fails when js.lock is missing or disagrees with package.json. Keeps js.importmap.json covering what the app imports.",
  },
  {
    name: "install",
    body: "Adds what is missing to js.lock and removes what package.json no longer declares. Locked versions are kept. Fetches and verifies the packages, then writes js.lock and js.importmap.json.",
  },
  {
    name: "update",
    body: "Resolves every dependency again, ignoring js.lock. The only command that raises versions you already have.",
  },
  {
    name: "tidy",
    body: "Makes dependencies in package.json match what src imports, then installs. A package js.lock already holds keeps its version; a new one gets the newest version old enough. devDependencies are left alone.",
  },
  {
    name: "build",
    body: "Writes the app as static files for any host and base path. TSX, TS and JSX under src are compiled to .js (two files that would build to the same .js are an error) and the other files are copied, except package.json, js.lock, js.importmap.json, dist and dotfiles. An -out inside the app, such as the default, is emptied first; one outside it is written over. The output is for production: no dev checks and no hot module code, with the compiled TSX and the CSS under src minified. index.html declares the modules the page always loads with modulepreload, so the browser need not find them one import at a time: the app's own, and the packages' with their hashes. A module only an import() reaches is left out. Packages load from the CDN through the recorded import map, using their production files; they are served as published, so not minified. Reads js.lock and js.importmap.json and fails if they are out of date; never rewrites them.",
  },
] as const;

const flags = [
  { name: "-wasm", value: "path", body: "The compiled udone-solid.wasm. Required." },
  { name: "-app", value: "dir", body: "The app directory. Default: examples/solid." },
  {
    name: "-cache",
    value: "dir",
    body: "A cache directory, global and outside the app. Optional for dev and build, required for install, update and tidy. When it holds the locked packages, dev serves them locally.",
  },
  {
    name: "-cdn",
    value: "url",
    body: "Where the browser loads packages that are not cached, and every package after build. Default: https://cdn.jsdelivr.net/npm/.",
  },
  { name: "-addr", value: "host:port", body: "Where dev listens. Default: 127.0.0.1:5199." },
  { name: "-out", value: "dir", body: "Where build writes. Default: <app>/dist." },
  { name: "-template", value: "name", body: "The app new writes: react, preact or solid. Default: react." },
  {
    name: "-min-age",
    value: "duration",
    body: "Skip versions published more recently than this when choosing versions. Default: 24h. 0 turns it off.",
  },
] as const;

export default function Commands() {
  return (
    <>
      <StatusNote>
        Commands run through <code>go run ./serve</code> from a checkout until a{" "}
        <code>udone</code> binary exists. Flags go before the command.
      </StatusNote>
      <CodeBlock code={usage} label="Usage" />

      <h2>Commands</h2>
      <dl class="def-list">
        <For each={commands}>
          {(command) => (
            <>
              <dt>
                <code>{command.name}</code>
              </dt>
              <dd>{command.body}</dd>
            </>
          )}
        </For>
      </dl>

      <h2>Flags</h2>
      <dl class="def-list">
        <For each={flags}>
          {(flag) => (
            <>
              <dt>
                <code>
                  {flag.name} {flag.value}
                </code>
              </dt>
              <dd>{flag.body}</dd>
            </>
          )}
        </For>
      </dl>

      <h2>Not implemented yet</h2>
      <ul>
        <li>
          <code>add &lt;package&gt;</code>, and <code>update</code> for a single package
        </li>
        <li>
          Hashed file names and source maps in the output of <code>build</code>
        </li>
        <li>A single udone binary</li>
      </ul>
    </>
  );
}
