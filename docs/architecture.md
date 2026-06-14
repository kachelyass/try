# marketplace-integration-service

Учебный сервис показывает production-подход без претензии на готовность к нагрузке реального маркетплейса.

## Назначение

Сервис стоит между внешними marketplace adapters, внутренним `order-service` и пользовательской диагностикой:

- связывает внешний заказ с заказом CRM;
- хранит текущее состояние синхронизации;
- нормализует ошибки внешних адаптеров;
- делает операции идемпотентными через Redis;
- публикует доменные события в Redpanda через Kafka-compatible protocol;
- открывает gRPC API для внутренних сервисов и REST API для админки.

## Порты

- REST: `:8080`
- gRPC: `:9090`
- Prometheus metrics: `:9100`
- pprof: `:6060`
- Grafana: `:3000`
- Kibana: `:5601`

## REST примеры

```bash
curl -X POST http://localhost:8080/admin/v1/order-links \
  -H 'Content-Type: application/json' \
  -d '{
    "idempotency_key": "ozon-42-link-v1",
    "marketplace": "ozon",
    "external_order_id": "ozon-42",
    "crm_order_id": "crm-100500",
    "actor": "order-service"
  }'
```

```bash
curl -X POST http://localhost:8080/admin/v1/sync-failures \
  -H 'Content-Type: application/json' \
  -d '{
    "idempotency_key": "wb-77-fail-v1",
    "marketplace": "wildberries",
    "external_order_id": "wb-77",
    "raw_error": "adapter deadline exceeded",
    "actor": "adapter-wb"
  }'
```

```bash
curl http://localhost:8080/admin/v1/sync-states/ozon/ozon-42
```

## Production-подходи, которые здесь показаны

- `internal/service`: use-case слой не зависит от transport/storage.
- `internal/storage/postgres`: транзакционное обновление связи и sync state через `pgxpool`.
- `internal/idempotency`: replay результата по ключу идемпотентности.
- `internal/kafka`: публикация событий через Sarama в Kafka-compatible broker Redpanda.
- `internal/transport/rest`: внешний API админки с нормализованным error envelope.
- `internal/transport/grpc`: внутренний API для сервисов.
- `slog`: структурные JSON-логи для ELK.
- `prometheus`: метрики latency/rate по операциям.
- `net/http/pprof`: runtime-профили.
- `testify/mock`: unit-тесты и моки интерфейсов.

## Запуск

```bash
make up
make test
```

Для локального запуска приложения с инфраструктурой из Docker используй Redpanda broker `localhost:19092` из `config/local.yaml`.
