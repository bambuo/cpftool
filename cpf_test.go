package main

import (
	"regexp"
	"testing"
)

func TestValidCPF(t *testing.T) {
	tests := []struct {
		value string
		valid bool
	}{
		// Golden values confirmed against cpfgenerator.org/api/cpf/validator and generator.
		{"123.456.789-09", true},
		{"319.982.747-05", true},
		{"419.504.569-00", true},
		{"987.654.321-00", true},
		{"98765432100", true},
		{"392.937.049-27", true},
		{"860.749.203-97", true},
		{"523.858.037-12", true},
		{"28681634240", true},
		{"03580114182", true},

		{"123.456.789-00", false},
		{"11111111111", false},
		{"00000000000", false},
		{"99999999999", false},
		{"12345678900", false},
		{"1234567890", false},
		{"123456789012", false},
		{"", false},
		{"abc", false},
		{"123.456.789-0a", false},
	}
	for _, tt := range tests {
		if got := validCPF(tt.value); got != tt.valid {
			t.Errorf("validCPF(%q) = %v, want %v", tt.value, got, tt.valid)
		}
	}
}

func TestFormatCPF(t *testing.T) {
	if got := formatCPF("12345678909"); got != "123.456.789-09" {
		t.Errorf("formatCPF = %q, want %q", got, "123.456.789-09")
	}
	if got := formatCPF("123"); got != "123" {
		t.Errorf("formatCPF short = %q, want %q", got, "123")
	}
}

var (
	cpfFormattedRe = regexp.MustCompile(`^\d{3}\.\d{3}\.\d{3}-\d{2}$`)
	raw11Re        = regexp.MustCompile(`^\d{11}$`)
)

func TestGenerateCPF(t *testing.T) {
	for range 300 {
		formatted := generateCPF(true, nil)
		if !cpfFormattedRe.MatchString(formatted) {
			t.Fatalf("formatted CPF %q does not match pattern", formatted)
		}
		if !validCPF(formatted) {
			t.Fatalf("generated CPF %q is invalid", formatted)
		}

		raw := generateCPF(false, nil)
		if !raw11Re.MatchString(raw) {
			t.Fatalf("raw CPF %q does not match pattern", raw)
		}
		if !validCPF(raw) {
			t.Fatalf("generated raw CPF %q is invalid", raw)
		}
	}
}

func TestGenerateCPFRegion(t *testing.T) {
	for uf, region := range cpfUFRegion {
		for range 10 {
			cpf := generateCPF(false, []int{region})
			if !validCPF(cpf) {
				t.Fatalf("%s: generated CPF %q is invalid", uf, cpf)
			}
			if got := int(cpf[8] - '0'); got != region {
				t.Fatalf("%s: ninth digit = %d, want %d (CPF %q)", uf, got, region, cpf)
			}
		}
	}
}
