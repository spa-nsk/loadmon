---
slug: clusterperfday
title: Загрузка кластера за текущий день (/sprsrv/clusterperfday)
route: /sprsrv/clusterperfday
kind: page
order: 163
summary: Графики кластера за текущие сутки и PDF с расшифровкой.
updated: 2026-12-25
---
## Назначение

Страница `/sprsrv/clusterperfday/:Vcenter/:Datacenter/:Cluster` показывает
загрузку кластера за текущий день: CPU, память, диск, сеть, задержки и
агрегаты по хостам.

## Управление

- **Сохранить графики в PDF** — сформировать PDF с графиками и разделом
  «Расшифровка графиков».
- **Наведение/фокус на график** — показать значения и подсказку по метрике.

Для исторического периода используйте `/sprsrv/clusterperfperiod`; для
отдельного хоста — `/sprsrv/hostperfday` и `/sprsrv/hostperfperiod`.
