ALTER TABLE tickets
    ADD COLUMN assignee_id BIGINT REFERENCES users(id),
    ADD COLUMN created_by BIGINT REFERENCES users(id);