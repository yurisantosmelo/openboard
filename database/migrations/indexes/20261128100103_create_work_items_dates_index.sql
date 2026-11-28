--liquibase formatted sql

--changeset openboard:20261128100103
--comment: Index Work Items by due_date inside a Project for Calendar and date-range filtering.
CREATE INDEX ix_work_items_project_due_date
    ON work_items (project_id, due_date)
    WHERE due_date IS NOT NULL;

--rollback DROP INDEX ix_work_items_project_due_date;
