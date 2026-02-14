# SalesTracker — CRUD + аналитика

## Описание
Сервис для хранения транзакций и расчёта агрегированной аналитики за период (sum/avg/count/median/p90).  
Все данные хранятся в PostgreSQL, агрегации считаются SQL‑запросами.  
HTTP‑API реализован на `ginext` (wbf), есть простой Web UI.

## Стек
- Go
- PostgreSQL
- Ginext (`github.com/wb-go/wbf/ginext`)
- SQL‑миграции (`migrations/`)

## Установка и запуск
Поднимите через Docker Compose:
```bash
docker compose up -d
```


Откройте:
- Web UI: http://localhost:8080/

## API

### CRUD транзакций
- `POST /items` — создать транзакцию  
- `GET /items` — получить список  
- `GET /items/:id` — получить по id  
- `PUT /items/:id` — обновить  
- `DELETE /items/:id` — удалить  

### Аналитика
- `GET /analytics?user_id=...&from=...&to=...`

Возвращает:
- `sum`
- `avg`
- `count`
- `median`
- `percentile_90`

### Группировка 
- `GET /analytics?user_id=...&from=...&to=...&group_by=day|week|month`

Возвращает массив бакетов с агрегацией по каждому периоду.

### Сортировка 
- `GET /items?user_id=...&sort_by=amount|occurred_at|status|type|currency&sort_dir=asc|desc`

### Экспорт CSV 
- `GET /items/export?user_id=...&from=...&to=...`

## Web UI
Интерфейс на HTML + JS:
- добавление транзакций
- таблица с фильтрами/сортировкой
- аналитика за период
