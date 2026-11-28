--liquibase formatted sql

--changeset openboard:20261128100101
--comment: Add optional start_date and due_date scheduling fields to Work Items for Calendar and Timeline layouts.
ALTER TABLE work_items
    ADD COLUMN start_date DATE,
    ADD COLUMN due_date   DATE;

--rollback ALTER TABLE work_items DROP COLUMN due_date, DROP COLUMN start_date;
