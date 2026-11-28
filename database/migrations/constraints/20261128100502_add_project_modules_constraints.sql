--liquibase formatted sql

--changeset openboard:20261128100502
--comment: Enforce Project boundary, status values, date order, and safe Module deletion on Work Items.
ALTER TABLE project_modules
    ADD CONSTRAINT uq_project_modules_id_project UNIQUE (id, project_id),
    ADD CONSTRAINT fk_project_modules_project FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    ADD CONSTRAINT ck_project_modules_name_not_blank CHECK (btrim(name) <> ''),
    ADD CONSTRAINT ck_project_modules_status CHECK (status IN ('planned', 'in_progress', 'paused', 'completed', 'cancelled')),
    ADD CONSTRAINT ck_project_modules_dates_order CHECK (start_date IS NULL OR target_date IS NULL OR target_date >= start_date);

ALTER TABLE work_items
    ADD CONSTRAINT fk_work_items_module FOREIGN KEY (module_id, project_id) REFERENCES project_modules (id, project_id) ON DELETE SET NULL (module_id);

--rollback ALTER TABLE work_items DROP CONSTRAINT fk_work_items_module;
--rollback ALTER TABLE project_modules DROP CONSTRAINT ck_project_modules_dates_order, DROP CONSTRAINT ck_project_modules_status, DROP CONSTRAINT ck_project_modules_name_not_blank, DROP CONSTRAINT fk_project_modules_project, DROP CONSTRAINT uq_project_modules_id_project;
