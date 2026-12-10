import Logo from "./Logo.tsx";

export default function SiteHeader() {
  return (
    <header class="site-header">
      <nav class="site-nav" aria-label="Site">
        <a class="logo" href="/">
          <Logo />
        </a>
        <ul class="nav-links">
          <li>
            <a href="https://docs.udone.dev/">Docs</a>
          </li>
          <li>
            <a href="https://play.udone.dev/">Playground</a>
          </li>
          <li>
            <a href="#demo">Demo</a>
          </li>
          <li>
            <a href="https://docs.udone.dev/decisions">Decisions</a>
          </li>
          <li>
            <a href="https://github.com/foalk-inc/udone">GitHub</a>
          </li>
        </ul>
      </nav>
    </header>
  );
}
