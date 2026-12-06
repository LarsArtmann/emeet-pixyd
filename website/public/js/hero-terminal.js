(function () {
  const FEEDBACK_MS = 2000;
  const RESTING_LABEL = "Copy";
  const COPIED_LABEL = "Copied";
  const FAILED_LABEL = "Press Ctrl+C";

  function initTerminal(root) {
    const tabs = Array.from(root.querySelectorAll('[role="tab"][data-terminal-tab]'));
    const panels = Array.from(root.querySelectorAll('[role="tabpanel"][data-terminal-panel]'));
    const copyButton = root.querySelector("[data-terminal-copy]");
    const status = root.querySelector("[data-terminal-copy-status]");
    if (!root || !tabs.length || !panels.length) {
      return;
    }

    function selectedPanel() {
      const tab = tabs.find((candidate) => candidate.getAttribute("aria-selected") === "true");
      const id = tab ? tab.getAttribute("data-terminal-tab") : null;
      return panels.find((panel) => panel.getAttribute("data-terminal-panel") === id) || null;
    }

    function select(tab, focus) {
      if (!tab || tabs.indexOf(tab) === -1) {
        return;
      }
      const id = tab.getAttribute("data-terminal-tab");
      for (const candidate of tabs) {
        const isSelected = candidate === tab;
        if (isSelected) {
          candidate.setAttribute("aria-selected", "true");
          candidate.tabIndex = 0;
        } else {
          candidate.setAttribute("aria-selected", "false");
          candidate.tabIndex = -1;
        }
      }
      for (const panel of panels) {
        panel.toggleAttribute("hidden", panel.getAttribute("data-terminal-panel") !== id);
      }
      if (focus) {
        tab.focus();
      }
    }

    function announce(button, label, message) {
      button.textContent = label;
      if (status) {
        status.textContent = "";
        status.textContent = message;
      }
    }

    function copy(button) {
      const panel = selectedPanel();
      const code = panel ? panel.querySelector("code") : null;
      if (!code || !navigator.clipboard || !navigator.clipboard.writeText) {
        announce(button, FAILED_LABEL, "Copy failed");
        window.setTimeout(() => announce(button, RESTING_LABEL, ""), FEEDBACK_MS);
        return;
      }
      navigator.clipboard.writeText(code.textContent || "").then(
        () => {
          announce(button, COPIED_LABEL, COPIED_LABEL);
          window.setTimeout(() => announce(button, RESTING_LABEL, ""), FEEDBACK_MS);
        },
        () => {
          announce(button, FAILED_LABEL, "Copy failed");
          window.setTimeout(() => announce(button, RESTING_LABEL, ""), FEEDBACK_MS);
        }
      );
    }

    function onKeydown(event) {
      const tab = event.target instanceof Element ? event.target.closest('[role="tab"][data-terminal-tab]') : null;
      const index = tabs.indexOf(tab);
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
      tab.setAttribute("aria-selected", tab.getAttribute("aria-selected") === "true" ? "true" : "false");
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
