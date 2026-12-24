/// <reference types="astro/client" />

// Build provenance injected through vite.define in astro.config.mjs
// (from git log -1). Both are null when the site is built outside a
// git checkout, and the footer hides its build line in that case.
interface ImportMetaEnv {
  readonly BUILD_DATE: string | null;
  readonly BUILD_SHA: string | null;
}

// Astro 7 ships no module declaration for .astro files, so tsc cannot type a
// static component import on its own. The default export is the factory type
// that the container API's renderToString accepts.
declare module "*.astro" {
  import type { AstroComponentFactory } from "astro/runtime/server/index.js";

  const component: AstroComponentFactory;
  export default component;
}
