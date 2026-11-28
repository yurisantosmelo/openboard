--liquibase formatted sql

--changeset openboard:20261128100201
--comment: Project-scoped Labels and their many-to-many association with Work Items (ADR 0007).
CREATE TABLE project_labels (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID        NOT NULL,
    name       VARCHAR(64) NOT NULL,
    color      VARCHAR(7)  NOT NULL DEFAULT '#64748b',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE work_item_labels (
    work_item_id UUID        NOT NULL,
    label_id     UUID        NOT NULL,
    project_id   UUID        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (work_item_id, label_id)
);

--rollback DROP TABLE work_item_labels;
--rollback DROP TABLE project_labels;
