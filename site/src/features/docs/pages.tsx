import type { Component } from "solid-js";
import GettingStarted from "./GettingStarted";
import Commands from "./Commands";
import PackageManagement from "./PackageManagement";
import DevServer from "./DevServer";
import Decisions from "./Decisions";

export interface DocsPage {
  readonly slug: string;
  readonly title: string;
  readonly view: Component;
}

// docsPages is the table of contents, in reading order.
export const docsPages: readonly DocsPage[] = [
  { slug: "getting-started", title: "Getting started", view: GettingStarted },
  { slug: "commands", title: "Commands", view: Commands },
  { slug: "packages", title: "Package management", view: PackageManagement },
  { slug: "dev-server", title: "Dev server and HMR", view: DevServer },
  { slug: "decisions", title: "Design decisions", view: Decisions },
];

// docsPage finds the page for a route; "/docs" opens the first one.
export function docsPage(path: string): DocsPage | undefined {
  if (path === "/docs" || path === "/docs/") return docsPages[0];
  const slug = path.match(/^\/docs\/([a-z-]+)$/)?.[1];
  return docsPages.find((page) => page.slug === slug);
}
