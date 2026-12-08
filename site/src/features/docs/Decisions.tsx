import { For } from "solid-js";

const discussions = "https://github.com/foalk-inc/udone/discussions";

const records = [
  {
    number: 1,
    title: "Solid 2.0 and the official compiler as WASM",
    body: "The official Solid 2.0 compiler, written in Rust, is built for wasm32-wasip1 and runs inside udone. esbuild strips types. The aim is that users need only the udone binary, and Rust only for developing udone.",
  },
  {
    number: 2,
    title: "package.json and js.lock",
    body: "Dependencies are declared in package.json, resolved with deno_npm and locked in js.lock. The cache only makes things faster. dev and build never rewrite js.lock.",
  },
  {
    number: 3,
    title: "Unbundled delivery through an import map",
    body: "Nothing is bundled. Packages come from the local cache when it has them and otherwise from a CDN, and the browser verifies every file with the import map's integrity entries.",
  },
  {
    number: 4,
    title: "HMR over WebSocket",
    body: "Edits apply without a reload, and components you did not edit keep their state. CSS swaps in place, and syntax errors show in the page until fixed.",
  },
  {
    number: 5,
    title: "Scope of the first release",
    body: "Develop a small Solid 2.0 app with the dev server, from a single binary on a machine without Node.js. Type checking, Tailwind, CommonJS and SSR are out of scope.",
  },
] as const;

export default function Decisions() {
  return (
    <>
      <p>
        Specifications are recorded as ADRs in{" "}
        <a href={discussions}>GitHub Discussions</a>, one topic each. All are currently
        proposed, and each lists its prototype results and open questions.
      </p>
      <ol class="adr-list">
        <For each={records}>
          {(record) => (
            <li class="card">
              <h2 class="card-title">
                <a href={`${discussions}/${record.number}`}>
                  ADR {String(record.number).padStart(4, "0")}: {record.title}
                </a>
              </h2>
              <p>{record.body}</p>
            </li>
          )}
        </For>
      </ol>
    </>
  );
}
