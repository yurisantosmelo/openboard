--liquibase formatted sql

--changeset openboard:20261128100403
--comment: Index Work Item Attachments by Work Item and creation order.
CREATE INDEX ix_work_item_attachments_work_item
    ON work_item_attachments (work_item_id, created_at ASC, id ASC);

--rollback DROP INDEX ix_work_item_attachments_work_item;
