-- Demo seed data for local development only.
-- Apply AFTER the API has run its migrations once, e.g.:
--   psql "$DATABASE_URL" -f scripts/seed.sql
-- Safe to re-run: every insert uses ON CONFLICT DO NOTHING.
--
-- Demo logins (change immediately; never use these in production):
--   Admin:   admin@school.local    / Admin@12345
--   Teacher: teacher@school.local  / Teacher@12345
--   Student: student@school.local  / Student@12345

INSERT INTO users (name, email, password_hash, role) VALUES
    ('School Admin', 'admin@school.local', '$2a$10$YmmZYYMSKCvhTV0TEcYlVeXnSLsDhiGbJDf4cY6hgD0CCbjTqc99a', 'ADMIN'),
    ('Demo Teacher', 'teacher@school.local', '$2a$10$dTEcM7NPDUmbSOC3CTqQIuxLfB0G6tlFDyJLXZStGjo3c5Zt1bMF6', 'TEACHER'),
    ('Demo Student', 'student@school.local', '$2a$10$e79IMG00lIbzGukTgikR1urpR9BLqH9Rw05Hr3qV6eSqwYF6qP0iW', 'STUDENT')
ON CONFLICT (email) DO NOTHING;

INSERT INTO teachers (teacher_id, name, email, phone, subject, user_id)
SELECT 'TCH-001', 'Demo Teacher', 'teacher@school.local', '01XXXXXXXXX', 'Mathematics', id
FROM users WHERE email = 'teacher@school.local'
ON CONFLICT (teacher_id) DO NOTHING;

INSERT INTO classes (name, section, teacher_id)
SELECT 'Class 6', 'A', id FROM teachers WHERE teacher_id = 'TCH-001'
ON CONFLICT (name, section) DO NOTHING;

INSERT INTO classes (name, section) VALUES ('Class 7', 'A')
ON CONFLICT (name, section) DO NOTHING;

INSERT INTO students (student_id, name, email, phone, gender, class_id, user_id)
SELECT 'STU-001', 'Demo Student', 'student@school.local', '01XXXXXXXXX', 'Female',
    (SELECT id FROM classes WHERE name = 'Class 6' AND section = 'A'),
    (SELECT id FROM users WHERE email = 'student@school.local')
ON CONFLICT (student_id) DO NOTHING;

INSERT INTO subjects (name) VALUES ('Mathematics'), ('English'), ('Science')
ON CONFLICT (name) DO NOTHING;

INSERT INTO exams (name, class_id, exam_date)
SELECT 'Midterm Examination', id, CURRENT_DATE - 7
FROM classes c WHERE c.name = 'Class 6' AND c.section = 'A'
    AND NOT EXISTS (SELECT 1 FROM exams e WHERE e.name = 'Midterm Examination' AND e.class_id = c.id);

INSERT INTO results (student_id, exam_id, subject_id, marks, grade)
SELECT s.id, e.id, sub.id, 85, 'A+'
FROM students s
JOIN exams e ON e.name = 'Midterm Examination'
JOIN subjects sub ON sub.name = 'Mathematics'
WHERE s.student_id = 'STU-001'
ON CONFLICT (student_id, exam_id, subject_id) DO NOTHING;

INSERT INTO attendance (student_id, attendance_date, status)
SELECT id, CURRENT_DATE, 'PRESENT' FROM students WHERE student_id = 'STU-001'
ON CONFLICT (student_id, attendance_date) DO NOTHING;

INSERT INTO fees (student_id, amount, status, payment_date, due_date, payment_method, description)
SELECT id, 1500, 'PAID', CURRENT_DATE, CURRENT_DATE - 3, 'CASH', 'January tuition fee (demo)'
FROM students WHERE student_id = 'STU-001'
    AND NOT EXISTS (SELECT 1 FROM fees WHERE description = 'January tuition fee (demo)');

INSERT INTO fees (student_id, amount, status, due_date, description)
SELECT id, 1500, 'UNPAID', CURRENT_DATE - 3, 'February tuition fee (demo, overdue)'
FROM students WHERE student_id = 'STU-001'
    AND NOT EXISTS (SELECT 1 FROM fees WHERE description = 'February tuition fee (demo, overdue)');

INSERT INTO notices (title, content)
SELECT 'Welcome to SchoolDesk', 'This demo notice was added by scripts/seed.sql. Replace it with your own announcements from Admin > Notices.'
WHERE NOT EXISTS (SELECT 1 FROM notices WHERE title = 'Welcome to SchoolDesk');
