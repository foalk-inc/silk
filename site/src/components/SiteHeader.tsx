const repository = "https://github.com/foalk-inc/silk";

export default function SiteHeader(props: { path: string }) {
  return (
    <header class="site-header">
      <nav class="site-nav" aria-label="Site">
        <a class="site-logo" href="#/" aria-current={props.path === "/" ? "page" : undefined}>
          silk
        </a>
        <ul class="site-nav-links">
          <li>
            <a href="#/docs" aria-current={props.path.startsWith("/docs") ? "page" : undefined}>
              Docs
            </a>
          </li>
          <li>
            <a href={`${repository}/discussions`}>Decisions</a>
          </li>
          <li>
            <a href={repository}>GitHub</a>
          </li>
        </ul>
      </nav>
    </header>
  );
}
