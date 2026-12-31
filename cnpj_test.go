package main

import (
	"regexp"
	"testing"
)

func TestValidCNPJ(t *testing.T) {
	tests := []struct {
		value string
		valid bool
	}{
		// Golden values confirmed against cpfgenerator.org/api/cnpj/validator and generator.
		{"95.811.069/0676-05", true},
		{"95811069067605", true},
		{"19.909.725/2666-64", true},
		{"56.624.829/3453-62", true},
		{"13.020.015/3300-31", true},
		{"63.445.046/5611-60", true},
		{"12.345.678/0001-95", true},

		{"12.345.678/0001-90", false},
		{"98.765.432/0001-10", false},
		{"98765432000110", false},
		{"11111111111111", false},
		{"00000000000000", false},
		{"12345678000100", false},
		{"95.811.069/0676-0", false},
		{"95.811.069/0676-051", false},
		{"", false},
		{"abc", false},
	}
	for _, tt := range tests {
		if got := validCNPJ(tt.value); got != tt.valid {
			t.Errorf("validCNPJ(%q) = %v, want %v", tt.value, got, tt.valid)
		}
	}
}

func TestFormatCNPJ(t *testing.T) {
	if got := formatCNPJ("95811069067605"); got != "95.811.069/0676-05" {
		t.Errorf("formatCNPJ = %q, want %q", got, "95.811.069/0676-05")
	}
	if got := formatCNPJ("123"); got != "123" {
		t.Errorf("formatCNPJ short = %q, want %q", got, "123")
	}
}

var (
	cnpjFormattedRe = regexp.MustCompile(`^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`)
	raw14Re         = regexp.MustCompile(`^\d{14}$`)
)

func TestGenerateCNPJ(t *testing.T) {
	for range 300 {
		formatted := generateCNPJ(true)
		if !cnpjFormattedRe.MatchString(formatted) {
			t.Fatalf("formatted CNPJ %q does not match pattern", formatted)
		}
		if !validCNPJ(formatted) {
			t.Fatalf("generated CNPJ %q is invalid", formatted)
		}

		raw := generateCNPJ(false)
		if !raw14Re.MatchString(raw) {
			t.Fatalf("raw CNPJ %q does not match pattern", raw)
		}
		if !validCNPJ(raw) {
			t.Fatalf("generated raw CNPJ %q is invalid", raw)
		}
	}
}
