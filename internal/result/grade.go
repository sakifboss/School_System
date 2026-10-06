package result

import (
	"fmt"
	"math"
)

// CalculateGrade maps a mark from 0 to 100 to the school's grade bands.
func CalculateGrade(marks float64) (string, error) {
	if math.IsNaN(marks) || math.IsInf(marks, 0) || marks < 0 || marks > 100 {
		return "", fmt.Errorf("marks must be between 0 and 100")
	}
	if math.Abs(marks*100-math.Round(marks*100)) > 1e-8 {
		return "", fmt.Errorf("marks may have at most two decimal places")
	}

	switch {
	case marks >= 80:
		return "A+", nil
	case marks >= 70:
		return "A", nil
	case marks >= 60:
		return "A-", nil
	case marks >= 50:
		return "B", nil
	case marks >= 40:
		return "C", nil
	case marks >= 33:
		return "D", nil
	default:
		return "F", nil
	}
}
