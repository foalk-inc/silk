import { For } from "solid-js";
import CodeBlock from "../../components/CodeBlock";
import StatusNote from "../../components/StatusNote";

const urls = `cached:     /@silk/npm/solid-js@2.0.5/dist/solid.dev.js
not cached: https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.dev.js`;

const hot = `if (import.meta.hot) {
  import.meta.hot.data;        // kept across updates
  import.meta.hot.accept();    // apply updates in place
  import.meta.hot.dispose(fn); // clean up before the next version
  import.meta.hot.invalidate(); // fall back to a full reload
}`;

const messages = [
  { name: "update", body: "A TSX module changed and accepts updates: it is imported again in place." },
  { name: "css", body: "A style sheet changed: its link is swapped without a reload." },
  { name: "reload", body: "The change cannot be applied in place, or the import map changed: the page reloads." },
  { name: "error", body: "The module does not compile: the error shows over the page until it is fixed." },
] as const;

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
          Modules under <code>src</code> are compiled on request. An import without an extension,
          such as <code>./Counter</code>, loads <code>Counter.tsx</code>.
        </li>
        <li>Nothing is bundled. The browser loads each module as its own file.</li>
      </ul>

      <h2>Packages: cache or CDN</h2>
      <p>
        The local and CDN URLs share one layout, so <code>dev</code> only picks the prefix at
        startup. With <code>-cache</code> holding the locked packages, they are served locally;
        otherwise the browser loads them from the CDN. Either way, each file is checked against
        its hash.
      </p>
      <CodeBlock code={urls} label="Package URLs" />

      <h2>HMR</h2>
      <p>
        Changes are pushed over WebSocket. Solid's refresh transform from the official compiler
        keeps the state of components you did not edit. The component you edited runs again, so
        its own signals start from their initial values.
      </p>
      <dl class="def-list">
        <For each={messages}>
          {(message) => (
            <>
              <dt>
                <code>{message.name}</code>
              </dt>
              <dd>{message.body}</dd>
            </>
          )}
        </For>
      </dl>
      <p>
        Modules can use <code>import.meta.hot</code>, the part of the API that{" "}
        <code>solid-js/refresh</code> needs:
      </p>
      <CodeBlock code={hot} label="import.meta.hot" />

      <StatusNote>
        <p>Known limits of the prototype:</p>
        <ul>
          <li>
            Files are watched by polling every 100 ms, and only <code>.tsx</code> and{" "}
            <code>.css</code> under <code>src</code>.
          </li>
          <li>The client does not reconnect after the server stops.</li>
          <li>Several open tabs have not been checked.</li>
        </ul>
      </StatusNote>
    </>
  );
}
