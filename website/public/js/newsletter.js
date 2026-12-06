(function initNewsletter() {
  const form = document.getElementById("newsletter-form");
  if (!form) {
    return;
  }
  form.addEventListener("submit", () => {
    window.open("about:blank", "popupwindow", "scrollbars=yes,width=560,height=540");
  });
})();
