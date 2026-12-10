import { describe, expect, it } from "vitest";
import { siteConfig } from "../../src/data/config";
import { faq } from "../../src/data/faq";
import { features } from "../../src/data/features";
import {
  escapeHtml,
  heroTabs,
  renderLineHtml,
  renderPlainText,
  tokenClass,
  type HeroLine,
  type HeroTabId,
  type HeroTokenKind,
} from "../../src/data/hero-tabs";
import { featureIconKeys, uiIconKeys, useCaseIconKeys } from "../../src/data/types";

const PLACEHOLDER_MARKER = /todo|tbd|lorem|xxx/i;

// Doubles as the exhaustive list of HeroTokenKind: tsc rejects a union member
// missing here, so every new kind needs an explicit class expectation.
const expectedTokenClassByKind: Record<HeroTokenKind, string> = {
  muted: "text-text-muted",
  accent: "text-accent",
  amber: "text-amber",
  inline: "text-code-comment",
  plain: "",
};

const expectedHeroTabIds = ["nix", "tarball", "control"] as const satisfies readonly HeroTabId[];

describe("Features data", () => {
  it("ships at least one feature", () => {
    expect(features.length).toBeGreaterThan(0);
  });

  it("titles and describes every feature without blanks", () => {
    for (const feature of features) {
      expect(feature.title.trim()).not.toBe("");
      expect(feature.desc.trim()).not.toBe("");
    }
  });

  it("gives every feature a unique title", () => {
    const titles = features.map((feature) => feature.title.trim());
    expect(new Set(titles).size).toBe(titles.length);
  });

  it("only picks icons from the declared feature icon keys", () => {
    for (const feature of features) {
      expect(featureIconKeys).toContain(feature.icon);
    }
  });

  it("ships no placeholder marker in a description", () => {
    for (const feature of features) {
      expect(feature.desc).not.toMatch(PLACEHOLDER_MARKER);
    }
  });
});

describe("FAQ data", () => {
  it("ships at least one entry", () => {
    expect(faq.length).toBeGreaterThan(0);
  });

  it("asks unique questions that each end with a question mark", () => {
    const questions = faq.map((item) => item.question.trim().toLowerCase());
    for (const question of questions) {
      expect(question.endsWith("?")).toBe(true);
    }
    expect(new Set(questions).size).toBe(questions.length);
  });

  it("answers every question without blanks", () => {
    for (const item of faq) {
      expect(item.answer.trim()).not.toBe("");
    }
  });

  it("ships no placeholder marker in a question or answer", () => {
    for (const item of faq) {
      expect(`${item.question} ${item.answer}`).not.toMatch(PLACEHOLDER_MARKER);
    }
  });
});

describe("Hero tab helpers", () => {
  it("escapes ampersands and angle brackets and leaves plain text untouched", () => {
    expect(escapeHtml("a & b")).toBe("a &amp; b");
    expect(escapeHtml("<script>alert(1)</script>")).toBe("&lt;script&gt;alert(1)&lt;/script&gt;");
    expect(escapeHtml("hardware.emeet-pixy = {")).toBe("hardware.emeet-pixy = {");
  });

  it("passes quotes through because token text only ever lands in element content", () => {
    expect(escapeHtml('  user = "your-username";')).toBe('  user = "your-username";');
    expect(escapeHtml("don't panic")).toBe("don't panic");
  });

  it("maps every token kind to its stylesheet class, keeping plain tokens unstyled", () => {
    const kinds = Object.keys(expectedTokenClassByKind) as HeroTokenKind[];
    expect(kinds).toHaveLength(5);
    for (const kind of kinds) {
      const cls = tokenClass(kind);
      expect(cls).toBe(expectedTokenClassByKind[kind]);
      expect(cls.startsWith(" ")).toBe(false);
      if (kind === "plain") {
        expect(cls).toBe("");
      } else {
        expect(cls).not.toBe("");
      }
    }
  });

  it("wraps styled tokens in spans and keeps plain tokens bare", () => {
    const line: HeroLine = [
      { text: "emeet-pixyd", kind: "accent" },
      { text: " ", kind: "plain" },
      { text: "status", kind: "amber" },
    ];
    expect(renderLineHtml(line)).toBe(
      '<span class="text-accent">emeet-pixyd</span> <span class="text-amber">status</span>',
    );
  });

  it("escapes token text even when the token carries a class", () => {
    expect(renderLineHtml([{ text: "a & <b>", kind: "inline" }])).toBe(
      '<span class="text-code-comment">a &amp; &lt;b&gt;</span>',
    );
    expect(renderLineHtml([{ text: "x < y", kind: "plain" }])).toBe("x &lt; y");
  });

  it("concatenates token texts verbatim, so whitespace must be an explicit token", () => {
    const glued: HeroLine = [
      { text: "ab", kind: "plain" },
      { text: "cd", kind: "plain" },
    ];
    expect(renderLineHtml(glued)).toBe("abcd");
  });

  it("returns an empty string for an empty line", () => {
    expect(renderLineHtml([])).toBe("");
  });

  it("joins line texts with newlines and never escapes or wraps anything", () => {
    const lines: HeroLine[] = [
      [
        { text: "emeet-pixyd", kind: "accent" },
        { text: " ", kind: "plain" },
        { text: "track", kind: "amber" },
      ],
      [],
      [{ text: "a < b & c", kind: "plain" }],
    ];
    expect(renderPlainText(lines)).toBe("emeet-pixyd track\n\na < b & c");
  });

  it("renders the shipped tab lines without any html tag", () => {
    const plain = renderPlainText(heroTabs.flatMap((tab) => tab.lines));
    expect(plain).not.toContain("<");
  });
});

describe("Hero tabs data", () => {
  it("lists exactly the hero tab ids in order", () => {
    expect(heroTabs.map((tab) => tab.id)).toEqual(["tarball", "nix", "control"]);
  });

  it("labels its tabs uniquely without blanks", () => {
    const labels = heroTabs.map((tab) => tab.label.trim());
    for (const label of labels) {
      expect(label).not.toBe("");
    }
    expect(new Set(labels).size).toBe(labels.length);
  });

  it("gives every tab at least one line, allowing empty lines only as blank separators", () => {
    for (const tab of heroTabs) {
      expect(tab.lines.length).toBeGreaterThan(0);
      for (const line of tab.lines) {
        if (line.length === 0) {
          continue;
        }
        expect(line.some((token) => token.text.trim() !== "")).toBe(true);
      }
    }
  });

  it("types every token with one of the five declared kinds", () => {
    const knownKinds = new Set(Object.keys(expectedTokenClassByKind));
    for (const tab of heroTabs) {
      for (const line of tab.lines) {
        for (const token of line) {
          expect(knownKinds.has(token.kind)).toBe(true);
        }
      }
    }
  });
});

describe("Site config", () => {
  it("points siteUrl and github at absolute https origins without a trailing slash", () => {
    for (const value of [siteConfig.siteUrl, siteConfig.github]) {
      expect(new URL(value).protocol).toBe("https:");
      expect(new URL(value).host).not.toBe("");
      expect(value.endsWith("/")).toBe(false);
    }
  });

  it("names itself after the github repository and opens the title with that name", () => {
    const repository = new URL(siteConfig.github).pathname.split("/").filter(Boolean).pop();
    expect(repository).toBeDefined();
    expect(siteConfig.name).toBe(repository);
    expect(siteConfig.title.startsWith(siteConfig.name)).toBe(true);
  });

  it("describes the product in at least sixty non-blank characters ending in a full stop", () => {
    const description = siteConfig.description.trim();
    expect(description.length).toBeGreaterThanOrEqual(60);
    expect(description.endsWith(".")).toBe(true);
  });

  it("links the author page over https", () => {
    const url = new URL(siteConfig.author.url);
    expect(url.protocol).toBe("https:");
    expect(url.host).not.toBe("");
  });
});

describe("Icon key tuples", () => {
  it("declares unique non-blank lowercase keys without whitespace", () => {
    for (const keys of [featureIconKeys, useCaseIconKeys, uiIconKeys]) {
      expect(new Set(keys).size).toBe(keys.length);
      for (const key of keys) {
        expect(key).not.toBe("");
        expect(key).toBe(key.trim());
        expect(key).not.toMatch(/\s/);
        expect(key).toBe(key.toLowerCase());
      }
    }
  });
});
