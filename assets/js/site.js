// Light and dark: the choice is saved, and the button names the other mode.
(function () {
  var root = document.documentElement;
  var button = document.querySelector(".theme-toggle");
  function show(theme) {
    root.dataset.theme = theme;
    button.textContent = theme === "dark" ? "Light" : "Dark";
  }
  show(root.dataset.theme || "light");
  button.addEventListener("click", function () {
    var next = root.dataset.theme === "dark" ? "light" : "dark";
    try { localStorage.setItem("theme", next); } catch (e) {}
    show(next);
  });
})();

// The tour on the home page: tabs for each kind of reader, and a screenshot
// for whichever item in the tab is picked.
(function () {
  var tabs = document.querySelectorAll(".tabs button");
  tabs.forEach(function (tab) {
    tab.addEventListener("click", function () {
      tabs.forEach(function (t) {
        var on = t === tab;
        t.setAttribute("aria-selected", on);
        document.getElementById(t.getAttribute("aria-controls")).hidden = !on;
      });
    });
  });
  document.querySelectorAll(".panel").forEach(function (panel) {
    var steps = panel.querySelectorAll(".step");
    var img = panel.querySelector(".big img");
    steps.forEach(function (step) {
      step.addEventListener("click", function () {
        steps.forEach(function (s) { s.setAttribute("aria-pressed", s === step); });
        img.src = step.dataset.img;
        img.alt = step.dataset.alt;
      });
    });
  });
})();
