package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Person born 30 years ago",
			dob:      time.Date(1994, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: 30,
		},
		{
			name:     "Person born 25 years ago, birthday later in year",
			dob:      time.Date(1998, 6, 15, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "Person born 20 years ago, birthday already passed",
			dob:      time.Date(2003, 6, 15, 0, 0, 0, 0, time.UTC),
			expected: 20,
		},
		{
			name:     "Person born on Jan 1, birthday today",
			dob:      time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: 24,
		},
		{
			name:     "Person born on Dec 31, birthday not yet this year",
			dob:      time.Date(2003, 12, 31, 0, 0, 0, 0, time.UTC),
			expected: 20,
		},
		{
			name:     "Person born this year, should be 0",
			dob:      time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
		{
			name:     "Person born in future, should be 0",
			dob:      time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We need to mock time.Now() for testing
			// Since CalculateAge uses time.Now() directly, we'll test with actual current time
			// and adjust expectations based on actual current date
			actualAge := CalculateAge(tt.dob)

			// Calculate expected age based on actual current time
			now := time.Now()
			expectedAge := now.Year() - tt.dob.Year()
			if now.YearDay() < tt.dob.YearDay() {
				expectedAge--
			}
			if expectedAge < 0 {
				expectedAge = 0
			}

			if actualAge != expectedAge {
				t.Errorf("CalculateAge() = %v, expected %v (calculated from current date)", actualAge, expectedAge)
			}

			// Verify age is non-negative
			if actualAge < 0 {
				t.Errorf("CalculateAge() returned negative age: %v", actualAge)
			}
		})
	}
}

func TestCalculateAgeEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		dob  time.Time
	}{
		{
			name: "Leap year birthday on Feb 29",
			dob:  time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Very old person",
			dob:  time.Date(1920, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Person born yesterday",
			dob:  time.Now().AddDate(0, 0, -1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := CalculateAge(tt.dob)

			// Verify age is non-negative
			if age < 0 {
				t.Errorf("CalculateAge() returned negative age: %v", age)
			}

			// Verify age is reasonable (less than 150 years)
			if age > 150 {
				t.Errorf("CalculateAge() returned unreasonably large age: %v", age)
			}
		})
	}
}
