import { describe, expect, it } from "vitest";
import {
  contentRegion,
  countWords,
  readingMinutes,
  readingTimeForPage,
} from "../../scripts/reading-time.mjs";

describe("countWords", () => {
  it("counts zero words in empty input", () => {
    expect(countWords("")).toBe(0);
  });

  it("counts whitespace-separated prose words", () => {
    expect(countWords("The daemon watches the camera.")).toBe(5);
  });

  it("ignores markup tags", () => {
    expect(countWords("<p>Hello <em>world</em></p>")).toBe(2);
  });

  it("ignores comments and script or style bodies", () => {
    const html =
      "<p>Run it</p><!-- draft note --><script>var a = 1;</script><style>p { color: red }</style>";
    expect(countWords(html)).toBe(2);
  });

  it("collapses runs of whitespace", () => {
    expect(countWords("one\n\t  two   three")).toBe(3);
  });
});

describe("readingMinutes", () => {
  it("never falls below one minute", () => {
    expect(readingMinutes("")).toBe(1);
  });

  it("uses about 220 words per minute", () => {
    expect(readingMinutes("word ".repeat(220).trim())).toBe(1);
    expect(readingMinutes("word ".repeat(441).trim())).toBe(2);
  });
});

describe("contentRegion", () => {
  it("cuts the page-feedback link out of the region", () => {
    const html =
      '<div class="sl-markdown-content"><p>word</p></div><div class="sl-markdown-content page-feedback"><a>Report a problem on this page</a></div>';
    expect(countWords(contentRegion(html))).toBe(1);
  });

  it("falls back to ending at the docs footer", () => {
    const html =
      '<div class="sl-markdown-content"><p>word</p></div><footer class="sl-flex">Last updated</footer>';
    expect(countWords(contentRegion(html))).toBe(1);
  });

  it("answers empty for pages without a markdown region", () => {
    expect(contentRegion("<p>landing prose</p>")).toBe("");
  });
});

describe("readingTimeForPage", () => {
  const page = (content: string) =>
    `<main><h1 id="_top">Install</h1><div class="sl-markdown-content">${content}</div><div class="sl-markdown-content page-feedback"><a>Report a problem on this page</a></div></main>`;

  it("skips pages without the docs title heading", () => {
    expect(readingTimeForPage("<h1>Landing hero</h1>")).toBeUndefined();
  });

  it("never falls below one minute on a short page", () => {
    expect(readingTimeForPage(page("<p>One short sentence.</p>"))).toBe(1);
  });

  it("counts only the content region: 326 content words round to one minute while six feedback words would push the same page over the boundary", () => {
    const words = Array.from({ length: 326 }, (_, i) => `w${i}`).join(" ");
    expect(readingTimeForPage(page(`<p>${words}</p>`))).toBe(1);
    expect(readingMinutes(`<p>${words}</p>Report a problem on this page`)).toBe(2);
  });
});
