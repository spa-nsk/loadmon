// Автоматическая раскладка шкафов по сетке площадки.
// Используется всеми визуализациями, где шкафы показываются на плане:
// карта площадок, просмотр/редактор площадки, 3D-утилизация. Явно заданные
// координаты (mapX/mapY >= 0) сохраняются; шкафы без координат занимают
// свободные клетки плана, чтобы не накладываться друг на друга.
(function (global) {
    'use strict';

    // Ключ координаты с сохранением дробной части: редактор допускает
    // полклетки (0.5), поэтому округлять координату до целой клетки для
    // поиска дублей нельзя — иначе два реально разных шкафа считаются одним
    // и размещённый план перестраивается.
    function coordKey(x, y) {
        return Math.round(Number(x) * 1000000) / 1000000 + ',' +
            Math.round(Number(y) * 1000000) / 1000000;
    }

    function autoFill(racks, cols, rows) {
        if (!racks || !racks.length) return;
        cols = Math.max(1, Math.floor(Number(cols) || 1));
        rows = Math.max(1, Math.floor(Number(rows) || 1));

        var occupied = {};
        var keep = [];
        racks.forEach(function (r, idx) {
            if (r && r.mapX >= 0 && r.mapY >= 0) {
                var key = coordKey(r.mapX, r.mapY);
                // Два шкафа не могут физически стоять в одной клетке. Если
                // координаты продублированы (например, старые записи с 0;0),
                // первый шкаф остаётся на месте, остальные считаются
                // неразмещёнными и получают свободные клетки.
                if (!occupied[key]) {
                    occupied[key] = true;
                    keep[idx] = true;
                }
            }
        });

        var cursor = 0;
        var capacity = cols * rows;
        racks.forEach(function (r, idx) {
            if (!r || keep[idx]) return;
            while (cursor < capacity) {
                var x = cursor % cols;
                var y = Math.floor(cursor / cols);
                cursor++;
                var key = x + ',' + y;
                if (occupied[key]) continue;
                r.mapX = x;
                r.mapY = y;
                occupied[key] = true;
                return;
            }
            // Если план заполнен целиком — продолжаем сеткой за его пределами,
            // но не сваливаем все оставшиеся шкафы в одну клетку и не
            // накладываем их на уже занятые.
            var extra = cursor - capacity;
            while (true) {
                var ex = extra % cols;
                var ey = Math.floor(extra / cols);
                extra++;
                var ekey = ex + ',' + ey;
                if (occupied[ekey]) continue;
                r.mapX = ex;
                r.mapY = ey;
                occupied[ekey] = true;
                break;
            }
        });
    }

    // Есть ли у площадки осмысленный сохранённый план. Ситуация «все шкафы
    // в одной и той же точке» (например, старые записи с 0;0) считается
    // отсутствием плана: иначе площадка рисуется огромной, а шкафы сбиты в
    // один угол. Одиночный явно размещённый шкаф при остальных без координат
    // не считается отсутствием плана — его позиция сохраняется.
    function hasMeaningfulMap(racks) {
        if (!racks || !racks.length) return false;
        var placed = 0;
        var unique = {};
        racks.forEach(function (r) {
            if (r && r.mapX >= 0 && r.mapY >= 0) {
                placed++;
                unique[coordKey(r.mapX, r.mapY)] = true;
            }
        });
        if (!placed) return false;
        // Один шкаф с координатами (обычно 0;0) тоже не задаёт осмысленный
        // план площадки: иначе площадка 40×24 выглядит огромной с одним
        // шкафом в углу.
        if (placed === racks.length && Object.keys(unique).length === 1) return false;
        return true;
    }

    global.LoadmonRackLayout = {
        autoFill: autoFill,
        hasMeaningfulMap: hasMeaningfulMap
    };
})(window);
