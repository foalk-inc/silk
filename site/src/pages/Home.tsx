import { For } from "solid-js";
import Bowl from "../components/Bowl.tsx";
import InstallTabs from "../components/InstallTabs.tsx";
import Terminal from "../components/Terminal.tsx";
import type { Line } from "../components/Terminal.tsx";
import DemoFrame from "../components/DemoFrame.tsx";
import Icon from "../components/Icon.tsx";
import type { IconName } from "../components/Icon.tsx";

const repo = "https://github.com/foalk-inc/udone";
const docs = "https://docs.udone.dev";

const session: readonly Line[] = [
  { kind: "cmd", text: "udone new my-app" },
  { kind: "out", text: "wrote the react app in my-app" },
  { kind: "ok", text: "added react@^19.3.1" },
  { kind: "ok", text: "added react-dom@^19.3.1" },
  { kind: "out", text: "wrote package.json, js.lock, js.importmap.json" },
  { kind: "cmd", text: "cd my-app && udone dev" },
  { kind: "out", text: "ready  http://127.0.0.1:5199/" },
  { kind: "dim", text: "no node_modules · no install scripts · nothing bundled" },
];

const frameworks = [
  { name: "React", note: "as npm publishes it", class: "fw-react" },
  { name: "Preact", note: "with preact-compat", class: "fw-preact" },
  { name: "Solid", note: "official compiler", class: "fw-solid" },
] as const;

const features: readonly { icon: IconName; title: string; body: string }[] = [
  {
    icon: "bolt",
    title: "Instant start",
    body: "No install step and nothing to pre-bundle. dev serves your files over native ESM the moment it starts, compiling each module as the browser asks for it.",
  },
  {
    icon: "folder",
    title: "No node_modules",
    body: "An app is its own files: a new React app is 7 files and 21 KB. Every clone and every git worktree runs as it is, so agents working side by side never wait.",
  },
  {
    icon: "layers",
    title: "Edits that keep state",
    body: "Saving applies the change in place. In Solid, components you did not touch keep their state; CSS swaps without a reload; errors show in the page.",
  },
  {
    icon: "globe",
    title: "Static, optimized output",
    body: "build writes plain files for any host and path: minified, every module declared up front with modulepreload, packages served from the CDN with their hashes.",
  },
];

const steps = [
  {
    ja: "打つ",
    en: "Knead",
    title: "Write TSX, nothing else",
    body: "udone new writes the app and declares what it imports. package.json and js.lock are the whole setup.",
  },
  {
    ja: "茹でる",
    en: "Boil",
    title: "Compiled while you wait for nothing",
    body: "The dev server compiles each module when the browser asks for it, with Solid's own compiler or esbuild, inside one binary.",
  },
  {
    ja: "盛る",
    en: "Serve",
    title: "Straight into the bowl",
    body: "Packages go to the browser as the npm package holds them, through an import map with a hash for every file. Nothing is bundled.",
  },
] as const;

const safety: readonly { icon: IconName; title: string; body: string }[] = [
  {
    icon: "shield",
    title: "No install scripts, ever",
    body: "There is no postinstall, and no package code is evaluated on your machine to resolve, install or build.",
  },
  {
    icon: "box",
    title: "Every file checked",
    body: "Packages are verified against npm's sha512 integrity, and the browser checks each file against a sha384 hash before it runs it.",
  },
  {
    icon: "globe",
    title: "No telemetry",
    body: "udone talks to the npm registry and the CDN, and to nothing else. The dev server answers only to your own machine.",
  },
];

export default function Home() {
  return (
    <>
      <section class="hero">
        <div class="hero-copy">
          <p class="eyebrow">
            <span class="pill">Preview</span> The frontend toolchain with nothing in the bowl but noodles
          </p>
          <h1 class="hero-title">
            No Node.js.
            <br />
            <span class="accent-text">Just Web.</span>
          </h1>
          <p class="hero-lead">
            udone builds React, Preact and Solid apps with native ES modules and import maps. No
            node_modules, no install scripts, no bundler in your way. One binary, and the browser
            does the rest.
          </p>
          <div class="hero-actions">
            <a class="btn btn-primary" href={docs}>
              Get started
            </a>
            <a class="btn btn-ghost" href={repo}>
              View on GitHub
            </a>
          </div>
          <InstallTabs />
        </div>
        <Bowl />
      </section>

      <section class="frameworks" aria-label="Frameworks">
        <p>Works with the TSX you already write</p>
        <ul>
          <For each={frameworks}>
            {(fw) => (
              <li class={fw.class}>
                <strong>{fw.name}</strong>
                <span>{fw.note}</span>
              </li>
            )}
          </For>
        </ul>
      </section>

      <section class="section" aria-labelledby="dx-title">
        <p class="kicker">Developer experience</p>
        <h2 id="dx-title" class="section-title">Frontend development, as simple as a bowl of udon</h2>
        <ul class="features features-4">
          <For each={features}>
            {(feature) => (
              <li class="feature">
                <Icon name={feature.icon} />
                <h3>{feature.title}</h3>
                <p>{feature.body}</p>
              </li>
            )}
          </For>
        </ul>
      </section>

      <section class="section" id="demo" aria-labelledby="demo-title">
        <p class="kicker">Live</p>
        <h2 id="demo-title" class="section-title">One app, three frameworks</h2>
        <p class="section-lead">
          The same task app, built by udone with React, Solid and Preact. Each one below is the
          real thing, loaded from this site and the CDN as you watch. Add a task.
        </p>
        <DemoFrame />
      </section>

      <section class="section" aria-labelledby="how-title">
        <p class="kicker">How it works</p>
        <h2 id="how-title" class="section-title">Knead, boil, serve</h2>
        <ol class="steps">
          <For each={steps}>
            {(step) => (
              <li class="step">
                <p class="step-ja" lang="ja">
                  {step.ja}
                </p>
                <p class="step-en">{step.en}</p>
                <h3>{step.title}</h3>
                <p>{step.body}</p>
              </li>
            )}
          </For>
        </ol>
        <div class="split">
          <Terminal title="~/projects" lines={session} />
          <pre class="code" aria-label="The import map udone writes into index.html">
            <code>
              <span class="t-punct">&lt;</span>
              <span class="t-tag">script</span> <span class="t-attr">type</span>
              <span class="t-punct">=</span>
              <span class="t-str">"importmap"</span>
              <span class="t-punct">&gt;</span>
              {"\n{\n  "}
              <span class="t-key">"imports"</span>
              {": {\n    "}
              <span class="t-key">"react"</span>
              {": "}
              <span class="t-str">"/@udone/cjs/react.js"</span>
              {",\n    "}
              <span class="t-key">"solid-js"</span>
              {": "}
              <span class="t-str">"https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.js"</span>
              {"\n  },\n  "}
              <span class="t-key">"integrity"</span>
              {": {\n    "}
              <span class="t-str">"https://cdn.jsdelivr.net/…/solid.js"</span>
              {": "}
              <span class="t-str">"sha384-…"</span>
              {"\n  }\n}\n"}
              <span class="t-punct">&lt;/</span>
              <span class="t-tag">script</span>
              <span class="t-punct">&gt;</span>
            </code>
          </pre>
        </div>
      </section>

      <section class="section" aria-labelledby="safe-title">
        <p class="kicker">Safe by default</p>
        <h2 id="safe-title" class="section-title">Nothing runs that you did not write</h2>
        <p class="section-lead">
          npm packages can run code the moment you install them. With udone they never get the
          chance: package code only ever runs in the browser, after the browser has checked it.
        </p>
        <ul class="features features-3">
          <For each={safety}>
            {(item) => (
              <li class="feature">
                <Icon name={item.icon} />
                <h3>{item.title}</h3>
                <p>{item.body}</p>
              </li>
            )}
          </For>
        </ul>
      </section>

      <section class="section oss" aria-labelledby="oss-title">
        <div>
          <p class="kicker">Free & open source</p>
          <h2 id="oss-title" class="section-title">MIT licensed, built in the open</h2>
          <p class="section-lead">
            Every design decision is written down as an ADR in GitHub Discussions, with what we
            measured and what is still open. Come and argue with them.
          </p>
        </div>
        <div class="oss-links">
          <a class="btn btn-ghost" href={repo}>
            GitHub
          </a>
          <a class="btn btn-ghost" href={`${repo}/discussions`}>
            Discussions
          </a>
          <a class="btn btn-ghost" href={`${docs}/decisions`}>
            Design decisions
          </a>
        </div>
      </section>

      <section class="cta" aria-labelledby="cta-title">
        <h2 id="cta-title">Start building with udone</h2>
        <p>Hot, simple, and nothing in the bowl you did not ask for.</p>
        <div class="hero-actions">
          <a class="btn btn-primary" href={docs}>
            Get started
          </a>
        </div>
      </section>
    </>
  );
}
