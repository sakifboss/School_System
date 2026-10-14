ALTER TABLE classes
    ADD COLUMN teacher_id BIGINT REFERENCES teachers (id) ON DELETE SET NULL;

CREATE INDEX classes_teacher_id_idx ON classes (teacher_id);
