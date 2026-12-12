// udone's CommonJS loader, which `config` precedes: the package prefix, the
// integrity of each CommonJS file, the NODE_ENV the packages see, and where each require in it leads.

// Packages read NODE_ENV to turn on their development checks. They get it as
// an argument, so the page needs no global process.
const process = { env: { NODE_ENV: config.nodeEnv } };

const loading = new Map(); // file → promise of its source, or of its namespace
const sources = new Map(); // CommonJS file → source
const namespaces = new Map(); // ES module file → namespace
const modules = new Map(); // CommonJS file → module, once it runs

function fetchFile(file) {
  if (!loading.has(file)) {
    const url = config.prefix + file;
    loading.set(
      file,
      file in config.requires
        ? fetch(url, { integrity: config.integrity[file] }).then(async (response) => {
            if (!response.ok) throw new Error(`${url}: ${response.status}`);
            sources.set(file, await response.text());
          })
        : file.endsWith(".json")
          ? fetch(url, { integrity: config.integrity[file] }).then(async (response) => {
              if (!response.ok) throw new Error(`${url}: ${response.status}`);
              namespaces.set(file, await response.json());
            })
          : import(url).then((namespace) => namespaces.set(file, namespace)),
    );
  }
  return loading.get(file);
}

// Every file file can require, itself included: require is synchronous, so all
// of them must be here before it runs.
function reachable(file) {
  const seen = new Set([file]);
  const stack = [file];
  while (stack.length > 0) {
    for (const target of Object.values(config.requires[stack.pop()] ?? {})) {
      if (!seen.has(target)) {
        seen.add(target);
        stack.push(target);
      }
    }
  }
  return seen;
}

function run(file) {
  if (namespaces.has(file)) return namespaces.get(file);
  let module = modules.get(file);
  if (module) return module.exports;
  module = { exports: {} };
  modules.set(file, module); // before running, for require cycles
  const require = (specifier) => {
    const target = config.requires[file][specifier];
    if (target === undefined) {
      const error = new Error(`Cannot find module '${specifier}' from ${file}`);
      error.code = "MODULE_NOT_FOUND";
      throw error;
    }
    return run(target);
  };
  const url = new URL(config.prefix + file, location.href);
  new Function("module", "exports", "require", "process", `${sources.get(file)}\n//# sourceURL=${url}`).call(
    module.exports,
    module,
    module.exports,
    require,
    process,
  );
  return module.exports;
}

// load fetches file and everything it requires, then runs it.
export async function load(file) {
  await Promise.all([...reachable(file)].map(fetchFile));
  return run(file);
}
