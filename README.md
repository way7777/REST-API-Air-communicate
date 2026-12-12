# Авиасообщение (aviamess)

REST API для управления авиарейсами, пилотами и назначениями экипажей. Дисциплина «Технологии программирования», лабораторная работа № 5 — Docker, Liquibase и централизованная обработка ошибок.

## 1. Используемые технологии

Go (версия в go.mod), net/http, JSON, PostgreSQL, database/sql и pgx, Swagger UI/OpenAPI 3.0.3, testing/httptest, SMTP/TLS, Docker, Docker Compose, Liquibase, Git. Выбран непосредственный SQL через database/sql и pgx — аналог JDBC. Он позволяет явно задавать запросы, ограничения и транзакции, сохраняя модели Go. Преимущество — контроль над SQL; ограничение — ручное преобразование строк в модели.

## 2. Архитектура

HTTP Handler → Service → Repository (DAO) → PostgreSQL. DTO и мапперы отделены от доменных моделей. Сервисы выполняют бизнес-правила и получают интерфейсы DAO через конструкторы; PostgreSQL генерирует ID. Репозитории выполняют параметризованные SQL-запросы, функции scanFlight, scanPilot и scanAssignment преобразуют строки в модели. Отмена рейса и активных назначений выполняется одной транзакцией. Уведомления вызываются после успешной записи. В памяти хранятся только временные результаты чтения, а начальные данные в срезах используются только тестовыми двойниками DAO.

```text
aviamess_serv/
├── main.go, go.mod, go.sum
├── README.md
├── Dockerfile
├── .dockerignore
├── compose.yaml
├── compose.stage1.yaml
├── db/
│   ├── changelog/
│   │   ├── db.changelog-master.xml
│   │   ├── db.changelog-stage1.xml
│   │   ├── 001-schema.sql
│   │   ├── 002-seed.sql
│   │   └── 003-terminal.sql
│   └── queries.sql
├── docs/
│   ├── database.md
│   ├── api-contract.md
│   ├── openapi.yaml
│   └── test-results.md
└── internal/
    ├── model/, flight/, pilot/, crew/, mapper/
    ├── httpapi/
    ├── service/           # бизнес-правила, интерфейсы DAO
    └── repository/        # PostgreSQL, мапперы строк
        ├── memory/        # тестовые двойники
        └── postgres_test.go
```

[ER-диаграмма и словари данных](docs/database.md).

## 3. Подготовка базы, сборка и запуск без Docker

Основной способ запуска через Docker Compose описан
в разделе «Запуск в Docker Compose (ЛР № 5)».

Для альтернативного запуска нужны Go (версия в go.mod),
PostgreSQL и клиент psql.

```bash
git clone -b lab-5 https://github.com/way7777/REST-API-Air-communicate.git
cd REST-API-Air-communicate
go mod download

createdb aviamess_manual

psql -d aviamess_manual -1 -v ON_ERROR_STOP=1 -f db/changelog/001-schema.sql
psql -d aviamess_manual -1 -v ON_ERROR_STOP=1 -f db/changelog/002-seed.sql
psql -d aviamess_manual -1 -v ON_ERROR_STOP=1 -f db/changelog/003-terminal.sql

export DB_URL="postgres://$(whoami)@localhost:5432/aviamess_manual?sslmode=disable"

go build ./...
SMTP_ENABLED=false go run .
```

SQL-файлы выполняются однократно на новой пустой базе.
Используются те же SQL-файлы, что и в Liquibase.
При ручном запуске история Liquibase не создаётся.

DB_URL является обязательной переменной окружения.
Параметр sslmode=disable предназначен только для
локального учебного подключения.

API: http://localhost:8080

Swagger UI: http://localhost:8080/swagger/

Приложение не пересоздаёт схему и не сбрасывает
данные при перезапуске.


## 4. Документация Swagger UI

Интерактивная документация доступна по адресу:

http://localhost:8080/swagger/

OpenAPI-спецификация:

http://localhost:8080/openapi.yaml

Swagger UI позволяет просматривать структуры запросов
и ответов, а также выполнять HTTP-запросы непосредственно
из браузера через Try it out и Execute.

OpenAPI-спецификация встроена в приложение с помощью
механизма go:embed.

После изменения спецификации необходимо перезапустить
приложение.

Для загрузки ресурсов Swagger UI требуется доступ
к CDN jsDelivr.

## 5. Реализованные HTTP-операции

| Метод | Маршрут | Назначение |
|---|---|---|
| GET | `/api/flights` | Получить список рейсов |
| GET | `/api/flights/{id}` | Получить рейс |
| POST | `/api/flights` | Создать рейс |
| DELETE | `/api/flights/{id}` | Удалить рейс |
| PATCH | `/api/flights/{id}/cancel` | Отменить рейс |
| GET | `/api/flights/{id}/crew` | Получить состав и готовность экипажа |
| POST | `/api/flights/{id}/crew` | Назначить пилота |
| PATCH | `/api/crew/{id}` | Изменить роль пилота |
| PATCH | `/api/crew/{id}/pilot` | Заменить пилота |
| DELETE | `/api/crew/{id}` | Удалить назначение |
| GET | `/api/pilots/{id}` | Получить сведения о пилоте |
| DELETE | `/api/pilots/{id}` | Удалить пилота |
| GET | `/api/pilots/{id}/flights` | Получить рейсы пилота |

Всего реализовано 13 HTTP-операций.

## 6. Примеры использования API

### Получение списка рейсов

```bash
curl -i http://localhost:8080/api/flights
```

### Фильтрация рейсов

```bash
curl -i "http://localhost:8080/api/flights?status=planned"
```

### Создание рейса

```bash
curl -i -X POST http://localhost:8080/api/flights \
  -H "Content-Type: application/json" \
  -d '{
    "flightNumber": "SU-450",
    "departureAirport": "SVO",
    "arrivalAirport": "KZN",
    "departureTime": "2026-12-01T10:00:00+03:00",
    "arrivalTime": "2026-12-01T11:30:00+03:00",
    "aircraftType": "Airbus A320",
    "isInternational": false
  }'
```

При успешном создании возвращается HTTP 201 Created
и заголовок Location с адресом созданного рейса.

### Получение сведений о пилоте

```bash
curl -i http://localhost:8080/api/pilots/1
```

### Назначение командира воздушного судна

```bash
curl -i -X POST http://localhost:8080/api/flights/1/crew \
  -H "Content-Type: application/json" \
  -d '{"pilotId":1,"role":"captain"}'
```

### Назначение второго пилота

```bash
curl -i -X POST http://localhost:8080/api/flights/1/crew \
  -H "Content-Type: application/json" \
  -d '{"pilotId":2,"role":"first_officer"}'
```

### Получение состава экипажа

```bash
curl -i http://localhost:8080/api/flights/1/crew
```

Поле ready показывает готовность экипажа.

### Получение расписания пилота

```bash
curl -i http://localhost:8080/api/pilots/1/flights
```

### Замена пилота

```bash
curl -i -X PATCH http://localhost:8080/api/crew/1/pilot \
  -H "Content-Type: application/json" \
  -d '{"pilotId":4}'
```

### Изменение роли пилота

```bash
curl -i -X PATCH http://localhost:8080/api/crew/1 \
  -H "Content-Type: application/json" \
  -d '{"role":"first_officer"}'
```

Изменение роли допускается при отсутствии конфликтов
и соответствии пилота квалификационным требованиям.

### Отмена рейса

```bash
curl -i -X PATCH http://localhost:8080/api/flights/1/cancel
```

### Удаление назначения

```bash
curl -i -X DELETE http://localhost:8080/api/crew/1
```

### Удаление пилота

```bash
curl -i -X DELETE http://localhost:8080/api/pilots/1
```

### Удаление рейса

```bash
curl -i -X DELETE http://localhost:8080/api/flights/1
```

Результаты запросов зависят от текущего состояния
хранилища и ранее выполненных операций.

## 7. Бизнес-правила

В сервисном слое реализованы следующие бизнес-правила,
определённые в лабораторной работе № 1:

- БП-01. Запрещено повторное активное назначение
  одного пилота на один рейс.
- БП-02. Готовый экипаж состоит из одного командира
  воздушного судна и одного второго пилота.
  Неполный экипаж допускается.
- БП-03. Пилот должен иметь действующую лицензию,
  соответствующую назначаемой роли.
- БП-04. Пилот должен иметь действующий
  квалификационный допуск к типу воздушного судна.
- БП-05. Медицинское заключение должно быть
  действительным на дату вылета.
- БП-06. Запрещены пересечения активных назначений
  и периодов недоступности пилота.
- БП-07. Для международных рейсов требуется
  ICAO English Level не ниже 4 и действующее
  подтверждение языковой квалификации.
- БП-08. Аэропорты вылета и прибытия должны
  различаться, а время прибытия должно быть
  позже времени вылета.
- БП-09. Назначение разрешено только на
  запланированный рейс. При отмене рейса
  активные назначения прекращаются.
- БП-10. Удаление пилота или рейса запрещено
  при наличии активных назначений.
- БП-11. При создании, изменении и удалении
  назначения вызывается механизм уведомлений.

Дополнительно проверяются обязательные поля,
корректность идентификаторов и отсутствие
дубликатов рейсов по номеру и времени вылета.

При замене пилота первоначальное назначение
сохраняется, если новый кандидат не прошёл проверки.

При успешной замене сохраняются идентификатор
назначения, роль и идентификатор рейса.

## 8. Уведомления

Поддерживаются две реализации CrewNotifier:

- LogCrewNotifier — журналирование событий.
- EmailCrewNotifier — отправка писем по SMTP.

По умолчанию используется журналирование.

Для включения SMTP используются переменные окружения:

| Переменная | Назначение |
|---|---|
| SMTP_ENABLED | Включение SMTP: true |
| SMTP_HOST | Адрес SMTP-сервера |
| SMTP_PORT | Порт SMTP-сервера |
| SMTP_USERNAME | Имя пользователя |
| SMTP_PASSWORD | Пароль приложения |
| SMTP_FROM | Адрес отправителя |
| SMTP_TO | Необязательный демонстрационный получатель |

Если SMTP_TO заполнен, все письма направляются
на указанный демонстрационный адрес.

Если SMTP_TO не заполнен, получатель определяется
по email назначенного пилота.

Пример конфигурации для Яндекс Почты:

```dotenv
SMTP_ENABLED=true
SMTP_HOST=smtp.yandex.ru
SMTP_PORT=465
SMTP_USERNAME=your-email@yandex.ru
SMTP_PASSWORD=your-app-password
SMTP_FROM=your-email@yandex.ru
SMTP_TO=your-email@yandex.ru
```

Загрузка настроек из локального файла .env:

```bash
set -a
source .env
set +a
# DB_URL должен быть задан, как описано в разделе 3.
go run .
```

Файл .env с учётными данными не должен попадать
в репозиторий.

Реальная отправка SMTP ранее проверена в
демонстрационном режиме для создания, изменения
роли и удаления назначения.

Персональный выбор получателя проверяется
автоматическими тестами. Для реальной персональной
доставки необходимо заменить демонстрационные
адреса пилотов действующими адресами.

В соответствии с НФТ-05 при сбое отправки
уведомления основная операция не отменяется.
Изменения сохраняются, ошибка записывается в журнал.

## 9. Тестирование

Модульные и HTTP-тесты не требуют PostgreSQL: сервисы получают тестовые двойники DAO через конструкторы. Интеграционный тест TestPostgresRepositories проверяет настоящий PostgreSQL; без TEST_DB_URL он пропускается. Для него создайте отдельную БД:

```bash
createdb aviamess_test
export TEST_DB_URL="postgres://$(whoami)@localhost:5432/aviamess_test?sslmode=disable"
go test ./... -count=1
go test ./internal/repository -run '^TestPostgresRepositories$' -v -count=1
go vet ./...
```

Интеграционный тест принимает только БД `aviamess_test`, создаёт внутри неё отдельную схему, загружает миграции 001, 002 и 003 из db/changelog/, проверяет чтение/запись, связи, отказы и транзакцию отмены, затем удаляет только эту тестовую схему. Рабочая БД `aviamess` не затрагивается. Проверочные запросы для ручного запуска: `psql -d aviamess_manual -f db/queries.sql`.

Для демонстрации сохранности создайте рейс через Swagger, запишите полученный Location, выполните GET, остановите только Go-приложение и запустите его с прежним DB_URL. GET по тому же Location должен вернуть тот же ID и значения. Для повторного создания того же рейса ожидается 409.


### Интеграционное тестирование на PostgreSQL из Compose

При запущенном сервисе db однократно создайте тестовую БД:

```bash
docker compose exec db psql -U aviamess_app -d aviamess \
  -c "CREATE DATABASE aviamess_test;"
```

Если база уже существует, повторно создавать её не нужно.

```bash
export TEST_DB_URL="postgres://aviamess_app:aviamess_local@localhost:5433/aviamess_test?sslmode=disable"

go test ./internal/repository -v -count=1
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
```

Интеграционный тест использует SQL-файлы из changelog,
не дублируя схему базы данных.

На контрольном запуске обнаружено 88 тестовых функций.
Повторная проверка после исправлений 12 декабря 2026 года
завершилась успешно.


## 10. Документация

- [ER-диаграмма, словари данных, правила](docs/database.md)
- [HTTP-контракт](docs/api-contract.md)
- [OpenAPI](docs/openapi.yaml)
- [Результаты тестирования ЛР № 5 и предыдущих этапов](docs/test-results.md)

## 11. Ограничения

Учебный прототип: одна запущенная копия приложения; последовательная обработка запросов в одном процессе защищает многошаговые проверки и изменения, но не обеспечивает координацию нескольких экземпляров и сторонних записей SQL. На уровне БД действуют PK, FK, CHECK и частичные уникальные индексы. Сервис проверяет межтабличные бизнес-правила и ограничения удаления. PostgreSQL допускает пропуски ID (в частности, при отказе INSERT); ID не переиспользуются при обычном удалении. Каскадное удаление удаляет связанные отменённые назначения при удалении рейса/пилота. Авторизация и разграничение прав не реализованы. Нет расчёта полного рабочего времени, резервных экипажей, продажи билетов и оплат. Повторная отправка уведомлений отсутствует; реальная персональная SMTP-доставка не подтверждена.

## 12. Репозиторий и автор

https://github.com/way7777/REST-API-Air-communicate — ветка lab-5.

Зиядханов А. З., группа ДСН-31. Дисциплина: «Технологии программирования».

## Запуск в Docker Compose (ЛР № 5)

Нужны Docker Desktop с Docker Compose v2 и свободные
порты 8080 и 5433.

```bash
git clone -b lab-5 https://github.com/way7777/REST-API-Air-communicate.git
cd REST-API-Air-communicate

docker compose up --build -d
docker compose ps -a
```

Ожидаемое состояние контейнеров:

- db — healthy;
- liquibase — Exited (0);
- app — Up.

Swagger UI: http://localhost:8080/swagger/

PostgreSQL: localhost:5433, БД aviamess,
роль aviamess_app.

Пароль указан в compose.yaml и предназначен
для локального учебного использования.

### История миграций

```bash
docker compose exec db psql -U aviamess_app -d aviamess \
  -c "SELECT id, author, orderexecuted FROM databasechangelog ORDER BY orderexecuted;"
```

### Воспроизведение обновления схемы на новом томе

Сначала остановите основной проект, чтобы освободить
порты 8080 и 5433:

```bash
docker compose stop
```

Используйте отдельный проект aviamess-check
с новым, ранее не использовавшимся томом.

#### Этап 1. Начальная схема

```bash
docker compose -p aviamess-check -f compose.yaml -f compose.stage1.yaml up --build -d

docker compose -p aviamess-check logs liquibase
```

Liquibase применяет миграции 001 и 002.

Создайте контрольный рейс через Swagger UI
или следующим запросом:

```bash
curl -i -X POST http://localhost:8080/api/flights \
  -H "Content-Type: application/json" \
  -d '{
    "flightNumber": "SU-600",
    "departureAirport": "SVO",
    "arrivalAirport": "LED",
    "departureTime": "2026-12-26T10:00:00+03:00",
    "arrivalTime": "2026-12-26T12:00:00+03:00",
    "aircraftType": "Airbus A320",
    "isInternational": false
  }'
```

Ожидается HTTP 201 Created.
Запомните заголовок Location, например /api/flights/4.
Выполните GET по полученному адресу.

#### Этап 2. Обновление схемы

```bash
docker compose -p aviamess-check up --build -d

docker compose -p aviamess-check logs liquibase
```

Применяется только миграция 003.
Ранее выполненные миграции повторно не запускаются.

Повторите GET по сохранённому Location.
Ожидается HTTP 200 и прежние значения полей.

Проверьте сохранность записи:

```bash
docker compose -p aviamess-check exec db psql -U aviamess_app -d aviamess \
  -c "SELECT id, flight_number, departure_terminal FROM flights WHERE flight_number = 'SU-600';"
```

Ранее созданный рейс сохраняется, а новый столбец
departure_terminal содержит NULL.

#### Этап 3. Повторный запуск

```bash
docker compose -p aviamess-check down
docker compose -p aviamess-check up -d

docker compose -p aviamess-check logs liquibase
```

Ожидается сообщение Database is up to date.
Все три миграции остаются в истории.
Контрольный рейс сохраняется.

#### Завершение демонстрации

```bash
docker compose -p aviamess-check down
docker compose up -d
```

Команда docker compose down сохраняет именованный том.
Команда docker compose down -v удаляет том вместе с данными.

### Централизованная обработка ошибок

Ошибки сервисного слоя обрабатываются функцией
handleError в internal/httpapi/errors.go.

Модель ApiError содержит единственное поле message.

Используются HTTP-статусы 400, 404, 409, 422 и 500.
При внутренних ошибках технические подробности
записываются в журнал, но не передаются клиенту.
