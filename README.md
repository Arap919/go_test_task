# Wallet API

REST API для чтения баланса, пополнения и списания средств. Стек: Go, PostgreSQL 17 и Docker Compose.

## Запуск

Нужны Docker и Docker Compose. Выполните из корня репозитория:

```bash
test -f config.env || cp config.env.example config.env
docker compose up --build -d
docker compose ps
```

Compose передаёт настройки из `config.env` в окружение контейнеров. Приложение подключается к PostgreSQL по `DATABASE_URL`. Внутри Compose адрес базы — `db:5432`, API на хосте доступен по `http://127.0.0.1:8080`.

При первом запуске с пустым томом PostgreSQL применяет [миграцию](migrations/001_create_wallets.up.sql) и создаёт два кошелька.

| UUID | Начальный баланс |
| --- | ---: |
| `a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11` | `1000.00` |
| `b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12` | `250.50` |

`docker compose logs app db` показывает логи сервисов. `docker compose down` останавливает контейнеры. Том с балансами сохраняется между запусками.

## API

### Получить баланс

```bash
curl -i http://127.0.0.1:8080/api/v1/wallets/a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11
```

### Изменить баланс

```bash
curl -i -X POST http://127.0.0.1:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d '{"walletId":"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11","operationType":"DEPOSIT","amount":0.10}'
```

`operationType` принимает `DEPOSIT` или `WITHDRAW`. В примерах запроса используется поле `walletId`. Сумма `amount` передаётся в основных единицах. Она должна быть положительной и содержать не больше двух цифр после десятичной точки. В Go и PostgreSQL суммы хранятся в целых минимальных единицах: `0.10` соответствует `10`.

Оба маршрута при успехе возвращают `200 OK` и объект с UUID и балансом. Для POST это баланс сразу после операции. Пример после первого пополнения на чистой базе:

```json
{"walletId":"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11","balance":"1000.10"}
```

| Статус | Код в JSON | Причина |
| --- | --- | --- |
| `400` | `invalid_request` | Некорректный UUID, JSON, тип операции или сумма |
| `404` | `wallet_not_found` | Кошелёк отсутствует |
| `409` | `insufficient_funds` | Недостаточно средств для списания |
| `500` | `internal_error` | Внутренняя ошибка |

## Конкурентные операции

PostgreSQL выполняет прибавление или вычитание в одном `UPDATE ... RETURNING`. При списании в том же запросе проверяется `balance >= amount`. При одновременных изменениях одной строки PostgreSQL на уровне `READ COMMITTED` применяет следующий запрос к обновлённому балансу и повторно проверяет условие. Ограничение `CHECK (balance >= 0)` защищает баланс на уровне таблицы.

## Тесты

Для запуска тестов на хосте нужен Go 1.26.3 или новее.

```bash
go test ./...
```

Модульные тесты используют `sqlmock` для хранилища и `httptest` для HTTP. `TestConcurrentWithdrawal` пропускается, если `TEST_DATABASE_URL` не задан. Чтобы выполнить его с отдельной базой, запустите временный контейнер:

```bash
docker run --rm -d --name wallet-api-test \
  -p 127.0.0.1:5434:5432 \
  -e POSTGRES_PASSWORD=test-only-password \
  -e POSTGRES_DB=wallet_test \
  postgres:17

docker exec wallet-api-test pg_isready -h 127.0.0.1 -U postgres -d wallet_test
```

Когда `pg_isready` покажет `accepting connections`, примените миграцию и запустите тест:

```bash
docker exec -i wallet-api-test psql -U postgres -d wallet_test \
  -v ON_ERROR_STOP=1 < migrations/001_create_wallets.up.sql

TEST_DATABASE_URL='postgres://postgres:test-only-password@127.0.0.1:5434/wallet_test?sslmode=disable' \
  go test -count=1 -run '^TestConcurrentWithdrawal$' -v ./wallets

docker stop wallet-api-test
```

Тест выполняет два конкурентных списания по `800` минимальных единиц с баланса `1000`. Ожидается один успех, один отказ из-за нехватки средств и остаток `200`.

## Нагрузочная проверка

Запустите приложение через Compose и установите [Vegeta](https://github.com/tsenart/vegeta#install). Пример отправляет запросы на пополнение **одного и того же кошелька** со скоростью 1000 запросов в секунду в течение 10 секунд. Он изменяет баланс второго стартового кошелька.

```bash
wallet_url='http://127.0.0.1:8080/api/v1/wallets/b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12'
curl -fsS "$wallet_url"

load_body=$(mktemp)
printf '%s' '{"walletId":"b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12","operationType":"DEPOSIT","amount":0.01}' > "$load_body"

printf 'POST http://127.0.0.1:8080/api/v1/wallet\nContent-Type: application/json\n\n' \
  | vegeta attack -rate=1000/s -duration=10s -timeout=5s -body="$load_body" \
  | vegeta report

rm -f "$load_body"
curl -fsS "$wallet_url"
```

В отчёте проверьте фактическую частоту отправки, число ответов `200`, отсутствие `5xx`, таймаутов и сетевых ошибок. Прирост баланса должен составить `0.01` за каждый успешный ответ. При 10 000 успешных запросах это `100.00`.
