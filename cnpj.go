package main

import (
	"fmt"
	"strings"
)

var (
	cnpjWeights1 = []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	cnpjWeights2 = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
)

func cnpjCheckDigit(digits, weights []int) int {
	sum := 0
	for i, d := range digits {
		sum += d * weights[i]
	}
	r := 11 - sum%11
	if r >= 10 {
		return 0
	}
	return r
}

func validCNPJ(value string) bool {
	digits := digitsOnly(value)
	if len(digits) != 14 || allSameDigit(digits) {
		return false
	}
	nums := toInts(digits)
	return cnpjCheckDigit(nums[:12], cnpjWeights1) == nums[12] &&
		cnpjCheckDigit(nums[:13], cnpjWeights2) == nums[13]
}

func generateCNPJ(format bool) string {
	for {
		var nums [14]int
		for i := range 12 {
			nums[i] = randIntN(10)
		}
		nums[12] = cnpjCheckDigit(nums[:12], cnpjWeights1)
		nums[13] = cnpjCheckDigit(nums[:13], cnpjWeights2)

		var b strings.Builder
		for _, d := range nums {
			b.WriteByte(byte('0' + d))
		}
		digits := b.String()
		if allSameDigit(digits) {
			continue
		}
		if format {
			return formatCNPJ(digits)
		}
		return digits
	}
}

func formatCNPJ(digits string) string {
	if len(digits) != 14 {
		return digits
	}
	return fmt.Sprintf("%s.%s.%s/%s-%s", digits[0:2], digits[2:5], digits[5:8], digits[8:12], digits[12:14])
}
