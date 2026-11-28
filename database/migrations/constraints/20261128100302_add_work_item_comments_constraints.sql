--liquibase formatted sql

--changeset openboard:20261128100302
--comment: Enforce Work Item ownership, User authorship retention, and non-blank Comment body.
ALTER TABLE work_item_comments
    ADD CONSTRAINT fk_work_item_comments_work_item FOREIGN KEY (work_item_id, project_id) REFERENCES work_items (id, project_id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_work_item_comments_author FOREIGN KEY (author_id) REFERENCES users (id),
    ADD CONSTRAINT ck_work_item_comments_body_not_blank CHECK (btrim(body) <> '');

--rollback ALTER TABLE work_item_comments DROP CONSTRAINT ck_work_item_comments_body_not_blank, DROP CONSTRAINT fk_work_item_comments_author, DROP CONSTRAINT fk_work_item_comments_work_item;
