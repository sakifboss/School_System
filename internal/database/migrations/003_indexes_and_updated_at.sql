-- Indexes for foreign keys and common list filters.
CREATE INDEX IF NOT EXISTS students_class_id_idx ON students (class_id);
CREATE INDEX IF NOT EXISTS students_user_id_idx ON students (user_id);
CREATE INDEX IF NOT EXISTS teachers_user_id_idx ON teachers (user_id);
CREATE INDEX IF NOT EXISTS attendance_student_date_idx ON attendance (student_id, attendance_date);
CREATE INDEX IF NOT EXISTS attendance_date_idx ON attendance (attendance_date);
CREATE INDEX IF NOT EXISTS exams_class_date_idx ON exams (class_id, exam_date);
CREATE INDEX IF NOT EXISTS results_exam_idx ON results (exam_id);
CREATE INDEX IF NOT EXISTS results_student_idx ON results (student_id);
CREATE INDEX IF NOT EXISTS results_subject_idx ON results (subject_id);
CREATE INDEX IF NOT EXISTS fees_student_id_idx ON fees (student_id);
CREATE INDEX IF NOT EXISTS fees_status_idx ON fees (status);
CREATE INDEX IF NOT EXISTS notices_created_at_idx ON notices (created_at DESC);

-- Keep updated_at current on every UPDATE, not only where the query sets it.
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER classes_set_updated_at BEFORE UPDATE ON classes
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER teachers_set_updated_at BEFORE UPDATE ON teachers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER subjects_set_updated_at BEFORE UPDATE ON subjects
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER students_set_updated_at BEFORE UPDATE ON students
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER fees_set_updated_at BEFORE UPDATE ON fees
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
