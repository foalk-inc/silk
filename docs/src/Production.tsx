import CodeBlock from "./components/CodeBlock.tsx";

const layout = `src/main.tsx  ─┐
src/App.tsx    ├─ bundled ─▶  dist/src/main.js
src/Card.tsx  ─┘
react, react-dom  ─▶  the CDN, through the import map, one file at a time`;

export default function Production() {
  return (
    <>
      <p>
        Your code, bundled. Packages, as published. <code>udone build</code> turns your app into a
        few small files. React and every other package load straight from the CDN, as their
        authors published them.
      </p>
      <CodeBlock code={layout} label="What build writes" />

      <h2>What is bundled</h2>
      <ul>
        <li>
          Your app's modules: the <code>.tsx</code>, <code>.ts</code>, <code>.jsx</code>,{" "}
          <code>.js</code> and <code>.mjs</code> files that the module scripts of{" "}
          <code>index.html</code> reach through <code>import</code> and{" "}
          <code>import()</code>. They are compiled and minified, then bundled with esbuild into one
          file.
        </li>
        <li>
          That file is written where the page's script was:{" "}
          <code>&lt;script type="module" src="/src/main.tsx"&gt;</code> loads{" "}
          <code>src/main.js</code>. With several module scripts, the modules go into{" "}
          <code>@udone/app.js</code>, and each script's own file only imports it, so a module they
          share runs once.
        </li>
      </ul>

      <h2>What is left as it is</h2>
      <ul>
        <li>
          Packages. Their imports stay bare, and the import map points them at the published files
          on the CDN, each checked against its hash and declared with{" "}
          <code>modulepreload</code>. CommonJS packages load through the{" "}
          <a href="/plugins">commonjs plugin's</a> loader, as before.
        </li>
        <li>
          Every other file is copied: style sheets (those under <code>src</code>{" "}
          minified), images, fonts and JSON. A module that imports one, such as{" "}
          <code>import data from "./data.json" with {"{"} type: "json" {"}"}</code>, still imports
          that file.
        </li>
        <li>
          Plain <code>.js</code> files are also copied as they are, for a URL may name one, as{" "}
          <code>new Worker(new URL("./worker.js", import.meta.url))</code> does.
        </li>
        <li>
          <code>udone dev</code>. It serves every module as its own file and keeps HMR.
        </li>
      </ul>

      <h2>What stays the same for your code</h2>
      <p>
        The bundle behaves as the separate modules would: each keeps its own scope, they run in the
        same order, circular imports and live bindings work, and{" "}
        <code>import.meta.url</code> is still the URL of the module's own file, so{" "}
        <code>new URL("./logo.svg", import.meta.url)</code> finds the copied file. A module that
        only <code>import()</code> reaches runs when that <code>import()</code> does, but its code
        is in the same file: the bundle is not split yet.
      </p>
      <p>
        <code>import.meta.resolve("./x.js")</code> resolves against the bundle's URL, not the
        module's. There are no source maps yet.
      </p>

      <h2>Why</h2>
      <p>
        Browsers pay for every request and every module, however small. In headless Chrome, an
        app of 1000 components that loaded its modules one by one showed its first content after
        1.1 s, where Vite's bundle took 0.24 s, and over HTTP/1.1 it never loaded within 10 s.{" "}
        <a href="https://github.com/foalk-inc/udone/issues/83">Issue 83</a> has the measurements,
        and <a href="https://github.com/foalk-inc/udone/discussions/99">ADR 0009</a> the decision.
        Packages stay unbundled so that what the browser runs is what npm published, checked file
        by file.
      </p>
      <p>
        There is no option to turn this off. Ask in an issue if you need one.
      </p>
    </>
  );
}
