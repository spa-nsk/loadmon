// Автоматическая раскладка шкафов по сетке площадки.
// Используется всеми визуализациями, где шкафы показываются на плане:
// карта площадок, просмотр/редактор площадки, 3D-утилизация. Явно заданные
// координаты (mapX/mapY >= 0) сохраняются; шкафы без координат занимают
// свободные клетки плана, чтобы не накладываться друг на друга.
(function (global) {
    'use strict';

    function autoFill(racks, cols, rows) {
        if (!racks || !racks.length) return;
        cols = Math.max(1, Math.floor(Number(cols) || 1));
        rows = Math.max(1, Math.floor(Number(rows) || 1));

        var occupied = {};
        racks.forEach(function (r) {
            if (r && r.mapX >= 0 && r.mapY >= 0) {
                occupied[Math.round(r.mapX) + ',' + Math.round(r.mapY)] = true;
            }
        });

        var cursor = 0;
        var capacity = cols * rows;
        racks.forEach(function (r) {
            if (!r || (r.mapX >= 0 && r.mapY >= 0)) return;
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
            // но не сваливаем все оставшиеся шкафы в одну клетку.
            var extra = cursor - capacity;
            var ex = extra % cols;
            var ey = Math.floor(extra / cols);
            r.mapX = ex;
            r.mapY = ey;
            cursor++;
        });
    }

    global.LoadmonRackLayout = {
        autoFill: autoFill
    };
})(window);
