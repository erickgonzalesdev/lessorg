(function () {
  var placeSeed = null;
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
    moveTo(list[index]);
  }

  function firstChild(row) {
    return row.querySelector(":scope > .outline > .node > .node-row .node-title");
  }

  function parentTitle(row) {
    var parent = row.parentElement && row.parentElement.closest(".node");
    if (!parent) return null;
    return parent.querySelector(":scope > .node-row .node-title");
  }

  function linkItem(id, href, text, here) {
    var li = document.createElement("li");
    if (id) li.setAttribute("data-id", id);
    var a = document.createElement("a");
    a.href = href;
    a.textContent = text;
    if (here) {
      li.className = "here";
      a.setAttribute("aria-current", "location");
    }
    li.appendChild(a);
    return li;
  }

  function spineFrom(title) {
    var focus = title.closest(".node");
    if (!focus) return null;
    var levels = [];
    var node = focus;
    while (node) {
      var parentList = node.parentElement;
      if (!parentList) break;
      var items = [];
      Array.prototype.forEach.call(parentList.children, function (sib) {
        if (!sib.classList || !sib.classList.contains("node")) return;
        var a = sib.querySelector(":scope > .node-row .node-title");
        if (!a) return;
        items.push({
          id: sib.getAttribute("data-id"),
          title: a.textContent,
          href: a.getAttribute("href"),
          node: sib
        });
      });
      levels.unshift({items: items, node: node});
      var parent = parentList.parentElement;
      node = parent && parent.classList && parent.classList.contains("node") ? parent : null;
    }
    function render(levelIndex) {
      var level = levels[levelIndex];
      var ol = document.createElement("ol");
      ol.className = "loc";
      level.items.forEach(function (item) {
        var onPath = item.node === level.node;
        var here = item.node === focus;
        var li = linkItem(item.id, item.href, item.title, here);
        if (onPath && levelIndex + 1 < levels.length) {
          li.appendChild(render(levelIndex + 1));
        } else if (here) {
          var kids = item.node.querySelector(":scope > .outline");
          if (kids) {
            var childList = document.createElement("ol");
            childList.className = "loc";
            Array.prototype.forEach.call(kids.children, function (kid) {
              if (!kid.classList || !kid.classList.contains("node")) return;
              var ka = kid.querySelector(":scope > .node-row .node-title");
              if (!ka) return;
              childList.appendChild(linkItem(kid.getAttribute("data-id"), ka.getAttribute("href"), ka.textContent, false));
            });
            if (childList.children.length) li.appendChild(childList);
          }
        }
        ol.appendChild(li);
      });
      return ol;
    }
    return levels.length ? render(0) : null;
  }

  function showPlace(title) {
    var place = document.getElementById("place");
    if (!place || !title) return;
    var current = place.querySelector(":scope > .loc");
    if (!placeSeed && current) placeSeed = current.cloneNode(true);
    if (!placeSeed) return;
    var spine = spineFrom(title);
    if (!spine) return;
    var next = placeSeed.cloneNode(true);
    Array.prototype.forEach.call(next.querySelectorAll(".here"), function (el) {
      el.classList.remove("here");
      var link = el.querySelector(":scope > a");
      if (link) link.removeAttribute("aria-current");
    });
    var first = spine.querySelector(":scope > li");
    var id = first && first.getAttribute("data-id");
    var existing = id && next.querySelector('li[data-id="' + CSS.escape(id) + '"]');
    if (existing && existing.parentElement && existing.parentElement.classList.contains("loc")) {
      existing.parentElement.replaceWith(spine);
    }
    place.replaceChildren(next);
  }

  function moveTo(title) {
    if (!title) return;
    title.focus();
    showPlace(title);
  }

  function climb() {
    var here = document.querySelector("#place li.here");
    if (!here || !here.parentElement) return false;
    var parent = here.parentElement.closest("li");
    var link = parent && parent.querySelector(":scope > a");
    if (!link) return false;
    if (link.pathname === window.location.pathname) return false;
    window.location = link.href;
    return true;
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
        moveTo(parent);
        return;
      }
      climb();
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
        moveTo(child);
        return;
      }
      window.location = el.href;
    }
  });

  document.addEventListener("focusin", function (e) {
    var target = e.target;
    if (!target || !target.classList || !target.classList.contains("node-title")) return;
    if (!target.matches(":focus-visible")) return;
    showPlace(target);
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
        moveTo(child);
        return;
      }
    }
    var title = fresh.querySelector(":scope > .node-row .node-title");
    if (title) moveTo(title);
  });
})();
