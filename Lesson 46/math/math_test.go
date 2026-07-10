package math_test

import (
	"os"
	"testing"

	"github.com/muhammad-talha-khalid-1024/effective-testing/math"
)

// func TestMinInt(t *testing.T) {
// 	result := math.MinInt(10, 5)
// 	if result != 5 {
// 		t.Errorf("expected: %d, got: %d", 5, result)
// 	}
// }

// func TestMaxInt(t *testing.T) {
// 	result := math.MaxInt(10, 100)
// 	if result != 100 {
// 		t.Errorf("expected: %d, got: %d", 100, result)
// 	}
// }

var something string

func TestMain(m *testing.M) {
	something = "test"
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestMinInt(t *testing.T) {
	t.Cleanup(func() {

	})
	testCases := []struct {
		name     string
		a        int
		b        int
		expected int
	}{
		{
			name:     "100 is less than 1000",
			a:        100,
			b:        1000,
			expected: 100,
		},
		{
			name:     "-2 is less than 0",
			a:        -2,
			b:        0,
			expected: -2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := math.MinInt(tc.a, tc.b)
			t.Log(something)
			if result != tc.expected {
				t.Errorf("Expected: %d, got: %d", tc.expected, result)
			}
		})
	}
}

func TestMaxInt(t *testing.T) {
	t.Cleanup(func() {

	})
	testCases := []struct {
		name     string
		a        int
		b        int
		expected int
	}{
		{
			name:     "100 is greater than 1000",
			a:        100,
			b:        1000,
			expected: 1000,
		},
		{
			name:     "-2 is greater than 0",
			a:        -2,
			b:        0,
			expected: -2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := math.MaxInt(tc.a, tc.b)
			t.Log(something)
			if result != tc.expected {
				t.Errorf("Expected: %d, got: %d", tc.expected, result)
			}
		})
	}
}
