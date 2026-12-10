import CodeBlock from "./components/CodeBlock.tsx";

const config = `{
  "dependencies": { "react": "^19.3.1", "react-dom": "^19.3.1" },
  "udone": { "plugins": ["commonjs"] }
}`;

export default function Plugins() {
  return (
    <>
      <p>
        udone serves packages as they are published. A plugin is a departure from that, built into
        udone and turned on by name in the <code>"udone"</code> field of{" "}
        <code>package.json</code>. udone runs no third-party plugin code. A name udone does not know
        is an error.
      </p>
      <CodeBlock code={config} label="package.json" />

      <h2>commonjs</h2>
      <p>
        Runs CommonJS packages, React among them, in the browser as they are published.{" "}
        <code>tidy</code> and <code>update</code>{" "}
        record each CommonJS file with its hash, and where each <code>require</code>{" "}
        in it leads. In the page, a small loader fetches those files from the CDN or the cache with
        that integrity and runs them, giving each its <code>module</code>, <code>exports</code> and
        {" "}
        <code>require</code>. Each import of such a package points at a few lines of ES module that
        udone writes, which export what the CommonJS module exports.
      </p>
      <p>
        The loader runs the files with{" "}
        <code>new Function</code>, so a Content Security Policy must allow <code>unsafe-eval</code>
        {" "}
        for now.
      </p>

      <h2>preact-compat</h2>
      <p>
        Resolves <code>react</code> and <code>react-dom</code> to{" "}
        <code>preact/compat</code>, so code and libraries written for React run on Preact, with no
        CommonJS at all. <code>preact</code>{" "}
        must be declared, and TSX compiles for Preact. Features preact/compat lacks, such as{" "}
        <code>useOptimistic</code>, are missing; use React with the <code>commonjs</code>{" "}
        plugin when you need them. A library that also uses a CommonJS package needs{" "}
        <code>commonjs</code> beside it.
      </p>
    </>
  );
}
