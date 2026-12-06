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
