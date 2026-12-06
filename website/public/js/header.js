const themeToggle = document.getElementById("theme-toggle");
const THEME_KEY = "starlight-theme";
const darkQuery = window.matchMedia("(prefers-color-scheme: dark)");

if (themeToggle) {
  const lightIcon = themeToggle.querySelector(".theme-icon-light");
  const darkIcon = themeToggle.querySelector(".theme-icon-dark");

  function applyTheme() {
    const isLight = document.documentElement.classList.contains("light");
    if (lightIcon) lightIcon.classList.toggle("hidden", !isLight);
    if (darkIcon) darkIcon.classList.toggle("hidden", isLight);
    themeToggle.setAttribute("aria-pressed", String(isLight));
  }

  applyTheme();

  themeToggle.addEventListener("click", () => {
    const isLight = document.documentElement.classList.toggle("light");
    localStorage.setItem(THEME_KEY, isLight ? "light" : "dark");
    applyTheme();
  });

  // While the choice is "auto" (or not made yet) the page follows the system,
  // exactly like the Starlight docs theme selector does.
  darkQuery.addEventListener("change", (event) => {
    const stored = localStorage.getItem(THEME_KEY);
    if (stored === "light" || stored === "dark") {
      return;
    }
    document.documentElement.classList.toggle("light", !event.matches);
    applyTheme();
  });
}

const toggle = document.getElementById("nav-toggle");
const navLinks = document.getElementById("nav-links");
if (toggle && navLinks) {
  const menuIcon = toggle.querySelector(".menu-icon");
  const closeIcon = toggle.querySelector(".close-icon");

  function setMenu(open) {
    navLinks.classList.toggle("open", open);
    if (menuIcon) menuIcon.classList.toggle("hidden", open);
    if (closeIcon) closeIcon.classList.toggle("hidden", !open);
    toggle.setAttribute("aria-expanded", String(open));
  }

  toggle.addEventListener("click", () => {
    setMenu(!navLinks.classList.contains("open"));
  });

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !navLinks.classList.contains("open")) {
      return;
    }
    setMenu(false);
    toggle.focus();
  });

  document.addEventListener("click", (event) => {
    if (
      !navLinks.classList.contains("open") ||
      navLinks.contains(event.target) ||
      toggle.contains(event.target)
    ) {
      return;
    }
    setMenu(false);
  });

  navLinks.querySelectorAll(".nav-link").forEach((link) => {
    link.addEventListener("click", () => setMenu(false));
  });
}
