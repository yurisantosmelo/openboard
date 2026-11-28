--liquibase formatted sql

--changeset openboard:20261128100102
--comment: Ensure Work Item due_date is on or after start_date when both are present.
ALTER TABLE work_items
    ADD CONSTRAINT ck_work_items_dates_order
        CHECK (start_date IS NULL OR due_date IS NULL OR due_date >= start_date);

--rollback ALTER TABLE work_items DROP CONSTRAINT ck_work_items_dates_order;
