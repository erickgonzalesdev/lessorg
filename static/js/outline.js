(function () {
  var placePrefix = null;
  var stepIn = null;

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

  function firstChild(row) {
    return row.querySelector(":scope > .outline > .node > .node-row .node-title");
  }

  function parentTitle(row) {
    var parent = row.parentElement && row.parentElement.closest(".node");
    if (!parent) return null;
    return parent.querySelector(":scope > .node-row .node-title");
  }

  function chain(title) {
    var found = [];
    var node = title.closest(".node");
    while (node) {
      var current = node.querySelector(":scope > .node-row .node-title");
      if (current) found.unshift(current);
      node = node.parentElement ? node.parentElement.closest(".node") : null;
    }
    return found;
  }

  function sep() {
    var s = document.createElement("span");
    s.className = "sep";
    s.textContent = "/";
    return s;
  }

  function showPlace(title) {
    var place = document.getElementById("place");
    if (!place) return;
    if (!placePrefix) {
      placePrefix = Array.prototype.map.call(place.childNodes, function (n) {
        return n.cloneNode(true);
      });
    }
    place.replaceChildren();
    placePrefix.forEach(function (n) {
      place.appendChild(n.cloneNode(true));
    });
    var steps = chain(title);
    steps.forEach(function (step, i) {
      if (place.childNodes.length) place.appendChild(sep());
      if (i === steps.length - 1) {
        var here = document.createElement("span");
        here.textContent = step.textContent;
        place.appendChild(here);
        return;
      }
      var a = document.createElement("a");
      a.href = step.getAttribute("href");
      a.textContent = step.textContent;
      place.appendChild(a);
    });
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
      var parent = parentTitle(row);
      if (parent) {
        parent.focus();
        return;
      }
      var crumbs = document.querySelectorAll(".crumbs a");
      if (crumbs.length) window.location = crumbs[crumbs.length - 1].href;
      return;
    }
    if (e.key === "l" || e.key === "ArrowRight") {
      e.preventDefault();
      if (toggle && toggle.getAttribute("aria-expanded") === "false") {
        stepIn = row.id;
        toggle.click();
        return;
      }
      var child = firstChild(row);
      if (child) {
        child.focus();
        return;
      }
      window.location = el.href;
    }
  });

  document.addEventListener("focusin", function (e) {
    if (e.target && e.target.classList && e.target.classList.contains("node-title")) {
      showPlace(e.target);
    }
  });

  document.addEventListener("htmx:afterSettle", function (e) {
    var target = e.detail && e.detail.target;
    var id = stepIn;
    if (!id && target && target.id && target.classList && target.classList.contains("node")) {
      id = target.id;
    }
    var into = id && id === stepIn;
    if (into) stepIn = null;
    if (!id) return;
    var fresh = document.getElementById(id);
    if (!fresh || !fresh.classList.contains("node")) return;
    if (into) {
      var child = firstChild(fresh);
      if (child) {
        child.focus();
        return;
      }
    }
    var title = fresh.querySelector(":scope > .node-row .node-title");
    if (title) title.focus();
  });
})();
