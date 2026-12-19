package service

import (
	"testing"

	"github.com/finance_app/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestSplitAdjustment(t *testing.T) {
	withBalances := func(balances ...int64) []domain.InvestmentAssetInput {
		inputs := make([]domain.InvestmentAssetInput, len(balances))
		for i, b := range balances {
			inputs[i] = domain.InvestmentAssetInput{CurrentBalance: b}
		}
		return inputs
	}

	tests := []struct {
		name     string
		diff     int64
		balances []int64
		expected []int64
	}{
		{"no difference", 0, []int64{100, 200}, []int64{0, 0}},
		{"proportional positive", 20_000, []int64{60_000, 40_000}, []int64{12_000, 8_000}},
		{"proportional negative", -30_000, []int64{30_000, 20_000}, []int64{-18_000, -12_000}},
		{"remainder goes to the largest asset", 10, []int64{1, 2}, []int64{3, 7}},
		{"negative remainder goes to the largest asset", -10, []int64{2, 1}, []int64{-7, -3}},
		{"all balances zero goes to the first asset", -5_000, []int64{0, 0}, []int64{-5_000, 0}},
		{"zero-balance asset gets nothing", 900, []int64{0, 300}, []int64{0, 900}},
		{"large values do not overflow", 4_000_000_000_000, []int64{3_000_000_000_000, 1_000_000_000_000}, []int64{3_000_000_000_000, 1_000_000_000_000}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shares := splitAdjustment(tt.diff, withBalances(tt.balances...))
			assert.Equal(t, tt.expected, shares)

			var sum int64
			for _, s := range shares {
				sum += s
			}
			assert.Equal(t, tt.diff, sum)
		})
	}
}
