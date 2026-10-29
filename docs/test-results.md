
# Результаты проверки REST API

## Лабораторная работа № 2

Проект: «Авиасообщение»

Проверка выполнена локально с помощью curl.

## Проверка HTTP-запросов

| № | Запрос | Ожидаемый результат | Фактический результат |
|---|---|---|---|
| 1 | GET /api/flights | 200 OK, список из 3 рейсов | 200 OK, 3 рейса |
| 2 | GET /api/flights?status=planned | 200 OK, 2 рейса | 200 OK, 2 рейса |
| 3 | GET /api/flights?status=unknown | 200 OK, пустой массив [] | 200 OK, [] |
| 4 | GET /api/flights/2 | 200 OK, рейс с ID 2 | 200 OK, рейс с ID 2 |
| 5 | GET /api/flights/999 | 404 Not Found | 404 Not Found |
| 6 | GET /api/flights/abc | 400 Bad Request | 400 Bad Request |

## Использованные команды

```bash
curl -i http://localhost:8080/api/flights
curl -i "http://localhost:8080/api/flights?status=planned"
curl -i "http://localhost:8080/api/flights?status=unknown"
curl -i http://localhost:8080/api/flights/2
curl -i http://localhost:8080/api/flights/999
curl -i http://localhost:8080/api/flights/abc
```

## Проверка сборки и запуска

Команда сборки:

```bash
go build -o aviamess .
```

Команда запуска:

```bash
./aviamess
```

Результат: приложение успешно собирается и запускается, HTTP-сервер принимает запросы на порту 8080.

## Вывод

Все шесть проверок HTTP-запросов завершились успешно. Реализованы получение списка авиарейсов, фильтрация по статусу и получение авиарейса по идентификатору. Некорректные и отсутствующие идентификаторы обрабатываются с соответствующими HTTP-статусами.





## Проверка запуска из нового клона GitHub

Репозиторий: way7777/REST-API-Air-communicate

Проверяемая ветка: lab-2

Выполненные команды:

```bash
git clone --branch lab-2 https://github.com/way7777/REST-API-Air-communicate.git aviamess-check
cd aviamess-check
go build -o aviamess .
./aviamess
```

Проверочный запрос:

```bash
curl -i http://localhost:8080/api/flights/2
```

Ожидаемый результат: HTTP 200 OK и JSON с авиарейсом ID 2.

Фактический результат: HTTP 200 OK, данные авиарейса успешно получены.

Вывод: проект успешно клонируется, собирается и запускается без изменения исходного кода.
