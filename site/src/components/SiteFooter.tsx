import { For } from "solid-js";
import Logo from "./Logo.tsx";

const columns = [
  {
    title: "udone",
    links: [
      ["Getting started", "https://docs.udone.dev/"],
      ["Commands", "https://docs.udone.dev/commands"],
      ["Plugins", "https://docs.udone.dev/plugins"],
    ],
  },
  {
    title: "Resources",
    links: [
      ["Design decisions", "https://docs.udone.dev/decisions"],
      ["Roadmap", "https://github.com/foalk-inc/udone/discussions/31"],
      ["Demos", "/#demo"],
    ],
  },
  {
    title: "Community",
    links: [
      ["GitHub", "https://github.com/foalk-inc/udone"],
      ["Discussions", "https://github.com/foalk-inc/udone/discussions"],
      ["Issues", "https://github.com/foalk-inc/udone/issues"],
    ],
  },
] as const;

export default function SiteFooter() {
  return (
    <footer class="site-footer">
      <div class="footer-brand">
        <span class="logo">
          <Logo />
          udone
        </span>
        <p>Experimental and MIT licensed. This site, the docs and the demos are built with udone.</p>
      </div>
      <For each={columns}>
        {(column) => (
          <nav class="footer-column" aria-label={column.title}>
            <p class="footer-title">{column.title}</p>
            <ul>
              <For each={column.links}>
                {([label, href]) => (
                  <li>
                    <a href={href}>{label}</a>
                  </li>
                )}
              </For>
            </ul>
          </nav>
        )}
      </For>
    </footer>
  );
}
