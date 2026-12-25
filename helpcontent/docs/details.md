---
slug: details
title: Графики загрузки по данным report (/details)
route: /details
kind: 183
order: page
summary: Старые графики загрузки сервера по данным таблицы report за месяц/весь период/фильтр.
updated: 2026-12-25
---

## Назначение

Маршрут `/details/:Mode/:ServerName` показывает графики загрузки сервера по
данным таблицы `report` (исторический отчёт).

## Режимы

| Режим | Что означает |
|---|---|
| `/details/month/:Name` | Последний месяц. |
| `/details/all/:Name` | Весь период. |
| `/details/filter/:Name` | Период из фильтра, сохранённого в сессии. |

Пункты доступны в контекстном меню `view2` для внешних облачных серверов
(Type=3). Для ВМ используйте `/sprsrv/vmperfday`/`vmperfperiod`, для серверов
с Zabbix — `/sprsrv/zabbixperfperiod/:id`.
