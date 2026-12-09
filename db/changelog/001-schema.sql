
CREATE TABLE flights (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    flight_number TEXT NOT NULL CHECK (flight_number <> ''),
    departure_airport TEXT NOT NULL CHECK (departure_airport <> ''),
    arrival_airport TEXT NOT NULL CHECK (arrival_airport <> ''),
    departure_time TIMESTAMPTZ NOT NULL,
    arrival_time TIMESTAMPTZ NOT NULL,
    departure_offset INTEGER NOT NULL,
    arrival_offset INTEGER NOT NULL,
    aircraft_type TEXT NOT NULL CHECK (aircraft_type <> ''),
    status TEXT NOT NULL DEFAULT 'planned',
    is_international BOOLEAN NOT NULL DEFAULT FALSE,

    CONSTRAINT uq_flight UNIQUE (flight_number, departure_time),
    CONSTRAINT chk_flight_airports
        CHECK (departure_airport <> arrival_airport),
    CONSTRAINT chk_flight_time
        CHECK (arrival_time > departure_time),
    CONSTRAINT chk_flight_status
        CHECK (status IN ('planned', 'cancelled', 'completed'))
);

CREATE TABLE pilots (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    full_name TEXT NOT NULL,
    email TEXT NOT NULL,
    license_type TEXT NOT NULL,
    license_valid_until DATE,
    medical_valid_until DATE,
    english_level INTEGER NOT NULL,
    english_valid_until DATE,

    CONSTRAINT chk_license_type
        CHECK (license_type IN ('ATPL', 'CPL')),
    CONSTRAINT chk_english_level
        CHECK (english_level BETWEEN 0 AND 6)
);

CREATE TABLE qualification_ratings (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pilot_id INTEGER NOT NULL
        REFERENCES pilots(id) ON DELETE CASCADE,
    aircraft_type TEXT NOT NULL,
    valid_until DATE
);

CREATE TABLE unavailability_periods (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pilot_id INTEGER NOT NULL
        REFERENCES pilots(id) ON DELETE CASCADE,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    reason TEXT NOT NULL,

    CONSTRAINT chk_unavailability_time
        CHECK (end_time > start_time)
);

CREATE TABLE crew_assignments (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    flight_id INTEGER NOT NULL
        REFERENCES flights(id) ON DELETE CASCADE,
    pilot_id INTEGER NOT NULL
        REFERENCES pilots(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',

    CONSTRAINT chk_crew_role
        CHECK (role IN ('captain', 'first_officer')),
    CONSTRAINT chk_crew_status
        CHECK (status IN ('active', 'cancelled'))
);

CREATE UNIQUE INDEX uq_active_flight_pilot
    ON crew_assignments (flight_id, pilot_id)
    WHERE status = 'active';

CREATE UNIQUE INDEX uq_active_flight_role
    ON crew_assignments (flight_id, role)
    WHERE status = 'active';

-- Дополнение схемы после исправления нормализации в ЛР № 3.
-- Выполняется один раз после schema.sql (в том числе для уже созданной БД).
ALTER TABLE flights
    ADD CONSTRAINT chk_flight_number_normalized
        CHECK (flight_number = upper(flight_number)
               AND flight_number !~ '^[[:space:]]|[[:space:]]$'),
    ADD CONSTRAINT chk_departure_airport_normalized
        CHECK (departure_airport = upper(departure_airport)
               AND departure_airport !~ '^[[:space:]]|[[:space:]]$'),
    ADD CONSTRAINT chk_arrival_airport_normalized
        CHECK (arrival_airport = upper(arrival_airport)
               AND arrival_airport !~ '^[[:space:]]|[[:space:]]$'),
    ADD CONSTRAINT chk_aircraft_type_normalized
        CHECK (aircraft_type !~ '^[[:space:]]|[[:space:]]$');
