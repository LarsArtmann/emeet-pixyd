/// <reference types="astro/client" />

// Build provenance injected through vite.define in astro.config.mjs
// (from git log -1). Both are null when the site is built outside a
// git checkout, and the footer hides its build line in that case.
interface ImportMetaEnv {
  readonly BUILD_DATE: string | null;
  readonly BUILD_SHA: string | null;
}
