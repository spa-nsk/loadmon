---
slug: bladesystemserverslist
title: Серверы в блейд-корзине (/sprsrv/bladesystemserverslist)
route: /sprsrv/bladesystemserverslist
kind: 193
order: page
summary: Список блейд-серверов, установленных в корзину, по слотам.
updated: 2026-12-25
---

## Назначение

Страница `/sprsrv/bladesystemserverslist/:id` показывает серверы,
установленные в блейд-корзину. Открывается из контекстного меню
`/sprsrv/bladesystemslist`.

## Таблица

Колонки: **Слот**, **Питание**, **Сервер**, **Модель**, **Серийный №**,
**CPU**, **Память, Мб**, **Контроллер управления (iLO/OA)**. Пустые слоты
показывают свободные позиции; имя/строка сервера ведёт к его карточке.
Для графического вида используйте `/sprsrv/bladesystemserverslistvisual/:id`.
