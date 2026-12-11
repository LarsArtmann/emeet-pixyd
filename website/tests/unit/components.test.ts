import { experimental_AstroContainer } from "astro/container";
import { DOMParser } from "happy-dom";
import { beforeAll, describe, it } from "vitest";
import CTASection from "../../src/components/CTASection.astro";
import FaqSection from "../../src/components/FaqSection.astro";
import FeatureGrid from "../../src/components/FeatureGrid.astro";
import Icon from "../../src/components/Icon.astro";
import Newsletter from "../../src/components/Newsletter.astro";
import SectionHeader from "../../src/components/SectionHeader.astro";
import TrustStrip from "../../src/components/TrustStrip.astro";

let container: experimental_AstroContainer;

beforeAll(async () => {
  container = await experimental_AstroContainer.create();
});

describe("explore", () => {
  it("dumps", async () => {
    const out: Record<string, string> = {};
    out.iconEye = await container.renderToString(Icon, { props: { name: "eye" } });
    out.iconGithub = await container.renderToString(Icon, { props: { name: "github", size: 32 } });
    out.headerAll = await container.renderToString(SectionHeader, {
      props: { title: "T < & >", subtitle: "Sub", eyebrow: "Brow" },
    });
    out.headerTitle = await container.renderToString(SectionHeader, { props: { title: "Only" } });
    out.grid = await container.renderToString(FeatureGrid);
    out.faq = await container.renderToString(FaqSection);
    out.cta = await container.renderToString(CTASection);
    out.trust = await container.renderToString(TrustStrip);
    out.newsDefault = await container.renderToString(Newsletter);
    out.newsCustom = await container.renderToString(Newsletter, { props: { maxWidth: "max-w-4xl" } });
    for (const [key, html] of Object.entries(out)) {
      console.log(`\n##### ${key} (${html.length} chars)\n${html}`);
    }
    const doc = new DOMParser().parseFromString(out.faq, "text/html");
    console.log("##### faq script outerHTML:", doc.querySelector("script")?.outerHTML);
  });
});
