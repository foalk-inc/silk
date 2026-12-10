import { For } from "solid-js";
import CodeBlock from "../components/CodeBlock.tsx";
import StatusNote from "../components/StatusNote.tsx";
import { worktrees } from "../worktrees.data.ts";

const repo = "https://github.com/foalk-inc/udone";

const points = [
  {
    title: "No node_modules",
    body: "An app is its own files and nothing else. A new React app is 7 files and 21 KB. Every clone and every git worktree runs as it is, with no install step, so agents working side by side never wait for one.",
  },
  {
    title: "No install scripts, ever",
    body: "Package code never runs on your machine: there is no postinstall, and nothing is evaluated to resolve or build. The browser checks every file it loads against a hash taken from the npm package itself.",
  },
  {
    title: "One binary",
    body: "Resolving, locking, the dev server with HMR, compiling TSX and building for production are one Go program. The Solid compiler runs inside it as WASM. No Node.js, Deno or Bun.",
  },
  {
    title: "React, Preact and Solid",
    body: "Real React runs as npm publishes it, through a small loader. Preact runs React code with preact-compat. Solid 2.0 compiles with its official compiler. Your TSX, unchanged.",
  },
  {
    title: "Serve, don't bundle",
    body: "Saving a file is all a preview needs: modules are compiled as the browser asks for them, and packages load through an import map. That suits apps an AI writes and you look at right away.",
  },
  {
    title: "Static output",
    body: "build writes plain files for any host and any path: minified, with every module the page needs declared up front with modulepreload, and packages served from the CDN with their hashes.",
  },
] as const;

const demos = [
  { name: "Solid", path: "/demo/solid/", source: `${repo}/tree/main/examples/solid`, body: "Solid 2.0, compiled by the official compiler running as WASM inside udone." },
  { name: "React", path: "/demo/react/", source: `${repo}/tree/main/examples/react`, body: "React 19 as npm publishes it, run by the commonjs plugin's loader. Nothing converted." },
  { name: "Preact", path: "/demo/preact/", source: `${repo}/tree/main/examples/preact`, body: "Preact, with its ES modules loaded straight from the CDN." },
] as const;

const commands = `udone new my-app     # a React app, packages at their newest versions
cd my-app
udone dev            # http://127.0.0.1:5199/
udone build          # static files in dist/`;

const importMap = `<script type="importmap">
{
  "imports": {
    "solid-js": "https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.js"
  },
  "integrity": {
    "https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.js": "sha384-…"
  }
}
</script>`;

function warm(tool: string) {
  const found = worktrees.single.find((s) => s.cache === "warm" && s.tool === tool);
  if (!found) throw new Error(`benchmark has no warm ${tool}`);
  return found.median;
}

const others = [
  { tool: "vite+npm", name: "Vite with npm" },
  { tool: "vite+pnpm", name: "Vite with pnpm" },
  { tool: "vite+bun", name: "Vite with Bun" },
] as const;

export default function Home() {
  const own = warm("udone");
  return (
    <>
      <section class="hero">
        <p class="hero-eyebrow">A frontend toolchain built on what browsers already do.</p>
        <h1 class="hero-title">No Node.js. Just Web.</h1>
        <p class="hero-lead">
          udone develops and builds React, Preact and Solid apps with native ES modules and import
          maps. No node_modules, no install scripts, no bundler in the way: one binary, and the
          browser does the rest.
        </p>
        <div class="hero-actions">
          <a class="btn btn-primary" href="https://docs.udone.dev/">
            Get started
          </a>
          <a class="btn btn-secondary" href="#demos">
            See the demos
          </a>
        </div>
      </section>

      <section class="section" aria-labelledby="why">
        <h2 id="why">Why udone</h2>
        <ul class="card-grid">
          <For each={points}>
            {(point) => (
              <li class="card">
                <h3 class="card-title">{point.title}</h3>
                <p>{point.body}</p>
              </li>
            )}
          </For>
        </ul>
      </section>

      <section class="section" aria-labelledby="numbers">
        <h2 id="numbers">A new worktree, running</h2>
        <p>
          From <code>git worktree add</code> to the first content in a browser, with the package
          cache filled by another worktree. The same React counter, committed with its lockfile.
        </p>
        <table>
          <thead>
            <tr>
              <th scope="col">Tool</th>
              <th scope="col">Time</th>
              <th scope="col">Files added</th>
              <th scope="col">Disk added</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <th scope="row">udone</th>
              <td>{(own.totalMs / 1000).toFixed(1)} s</td>
              <td>{own.files}</td>
              <td>{own.bytes < 5e4 ? "0 MB" : `${(own.bytes / 1e6).toFixed(1)} MB`}</td>
            </tr>
            <For each={others}>
              {(other) => {
                const m = warm(other.tool);
                return (
                  <tr>
                    <th scope="row">{other.name}</th>
                    <td>{(m.totalMs / 1000).toFixed(1)} s</td>
                    <td>{m.files}</td>
                    <td>{(m.bytes / 1e6).toFixed(m.bytes < 1e7 ? 1 : 0)} MB</td>
                  </tr>
                );
              }}
            </For>
          </tbody>
        </table>
        <p>
          Reference numbers from one Windows machine over the real npm registry; the totals vary
          by 20% or more from run to run. How it was measured, the cold-cache and ten-at-once
          results, and how to run it:{" "}
          <a href="https://docs.udone.dev/benchmarks">Benchmarks</a>.
        </p>
      </section>

      <section class="section" aria-labelledby="demos">
        <h2 id="demos">Demos</h2>
        <p>Each demo is built by udone from the example in the repository, and loads its packages from the CDN.</p>
        <ul class="card-grid">
          <For each={demos}>
            {(demo) => (
              <li class="card">
                <h3 class="card-title">{demo.name}</h3>
                <p>{demo.body}</p>
                <p class="card-links">
                  <a href={demo.path}>Open the demo</a> · <a href={demo.source}>Source</a>
                </p>
              </li>
            )}
          </For>
        </ul>
      </section>

      <section class="section" aria-labelledby="use">
        <h2 id="use">Four commands</h2>
        <CodeBlock code={commands} label="Shell commands" />
        <StatusNote>
          The <code>udone</code> binary and its installer come with the first release. Until then
          the same commands run from a checkout of the repository, as the{" "}
          <a href="https://docs.udone.dev/">docs</a> show.
        </StatusNote>
      </section>

      <section class="section" aria-labelledby="how">
        <h2 id="how">The browser is the runtime</h2>
        <p>
          Your modules are compiled as the browser asks for them. Packages are the plain files of
          the npm package, loaded through an import map that udone writes into{" "}
          <code>index.html</code>, each with the hash the browser checks it against.
        </p>
        <CodeBlock code={importMap} label="Import map that udone writes into index.html" />
      </section>
    </>
  );
}
