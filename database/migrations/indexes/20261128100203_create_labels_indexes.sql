--liquibase formatted sql

--changeset openboard:20261128100203
--comment: Unique case-insensitive Label names per Project and reverse lookup index for filtering Work Items by Label.
CREATE UNIQUE INDEX ux_project_labels_project_name
    ON project_labels (project_id, lower(name));

CREATE INDEX ix_work_item_labels_label_id
    ON work_item_labels (label_id, work_item_id);

--rollback DROP INDEX ix_work_item_labels_label_id;
--rollback DROP INDEX ux_project_labels_project_name;
