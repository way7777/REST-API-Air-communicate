
INSERT INTO flights (
    flight_number,
    departure_airport,
    arrival_airport,
    departure_time,
    arrival_time,
    departure_offset,
    arrival_offset,
    aircraft_type,
    status,
    is_international
)
VALUES
(
    'SU-101', 'SVO', 'KZN',
    '2026-11-15 10:00:00+03',
    '2026-11-15 11:30:00+03',
    10800, 10800,
    'Airbus A320', 'planned', FALSE
),
(
    'SU-205', 'SVO', 'AER',
    '2026-11-16 09:00:00+03',
    '2026-11-16 11:30:00+03',
    10800, 10800,
    'Boeing 737', 'planned', FALSE
),
(
    'SU-310', 'LED', 'DME',
    '2026-11-17 14:00:00+03',
    '2026-11-17 15:30:00+03',
    10800, 10800,
    'Airbus A320', 'cancelled', FALSE
);

INSERT INTO pilots (
    full_name,
    email,
    license_type,
    license_valid_until,
    medical_valid_until,
    english_level,
    english_valid_until
)
VALUES
(
    'Иванов Иван Иванович',
    'ivanov@example.com',
    'ATPL',
    '2027-12-31',
    '2027-12-31',
    4,
    '2027-12-31'
),
(
    'Петров Пётр Петрович',
    'petrov@example.com',
    'CPL',
    '2027-12-31',
    '2027-06-30',
    4,
    '2027-12-31'
),
(
    'Сидоров Алексей Сергеевич',
    'sidorov@example.com',
    'ATPL',
    '2027-12-31',
    '2026-10-01',
    3,
    '2027-12-31'
),
(
    'Смирнов Андрей Викторович',
    'smirnov@example.com',
    'ATPL',
    '2027-12-31',
    '2027-12-31',
    4,
    '2027-12-31'
);

INSERT INTO qualification_ratings (
    pilot_id, aircraft_type, valid_until
)
VALUES
    (1, 'Airbus A320', '2027-12-31'),
    (1, 'Boeing 737', '2027-12-31'),
    (2, 'Airbus A320', '2027-12-31'),
    (3, 'Boeing 737', '2027-12-31'),
    (4, 'Airbus A320', '2027-12-31');

INSERT INTO unavailability_periods (
    pilot_id, start_time, end_time, reason
)
VALUES (
    4,
    '2026-12-10 00:00:00+00',
    '2026-12-20 00:00:00+00',
    'Отпуск'
);
