import { experimental_AstroContainer } from "astro/container";
import { type Document, type Element, Window } from "happy-dom";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import NotFoundPage from "../../src/pages/404.astro";
import { siteConfig } from "../../src/data/config.ts";

// The 404 page is a standalone document without a shared layout, so its head
// (robots meta included) comes from the page itself. It is server-rendered
// through Astro's container API and parsed with an explicit happy-dom window,
// like the component tests: the DOMParser happy-dom exports on its own is
// bound to no window and throws when used directly.
const dom = new Window({ settings: { disableJavaScriptFileLoading: true } });

let container: experimental_AstroContainer;
let document: Document;

beforeAll(async () => {
  container = await experimental_AstroContainer.create();
  document = new dom.DOMParser().parseFromString(
    await container.renderToString(NotFoundPage),
    "text/html",
  );
});

afterAll(async () => {
  await dom.happyDOM.close();
});

function select(selector: string): Element {
  const element = document.querySelector(selector);
  if (!element) {
    throw new Error(`nothing in the 404 markup matches \`${selector}\``);
  }
  return element;
}

function selectAll(selector: string): Element[] {
  return Array.from(document.querySelectorAll(selector));
}

describe("404 page", () => {
  it("renders the status code, the explanation heading and the site name in the title", () => {
    expect(select("main p").textContent, "the page opens with the status code").toBe("404");
    expect(select("main h1").textContent, "the h1 explains what happened").toBe(
      "This page does not exist.",
    );
    expect(select("title").textContent, "the title carries the site name").toBe(
      `Page not found | ${siteConfig.name}`,
    );
  });

  it("tells crawlers not to index the page", () => {
    // The real mechanism: a hardcoded <meta name="robots"> in the page's own
    // head. The page uses no layout and no noindex frontmatter flag, so the
    // meta element is the only thing keeping the 404 out of search indexes.
    const robots = selectAll('meta[name="robots"]');
    expect(robots, "exactly one robots meta is rendered").toHaveLength(1);
    expect(robots[0]?.getAttribute("content"), "the robots meta disallows indexing").toBe("noindex");
  });

  it("links back to the home page through the header brand", () => {
    const home = selectAll('header a[href="/"]');
    expect(home, "exactly one header link points at /").toHaveLength(1);
    expect((home[0]?.textContent ?? "").trim(), "the home link names the site").toContain(
      siteConfig.name,
    );
  });

  it("offers the four wayfinding links to docs pages", () => {
    const hrefs = selectAll("main ul a").map((link) => link.getAttribute("href"));

    expect(hrefs, "the wayfinding list links the four entry pages").toEqual([
      "/getting-started/",
      "/getting-started/installation/",
      "/troubleshooting/",
      "/getting-started/supported-devices/",
    ]);
  });

  it("points the broken-link report at the repository issue tracker without opener leakage", () => {
    const report = select(`main a[href^="${siteConfig.github}/issues/new"]`);

    expect(report.textContent, "the report link is labelled").toContain("Report the broken link");
    expect(report.getAttribute("target"), "the report opens in a new tab").toBe("_blank");
    expect(report.getAttribute("rel")?.split(/\s+/), "the report link cannot leak the opener").toEqual(
      expect.arrayContaining(["noopener", "noreferrer"]),
    );
  });

  it("describes the page to crawlers and keeps the skip link target reachable", () => {
    expect(select('meta[name="description"]').getAttribute("content")).toBe(
      "This page does not exist. Start with the getting started guide or search the docs.",
    );
    expect(select('a[href="#main-content"]'), "the skip link precedes the content landmark").toBeDefined();
    expect(select("main#main-content")).toBeDefined();
  });
});
