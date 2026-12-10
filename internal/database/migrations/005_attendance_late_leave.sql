-- Allow LATE and LEAVE attendance statuses in addition to PRESENT/ABSENT.
ALTER TABLE attendance DROP CONSTRAINT attendance_status_check;
ALTER TABLE attendance
    ADD CONSTRAINT attendance_status_check
    CHECK (status IN ('PRESENT', 'ABSENT', 'LATE', 'LEAVE'));
