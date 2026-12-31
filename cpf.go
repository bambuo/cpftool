package main

import (
	"fmt"
	"strings"
)

// Fiscal region (ninth base digit) for each Brazilian state.
var cpfUFRegion = map[string]int{
	"AC": 8, "AL": 0, "AP": 8, "AM": 8, "BA": 5, "CE": 0, "DF": 9, "ES": 3,
	"GO": 9, "MA": 0, "MT": 9, "MS": 9, "MG": 4, "PA": 8, "PB": 0, "PR": 6,
	"PE": 0, "PI": 0, "RJ": 2, "RN": 0, "RS": 7, "RO": 8, "RR": 8, "SC": 6,
	"SP": 1, "SE": 0, "TO": 9,
}

var ufCodes = []string{
	"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO", "MA", "MS", "MT",
	"MG", "PA", "PB", "PR", "PE", "PI", "RJ", "RN", "RS", "RO", "RR", "SC",
	"SP", "SE", "TO",
}

func cpfCheckDigit(digits []int) int {
	sum := 0
	for i, d := range digits {
		sum += d * (len(digits) + 1 - i)
	}
	r := sum % 11
	if r < 2 {
		return 0
	}
	return 11 - r
}

func validCPF(value string) bool {
	digits := digitsOnly(value)
	if len(digits) != 11 || allSameDigit(digits) {
		return false
	}
	nums := toInts(digits)
	return cpfCheckDigit(nums[:9]) == nums[9] && cpfCheckDigit(nums[:10]) == nums[10]
}

// generateCPF returns a valid random CPF. When regions is non-empty, the ninth
// base digit (fiscal region) is restricted to one of the given region codes.
func generateCPF(format bool, regions []int) string {
	for {
		var nums [11]int
		for i := range 8 {
			nums[i] = randIntN(10)
		}
		if len(regions) > 0 {
			nums[8] = regions[randIntN(len(regions))]
		} else {
			nums[8] = randIntN(10)
		}
		nums[9] = cpfCheckDigit(nums[:9])
		nums[10] = cpfCheckDigit(nums[:10])

		var b strings.Builder
		for _, d := range nums {
			b.WriteByte(byte('0' + d))
		}
		digits := b.String()
		if allSameDigit(digits) {
			continue
		}
		if format {
			return formatCPF(digits)
		}
		return digits
	}
}

func formatCPF(digits string) string {
	if len(digits) != 11 {
		return digits
	}
	return fmt.Sprintf("%s.%s.%s-%s", digits[0:3], digits[3:6], digits[6:9], digits[9:11])
}
