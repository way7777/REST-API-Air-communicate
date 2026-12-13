-- У старых записей дата выдачи неизвестна. Не подменяем её вымышленной датой.
ALTER TABLE qualification_ratings
    ADD COLUMN valid_from DATE,
    ADD CONSTRAINT chk_rating_dates CHECK (valid_from <= valid_until);

ALTER TABLE crew_assignments DROP CONSTRAINT chk_crew_status;
ALTER TABLE crew_assignments ADD CONSTRAINT chk_crew_status
    CHECK (status IN ('active', 'cancelled', 'completed'));
CREATE INDEX idx_active_pilot ON crew_assignments (pilot_id, flight_id)
    WHERE status = 'active';
