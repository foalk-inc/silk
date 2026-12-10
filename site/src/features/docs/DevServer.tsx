import CodeBlock from "../../components/CodeBlock";
import StatusNote from "../../components/StatusNote";

const urls = `cached:     /@udone/npm/solid-js@2.0.5/dist/solid.dev.js
not cached: https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.dev.js`;

const hot = `if (import.meta.hot) {
  import.meta.hot.data;        // kept across updates
  import.meta.hot.accept();    // apply updates in place
  import.meta.hot.dispose(fn); // clean up before the next version
  import.meta.hot.invalidate(); // fall back to a full reload
}`;

export default function DevServer() {
  return (
    <>
      <h2>Serving</h2>
      <ul>
        <li>
          <code>index.html</code> is served with the import map inserted at{" "}
          <code>&lt;!-- importmap --&gt;</code>, followed by the HMR client.
        </li>
        <li>
          <code>.tsx</code>, <code>.ts</code> and <code>.jsx</code> modules under <code>src</code>{" "}
          are compiled on request. An import without an extension, such as{" "}
          <code>./Counter</code>, loads <code>Counter.tsx</code>, <code>.ts</code> or{" "}
          <code>.jsx</code>; if more than one exists, the request fails. A plain{" "}
          <code>.js</code> and the other files under <code>src</code> are served as they are, so
          importing a <code>.js</code> file needs its extension.
        </li>
        <li>Nothing is bundled. The browser loads each module as its own file.</li>
      </ul>

      <h2>Packages: cache or CDN</h2>
      <p>
        With <code>-cache</code> holding the locked packages, they are served locally; otherwise
        the browser loads them from the CDN. Either way, each file is checked against its hash.
      </p>
      <CodeBlock code={urls} label="Package URLs" />

      <h2>HMR</h2>
      <p>
        Solid's refresh transform from the official compiler keeps the state of components you
        did not edit. The component you edited runs again, so its own signals start from their
        initial values. React and Preact have no refresh transform yet, so an edit to their
        components reloads the page.
      </p>
      <ul>
        <li>A changed module that accepts updates is imported again in place.</li>
        <li>A changed style sheet is swapped without a reload.</li>
        <li>
          When a change cannot be applied in place, or the import map changed, the page reloads.
        </li>
        <li>A module that does not compile shows its error over the page until it is fixed.</li>
      </ul>
      <p>
        Modules can use <code>import.meta.hot</code>, the part of the API that{" "}
        <code>solid-js/refresh</code> needs:
      </p>
      <CodeBlock code={hot} label="import.meta.hot" />

      <StatusNote>
        <p>Known limits of the prototype:</p>
        <ul>
          <li>
            Files are watched by polling every 100 ms, and only <code>.tsx</code>,{" "}
            <code>.ts</code>, <code>.jsx</code>, <code>.js</code> and <code>.css</code> under{" "}
            <code>src</code>. Only Solid components are swapped in place; an edit to other
            modules reloads the page.
          </li>
          <li>The page does not reconnect after the server stops.</li>
        </ul>
      </StatusNote>
    </>
  );
}
