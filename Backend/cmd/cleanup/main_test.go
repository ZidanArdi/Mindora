package main

import "testing"

func TestIsConfirmedTestAccount(t *testing.T) {
	cases := []struct {
		role     string
		email    string
		expected bool
	}{
		{"admin", "admin@mindora.app", false},
		{"admin", "rec_test_123@mindora.app", false},
		{"user", "zidan@mindora.app", false},
		{"user", "badrul@mindora.app", false},
		{"user", "cakleghid@gmail.com", false},
		{"user", "panjihadi6@gmail.com", false},
		{"user", "rec_test_abcd1234@mindora.app", true},
		{"user", "student_a_123@mindora.test", true},
		{"user", "aitest_12345@mindora.app", true},
		{"user", "groq.companion.123@mindora.app", true},
		{"user", "smoke_test_2026@mindora.app", true},
		{"user", "test.student.ui@mindora.app", true},
		{"user", "teststudent@mindora.app", true},
		{"user", "range2@mindora.app", true},
	}

	for _, tc := range cases {
		if got := IsConfirmedTestAccount(tc.role, tc.email); got != tc.expected {
			t.Errorf("IsConfirmedTestAccount(%q, %q) = %v, want %v", tc.role, tc.email, got, tc.expected)
		}
	}
}
