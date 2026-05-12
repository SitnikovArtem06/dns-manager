## Запуск

Сервер:

```bash
go run ./cmd/server
```

Клиент:

Один из вариантов запуска

```bash
go run ./cmd/client --action list
```

## Флаги сервера

- `--port` — порт сервера (по умолчанию `8080`)
- `--resolv-conf` — путь к `resolv.conf` (по умолчанию `/etc/resolv.conf`)


флаг `--resolv-conf` был добавлен для удобства локального тестирования



## Флаги клиента

- `--action` — действие: `list`, `add`, `remove`
- `--server` — IP DNS-сервера (обязателен для `add` и `remove`)
- `--api-url` — URL сервера (по умолчанию `http://127.0.0.1:8080`)
- `--help` — показать справку по CLI-клиенту

Примеры:

```bash
go run ./cmd/client --help
go run ./cmd/client --action list
go run ./cmd/client --action add --server 8.8.8.8
go run ./cmd/client --action remove --server 8.8.8.8
```
