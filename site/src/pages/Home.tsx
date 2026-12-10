import { For } from "solid-js";
import CodeBlock from "../components/CodeBlock.tsx";
import StatusNote from "../components/StatusNote.tsx";

const goals = [
  "A single binary, with nothing else to install",
  "No Node.js, and no other JavaScript runtime",
  "No node_modules",
  "Serve what the browser understands as it is, wherever possible",
  "Versions change only when you update them explicitly",
] as const;

const steps = [
  {
    title: "Compile with the official compiler",
    body: "TSX is compiled by the official Solid 2.0 compiler, which udone runs itself. No Babel, no JavaScript runtime.",
  },
  {
    title: "Resolve once, lock it",
    body: "Dependencies are declared in package.json and locked in js.lock. dev and build never change a version; only install, update and tidy do.",
  },
  {
    title: "Let the browser load packages",
    body: "Nothing is bundled. A generated import map points each package at its files, from the local cache when it has them and otherwise straight from a CDN.",
  },
  {
    title: "Verify every file",
    body: "Packages are checked against their sha512 integrity when fetched, and the browser checks each file against a sha384 hash in the import map.",
  },
  {
    title: "Edit without losing state",
    body: "Components you did not edit keep their state, CSS swaps without a reload, and compile errors show in the page.",
  },
  {
    title: "Ship static files",
    body: "build writes the app as static files that work on any host and under any path, loading packages from the CDN.",
  },
] as const;

const importMap = `<script type="importmap">
{
  "imports": {
    "solid-js": "https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.dev.js"
  },
  "integrity": {
    "https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.dev.js": "sha384-…"
  }
}
</script>`;

export default function Home() {
  return (
    <>
      <section class="hero">
        <p class="hero-eyebrow">A browser-native frontend toolchain.</p>
        <h1 class="hero-title">No Node.js. Just Web.</h1>
        <p class="hero-lead">
          udone develops frontend apps without Node.js or node_modules, using what browsers
          already provide: native ES modules and import maps. Solid 2.0 is the first target.
        </p>
        <div class="hero-actions">
          <a class="btn btn-primary" href="#/docs/getting-started">
            Get started
          </a>
          <a class="btn btn-secondary" href="https://github.com/foalk-inc/udone">
            View on GitHub
          </a>
        </div>
      </section>

      <section class="section">
        <StatusNote>
          There is no <code>udone</code> command to install yet. The repository holds a working
          prototype that you build and run from source.
        </StatusNote>
      </section>

      <section class="section" aria-labelledby="goals">
        <h2 id="goals">Goals</h2>
        <ul class="goal-list">
          <For each={goals}>{(goal) => <li class="goal-item">{goal}</li>}</For>
        </ul>
      </section>

      <section class="section" aria-labelledby="how">
        <h2 id="how">How it works</h2>
        <ol class="card-grid">
          <For each={steps}>
            {(step) => (
              <li class="card">
                <h3 class="card-title">{step.title}</h3>
                <p>{step.body}</p>
              </li>
            )}
          </For>
        </ol>
      </section>

      <section class="section" aria-labelledby="map">
        <h2 id="map">The browser is the runtime</h2>
        <p>
          Your own modules are compiled on request by the dev server. Packages are loaded as the
          plain files of the npm package, from the local cache or from the CDN, through an import
          map that udone inserts into <code>index.html</code>.
        </p>
        <CodeBlock code={importMap} label="Import map that udone inserts into index.html" />
      </section>
    </>
  );
}
