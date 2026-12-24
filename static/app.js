(function () {
  "use strict";

  var TOAST_DISPLAY_MS = 2500;
  var TOAST_FADE_MS = 300;
  var STREAM_RETRY_INITIAL_MS = 3000;
  var STREAM_RETRY_MAX_MS = 30000;

  /* -------------------------------------------------------------------- */
  /*  Toast — invoked by server ExecuteScript and local callers           */
  /* -------------------------------------------------------------------- */

  window.__showToast = showToast;

  function showToast(msg, type) {
    type = type || "success";
    var container = document.getElementById("toast-container");
    if (!container) return;
    var toast = document.createElement("div");
    toast.className = "toast toast-" + type + " show";
    toast.textContent = msg;
    container.appendChild(toast);
    setTimeout(function () {
      toast.classList.remove("show");
      setTimeout(function () {
        toast.remove();
      }, TOAST_FADE_MS);
    }, TOAST_DISPLAY_MS);
  }

  /* -------------------------------------------------------------------- */
  /*  SSE connection state indicator + offline banner                     */
  /*  DataStar dispatches 'datastar-fetch' custom events on document.     */
  /*  We listen to all events (no element filter) because:                */
  /*  - datastar-patch-elements = data flowing (green)                    */
  /*  - started = a fetch is in flight (yellow)                           */
  /*  - retries-failed = server unreachable (red + banner)               */
  /*  Button clicks also trigger these events, which is fine — they       */
  /*  prove the server is reachable.                                      */
  /* -------------------------------------------------------------------- */

  (function () {
    var indicator = document.getElementById("sse-indicator");
    var banner = document.getElementById("offline-banner");
    if (!indicator && !banner) return;

    function setSSEState(state) {
      if (indicator) {
        indicator.className = "sse-indicator " + state;
        indicator.setAttribute(
          "aria-label",
          state === "connected"
            ? "Live updates connected"
            : state === "disconnected"
              ? "Live updates disconnected"
              : "Live updates connecting",
        );
      }
      if (banner) banner.style.display = state === "disconnected" ? "flex" : "none";
    }

    window.setSSEState = setSSEState;

    document.addEventListener("datastar-fetch", function (e) {
      var type = e.detail && e.detail.type;
      if (!type) return;

      if (type === "datastar-patch-elements" || type === "datastar-patch-signals") {
        setSSEState("connected");
      } else if (type === "retrying" || type === "retries-failed") {
        setSSEState("disconnected");
      } else if (type === "started") {
        setSSEState("");
      }
    });
  })();

  /* -------------------------------------------------------------------- */
  /*  Keyboard shortcuts                                                  */
  /* -------------------------------------------------------------------- */

  function clickDataStarButton(selector) {
    var btn = document.querySelector(selector);
    if (btn && !btn.disabled) btn.click();
  }

  document.addEventListener("keydown", function (e) {
    if (
      e.target.tagName === "INPUT" ||
      e.target.tagName === "TEXTAREA" ||
      e.target.tagName === "SELECT"
    )
      return;

    if (e.key === "?") {
      e.preventDefault();
      toggleLegend();
      return;
    }

    if (e.key === "Escape") {
      toggleLegend(false);
      return;
    }

    var modeMap = {
      t: ".mode-track",
      i: ".mode-idle",
      p: ".mode-privacy",
    };
    var selector = modeMap[e.key.toLowerCase()];
    if (selector) {
      e.preventDefault();
      clickDataStarButton(selector);
      return;
    }

    if (e.key.toLowerCase() === "c") {
      e.preventDefault();
      var centerBtn = document.querySelector('[aria-label="Center camera"]');
      if (centerBtn && !centerBtn.disabled) centerBtn.click();
      return;
    }

    var ptzStep = { pan: 5, tilt: 5, zoom: 10 };
    var ptzAction = null;
    switch (e.key) {
      case "ArrowLeft":
        ptzAction = { axis: "pan", delta: -ptzStep.pan };
        break;
      case "ArrowRight":
        ptzAction = { axis: "pan", delta: ptzStep.pan };
        break;
      case "ArrowUp":
        ptzAction = { axis: "tilt", delta: ptzStep.tilt };
        break;
      case "ArrowDown":
        ptzAction = { axis: "tilt", delta: -ptzStep.tilt };
        break;
      case "+":
      case "=":
        ptzAction = { axis: "zoom", delta: ptzStep.zoom };
        break;
      case "-":
      case "_":
        ptzAction = { axis: "zoom", delta: -ptzStep.zoom };
        break;
    }
    if (!ptzAction) return;
    e.preventDefault();
    var slider = document.getElementById("slider-" + ptzAction.axis);
    if (!slider) return;
    var current = parseInt(slider.value, 10) || 0;
    var next = current + ptzAction.delta;
    var min = parseInt(slider.min, 10);
    var max = parseInt(slider.max, 10);
    next = Math.max(min, Math.min(max, next));
    /* At the limit the step changes nothing: skip the post so the camera
       is not commanded to the position it already holds. */
    if (next === current) return;
    slider.value = String(next);
    slider.dispatchEvent(new Event("input", { bubbles: true }));
  });

  /* -------------------------------------------------------------------- */
  /*  Shortcut legend toggle                                              */
  /* -------------------------------------------------------------------- */

  function toggleLegend(force) {
    var legend = document.getElementById("shortcut-legend");
    var fab = document.getElementById("shortcut-fab");
    if (!legend) return;
    var shouldShow = force !== undefined ? force : legend.hidden;
    legend.hidden = !shouldShow;
    if (fab) fab.setAttribute("aria-expanded", String(shouldShow));
  }

  (function () {
    var fab = document.getElementById("shortcut-fab");
    var closeBtn = document.getElementById("legend-close");
    if (fab) {
      fab.setAttribute("aria-expanded", "false");
      fab.addEventListener("click", function () {
        toggleLegend();
      });
    }
    if (closeBtn) {
      closeBtn.addEventListener("click", function () {
        toggleLegend(false);
      });
    }
  })();

  /* -------------------------------------------------------------------- */
  /*  Snapshot button                                                     */
  /* -------------------------------------------------------------------- */

  (function () {
    var snapshotBtn = document.getElementById("snapshot-btn");
    if (!snapshotBtn) return;

    snapshotBtn.addEventListener("click", function () {
      snapshotBtn.classList.add("flash");
      setTimeout(function () {
        snapshotBtn.classList.remove("flash");
      }, 400);

      fetch("/api/snapshot?ts=" + Date.now())
        .then(function (resp) {
          if (!resp.ok) throw new Error("HTTP " + resp.status);
          return resp.blob();
        })
        .then(function (blob) {
          if (blob.size === 0) throw new Error("empty");
          var url = URL.createObjectURL(blob);
          var a = document.createElement("a");
          a.href = url;
          a.download =
            "pixy-" + new Date().toISOString().slice(0, 19).replace(/[:T]/g, "-") + ".jpg";
          document.body.appendChild(a);
          a.click();
          a.remove();
          URL.revokeObjectURL(url);
          showToast("Snapshot saved", "success");
        })
        .catch(function () {
          showToast("Snapshot unavailable", "error");
        });
    });
  })();

  /* -------------------------------------------------------------------- */
  /*  Preview stream error recovery                                       */
  /* -------------------------------------------------------------------- */

  (function () {
    var STREAM_MAX_RETRIES = 10;
    var retryTimer = null;
    var streamRetryCount = 0;
    var streamRetryDelay = STREAM_RETRY_INITIAL_MS;
    var activeImg = null;

    function isPreviewImg(target) {
      return target && target.id === "preview-img";
    }

    function retryStateFor(img) {
      if (img === activeImg) return;
      if (retryTimer) {
        clearTimeout(retryTimer);
        retryTimer = null;
      }
      activeImg = img;
      streamRetryCount = 0;
      streamRetryDelay = STREAM_RETRY_INITIAL_MS;
    }

    // Delegated to the document so the preview image created later by a
    // DataStar morph (privacy -> tracking, offline -> online) is covered too.
    document.addEventListener(
      "load",
      function (event) {
        if (!isPreviewImg(event.target)) return;
        retryStateFor(event.target);
        streamRetryDelay = STREAM_RETRY_INITIAL_MS;
        streamRetryCount = 0;
      },
      true,
    );

    document.addEventListener(
      "error",
      function (event) {
        var img = event.target;
        if (!isPreviewImg(img)) return;
        retryStateFor(img);
        if (retryTimer) return;
        streamRetryCount++;
        let fallback, label;

        if (streamRetryCount > STREAM_MAX_RETRIES) {
          img.style.display = "none";
          fallback = document.getElementById("preview-fallback");
          if (fallback) {
            fallback.style.display = "flex";
            label = fallback.querySelector("div:last-child");
            if (label) label.textContent = "Stream unavailable \u2014 reload page to retry";
          }
          streamRetryDelay = STREAM_RETRY_INITIAL_MS;
          streamRetryCount = 0;
          return;
        }

        img.style.display = "none";
        fallback = document.getElementById("preview-fallback");
        if (fallback) {
          fallback.style.display = "flex";
          label = fallback.querySelector("div:last-child");
          if (label)
            label.textContent =
              "Reconnecting\u2026 (" + streamRetryCount + "/" + STREAM_MAX_RETRIES + ")";
        }
        var delay = streamRetryDelay;
        retryTimer = setTimeout(function () {
          retryTimer = null;
          var current = document.getElementById("preview-img");
          if (!current) return;
          current.src = "/api/stream?" + Date.now();
          current.style.display = "";
          var retryFallback = document.getElementById("preview-fallback");
          if (retryFallback) retryFallback.style.display = "none";
        }, delay);
        streamRetryDelay = Math.min(streamRetryDelay * 2, STREAM_RETRY_MAX_MS);
      },
      true,
    );
  })();

  /* -------------------------------------------------------------------- */
  /*  Relative "Last synced" refresher (issue #56, client-side time)      */
  /*  The footer span carries data-timestamp (Unix seconds); the server   */
  /*  text goes stale between broadcasts, so recompute it locally.        */
  /* -------------------------------------------------------------------- */

  (function () {
    var RELATIVE_REFRESH_MS = 30000;

    function versionSuffix(text) {
      var idx = text.lastIndexOf(" \u00b7 v");
      return idx === -1 ? "" : text.slice(idx);
    }

    function relativeLabel(elapsedSeconds) {
      if (elapsedSeconds < 10) return "just now";
      if (elapsedSeconds < 60) return elapsedSeconds + " seconds ago";
      if (elapsedSeconds < 3600)
        return Math.floor(elapsedSeconds / 60) + " minutes ago";
      if (elapsedSeconds < 86400)
        return Math.floor(elapsedSeconds / 3600) + " hours ago";
      return Math.floor(elapsedSeconds / 86400) + " days ago";
    }

    function refreshRelativeTimes() {
      var elements = document.querySelectorAll("[data-timestamp]");
      var nowSeconds = Math.floor(Date.now() / 1000);
      for (var i = 0; i < elements.length; i++) {
        var timestamp = parseInt(elements[i].getAttribute("data-timestamp"), 10);
        if (!isFinite(timestamp) || timestamp <= 0) continue;
        var elapsed = Math.max(0, nowSeconds - timestamp);
        elements[i].textContent =
          "Last synced " +
          relativeLabel(elapsed) +
          versionSuffix(elements[i].textContent);
      }
    }

    refreshRelativeTimes();
    setInterval(refreshRelativeTimes, RELATIVE_REFRESH_MS);
  })();
})();
