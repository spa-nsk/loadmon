// Единые всплывающие расшифровки графиков и диаграмм.
// Любой заголовок/элемент с data-hint показывает полный текст при наведении
// или фокусе. Шаблоны отчётов могут вызвать LoadmonChartHints.attach(el, text).
(function () {
    "use strict";

    var popup = null;

    function ensurePopup() {
        if (popup) return popup;
        popup = document.createElement("div");
        popup.className = "loadmon-chart-hint-popup";
        document.body.appendChild(popup);
        return popup;
    }

    function show(el) {
        var text = el.getAttribute("data-hint");
        if (!text) return;
        var p = ensurePopup();
        p.textContent = text;
        p.style.display = "block";
        var rect = el.getBoundingClientRect();
        var pr = p.getBoundingClientRect();
        var left = Math.min(Math.max(8, rect.left), window.innerWidth - pr.width - 8);
        var top = rect.bottom + 8;
        if (top + pr.height > window.innerHeight - 8) {
            top = Math.max(8, rect.top - pr.height - 8);
        }
        p.style.left = left + "px";
        p.style.top = top + "px";
    }

    function hide() {
        if (popup) popup.style.display = "none";
    }

    function targetOf(e) {
        var t = e.target;
        if (!t || !t.closest) return null;
        return t.closest("[data-hint]");
    }

    document.addEventListener("mouseover", function (e) {
        var el = targetOf(e);
        if (el) show(el);
    });
    document.addEventListener("mouseout", function (e) {
        var el = targetOf(e);
        if (el && !(e.relatedTarget && el.contains(e.relatedTarget))) hide();
    });
    document.addEventListener("focusin", function (e) {
        var el = targetOf(e);
        if (el) show(el);
    });
    document.addEventListener("focusout", hide);
    window.addEventListener("scroll", hide, true);
    window.addEventListener("resize", hide);

    window.LoadmonChartHints = {
        attach: function (el, hint) {
            if (!el || !hint) return;
            el.setAttribute("data-hint", hint);
            el.style.cursor = "help";
            if (el.tabIndex < 0) el.tabIndex = 0;
            if (el.tagName === "H6" && !el.querySelector(".loadmon-chart-hint-icon")) {
                var icon = document.createElement("span");
                icon.className = "loadmon-chart-hint-icon";
                icon.textContent = "ⓘ";
                el.appendChild(icon);
            }
        }
    };
})();
