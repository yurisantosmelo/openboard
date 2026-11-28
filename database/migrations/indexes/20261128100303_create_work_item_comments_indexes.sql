--liquibase formatted sql

--changeset openboard:20261128100303
--comment: Index Work Item Comments chronologically per Work Item.
CREATE INDEX ix_work_item_comments_work_item_created
    ON work_item_comments (work_item_id, created_at ASC, id ASC);

--rollback DROP INDEX ix_work_item_comments_work_item_created;
