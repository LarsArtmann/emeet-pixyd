import type { APIContext, APIRoute, GetStaticPaths } from "astro";
import { getCollection } from "astro:content";
import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it, vi } from "vitest";
import { siteConfig } from "../../src/data/config.ts";
import { GET, getStaticPaths } from "../../src/pages/open-graph/[...route].ts";

interface PageMeta {
  title: string;
  description: string;
}

interface RenderOptions {
  title: string;
  description: string;
  fonts: string[];
  padding: number;
  logo: { path: string };
  bgGradient: [number, number, number][];
  border: { color: [number, number, number]; width: number };
  font: {
    title: { color: [number, number, number]; size: number };
    description: { color: [number, number, number]; size: number };
  };
}

// The route module hands its whole page table and the image-option builder to
// astro-og-canvas once, at import time. The package is mocked around its real
// implementation: getStaticPaths stays real (pure bookkeeping over the page
// table), while GET is replaced so no CanvasKit pixel is ever rendered and no
// font file fetch or fontsource API call can happen in a unit test.
interface CapturedRoutes {
  pages?: Record<string, PageMeta>;
  getImageOptions?: (path: string, page: PageMeta) => unknown;
  realGet?: APIRoute;
}

// The route module evaluates before this file's body (static import order),
// so the capture target must be hoisted above the imports.
const captured = vi.hoisted((): CapturedRoutes => ({}));

vi.mock("astro-og-canvas", async (importOriginal) => {
  const actual = await importOriginal<typeof import("astro-og-canvas")>();
  return {
    OGImageRoute: async (options: Parameters<typeof actual.OGImageRoute>[0]) => {
      const real = await actual.OGImageRoute(options);
      captured.pages = options.pages as Record<string, PageMeta>;
      captured.getImageOptions = options.getImageOptions;
      captured.realGet = real.GET;
      return {
        getStaticPaths: real.getStaticPaths,
        GET: async () =>
          new Response("unit test stub: pixels are never rendered", { status: 200 }),
      };
    },
  };
});

const docs = await getCollection("docs");
const { pages, getImageOptions, realGet } = captured as {
  pages: Record<string, PageMeta>;
  getImageOptions: (path: string, page: PageMeta) => unknown;
  realGet: APIRoute;
};

const COMMITTED_TTF = "src/assets/fonts/noto-sans-latin-400-normal.ttf";

/** The image options the route computes for a synthetic page record. */
function optionsFor(page: PageMeta): RenderOptions {
  return getImageOptions("/open-graph/probe", page) as RenderOptions;
}

describe("open-graph page table", () => {
  it("registers exactly one image per docs entry plus the landing page", () => {
    const expected = [...docs.map((doc) => doc.id), "home"].toSorted();

    expect(Object.keys(pages).toSorted(), "the table covers every docs entry and home, nothing else").toEqual(
      expected,
    );
  });

  it("maps each docs entry to its collection title and description", () => {
    for (const doc of docs) {
      expect(pages[doc.id], `the ${doc.id} image uses the entry metadata`).toEqual({
        title: doc.data.title,
        description: doc.data.description,
      });
    }
  });

  it("gives the landing page its own metadata instead of a docs entry", () => {
    expect(docs.some((doc) => doc.id === "home"), "home is not a docs entry").toBe(false);
    expect(pages.home).toEqual({
      title: siteConfig.name,
      description:
        "Auto-activation daemon for the EMEET PIXY webcam on Linux. Face tracking, privacy mode, audio switching.",
    });
  });
});

describe("open-graph image options", () => {
  it("passes the page title and description through unchanged", () => {
    const options = optionsFor({ title: "Short one", description: "A probe page." });

    expect(options.title).toBe("Short one");
    expect(options.description).toBe("A probe page.");
  });

  it("loads only the committed TTF, which exists on disk as a TrueType file", () => {
    for (const title of ["Short one", "Auto Activation Daemon"]) {
      expect(optionsFor({ title, description: "" }).fonts, `the ${title} options use the committed font`).toEqual([
        COMMITTED_TTF,
      ]);
    }

    // Read-only existence pin: the route points CanvasKit's font loader at a
    // committed file so the build never fetches Noto Sans from fontsource.
    const fontPath = resolve(process.cwd(), COMMITTED_TTF);
    expect(existsSync(fontPath), "the committed TTF exists on disk (read-only check)").toBe(true);
    const magic = Array.from(readFileSync(fontPath).subarray(0, 4));
    expect(magic, "the file opens with the TrueType 00 01 00 00 tag").toEqual([0, 1, 0, 0]);
  });

  it("steps the title size down in three tiers as the longest wrapped line grows", () => {
    // Words wrap greedily at 26 columns per line and the longest resulting
    // line picks the tier: up to 14 columns renders at 64, up to 20 at 54,
    // anything wider at 44 (the canvas clips overflow without reporting it).
    expect(optionsFor({ title: "Short one", description: "" }).font.title.size, "a 9 column line stays at 64").toBe(
      64,
    );
    expect(optionsFor({ title: "Privacy Mode Works", description: "" }).font.title.size, "an 18 column line drops to 54").toBe(
      54,
    );
    expect(optionsFor({ title: "Auto Activation Daemon", description: "" }).font.title.size, "a 23 column line drops to 44").toBe(
      44,
    );
  });

  it("keeps the description size, padding, logo and brand colors identical for every page", () => {
    const options = optionsFor({ title: "Anything", description: "d" });

    expect(options.font.description.size).toBe(34);
    expect(options.font.description.color).toEqual([167, 158, 199]);
    expect(options.font.title.color).toEqual([244, 242, 255]);
    expect(options.padding).toBe(72);
    expect(options.logo.path, "the logo is the committed docs logo").toBe("src/assets/docs-logo.png");
    expect(options.border.color, "the border is the accent violet #8b5cf6").toEqual([139, 92, 246]);
    expect(options.bgGradient).toEqual([
      [17, 15, 26],
      [38, 26, 66],
    ]);
  });
});

describe("open-graph routing", () => {
  it("enumerates one <id>.png route per table entry, so every known path gets an image", async () => {
    const entries = await getStaticPaths({ routePattern: "/open-graph/[...route]" } as Parameters<GetStaticPaths>[0]);
    const expected = [...docs.map((doc) => doc.id), "home"].map((id) => `${id}.png`).toSorted();

    expect(entries.map((entry) => entry.params.route).toSorted(), "one route per table entry").toEqual(expected);
    expect(
      entries.every((entry) => entry.props?.imageOptions !== undefined),
      "every route carries prebuilt image options",
    ).toBe(true);
  });

  it("keeps unknown paths out of the route list, leaving their 404 to Astro", async () => {
    // The module has no eligibility fallback of its own: unknown paths simply
    // match no static route, so Astro answers them with its default 404.
    const entries = await getStaticPaths({ routePattern: "/open-graph/[...route]" } as Parameters<GetStaticPaths>[0]);

    expect(entries.some((entry) => entry.params.route === "missing.png"), "an unknown path matches no route").toBe(
      false,
    );
    expect(entries.some((entry) => entry.params.route === "home.png"), "a known path matches its route").toBe(true);
  });

  it("hides the CanvasKit renderer behind GET and never invokes it in a unit test", async () => {
    expect(GET, "the exported GET is the unit test stub, not the real renderer").not.toBe(realGet);

    const response = await GET({} as APIContext);
    expect(response.status, "the stub answers without rendering pixels").toBe(200);
    expect(await response.text()).toContain("pixels are never rendered");
  });
});
