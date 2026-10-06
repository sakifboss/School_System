package result

import "testing"

func TestCalculateGradeBoundaries(t *testing.T) {
	tests := []struct {
		marks float64
		grade string
	}{
		{0, "F"},
		{32, "F"},
		{33, "D"},
		{39, "D"},
		{40, "C"},
		{49, "C"},
		{50, "B"},
		{59, "B"},
		{60, "A-"},
		{69, "A-"},
		{70, "A"},
		{79.99, "A"},
		{80, "A+"},
		{100, "A+"},
	}

	for _, test := range tests {
		t.Run(test.grade+"_mark", func(t *testing.T) {
			grade, err := CalculateGrade(test.marks)
			if err != nil {
				t.Fatalf("CalculateGrade(%v) returned error: %v", test.marks, err)
			}
			if grade != test.grade {
				t.Errorf("CalculateGrade(%v) = %q, want %q", test.marks, grade, test.grade)
			}
		})
	}
}

func TestCalculateGradeRejectsInvalidMarks(t *testing.T) {
	for _, marks := range []float64{-0.01, 100.01, 80.001} {
		if _, err := CalculateGrade(marks); err == nil {
			t.Errorf("CalculateGrade(%v) should reject invalid marks", marks)
		}
	}
}
