---
slug: admin-imports
title: Импорт оборудования и связей (Итилиум)
route: /admin/importrackservers
routes: /admin/importblades, /admin/importbladeservers, /admin/importstorages, /admin/importtapelibraries, /admin/importnetworkequipment, /admin/importlocalities, /admin/importserversystems
kind: page
order: 158
summary: Загрузка XLSX/CSV из Итилиум для серверов, корзин, СХД, библиотек, сетей и связей.
updated: 2026-12-25
---

## Общий порядок

1. Откройте нужный пункт меню **Администрирование → Импорт**.
2. Выберите файл требуемого формата.
3. Нажмите кнопку загрузки; импорт выполняется асинхронно, прогресс и итог
   отображаются на странице/в журнале.
4. Проверьте отчёт об ошибках и при необходимости исправьте исходный файл.

## Страницы импорта

| Страница | Что импортируется |
|---|---|
| **`/admin/importrackservers`** | Rack-серверы; XLSX-выгрузка Итилиум. |
| **`/admin/importblades`** | Блейд-корзины. |
| **`/admin/importbladeservers`** | Блейд-серверы. |
| **`/admin/importstorages`** | СХД и их размещение. |
| **`/admin/importtapelibraries`** | Ленточные библиотеки. |
| **`/admin/importnetworkequipment`** | Сетевое оборудование и типы. |
| **`/admin/importlocalities`** | Справочник населённых пунктов (CSV ОКТМО). |
| **`/admin/importserversystems`** | Связи серверов с ИТ-системами (лист «1 + 1»: Label, CMDB ID); есть режим DryRun и отчёт. |

Для импорта связей серверов и ИТ-систем после загрузки проверьте отчёт/статус:
строки с ненайденным или неоднозначным сервером пропускаются с пояснением.
Все импорты доступны только администратору (`Priv == 3`).
