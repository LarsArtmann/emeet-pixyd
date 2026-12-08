(function () {
  const STATE_CLASS = {
    idle: "lens--idle",
    tracking: "lens--tracking",
    privacy: "lens--privacy",
  };
  const STATE_TEXT = {
    idle: "Idle",
    tracking: "Tracking",
    privacy: "Privacy",
  };
  const MAX_OFFSET = 64;
  const EASE = 0.18;
  const EPSILON = 0.05;

  function setLensState(lens, state) {
    const className = STATE_CLASS[state];
    const stateText = lens.querySelector("[data-lens-state]");
    if (!className) {
      return;
    }
    lens.classList.remove("lens--idle", "lens--tracking", "lens--privacy");
    lens.classList.add(className);
    if (stateText) {
      stateText.textContent = STATE_TEXT[state];
    }
  }

  function formatDegrees(value) {
    const rounded = Math.round(value);
    return (rounded > 0 ? "+" : "") + String(rounded);
  }

  function initPointerTracking(lens) {
    const panText = lens.querySelector("[data-lens-pan]");
    const tiltText = lens.querySelector("[data-lens-tilt]");
    const motion = window.matchMedia("(prefers-reduced-motion: reduce)");
    const pointer = window.matchMedia("(hover: hover) and (pointer: fine)");
    let currentX = 0;
    let currentY = 0;
    let targetX = 0;
    let targetY = 0;
    let frame = 0;

    if (motion.matches || !pointer.matches || !panText || !tiltText) {
      return;
    }

    function render() {
      lens.style.setProperty("--lens-x", currentX.toFixed(1) + "px");
      lens.style.setProperty("--lens-y", currentY.toFixed(1) + "px");
      panText.textContent = "pan " + formatDegrees((currentX / MAX_OFFSET) * 150) + "deg";
      tiltText.textContent = "tilt " + formatDegrees((-currentY / MAX_OFFSET) * 90) + "deg";
    }

    function tick() {
      frame = 0;
      currentX += (targetX - currentX) * EASE;
      currentY += (targetY - currentY) * EASE;
      if (Math.abs(targetX - currentX) < EPSILON && Math.abs(targetY - currentY) < EPSILON) {
        currentX = targetX;
        currentY = targetY;
        render();
        return;
      }
      render();
      frame = requestAnimationFrame(tick);
    }

    function startLoop() {
      if (!frame) {
        frame = requestAnimationFrame(tick);
      }
    }

    lens.addEventListener("pointerenter", () => {
      if (motion.matches || !pointer.matches) {
        return;
      }
      setLensState(lens, "tracking");
      startLoop();
    });

    lens.addEventListener("pointermove", (event) => {
      if (motion.matches || !pointer.matches) {
        return;
      }
      const rect = lens.getBoundingClientRect();
      if (rect.width === 0 || rect.height === 0) {
        return;
      }
      let nx = ((event.clientX - rect.left) / rect.width) * 2 - 1;
      let ny = ((event.clientY - rect.top) / rect.height) * 2 - 1;
      nx = Math.max(-1, Math.min(1, nx));
      ny = Math.max(-1, Math.min(1, ny));
      let x = nx * MAX_OFFSET;
      let y = ny * MAX_OFFSET;
      const length = Math.hypot(x, y);
      if (length > MAX_OFFSET) {
        x = (x / length) * MAX_OFFSET;
        y = (y / length) * MAX_OFFSET;
      }
      targetX = x;
      targetY = y;
      startLoop();
    });

    lens.addEventListener("pointerleave", () => {
      if (motion.matches || !pointer.matches) {
        return;
      }
      targetX = 0;
      targetY = 0;
      setLensState(lens, "idle");
      startLoop();
    });
  }

  function initStepStates(section) {
    if (typeof IntersectionObserver === "undefined") {
      return;
    }
    const lens = section.querySelector("[data-lens]");
    if (!lens) {
      return;
    }
    const steps = section.querySelectorAll("[data-step-lens-state]");
    if (!steps.length) {
      return;
    }
    // Two steps can be in view at once, so the lens follows the step whose
    // center sits closest to the viewport center. It is re-evaluated when a
    // step enters or leaves the viewport and while the page scrolls.
    function updateFromViewport() {
      const middle = window.innerHeight / 2;
      let closest = null;
      let closestDistance = Infinity;
      for (const step of steps) {
        const rect = step.getBoundingClientRect();
        if (rect.bottom < 0 || rect.top > window.innerHeight) {
          continue;
        }
        const distance = Math.abs((rect.top + rect.bottom) / 2 - middle);
        if (distance < closestDistance) {
          closestDistance = distance;
          closest = step;
        }
      }
      if (!closest) {
        return;
      }
      const state = closest.getAttribute("data-step-lens-state");
      if (state === "idle" || state === "tracking" || state === "privacy") {
        setLensState(lens, state);
      }
    }

    let frame = 0;
    function scheduleUpdate() {
      if (frame) {
        return;
      }
      frame = requestAnimationFrame(() => {
        frame = 0;
        updateFromViewport();
      });
    }

    const observer = new IntersectionObserver(scheduleUpdate);
    steps.forEach((step) => observer.observe(step));
    window.addEventListener("scroll", scheduleUpdate, { passive: true });
    window.addEventListener("resize", scheduleUpdate);
    updateFromViewport();
  }

  document.querySelectorAll("[data-lens][data-lens-interactive='true']").forEach(initPointerTracking);
  document.querySelectorAll("[data-lens-steps]").forEach(initStepStates);
})();
