--liquibase formatted sql

--changeset openboard:20261128100503
--comment: Unique case-insensitive Module names per Project and Work Item module lookup index.
CREATE UNIQUE INDEX ux_project_modules_project_name
    ON project_modules (project_id, lower(name));

CREATE INDEX ix_work_items_project_module
    ON work_items (project_id, module_id)
    WHERE module_id IS NOT NULL;

--rollback DROP INDEX ix_work_items_project_module;
--rollback DROP INDEX ux_project_modules_project_name;
