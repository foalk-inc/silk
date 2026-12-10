import CodeBlock from "../../components/CodeBlock.tsx";
import StatusNote from "../../components/StatusNote.tsx";

const build = `git clone https://github.com/foalk-inc/udone.git
cd udone
rustup toolchain install 1.95 --target wasm32-wasip1
cargo +1.95 build --release --target wasm32-wasip1`;

const run = `go run ./serve -wasm target/wasm32-wasip1/release/udone-solid.wasm dev`;

const app = `examples/solid/
├── index.html          <!-- importmap --> marks where the import map goes
├── package.json        dependencies
├── js.lock             locked versions
├── js.importmap.json   where each import points, and a hash per file
└── src/
    ├── main.tsx        entry point
    ├── Counter.tsx
    ├── Label.tsx
    └── style.css`;

const ownApp = `go run ./serve -wasm target/wasm32-wasip1/release/udone-solid.wasm -app ../my-app -cache ../udone-cache tidy
go run ./serve -wasm target/wasm32-wasip1/release/udone-solid.wasm -app ../my-app -cache ../udone-cache dev`;

export default function GettingStarted() {
  return (
    <>
      <StatusNote>
        There is no <code>udone</code> command yet. You run the prototype from a checkout of the
        repository.
      </StatusNote>

      <h2>Requirements</h2>
      <p>To run the prototype you build it from source, which needs:</p>
      <ul>
        <li>Go 1.26.1 or later</li>
        <li>
          Rust 1.95 or later with the <code>wasm32-wasip1</code> target, to build the compiler
          and resolver as WASM
        </li>
      </ul>
      <p>
        Apps you build need neither: no Node.js, no Deno, no Bun, and no{" "}
        <code>node_modules</code>.
      </p>

      <h2>Build the WASM</h2>
      <CodeBlock code={build} label="Shell commands" />
      <p>
        On Windows without the MSVC Build Tools, you can build with MinGW <code>gcc</code> and
        the GNU toolchain (<code>1.95-x86_64-pc-windows-gnu</code>).
      </p>

      <h2>Run the sample app</h2>
      <CodeBlock code={run} label="Shell command" />
      <p>
        Open <code>http://127.0.0.1:5199/</code>. Edits under <code>examples/solid/src</code>{" "}
        apply as you save. With no cache, the browser loads Solid from jsDelivr and checks each
        file against its hash.
      </p>

      <h2>React and Preact</h2>
      <p>
        The framework is the one <code>package.json</code> declares: <code>solid-js</code>,{" "}
        <code>react</code> or <code>preact</code>. Solid TSX goes through the Solid compiler;
        React and Preact TSX through esbuild's automatic JSX transform. Try them with{" "}
        <code>-app examples/react</code> or <code>-app examples/preact</code>.
      </p>
      <p>
        React is published as CommonJS only, so udone converts it to ES modules on your machine
        and serves those itself, not from the CDN. For React and Preact an edit reloads the
        page: there is no Fast Refresh yet.
      </p>

      <h2>What an app looks like</h2>
      <CodeBlock code={app} label="Directory layout" />
      <p>
        The entry point is the module <code>index.html</code> loads, here{" "}
        <code>src/main.tsx</code>; it may be <code>.ts</code>, <code>.jsx</code> or <code>.js</code>
        too. In <code>index.html</code>, refer to your
        files from the app root, as in <code>/src/main.tsx</code>; <code>build</code> makes these
        URLs relative.
      </p>

      <h2>Start your own app</h2>
      <p>
        Make a directory with <code>index.html</code>, <code>src/main.tsx</code> and a{" "}
        <code>package.json</code> holding <code>{"{}"}</code>. Then let <code>tidy</code> declare
        what <code>src</code> imports and write <code>js.lock</code> and{" "}
        <code>js.importmap.json</code>, and start <code>dev</code> on it:
      </p>
      <CodeBlock code={ownApp} label="Shell commands" />

      <h2>Types in your editor</h2>
      <p>
        With <code>-cache</code>, udone keeps a <code>.udone</code> directory in the app, with
        links to the packages and their types in the cache, and writes the app's{" "}
        <code>tsconfig.json</code>, which points bare imports at them. An editor that ships
        TypeScript, such as VS Code, then finds every type with no <code>node_modules</code>.
      </p>
      <p>
        You never edit <code>tsconfig.json</code>: put TypeScript options in{" "}
        <code>package.json</code>, under <code>"udone": {"{"} "compilerOptions": ... {"}"}</code>,
        and udone writes them into it. <code>tsconfig.json</code> need not be committed; after a
        clone, running udone writes it again.
      </p>
    </>
  );
}
