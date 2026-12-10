import SiteHeader from "./components/SiteHeader.tsx";
import SiteFooter from "./components/SiteFooter.tsx";
import Home from "./pages/Home.tsx";

export default function App() {
  return (
    <>
      <a class="skip-link" href="#main">
        Skip to content
      </a>
      <SiteHeader />
      <main id="main" tabindex="-1" class="site-main">
        <Home />
      </main>
      <SiteFooter />
    </>
  );
}
