
-- Получение всех авиарейсов.
SELECT *
FROM flights
ORDER BY id;

-- Получение запланированных авиарейсов.
SELECT *
FROM flights
WHERE status = 'planned'
ORDER BY id;

-- Получение квалификационных допусков пилотов.
SELECT
    p.id,
    p.full_name,
    q.aircraft_type,
    q.valid_until
FROM pilots p
LEFT JOIN qualification_ratings q
    ON p.id = q.pilot_id
ORDER BY p.id, q.id;

-- Получение состава экипажей.
-- В выборке остаются рейсы без назначений.
SELECT
    f.id,
    f.flight_number,
    p.full_name,
    ca.role,
    ca.status
FROM flights f
LEFT JOIN crew_assignments ca
    ON f.id = ca.flight_id
    AND ca.status = 'active'
LEFT JOIN pilots p
    ON ca.pilot_id = p.id
ORDER BY f.id, ca.id;

-- Получение расписания первого пилота.
SELECT
    f.flight_number,
    f.departure_time,
    f.arrival_time,
    ca.role
FROM crew_assignments ca
JOIN flights f
    ON ca.flight_id = f.id
WHERE ca.pilot_id = 1
    AND ca.status = 'active'
ORDER BY f.departure_time;

-- Получение периодов недоступности.
SELECT
    p.full_name,
    u.start_time,
    u.end_time,
    u.reason
FROM pilots p
JOIN unavailability_periods u
    ON p.id = u.pilot_id
ORDER BY p.id, u.start_time;
