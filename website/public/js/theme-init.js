(function () {
  let stored = localStorage.getItem("starlight-theme");
  // The landing page used its own key; carry a legacy choice over once.
  if (stored === null && localStorage.getItem("theme") !== null) {
    stored = localStorage.getItem("theme");
    localStorage.setItem("starlight-theme", stored);
  }
  localStorage.removeItem("theme");
  const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
  const isLight = stored === "light" || ((stored === "auto" || stored === null) && !prefersDark);
  if (isLight) document.documentElement.classList.add("light");
})();
