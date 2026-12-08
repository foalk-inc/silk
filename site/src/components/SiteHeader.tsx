export default function SiteHeader(props: { path: string }) {
  return (
    <header class="site-header">
      <nav class="site-nav" aria-label="Site">
        <a class="site-logo" href="#/" aria-current={props.path === "/" ? "page" : undefined}>
          udone
        </a>
        <ul class="site-nav-links">
          <li>
            <a href="#/docs" aria-current={props.path.startsWith("/docs") ? "true" : undefined}>
              Docs
            </a>
          </li>
          <li>
            <a href="https://github.com/foalk-inc/udone">GitHub</a>
          </li>
        </ul>
      </nav>
    </header>
  );
}
