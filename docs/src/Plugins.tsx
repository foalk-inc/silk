import CodeBlock from "./components/CodeBlock.tsx";

const config = `{
  "dependencies": { "react": "^19.3.1", "react-dom": "^19.3.1" },
  "udone": { "plugins": ["commonjs"] }
}`;

const tailwindConfig = `{
  "devDependencies": { "tailwindcss": "^4" },
  "udone": { "plugins": ["tailwind"] }
}`;

const tailwindStyles = `@import "tailwindcss";`;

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
      <p data-since="0.4.0">
        <code>tidy</code>{" "}
        names every plugin your app needs and does not have, with the import or file that needs it,
        and prints the <code>"udone"</code> field that turns them all on.
      </p>

      <h2>commonjs</h2>
      <p>
        Runs CommonJS packages, React among them, in the browser as they are published.{" "}
        <code>tidy</code>{" "}
        records each CommonJS file with its hash, and where each <code>require</code>{" "}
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
      <p data-since="0.4.0">
        <code>build</code>{" "}
        needs no loader: it writes each CommonJS file as an ES module that runs the file's code, with
        the same <code>module</code>, <code>exports</code>, <code>require</code> and{" "}
        <code>process</code>, when something first requires it, and that imports the files it can
        require. Files that only pass on another file's exports once <code>NODE_ENV</code>{" "}
        is production, such as <code>react/index.js</code>, are left out. A file that does not start
        with <code>"use strict"</code> still runs through <code>new Function</code>, since a module
        is always strict, so only such a file needs <code>unsafe-eval</code> in a built page.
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

      <h2 data-since="0.4.0">react-refresh</h2>
      <p data-since="0.4.0">
        Keeps React state across edits in <code>dev</code>, as React Fast Refresh does. The
        development build of each module registers its components with the runtime of the{" "}
        <code>react-refresh</code> package, which <code>tidy</code> adds to{" "}
        <code>package.json</code>{" "}
        and the page loads through the import map like any other package. Nothing runs on your
        machine, and <code>build</code> leaves it out. <code>react</code>{" "}
        must be declared, and the runtime is CommonJS, so <code>commonjs</code> is needed too.
      </p>
      <p data-since="0.4.0">
        udone finds components without Babel, so it knows less than Babel would. A component is a
        top-level function, or a <code>const</code> set to a function, <code>memo</code> or{" "}
        <code>forwardRef</code>, whose name starts with a capital letter. A module is updated in
        place only if all it exports are components; an edit to any other module reloads the page.
        When the hooks a module calls change, its components mount again and lose their state,
        rather than keep state that no longer fits. Every hook call in the module counts, so a hook
        added to one component resets the others of that module too.
      </p>

      <h2 data-since="0.4.0">tailwind</h2>
      <p data-since="0.4.0">
        Compiles the style sheets under <code>src</code> that import Tailwind CSS, in{" "}
        <code>dev</code> and in <code>build</code>.
      </p>
      <div data-since="0.4.0">
        <CodeBlock code={tailwindConfig} label="package.json" />
        <CodeBlock code={tailwindStyles} label="src/app.css" />
      </div>
      <p data-since="0.4.0">
        udone runs Tailwind's standalone executable of the version in <code>js.lock</code>. The first{" "}
        <code>dev</code> or <code>build</code>{" "}
        downloads it from Tailwind's GitHub release into udone's cache, about 100 MB, once for all
        your apps. <code>js.importmap.json</code>{" "}
        records the hash of the executable for each system, and one that does not match is not run.
      </p>
      <p data-since="0.4.0">
        A style sheet can import another package's CSS, such as <code>tw-animate-css</code>, once it
        is in <code>package.json</code>. Tailwind is given only the CSS of your packages, so{" "}
        <code>@plugin</code> cannot load a package's JavaScript; the plugins built into Tailwind's
        executable (<code>@tailwindcss/forms</code>, <code>typography</code> and{" "}
        <code>aspect-ratio</code>) work. A <code>@plugin</code> or <code>@config</code>{" "}
        file of your own app runs as Tailwind would run it. Tailwind 3 is not supported.
      </p>

      <h2 data-since="0.4.0">ts-resolve</h2>
      <p data-since="0.4.0">
        A browser loads exactly the file an import names. With this plugin your app's own imports
        may be written as TypeScript resolves them with{" "}
        <code>moduleResolution: "bundler"</code>: without the extension (<code>./App</code>), naming
        a folder for its index file (<code>./components</code>), or through an alias such as{" "}
        <code>@/lib/utils</code>. Declare aliases in <code>package.json</code>, under{" "}
        <code>"udone": {"{"} "compilerOptions": {"{"} "paths": ... {"}"} {"}"}</code>
        ; udone reads no <code>tsconfig.json</code>. <code>dev</code> and <code>build</code>{" "}
        rewrite each one to the file it means. Packages are served as published.
      </p>

      <h2 data-since="0.4.0">css-import</h2>
      <p data-since="0.4.0">
        Lets a module <code>import "./index.css"</code>, as bundlers do: the import adds the style
        sheet to the page. CSS modules and style sheets inside packages are not supported; link
        those from <code>index.html</code>, or <code>@import</code> them from your CSS with the{" "}
        <code>tailwind</code> plugin.
      </p>

      <h2 data-since="0.4.0">vite-env</h2>
      <p data-since="0.4.0">
        Gives your modules <code>import.meta.env</code>{" "}
        as Vite defines it; a browser has none. <code>dev</code> and <code>build</code>{" "}
        write in the values of the variables whose names start with <code>VITE_</code>, from{" "}
        <code>.env</code>, <code>.env.local</code>, <code>.env.[mode]</code> and{" "}
        <code>.env.[mode].local</code>, a later file winning, and from the environment, which wins
        over them all. The mode is <code>development</code> in <code>dev</code> and{" "}
        <code>production</code> in <code>build</code>, and <code>MODE</code>, <code>DEV</code>,{" "}
        <code>PROD</code>, <code>SSR</code> and <code>BASE_URL</code>{" "}
        are there too. Only your app's modules are rewritten; packages are served as published.
      </p>
      <p data-since="0.4.0">
        The values end up in code that anyone can read, so put no secret in a <code>VITE_</code>
        {" "}
        variable. <code>build</code>{" "}
        warns of a name your app reads that has no value. <code>${"{NAME}"}</code>{" "}
        is not expanded in <code>.env</code> files.
      </p>
      <p data-since="0.4.0">
        Without the plugin, a module that reads <code>import.meta.env</code>{" "}
        is an error. The web's own ways need no plugin: settings that never change can be the
        exports of a module of your own, such as <code>src/config.ts</code>, and settings that
        change with where the app runs can be fetched when it starts, from a file such as{" "}
        <code>/config.json</code>, which lets one build serve them all.
      </p>
    </>
  );
}
