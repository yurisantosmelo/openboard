--liquibase formatted sql

--changeset openboard:20261128100402
--comment: Enforce Work Item ownership, uploader retention, and positive size on Attachments.
ALTER TABLE work_item_attachments
    ADD CONSTRAINT fk_work_item_attachments_work_item FOREIGN KEY (work_item_id, project_id) REFERENCES work_items (id, project_id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_work_item_attachments_uploader FOREIGN KEY (uploaded_by) REFERENCES users (id),
    ADD CONSTRAINT uq_work_item_attachments_storage_key UNIQUE (storage_key),
    ADD CONSTRAINT ck_work_item_attachments_filename_not_blank CHECK (btrim(filename) <> ''),
    ADD CONSTRAINT ck_work_item_attachments_size_positive CHECK (size_bytes > 0);

--rollback ALTER TABLE work_item_attachments DROP CONSTRAINT ck_work_item_attachments_size_positive, DROP CONSTRAINT ck_work_item_attachments_filename_not_blank, DROP CONSTRAINT uq_work_item_attachments_storage_key, DROP CONSTRAINT fk_work_item_attachments_uploader, DROP CONSTRAINT fk_work_item_attachments_work_item;
