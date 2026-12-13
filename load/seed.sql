-- ЛР6. Воспроизводимое учебное расписание, 25 пар аэропортов × 40 дней.
-- Запуск через sh scripts/lab6.sh load. Вся замена выполняется одной транзакцией.
BEGIN;
SET LOCAL TIME ZONE 'UTC';
SET LOCAL lock_timeout = '10s';
SELECT pg_advisory_xact_lock(41006);
LOCK TABLE flights, crew_assignments IN SHARE ROW EXCLUSIVE MODE;

-- Время условное. Смещения от UTC в часах для зимнего расписания.
-- Для каждого направления указано базовое время в пути в минутах.
CREATE TEMP TABLE lab6_schedule ON COMMIT DROP AS
WITH pairs(n, a, b, za, zb, minutes, abroad) AS (
    VALUES
    ( 0,'SVO','LED',3,3, 90,false),
    ( 1,'KZN','AER',3,3,205,false),
    ( 2,'DME','ASF',3,4,160,false),
    ( 3,'UFA','LED',5,3,175,false),
    ( 4,'VKO','IST',3,3,295,true),
    ( 5,'KUF','SVO',4,3,110,false),
    ( 6,'MRV','LED',3,3,250,false),
    ( 7,'DME','SVX',3,5,145,false),
    ( 8,'MCX','VKO',3,3,185,false),
    ( 9,'MSQ','SVO',3,3, 90,true),
    (10,'LED','KZN',3,3,125,false),
    (11,'GOJ','AER',3,3,210,false),
    (12,'DME','UFA',3,5,125,false),
    (13,'SVX','LED',5,3,175,false),
    (14,'SVO','EVN',3,4,210,true),
    (15,'KGD','SVO',2,3,165,false),
    (16,'LED','ARH',3,3,100,false),
    (17,'VKO','MRV',3,3,200,false),
    (18,'AER','KUF',3,4,195,false),
    (19,'GYD','DME',4,3,200,true),
    (20,'SVO','MMK',3,3,155,false),
    (21,'LED','KGD',3,2,110,false),
    (22,'MCX','KZN',3,3,145,false),
    (23,'SVO','PEE',3,5,135,false),
    (24,'VKO','TAS',3,5,240,true)
), slots AS (
    SELECT d, k, 25*d+k+1 AS seq, p.*,
           (d+n)%2 = 0 AS forward
    FROM generate_series(0,39) AS days(d)
    CROSS JOIN generate_series(0,24) AS times(k)
    JOIN pairs p ON p.n = (k+7*d)%25
), routes AS (
    SELECT seq, d, k, n, abroad,
        CASE WHEN forward THEN a ELSE b END AS src,
        CASE WHEN forward THEN b ELSE a END AS dst,
        CASE WHEN forward THEN za ELSE zb END AS zdep,
        CASE WHEN forward THEN zb ELSE za END AS zarr,
        minutes + 5*((d+2*n)%5-2) AS duration
    FROM slots
), departures AS (
    SELECT *, timestamptz '2027-01-01 06:00:00+00'
        + make_interval(days=>d, hours=>-zdep, mins=>35*k+5*((7*d)%19)) AS dep
    FROM routes
)
SELECT seq, 'LAB6-' || lpad(seq::text,4,'0') AS flight_number,
    src AS departure_airport, dst AS arrival_airport, dep AS departure_time,
    dep + make_interval(mins=>duration) AS arrival_time,
    3600*zdep AS departure_offset, 3600*zarr AS arrival_offset,
    CASE WHEN (d+n/2)%4 IN (0,1) THEN 'Airbus A320' ELSE 'Boeing 737' END AS aircraft_type,
    abroad AS is_international
FROM departures;
ALTER TABLE lab6_schedule ADD PRIMARY KEY (flight_number);

DO $$
DECLARE
    found_rows int;
    exact_rows int;
    changed_rows int;
BEGIN
    IF (SELECT count(*) FROM lab6_schedule) <> 1000 THEN
        RAISE EXCEPTION 'Ошибка генерации расписания';
    END IF;
    SELECT count(*), count(DISTINCT f.flight_number)
    INTO found_rows, exact_rows
    FROM flights f JOIN lab6_schedule s USING(flight_number);
    IF found_rows = 0 THEN
        INSERT INTO flights(flight_number,departure_airport,arrival_airport,
                            departure_time,arrival_time,departure_offset,arrival_offset,
                            aircraft_type,is_international)
        SELECT flight_number,departure_airport,arrival_airport,
               departure_time,arrival_time,departure_offset,arrival_offset,
               aircraft_type,is_international
        FROM lab6_schedule ORDER BY seq;
        RAISE NOTICE 'Добавлено 1000 учебных рейсов';
    ELSE
        IF found_rows <> 1000 OR exact_rows <> 1000 THEN
            RAISE EXCEPTION 'Неполный набор LAB6 или повтор номера. Отмена без потери данных';
        END IF;
        -- Не затираем вручную изменённые строки. Для перехода разрешён только
        -- точный исходный шаблон, включая обе даты, статус и отсутствие экипажа.
        IF EXISTS (
            SELECT FROM flights f JOIN lab6_schedule s USING(flight_number)
            WHERE f.status <> 'planned' OR f.departure_terminal IS NOT NULL OR
            (ROW(f.departure_airport,f.arrival_airport,f.departure_time,f.arrival_time,
                 f.departure_offset,f.arrival_offset,f.aircraft_type,f.is_international)
              IS DISTINCT FROM
             ROW(s.departure_airport,s.arrival_airport,s.departure_time,s.arrival_time,
                 s.departure_offset,s.arrival_offset,s.aircraft_type,s.is_international)
             AND (NOT (f.departure_airport='SVO' AND f.arrival_airport='LED'
                  AND f.departure_time = timestamptz '2027-01-01 08:00+03'+s.seq*interval '1 hour'
                  AND f.arrival_time = timestamptz '2027-01-01 09:30+03'+s.seq*interval '1 hour'
                  AND f.departure_offset=10800 AND f.arrival_offset=10800
                  AND f.aircraft_type='Airbus A320' AND NOT f.is_international)
                  OR EXISTS (SELECT FROM crew_assignments c WHERE c.flight_id=f.id)))
        ) THEN
            RAISE EXCEPTION 'Обнаружены правки или назначения на изменяемых рейсах LAB6. Обновление отменено';
        END IF;
        UPDATE flights f SET
            departure_airport=s.departure_airport, arrival_airport=s.arrival_airport,
            departure_time=s.departure_time, arrival_time=s.arrival_time,
            departure_offset=s.departure_offset, arrival_offset=s.arrival_offset,
            aircraft_type=s.aircraft_type, is_international=s.is_international
        FROM lab6_schedule s
        WHERE f.flight_number=s.flight_number
          AND ROW(f.departure_airport,f.arrival_airport,f.departure_time,f.arrival_time,
                  f.departure_offset,f.arrival_offset,f.aircraft_type,f.is_international)
            IS DISTINCT FROM
              ROW(s.departure_airport,s.arrival_airport,s.departure_time,s.arrival_time,
                  s.departure_offset,s.arrival_offset,s.aircraft_type,s.is_international);
        GET DIAGNOSTICS changed_rows = ROW_COUNT;
        RAISE NOTICE 'Обновлено рейсов LAB6: %. Прежние ID сохранены',changed_rows;
    END IF;
END $$;

CREATE TEMP VIEW lab6_check AS
SELECT f.id, f.flight_number, f.departure_airport, f.arrival_airport,
       ((f.departure_time AT TIME ZONE 'UTC') + make_interval(secs=>f.departure_offset))::date AS local_day,
       f.departure_time, f.arrival_time, f.aircraft_type, f.is_international
FROM flights f JOIN lab6_schedule s USING(flight_number);
DO $$
BEGIN
    IF (SELECT count(*) FROM lab6_check) <> 1000
       OR (SELECT count(DISTINCT (departure_airport,arrival_airport)) FROM lab6_check) <> 50
       OR (SELECT count(DISTINCT local_day) FROM lab6_check) <> 40
       OR EXISTS (SELECT FROM lab6_check GROUP BY departure_airport,arrival_airport,local_day HAVING count(*) > 1)
       OR EXISTS (SELECT FROM lab6_check GROUP BY local_day HAVING count(*) <> 25)
       OR EXISTS (SELECT FROM lab6_check GROUP BY departure_airport,arrival_airport HAVING count(*) <> 20)
       OR EXISTS (SELECT FROM lab6_check WHERE arrival_time<=departure_time OR departure_airport=arrival_airport)
    THEN
        RAISE EXCEPTION 'Контроль распределения рейсов не пройден. Изменения отменены';
    END IF;
    IF EXISTS (
        SELECT FROM flights
        GROUP BY departure_airport, arrival_airport,
          ((departure_time AT TIME ZONE 'UTC') + make_interval(secs=>departure_offset))::date
        HAVING count(*) > 50
    ) THEN
        RAISE EXCEPTION 'В базе более 50 рейсов на одно направление и дату. Изменения отменены';
    END IF;
END $$;
SELECT count(*) AS flights, count(DISTINCT (departure_airport,arrival_airport)) AS routes,
       count(DISTINCT local_day) AS days, count(*) FILTER(WHERE is_international) AS international,
       (SELECT max(cnt) FROM (SELECT count(*) AS cnt FROM lab6_check
         GROUP BY departure_airport,arrival_airport,local_day) g) AS max_per_route_day
FROM lab6_check;
DROP VIEW lab6_check;
COMMIT;
