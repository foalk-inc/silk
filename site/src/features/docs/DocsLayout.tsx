import { createMemo, For, Show } from "solid-js";
import { Dynamic } from "@solidjs/web";
import { docsPages } from "./pages";
import type { DocsPage } from "./pages";

export default function DocsLayout(props: { page: DocsPage }) {
  const index = createMemo(() => docsPages.indexOf(props.page));
  const next = createMemo(() => docsPages[index() + 1]);

  return (
    <div class="docs">
      <nav class="docs-nav" aria-label="Docs">
        <ul>
          <For each={docsPages}>
            {(page) => (
              <li>
                <a
                  href={`#/docs/${page.slug}`}
                  aria-current={page === props.page ? "page" : undefined}
                >
                  {page.title}
                </a>
              </li>
            )}
          </For>
        </ul>
      </nav>
      <article class="docs-article">
        <h1>{props.page.title}</h1>
        <Dynamic component={props.page.view} />
        <Show when={next()}>
          {(page) => (
            <p class="docs-next">
              Next: <a href={`#/docs/${page().slug}`}>{page().title}</a>
            </p>
          )}
        </Show>
      </article>
    </div>
  );
}
