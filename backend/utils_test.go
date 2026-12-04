package main

import (
	"strings"
	"testing"
	"time"
)

func TestConvertTime(t *testing.T) {
	t.Run("converts valid date string to time.Time", func(t *testing.T) {
		dateStr := "2025-10-01"
		result, err := ConvertTime(dateStr)

		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		expected := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
		if !result.Equal(expected) {
			t.Errorf("Expected %v, got %v", expected, result)
		}
	})

	t.Run("returns error for invalid date format", func(t *testing.T) {
		dateStr := "10/01/2025"
		_, err := ConvertTime(dateStr)

		if err == nil {
			t.Error("Expected error for invalid date format, got nil")
		}
	})

	t.Run("returns error for invalid date string", func(t *testing.T) {
		dateStr := "not-a-date"
		_, err := ConvertTime(dateStr)

		if err == nil {
			t.Error("Expected error for invalid date string, got nil")
		}
	})

	t.Run("returns error for empty string", func(t *testing.T) {
		dateStr := ""
		_, err := ConvertTime(dateStr)

		if err == nil {
			t.Error("Expected error for empty string, got nil")
		}
	})

	t.Run("handles leap year dates correctly", func(t *testing.T) {
		dateStr := "2024-02-29"
		result, err := ConvertTime(dateStr)

		if err != nil {
			t.Fatalf("Expected no error for leap year date, got %v", err)
		}

		expected := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
		if !result.Equal(expected) {
			t.Errorf("Expected %v, got %v", expected, result)
		}
	})

	t.Run("rejects invalid leap year dates", func(t *testing.T) {
		dateStr := "2023-02-29"
		_, err := ConvertTime(dateStr)

		if err == nil {
			t.Error("Expected error for invalid leap year date, got nil")
		}
	})
}

func TestSlugify(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"lowercases and joins words", "Paris Beer Week", "paris-beer-week"},
		{"strips french accents", "Fête de la Bière à Évry", "fete-de-la-biere-a-evry"},
		{"expands ligatures", "Œnologie & Bière", "oenologie-biere"},
		{"treats apostrophes as separators", "L'Arsenal d’Été", "l-arsenal-d-ete"},
		{"collapses punctuation and spaces", "  Brew -- Fest!! 2027  ", "brew-fest-2027"},
		{"drops characters it cannot transliterate", "Bière 🍺 Fest", "biere-fest"},
		{"returns empty string when nothing is usable", "🍺 !!", ""},
		{"keeps digits", "Saint-Malo 2027", "saint-malo-2027"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slugify(tc.input); got != tc.expected {
				t.Errorf("Slugify(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}

	t.Run("truncates long names on a word boundary", func(t *testing.T) {
		input := strings.Repeat("festival ", 20)
		got := Slugify(input)

		if len(got) > maxSlugLength {
			t.Errorf("expected at most %d characters, got %d", maxSlugLength, len(got))
		}
		if strings.HasSuffix(got, "-") || !strings.HasSuffix(got, "festival") {
			t.Errorf("expected slug to end on a full word, got %q", got)
		}
	})
}
