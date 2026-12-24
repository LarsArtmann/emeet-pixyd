import { experimental_AstroContainer } from "astro/container";
import { Element, Window } from "happy-dom";
import type { HTMLElement, Node } from "happy-dom";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import { faq } from "../../src/data/faq.ts";
import { features } from "../../src/data/features.ts";
import release from "../../src/data/release.json";
import {
  featureIconKeys,
  uiIconKeys,
  useCaseIconKeys,
} from "../../src/data/types.ts";
import type { IconName } from "../../src/data/types.ts";

// The components are server-rendered through Astro's container API and parsed
// with an explicit happy-dom window: the DOMParser that happy-dom exports on
// its own is bound to no window and throws when it is used directly.
const dom = new Window({ settings: { disableJavaScriptFileLoading: true } });
type Component = Parameters<experimental_AstroContainer["renderToString"]>[0];

// Astro 7 ships no module declaration for .astro files, so plain tsc cannot
// type a static import of one. Vite's typed glob loads the components instead.
const components = import.meta.glob<Component>(
  [
    "../../src/components/CTASection.astro",
    "../../src/components/FaqSection.astro",
    "../../src/components/FeatureGrid.astro",
    "../../src/components/Icon.astro",
    "../../src/components/Newsletter.astro",
    "../../src/components/SectionHeader.astro",
    "../../src/components/TrustStrip.astro",
  ],
  { eager: true, import: "default" },
);

function component(name: string): Component {
  const found = components[`../../src/components/${name}.astro`];
  if (!found) throw new Error(`no component called ${name}`);
  return found;
}

const CTASection = component("CTASection");
const FaqSection = component("FaqSection");
const FeatureGrid = component("FeatureGrid");
const Icon = component("Icon");
const Newsletter = component("Newsletter");
const SectionHeader = component("SectionHeader");
const TrustStrip = component("TrustStrip");

let container: experimental_AstroContainer;

beforeAll(async () => {
  container = await experimental_AstroContainer.create();
});

afterAll(async () => {
  await dom.happyDOM.close();
});

function parse(html: string): HTMLElement {
  return new dom.DOMParser().parseFromString(html, "text/html").body;
}

/** Server-renders a component and returns the element its markup was parsed into. */
async function render(
  astroComponent: Component,
  props: Record<string, unknown> = {},
): Promise<HTMLElement> {
  return parse(
    await container.renderToString(astroComponent, { props }),
  );
}

function select(root: Element, selector: string): Element {
  const element = root.querySelector(selector);
  if (!element) {
    throw new Error(`nothing in the rendered markup matches \`${selector}\``);
  }
  return element;
}

function selectAll(root: Element, selector: string): Element[] {
  return Array.from(root.querySelectorAll(selector));
}

/** The text assistive technology announces: the subtree minus aria-hidden branches. */
function announcedText(node: Node): string {
  if (!(node instanceof Element)) return node.textContent ?? "";
  if (node.getAttribute("aria-hidden") === "true") return "";
  return Array.from(node.childNodes).map(announcedText).join("");
}

function occurrences(text: string, needle: string): number {
  return text.split(needle).length - 1;
}

const iconNames: IconName[] = [
  ...featureIconKeys,
  ...useCaseIconKeys,
  ...uiIconKeys,
];
const SHAPE_SELECTOR = "path, circle, ellipse, rect, line, polyline, polygon";
const SHAPE_GEOMETRY = new Map<string, string>([
  ["path", "d"],
  ["circle", "r"],
  ["ellipse", "rx"],
  ["rect", "width"],
  ["line", "x2"],
  ["polyline", "points"],
  ["polygon", "points"],
]);

async function renderIcon(
  name: IconName,
  props: Record<string, unknown> = {},
): Promise<Element> {
  return select(await render(Icon, { name, ...props }), "svg");
}

/** Whether a shape carries geometry and is stroked or filled, itself or via its svg. */
function isDrawn(shape: Element, svg: Element): boolean {
  const geometry = SHAPE_GEOMETRY.get(shape.tagName.toLowerCase());
  if (geometry === undefined) return false;
  if ((shape.getAttribute(geometry) ?? "").trim() === "") return false;
  const paints = (property: string): boolean => {
    const value = shape.getAttribute(property) ?? svg.getAttribute(property);
    return value !== null && value !== "none";
  };
  return paints("stroke") || paints("fill");
}

describe("Icon", () => {
  it.each(iconNames)(
    "renders %s as exactly one inline svg with a drawn shape",
    async (name) => {
      const root = await render(Icon, { name });

      expect(selectAll(root, "svg")).toHaveLength(1);
      expect(root.children).toHaveLength(1);
      const svg = select(root, "svg");
      const shapes = selectAll(svg, SHAPE_SELECTOR);
      expect(shapes.length).toBeGreaterThan(0);
      expect(shapes.some((shape) => isDrawn(shape, svg))).toBe(true);
    },
  );

  it.each(iconNames)("hides the %s svg from assistive technology", async (name) => {
    const svg = await renderIcon(name);

    expect(svg.getAttribute("aria-hidden")).toBe("true");
  });

  it("sizes every icon 20 by 20 by default", async () => {
    for (const name of iconNames) {
      const svg = await renderIcon(name);

      expect(
        [svg.getAttribute("width"), svg.getAttribute("height")],
        name,
      ).toEqual(["20", "20"]);
    }
  });

  it("scales a custom size onto width and height without changing the viewBox", async () => {
    for (const name of iconNames) {
      const svg = await renderIcon(name, { size: 32 });

      expect(
        [svg.getAttribute("width"), svg.getAttribute("height")],
        name,
      ).toEqual(["32", "32"]);
      expect(svg.getAttribute("viewBox"), name).toBe("0 0 24 24");
    }
  });

  it("gives different icons different shapes", async () => {
    const [eye, bolt] = await Promise.all([
      renderIcon("eye"),
      renderIcon("bolt"),
    ]);

    expect(eye.innerHTML).not.toBe(bolt.innerHTML);
  });
});

describe("SectionHeader", () => {
  it("shows the title in one level-2 heading and the subtitle in one paragraph", async () => {
    const title = "What the daemon takes over";
    const subtitle = "It notices every call and switches the camera for you.";
    const root = await render(SectionHeader, { title, subtitle });
    const text = root.textContent ?? "";

    const headings = selectAll(root, "h1, h2, h3, h4, h5, h6");
    const paragraphs = selectAll(root, "p");

    expect(headings.map((heading) => heading.textContent)).toEqual([title]);
    expect(paragraphs.map((paragraph) => paragraph.textContent)).toEqual(
      [subtitle],
    );
    expect(occurrences(text, title)).toBe(1);
    expect(occurrences(text, subtitle)).toBe(1);
  });

  it("renders only the heading when no subtitle is given", async () => {
    const title = "Why this exists";
    const root = await render(SectionHeader, { title });

    expect(selectAll(root, "p")).toHaveLength(0);
    expect(root.textContent?.trim()).toBe(title);
    expect(
      selectAll(root, "*").filter(
        (element) => (element.textContent ?? "").trim() === "",
      ),
    ).toEqual([]);
  });

  it("shows a title that contains HTML as plain text instead of markup", async () => {
    const title = `Calls <em>and</em> "idle" & privacy`;
    const root = await render(SectionHeader, { title });

    expect(selectAll(root, "em")).toHaveLength(0);
    expect(select(root, "h2").textContent).toBe(title);
  });
});

describe("FeatureGrid", () => {
  it("renders one card per feature", async () => {
    const root = await render(FeatureGrid);

    expect(selectAll(root, "article, li")).toHaveLength(features.length);
  });

  it("shows every feature title and description exactly once", async () => {
    const text = (await render(FeatureGrid)).textContent ?? "";

    for (const feature of features) {
      expect(occurrences(text, feature.title), feature.title).toBe(1);
      expect(occurrences(text, feature.desc), feature.desc).toBe(1);
    }
  });

  it("announces exactly one section heading", async () => {
    const root = await render(FeatureGrid);

    expect(selectAll(root, "h1")).toHaveLength(0);
    expect(selectAll(root, "h2")).toHaveLength(1);
  });
});

interface JsonLdAnswer {
  "@type": string;
  text: string;
}

interface JsonLdQuestion {
  "@type": string;
  name: string;
  acceptedAnswer: JsonLdAnswer;
}

interface FaqPageJsonLd {
  "@context": string;
  "@type": string;
  mainEntity: JsonLdQuestion[];
}

const JSON_LD_SELECTOR = 'script[type="application/ld+json"]';
const HTML_ENTITIES = [
  ["&", "&amp;"],
  ["<", "&lt;"],
  [">", "&gt;"],
] as const;

function plainAnswer(answer: string): string {
  return answer.replaceAll("`", "");
}

function codeSegments(answer: string): string[] {
  return answer.split("`").filter((_, index) => index % 2 === 1);
}

describe("FaqSection", () => {
  it("renders one toggleable entry per question, with the question as its summary", async () => {
    const entries = selectAll(await render(FaqSection), "details");

    expect(entries).toHaveLength(faq.length);
    expect(
      entries.map((entry) => entry.firstElementChild?.tagName.toLowerCase()),
    ).toEqual(faq.map(() => "summary"));
    expect(
      entries.map((entry) => announcedText(select(entry, "summary")).trim()),
    ).toEqual(faq.map((item) => item.question));
    expect(entries.some((entry) => entry.hasAttribute("disabled"))).toBe(false);
  });

  it("shows the first answer on load and keeps the other answers collapsed", async () => {
    const openStates = selectAll(await render(FaqSection), "details").map(
      (entry) => entry.hasAttribute("open"),
    );

    expect(openStates).toEqual(faq.map((_, index) => index === 0));
  });

  it("ships FAQPage JSON-LD with every question and answer, minus the backticks", async () => {
    const scripts = selectAll(await render(FaqSection), JSON_LD_SELECTOR);

    expect(scripts).toHaveLength(1);
    const jsonLd = JSON.parse(scripts[0]?.textContent ?? "") as FaqPageJsonLd;

    expect(jsonLd["@context"]).toBe("https://schema.org");
    expect(jsonLd["@type"]).toBe("FAQPage");
    expect(jsonLd.mainEntity.map((entity) => entity["@type"])).toEqual(
      faq.map(() => "Question"),
    );
    expect(jsonLd.mainEntity.map((entity) => entity.name)).toEqual(
      faq.map((item) => item.question),
    );
    expect(jsonLd.mainEntity.map((entity) => entity.acceptedAnswer["@type"])).toEqual(
      faq.map(() => "Answer"),
    );
    expect(jsonLd.mainEntity.map((entity) => entity.acceptedAnswer.text)).toEqual(
      faq.map((item) => plainAnswer(item.answer)),
    );
  });

  it("keeps angle brackets out of the inline JSON-LD script", async () => {
    const scriptText =
      select(await render(FaqSection), JSON_LD_SELECTOR).textContent ?? "";

    expect(scriptText).not.toContain("<");
    for (const item of faq) {
      for (const text of [item.question, plainAnswer(item.answer)]) {
        if (text.includes("<")) {
          expect(scriptText).toContain(
            JSON.stringify(text).replaceAll("<", "\\u003c"),
          );
        }
      }
    }
  });

  it("renders the inline code of an answer as code elements without backticks", async () => {
    const answers = selectAll(await render(FaqSection), "details > p");

    expect(answers.map((answer) => answer.textContent)).toEqual(
      faq.map((item) => plainAnswer(item.answer)),
    );
    expect(
      answers.map((answer) =>
        selectAll(answer, "code").map((code) => code.textContent),
      ),
    ).toEqual(faq.map((item) => codeSegments(item.answer)));
    expect(answers.some((answer) => answer.querySelector("code") !== null)).toBe(
      true,
    );
  });

  it("escapes the HTML special characters of an answer in the visible markup", async () => {
    const answers = selectAll(await render(FaqSection), "details > p");

    for (const [index, item] of faq.entries()) {
      const used = HTML_ENTITIES.filter(([character]) =>
        item.answer.includes(character),
      );
      for (const [character, entity] of used) {
        expect(answers[index]?.innerHTML, item.question).toContain(entity);
        expect(answers[index]?.textContent, item.question).toContain(character);
      }
    }
  });
});

const INSTALL_GUIDE_HREF = "/getting-started/installation/";
const AMD64_TARBALL_URL =
  "https://github.com/LarsArtmann/emeet-pixyd/releases/latest/download/" +
  "emeet-pixyd_linux_amd64.tar.gz";
const INSTALL_PATH_TITLES = [
  "NixOS or Home Manager",
  "Any other Linux with systemd",
];

describe("CTASection", () => {
  it("titles every install path and links it to the installation guide", async () => {
    const cards = selectAll(await render(CTASection), "h3");

    expect(cards.map((card) => card.textContent)).toEqual(INSTALL_PATH_TITLES);
    expect(
      cards.map(
        (card) => card.parentElement?.querySelector("a")?.getAttribute("href"),
      ),
    ).toEqual(INSTALL_PATH_TITLES.map(() => INSTALL_GUIDE_HREF));
  });

  it("links the amd64 tarball from the latest release and names its version", async () => {
    const root = await render(CTASection);
    const downloads = selectAll(root, "a").filter(
      (link) => link.getAttribute("href") === AMD64_TARBALL_URL,
    );

    expect(downloads).toHaveLength(1);
    expect(announcedText(downloads[0] ?? root).trim()).toBe(
      `Download for Linux (amd64), version ${release.tag}`,
    );
  });

  it("opens the releases page in a new tab without exposing the opener", async () => {
    const newTabs = selectAll(await render(CTASection), 'a[target="_blank"]');

    expect(newTabs).toHaveLength(1);
    expect(newTabs[0]?.getAttribute("href")).toBe(
      "https://github.com/LarsArtmann/emeet-pixyd/releases/latest",
    );
    expect(newTabs[0]?.getAttribute("rel")?.split(/\s+/)).toEqual(
      expect.arrayContaining(["noopener", "noreferrer"]),
    );
  });
});

describe("TrustStrip", () => {
  it("renders exactly four chips, one link per list item", async () => {
    const root = await render(TrustStrip);
    const items = selectAll(root, "li");

    expect(items).toHaveLength(4);
    expect(items.map((item) => selectAll(item, "a").length)).toEqual([1, 1, 1, 1]);
    expect(selectAll(root, "a")).toHaveLength(4);
  });

  it("labels every chip uniquely and explains it in a title attribute", async () => {
    const chips = selectAll(await render(TrustStrip), "a");
    const labels = chips.map((chip) => (chip.textContent ?? "").trim());
    const titles = chips.map((chip) => (chip.getAttribute("title") ?? "").trim());

    expect(labels.every((label) => label !== "")).toBe(true);
    expect(new Set(labels).size).toBe(4);
    expect(titles.every((title) => title !== "")).toBe(true);
  });

  it("links every chip to an internal page path", async () => {
    const hrefs = selectAll(await render(TrustStrip), "a").map((chip) =>
      chip.getAttribute("href"),
    );

    expect(hrefs).toEqual(hrefs.map(() => expect.stringMatching(/^\/(?!\/).+\/$/)));
  });
});

const BUTTONDOWN_ACTION =
  "https://buttondown.email/api/emails/embed-subscribe/larsartmann";

function classesOf(element: Element | null): string[] {
  return (element?.getAttribute("class") ?? "").split(/\s+/);
}

function signupWrapper(root: HTMLElement): Element | null {
  return select(root, "form").parentElement?.parentElement ?? null;
}

describe("Newsletter", () => {
  it("posts the email address to the Buttondown endpoint", async () => {
    const root = await render(Newsletter);
    const forms = selectAll(root, "form");

    expect(forms).toHaveLength(1);
    expect(forms[0]?.getAttribute("action")).toBe(BUTTONDOWN_ACTION);
    expect(forms[0]?.getAttribute("method")?.toUpperCase()).toBe("POST");
    expect(select(root, 'input[name="email"]').getAttribute("type")).toBe(
      "email",
    );
  });

  it("names the email input with a label element bound to it", async () => {
    const root = await render(Newsletter);
    const input = select(root, 'input[type="email"]');
    const inputId = input.getAttribute("id") ?? "";
    const label = select(root, `label[for="${inputId}"]`);

    expect(inputId.trim()).not.toBe("");
    expect((label.textContent ?? "").trim()).not.toBe("");
    expect((label.textContent ?? "").trim()).not.toBe(
      (input.getAttribute("placeholder") ?? "").trim(),
    );
  });

  it("submits the form through its only button", async () => {
    const root = await render(Newsletter);
    const buttons = selectAll(root, "button");

    expect(buttons).toHaveLength(1);
    expect(buttons[0]?.getAttribute("type")).toBe("submit");
    expect(select(root, "form").contains(buttons[0] ?? root)).toBe(true);
  });

  it("wraps the signup in the default max width", async () => {
    const classes = classesOf(signupWrapper(await render(Newsletter)));

    expect(classes).toEqual(expect.arrayContaining(["max-w-7xl", "mx-auto"]));
  });

  it("puts a custom max width on the wrapper in place of the default", async () => {
    const classes = classesOf(
      signupWrapper(await render(Newsletter, { maxWidth: "max-w-4xl" })),
    );

    expect(classes).toContain("max-w-4xl");
    expect(classes).not.toContain("max-w-7xl");
  });
});
