import { createEffect, createMemo, Match, Switch } from "solid-js";
import SiteHeader from "./components/SiteHeader.tsx";
import SiteFooter from "./components/SiteFooter.tsx";
import Home from "./pages/Home.tsx";
import NotFound from "./pages/NotFound.tsx";
import DocsLayout from "./features/docs/DocsLayout.tsx";
import { docsPage } from "./features/docs/pages.tsx";
import { createHashPath } from "./router.tsx";

const mainId = "main";

export default function App() {
  const homeTitle = document.title;
  const path = createHashPath(mainId);
  const doc = createMemo(() => docsPage(path()));
  const title = createMemo(() => {
    if (path() === "/") return homeTitle;
    return `${doc()?.title ?? "Page not found"} - udone`;
  });
  createEffect(title, (value) => {
    document.title = value;
  });

  return (
    <>
      <a class="skip-link" href={`#${mainId}`} onClick={(e) => {
        // A plain "#main" link would replace the route.
        e.preventDefault();
        document.getElementById(mainId)?.focus();
      }}>
        Skip to content
      </a>
      <SiteHeader path={path()} />
      <main id={mainId} tabindex="-1" class="site-main">
        <Switch fallback={<NotFound />}>
          <Match when={path() === "/"}>
            <Home />
          </Match>
          <Match when={doc()}>
            {(page) => <DocsLayout page={page()} />}
          </Match>
        </Switch>
      </main>
      <SiteFooter />
    </>
  );
}
