--liquibase formatted sql

--changeset openboard:20261128100202
--comment: Enforce Project boundary and formatting constraints on Labels and Work Item Labels.
ALTER TABLE project_labels
    ADD CONSTRAINT uq_project_labels_id_project UNIQUE (id, project_id),
    ADD CONSTRAINT fk_project_labels_project FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
    ADD CONSTRAINT ck_project_labels_name_not_blank CHECK (btrim(name) <> ''),
    ADD CONSTRAINT ck_project_labels_color_hex CHECK (color ~ '^#[0-9a-f]{6}$');

ALTER TABLE work_item_labels
    ADD CONSTRAINT fk_work_item_labels_work_item FOREIGN KEY (work_item_id, project_id) REFERENCES work_items (id, project_id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_work_item_labels_label FOREIGN KEY (label_id, project_id) REFERENCES project_labels (id, project_id) ON DELETE CASCADE;

--rollback ALTER TABLE work_item_labels DROP CONSTRAINT fk_work_item_labels_label, DROP CONSTRAINT fk_work_item_labels_work_item;
--rollback ALTER TABLE project_labels DROP CONSTRAINT ck_project_labels_color_hex, DROP CONSTRAINT ck_project_labels_name_not_blank, DROP CONSTRAINT fk_project_labels_project, DROP CONSTRAINT uq_project_labels_id_project;
