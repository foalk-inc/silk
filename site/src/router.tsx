import { createSignal, onCleanup } from "solid-js";
import type { Accessor } from "solid-js";

// Routes live in the hash ("#/docs/commands"), so the site works from any
// static host and subpath, such as GitHub Pages under /udone/, with no rewrites.
function readPath(): string {
  return location.hash.replace(/^#/, "") || "/";
}

// createHashPath tracks the route. After a change it moves focus to the
// element with mainId, so keyboard and screen reader users land on the content.
export function createHashPath(mainId: string): Accessor<string> {
  const [path, setPath] = createSignal(readPath());
  const onChange = (): void => {
    setPath(readPath());
    window.scrollTo(0, 0);
    document.getElementById(mainId)?.focus();
  };
  window.addEventListener("hashchange", onChange);
  onCleanup(() => window.removeEventListener("hashchange", onChange));
  return path;
}
