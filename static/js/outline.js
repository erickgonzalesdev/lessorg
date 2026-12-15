(function () {
  function typing(el) {
    if (!el) return false;
    var tag = el.tagName;
    return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || el.isContentEditable;
  }

  function titles() {
    return Array.prototype.slice.call(document.querySelectorAll(".node-title"));
  }

  function focusAt(list, index) {
    if (!list.length) return;
    if (index < 0) index = 0;
    if (index >= list.length) index = list.length - 1;
    list[index].focus();
  }

  document.addEventListener("keydown", function (e) {
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    var el = document.activeElement;
    if (e.key === "/") {
      if (typing(el)) return;
      var q = document.getElementById("q");
      if (!q) return;
      e.preventDefault();
      q.focus();
      q.select();
      return;
    }
    if (typing(el)) return;
    var list = titles();
    var index = list.indexOf(el);
    if (e.key === "j" || e.key === "ArrowDown") {
      if (!list.length) return;
      e.preventDefault();
      focusAt(list, index < 0 ? 0 : index + 1);
      return;
    }
    if (e.key === "k" || e.key === "ArrowUp") {
      if (!list.length) return;
      e.preventDefault();
      focusAt(list, index < 0 ? list.length - 1 : index - 1);
      return;
    }
    if (!el || !el.classList || !el.classList.contains("node-title")) return;
    var row = el.closest(".node");
    if (!row) return;
    var toggle = row.querySelector(":scope > .node-row .node-toggle");
    if (e.key === "h" || e.key === "ArrowLeft") {
      e.preventDefault();
      if (toggle && toggle.getAttribute("aria-expanded") === "true") {
        toggle.click();
        return;
      }
      var crumbs = document.querySelectorAll(".crumbs a");
      if (crumbs.length) window.location = crumbs[crumbs.length - 1].href;
      return;
    }
    if (e.key === "l" || e.key === "ArrowRight") {
      e.preventDefault();
      if (toggle && toggle.getAttribute("aria-expanded") === "false") {
        toggle.click();
        return;
      }
      window.location = el.href;
    }
  });

  document.addEventListener("htmx:afterSettle", function (e) {
    var target = e.detail && e.detail.target;
    if (!target || !target.classList || !target.classList.contains("node")) return;
    var title = target.querySelector(":scope > .node-row .node-title");
    if (title) title.focus();
  });
})();
