(function () {
  const FEEDBACK_MS = 2000;
  const RESTING_LABEL = "Copy";
  const COPIED_LABEL = "Copied";
  const FAILED_LABEL = "Press Ctrl+C";
  const FAILED_STATUS = "Copy failed";

  function initTerminal(root) {
    if (!root) {
      return;
    }
    const tabs = Array.from(root.querySelectorAll('[role="tab"][data-terminal-tab]'));
    const panels = Array.from(root.querySelectorAll('[role="tabpanel"][data-terminal-panel]'));
    const copyButton = root.querySelector("[data-terminal-copy]");
    const status = root.querySelector("[data-terminal-copy-status]");
    if (tabs.length === 0 || panels.length === 0) {
      return;
    }

    function select(tab, focus) {
      if (!tab || tabs.indexOf(tab) === -1) {
        return;
      }
      const id = tab.getAttribute("data-terminal-tab");
      for (const candidate of tabs) {
        const isSelected = candidate === tab;
        candidate.setAttribute("aria-selected", isSelected ? "true" : "false");
        candidate.tabIndex = isSelected ? 0 : -1;
      }
      for (const panel of panels) {
        panel.toggleAttribute("hidden", panel.getAttribute("data-terminal-panel") !== id);
      }
      if (focus) {
        tab.focus();
      }
    }

    function copy(button) {
      const tab = tabs.find((candidate) => candidate.getAttribute("aria-selected") === "true");
      const id = tab ? tab.getAttribute("data-terminal-tab") : null;
      const panel = panels.find((candidate) => candidate.getAttribute("data-terminal-panel") === id);
      const code = panel ? panel.querySelector("code") : null;

      function showFeedback(label, message) {
        button.textContent = label;
        if (status) {
          status.textContent = "";
          status.textContent = message;
        }
      }

      function reset() {
        showFeedback(RESTING_LABEL, "");
      }

      function fail() {
        showFeedback(FAILED_LABEL, FAILED_STATUS);
        window.setTimeout(reset, FEEDBACK_MS);
      }

      if (!code || !navigator.clipboard || !navigator.clipboard.writeText) {
        fail();
        return;
      }
      navigator.clipboard.writeText(code.textContent || "").then(
        () => {
          showFeedback(COPIED_LABEL, COPIED_LABEL);
          window.setTimeout(reset, FEEDBACK_MS);
        },
        fail
      );
    }

    function onKeydown(event) {
      const target = event.target instanceof Element ? event.target.closest("[data-terminal-tab]") : null;
      const index = tabs.indexOf(target);
      if (index === -1) {
        return;
      }
      let next = -1;
      if (event.key === "ArrowRight") {
        next = (index + 1) % tabs.length;
      } else if (event.key === "ArrowLeft") {
        next = (index - 1 + tabs.length) % tabs.length;
      } else if (event.key === "Home") {
        next = 0;
      } else if (event.key === "End") {
        next = tabs.length - 1;
      }
      if (next === -1) {
        return;
      }
      event.preventDefault();
      select(tabs[next], true);
    }

    root.classList.add("terminal--js");
    for (const tab of tabs) {
      tab.addEventListener("click", () => select(tab, false));
    }
    const initial = tabs.find((tab) => tab.getAttribute("aria-selected") === "true") || tabs[0];
    select(initial, false);
    root.addEventListener("keydown", onKeydown);
    if (copyButton) {
      copyButton.addEventListener("click", () => copy(copyButton));
    }
  }

  document.querySelectorAll("[data-terminal]").forEach(initTerminal);
})();
