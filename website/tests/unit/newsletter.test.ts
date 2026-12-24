// @vitest-environment happy-dom
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { beforeEach, describe, expect, it, vi } from "vitest";

// Newsletter.js is a classic non-module script: the IIFE grabs #newsletter-form
// and wires its submit handler as soon as it is evaluated. Every test therefore
// mounts the form fixture and stubs window.open (happy-dom may ship none)
// first, then runs the source verbatim with `new Function`. (The path is
// joined via node:path because Vite statically rewrites `new URL("<literal>",
// import.meta.url)` into a non-file asset URL.)
const source = readFileSync(
  join(
    dirname(fileURLToPath(import.meta.url)),
    "../../public/js/newsletter.js",
  ),
  "utf8",
);

// Mirrors the markup of src/components/Newsletter.astro.
const NEWSLETTER_FORM_HTML = [
  '<form id="newsletter-form" action="https://buttondown.email/api/emails/embed-subscribe/larsartmann" method="POST" target="popupwindow">',
  '  <label for="newsletter-email">Email address</label>',
  '  <input type="email" id="newsletter-email" name="email" required placeholder="you@example.com" />',
  '  <button type="submit">Subscribe</button>',
  "</form>",
].join("\n");

const windowOpen = vi.fn();

function loadNewsletter(): void {
  new Function(source)();
}

function mountForm(html: string, id: string): HTMLFormElement {
  document.body.innerHTML = html;
  const form = document.getElementById(id);
  if (!(form instanceof HTMLFormElement)) {
    throw new Error("fixture form was not mounted");
  }
  return form;
}

function submit(form: HTMLFormElement): void {
  const init: EventInit = { bubbles: true, cancelable: true };
  const event =
    typeof SubmitEvent === "function"
      ? new SubmitEvent("submit", init)
      : new Event("submit", init);
  form.dispatchEvent(event);
}

beforeEach(() => {
  document.body.innerHTML = "";
  windowOpen.mockReset();
  Object.defineProperty(window, "open", {
    value: windowOpen,
    writable: true,
    configurable: true,
  });
});

describe("Newsletter signup form", () => {
  it("loads without throwing and opens nothing when the page has no newsletter form", () => {
    expect(() => loadNewsletter()).not.toThrow();
    expect(windowOpen).not.toHaveBeenCalled();
  });

  it("opens the popup exactly once with about:blank, popupwindow and its feature string when submitted", () => {
    const form = mountForm(NEWSLETTER_FORM_HTML, "newsletter-form");
    loadNewsletter();

    submit(form);

    expect(windowOpen).toHaveBeenCalledExactlyOnceWith(
      "about:blank",
      "popupwindow",
      "scrollbars=yes,width=560,height=540",
    );
  });

  it("binds by id, not by element order, ignoring a second form with a different id", () => {
    const otherForm = mountForm(
      '<form id="signup-form-alt"><button type="submit">Sign up</button></form>' +
        NEWSLETTER_FORM_HTML,
      "signup-form-alt",
    );
    const form = mountForm(NEWSLETTER_FORM_HTML, "newsletter-form");
    void otherForm;
    loadNewsletter();

    submit(otherForm);
    expect(windowOpen).not.toHaveBeenCalled();

    submit(form);
    expect(windowOpen).toHaveBeenCalledExactlyOnceWith(
      "about:blank",
      "popupwindow",
      "scrollbars=yes,width=560,height=540",
    );
  });

  it("opens nothing before a submit happens", () => {
    mountForm(NEWSLETTER_FORM_HTML, "newsletter-form");
    loadNewsletter();

    expect(windowOpen).not.toHaveBeenCalled();
  });
});
