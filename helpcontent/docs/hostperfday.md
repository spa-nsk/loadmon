---
slug: hostperfday
title: Загрузка хоста за текущий день (/sprsrv/hostperfday)
route: /sprsrv/hostperfday
kind: page
order: 164
summary: Графики ESXi-хоста за текущие сутки и PDF с расшифровкой.
updated: 2026-12-25
---
## Назначение

Страница `/sprsrv/hostperfday/:Vcenter/:Datacenter/:Cluster/:Host` показывает
загрузку ESXi-хоста за текущий день: CPU, память, диск (использование, IOPS,
задержки, очереди), сеть (использование, dropped/errors).

## Управление

- **Сохранить графики в PDF** — PDF со всеми графиками и расшифровкой.
- **Наведение/фокус на график** — точные значения и описание метрики.

За период используйте `/sprsrv/hostperfperiod`; для кластера — страницы
`clusterperfday`/`clusterperfperiod`.
