# База данных — ЛР № 6

## ER-диаграмма

```mermaid
erDiagram
    flights ||--o{ crew_assignments : flight_id
    pilots ||--o{ crew_assignments : pilot_id
    pilots ||--o{ qualification_ratings : pilot_id
    pilots ||--o{ unavailability_periods : pilot_id
    flights {
        integer id PK
        text flight_number
        text departure_airport
        text arrival_airport
        timestamptz departure_time
        timestamptz arrival_time
        integer departure_offset
        integer arrival_offset
        text aircraft_type
        text status
        text departure_terminal
        boolean is_international
    }
    pilots {
        integer id PK
        text full_name
        text email
        text license_type
        date license_valid_until
        date medical_valid_until
        integer english_level
        date english_valid_until
    }
    crew_assignments {
        integer id PK
        integer flight_id FK
        integer pilot_id FK
        text role
        text status
    }
    qualification_ratings {
        integer id PK
        integer pilot_id FK
        text aircraft_type
        date valid_from
        date valid_until
    }
    unavailability_periods {
        integer id PK
        integer pilot_id FK
        timestamptz start_time
        timestamptz end_time
        text reason
    }
```

Каждое назначение относится к одному рейсу и одному пилоту. Рейс и пилот могут иметь ноль или много назначений; связь многие ко многим реализована таблицей `crew_assignments`. Собственный ID назначения сохраняется при смене роли и замене пилота. У каждого допуска и периода недоступности ровно один пилот; у пилота допускается ноль или много связанных записей. Частичные индексы ограничивают активные назначения, не запрещая хранение отменённых назначений. `AircraftRatings` формируется из `qualification_ratings`, а `PilotFlight` — из рейса и назначения, поэтому отдельные таблицы для этих производных данных не нужны.

## Словарь данных

`IDENTITY` означает `GENERATED ALWAYS AS IDENTITY`. Дефис в столбце «По умолчанию» означает отсутствие явно заданного значения. Все внешние ключи объявлены с `ON DELETE CASCADE`: сервис предварительно запрещает удаление рейса/пилота с активным назначением. Каскад очищает зависимые строки при разрешённом удалении.

### flights — рейсы

| Поле | Тип | Ключ | NULL | По умолчанию | Назначение / ограничение |
|---|---|---|---|---|---|
| id | integer | PK | нет | IDENTITY | Идентификатор рейса |
| flight_number | text | — | нет | — | Непустой номер; верхний регистр, без крайних пробелов |
| departure_airport | text | — | нет | — | Непустой код вылета, нормализован |
| arrival_airport | text | — | нет | — | Непустой код прибытия, нормализован; отличается от departure_airport |
| departure_time | timestamptz | — | нет | — | Момент вылета |
| arrival_time | timestamptz | — | нет | — | Позднее departure_time |
| departure_offset | integer | — | нет | — | Смещение вылета от UTC в секундах |
| arrival_offset | integer | — | нет | — | Смещение прибытия от UTC в секундах |
| aircraft_type | text | — | нет | — | Непустой тип ВС, без крайних пробелов |
| status | text | — | нет | planned | planned, cancelled, completed |
| departure_terminal | text | — | да | NULL | Терминал вылета (003) |
| is_international | boolean | — | нет | false | Признак международного рейса |

Уникальна пара `(flight_number, departure_time)`. PostgreSQL сравнивает `timestamptz` по моменту времени, а не по тексту. Смещения сохраняются отдельно для восстановления исходного представления времени в API и проверки даты вылета при квалификационной проверке.

### pilots — пилоты

| Поле | Тип | Ключ | NULL | По умолчанию | Назначение / ограничение |
|---|---|---|---|---|---|
| id | integer | PK | нет | IDENTITY | Идентификатор пилота |
| full_name | text | — | нет | — | ФИО |
| email | text | — | нет | — | Адрес уведомлений; в HTTP-ответ не включается |
| license_type | text | — | нет | — | ATPL или CPL |
| license_valid_until | date | — | да | NULL | Срок действия лицензии |
| medical_valid_until | date | — | да | NULL | Срок медицинского заключения |
| english_level | integer | — | нет | — | Уровень английского 0–6 |
| english_valid_until | date | — | да | NULL | Срок подтверждения языковой квалификации |

Отсутствующую дату DAO преобразует в нулевое значение `time.Time`; маппер возвращает пустую строку. Сервис отклоняет назначение при отсутствии обязательного действующего документа.

### qualification_ratings — квалификационные допуски

| Поле | Тип | Ключ | NULL | По умолчанию | Назначение / ограничение |
|---|---|---|---|---|---|
| id | integer | PK | нет | IDENTITY | Идентификатор допуска |
| pilot_id | integer | FK | нет | — | pilots.id |
| aircraft_type | text | — | нет | — | Тип воздушного судна |
| valid_from | date | — | да | NULL | Дата начала допуска. Для новых допусков обязательна в API |
| valid_until | date | — | да | NULL | Срок действия допуска |

Допускается несколько записей о допуске к одному типу ВС; сервис проверяет наличие хотя бы одного действующего допуска.

### unavailability_periods — периоды недоступности

| Поле | Тип | Ключ | NULL | По умолчанию | Назначение / ограничение |
|---|---|---|---|---|---|
| id | integer | PK | нет | IDENTITY | Идентификатор периода |
| pilot_id | integer | FK | нет | — | pilots.id |
| start_time | timestamptz | — | нет | — | Начало периода |
| end_time | timestamptz | — | нет | — | Конец, строго позже start_time |
| reason | text | — | нет | — | Причина недоступности |

### crew_assignments — назначения экипажей

| Поле | Тип | Ключ | NULL | По умолчанию | Назначение / ограничение |
|---|---|---|---|---|---|
| id | integer | PK | нет | IDENTITY | Идентификатор назначения |
| flight_id | integer | FK | нет | — | flights.id |
| pilot_id | integer | FK | нет | — | pilots.id |
| role | text | — | нет | — | captain или first_officer |
| status | text | — | нет | active | active, cancelled или completed |

Уникальные индексы `uq_active_flight_pilot` и `uq_active_flight_role` действуют только для `status = 'active'`. Они запрещают повтор пилота и занятие одной роли на одном рейсе.

## Реализация правил и проверки

| Правило | Где выполняется | Проверка |
|---|---|---|
| БП-01 | CrewServiceImpl; частичный уникальный индекс flight_id/pilot_id | TestDuplicatePilotAssignment, TestRejectedAssignmentKeepsStateAndID; TestPostgresRepositories |
| БП-02 | CrewServiceImpl.IsCrewReady; индекс flight_id/role | TestDuplicateCaptainRole, TestCrewReadiness; TestPostgresRepositories |
| БП-03 | validatePilotQualification; допустимый license_type в БД | TestPilotQualificationDocuments, TestRejectedAssignmentKeepsStateAndID; TestPostgresRepositories |
| БП-04 | validatePilotQualification; FK qualification_ratings.pilot_id | TestPilotQualificationDocuments, TestPilotWithoutAircraftRatingCannotBeAssigned |
| БП-05 | validatePilotQualification | TestPilotWithExpiredMedicalCannotBeAssigned |
| БП-06 | validatePilotAvailability; сравнение расписаний в CrewServiceImpl | TestPilotUnavailabilityPeriods, TestPilotCannotBeAssignedToOverlappingFlights |
| БП-07 | validatePilotQualification; CHECK english_level | TestInternationalFlightRequiresEnglishLevel4 |
| БП-08 | FlightServiceImpl.Create; CHECK аэропортов, времени, нормализации | TestRejectedFlightKeepsStateAndID; TestPostgresRepositories |
| БП-09 | CrewServiceImpl; FlightRepository.Cancel (транзакция) | TestCancelFlightWithActiveCrew, TestAssignmentAfterFlightCancellation; TestPostgresRepositories |
| БП-10 | сервисы FlightServiceImpl.Delete и PilotServiceImpl.Delete; FK каскад при разрешённом удалении | TestCannotDeleteFlightWithActiveCrew, TestDeletePilotWithActiveAssignment; TestPostgresRepositories |
| БП-11 | CrewNotifier после успешной записи/COMMIT | TestAssignmentCreatedNotification, TestAssignmentUpdatedNotification, TestNotificationFailureAfterAssignmentCreation |

Список содержит предназначение тестов, а не утверждение о результате их запуска. Результаты фиксируются после выполнения команд из README.

SQL-запросы чтения связанных данных находятся в `db/queries.sql`. Отрицательные SQL-проверки (FK, уникальность и CHECK) выполняет `TestPostgresRepositories` в изолированной тестовой схеме.

## Способ доступа к данным

Выбран `database/sql` с драйвером pgx (аналог JDBC). Например, `FlightServiceImpl.Create` нормализует и проверяет рейс, вызывает `FlightRepository.FindDuplicate`, затем `FlightRepository.Create`. DAO формирует параметризованный `INSERT ... RETURNING`, `scanFlight` читает столбцы и преобразует их в `model.Flight`. Контроллер возвращает прежний DTO, HTTP 201 и Location с ID из PostgreSQL. Преимущество — явный SQL и контроль транзакции; ограничение — ручное сопоставление столбцов со структурами.

## Миграции базы данных

Управление схемой базы данных осуществляется с помощью Liquibase 4.33.0.

Миграции расположены в каталоге db/changelog/:

- 001-schema.sql — создание структуры базы данных;
- 002-seed.sql — заполнение начальными данными;
- 003-terminal.sql — добавление столбца departure_terminal.
- 004-qualification.sql — начало действия допуска, проверка периода, новое состояние completed у назначения и индекс активных назначений пилота.

История выполненных миграций хранится в databasechangelog.
Таблица databasechangeloglock используется для блокировки
одновременного выполнения миграций.

При повторном запуске уже применённые миграции не выполняются.
Данные сохраняются в именованном томе Docker.

## Конкурентный доступ

На запись сервис открывает транзакцию READ COMMITTED, выполняет SELECT pg_advisory_xact_lock(41006), затем читает данные, проверяет условия и записывает изменения. Блокировка действует до COMMIT или ROLLBACK. Так исключается принятие двух конфликтующих решений в параллельных запросах API. Цена такого решения — последовательное выполнение всех изменений. От прямой записи другим клиентом SQL эта договорённость не защищает.

Чтения выполняются в транзакции REPEATABLE READ с одним снимком данных для проверки полномочий и ответа. Уведомления отправляются после COMMIT.
