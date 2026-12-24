/**
 * Палитра ApexCharts под data-bs-theme (светлая/тёмная).
 * Явный foreColor нужен: при переключении темы без перезагрузки и когда
 * theme.mode один даёт слабый контраст подписей/иконок на карточках.
 */
(function (global) {
    'use strict';

    function isDark() {
        return document.documentElement.getAttribute('data-bs-theme') === 'dark';
    }

    function colors() {
        var dark = isDark();
        return {
            mode: dark ? 'dark' : 'light',
            foreColor: dark ? '#e2e8f0' : '#334155',
            grid: dark ? 'rgba(255,255,255,0.14)' : 'rgba(15,23,42,0.14)',
            muted: dark ? '#94a3b8' : '#64748b'
        };
    }

    // Нормализует число для подписей осей: убирает хвостовые нули и
    // микроскопические значения, которые ApexCharts показывает как
    // 13.000000000000000 / 0.000000000000001. Для таких значений 0.
    function formatAxis(v) {
        if (v === undefined || v === null) return "";
        var n = Number(v);
        if (!isFinite(n)) return "";
        if (Math.abs(n) < 1e-9) return "0";
        var abs = Math.abs(n);
        var digits = abs >= 10 ? 1 : abs >= 1 ? 2 : abs >= 0.1 ? 2 : 3;
        var s = n.toFixed(digits);
        s = s.replace(/(\.\d*?)0+$/, "$1").replace(/\.$/, "");
        return s === "-0" ? "0" : s;
    }

    // Глубокая копия конфигурации с сохранением функций-форматтеров.
    // JSON.stringify/parse здесь не подходит: он теряет formatter-функции,
    // после чего оси начинают показывать длинные хвосты нулей.
    function cloneConfig(value, seen) {
        if (value === null || typeof value !== "object") return value;
        if (value instanceof Date) return new Date(value.getTime());
        seen = seen || typeof WeakMap !== "undefined" ? (seen || new WeakMap()) : null;
        if (seen && seen.has(value)) return seen.get(value);
        var out = Array.isArray(value) ? [] : {};
        if (seen) seen.set(value, out);
        Object.keys(value).forEach(function (k) { out[k] = cloneConfig(value[k], seen); });
        return out;
    }

    // Сохраняет форматтеры/минимумы/максимумы осей при смене оформления:
    // updateOptions с голым yaxis.labels заменял весь объект и терял их.
    function mergeAxisStyles(axes, color, weight) {
        function one(axis) {
            if (!axis || typeof axis !== "object") return axis;
            var out = Object.assign({}, axis);
            out.labels = Object.assign({}, axis.labels || {});
            out.labels.style = Object.assign({}, out.labels.style || {}, { colors: color });
            if (weight) out.labels.style.fontWeight = weight;
            return out;
        }
        if (Array.isArray(axes)) return axes.map(one);
        return one(axes);
    }

    /** Опции для chart/theme/grid/axes/legend/tooltip — для new ApexCharts и updateOptions. */
    function chartOpts() {
        var c = colors();
        return {
            chart: { foreColor: c.foreColor, background: 'transparent' },
            theme: { mode: c.mode },
            grid: { borderColor: c.grid },
            legend: { labels: { colors: c.foreColor } },
            tooltip: { theme: c.mode },
            xaxis: {
                labels: { style: { colors: c.foreColor } },
                axisBorder: { color: c.grid },
                axisTicks: { color: c.grid }
            },
            yaxis: { labels: { style: { colors: c.foreColor } } }
        };
    }

    var charts = [];

    function register(chart) {
        if (chart && charts.indexOf(chart) < 0) charts.push(chart);
    }

    function applyAll() {
        if (!charts.length) return;
        var c = colors();
        var opts = chartOpts();
        charts.forEach(function (ch) {
            try {
                var o = Object.assign({}, opts);
                if (ch.w && ch.w.config) {
                    if (ch.w.config.xaxis) o.xaxis = mergeAxisStyles(ch.w.config.xaxis, c.foreColor, 600);
                    if (ch.w.config.yaxis) o.yaxis = mergeAxisStyles(ch.w.config.yaxis, c.foreColor, 600);
                }
                ch.updateOptions(o, false, false);
            } catch (e) { /* ignore destroyed */ }
        });
    }

    function watch() {
        if (window.MutationObserver) {
            new MutationObserver(function (muts) {
                for (var i = 0; i < muts.length; i++) {
                    if (muts[i].attributeName === 'data-bs-theme') { applyAll(); return; }
                }
            }).observe(document.documentElement, { attributes: true, attributeFilter: ['data-bs-theme'] });
        }
    }

    global.LoadmonApexTheme = {
        isDark: isDark,
        colors: colors,
        chartOpts: chartOpts,
        formatAxis: formatAxis,
        cloneConfig: cloneConfig,
        register: register,
        applyAll: applyAll,
        watch: watch
    };
    watch();
})(window);
