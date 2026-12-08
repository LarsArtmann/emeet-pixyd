(function () {
  const VENDOR = "328f";
  const ID_PATTERN = /328f:([0-9a-f]{1,4})\b/i;

  function describe(value) {
    const match = ID_PATTERN.exec(value);
    if (!match) {
      return "No EMEET device ID (328f:xxxx) in that line.";
    }
    const id = VENDOR + ":" + match[1].toLowerCase().padStart(4, "0");
    const device = window.emeetDeviceIds[id];
    if (!device) {
      return (
        id +
        " is an EMEET device emeet-pixyd does not know: it is logged as an unknown EMEET device. See the last row of the table above."
      );
    }
    if (device.family === "fixed-uvc") {
      return (
        id +
        " is the " +
        device.model +
        ": recognized, but it is a fixed-lens webcam; the standard UVC driver is all it needs."
      );
    }
    if (device.model === "Piko Dual") {
      return id + " is the " + device.model + ": controlled as experimental, not yet hardware-verified.";
    }
    return id + " is the " + device.model + ": fully controlled by emeet-pixyd.";
  }

  function initDeviceCheck() {
    const input = document.getElementById("device-check");
    const result = document.getElementById("device-check-result");
    if (!input || !result || !window.emeetDeviceIds) {
      return;
    }
    input.addEventListener("input", () => {
      const value = input.value.trim();
      result.textContent = value ? describe(value) : "";
    });
  }

  initDeviceCheck();
})();
