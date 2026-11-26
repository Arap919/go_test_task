package wallets

import (
	"encoding/json"
	"errors"
	"strconv"
	"testing"
)

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name        string
		amount      json.Number
		want        int64
		expectedErr error
	}{
		{
			name:        "integer_amount",
			amount:      "1000",
			want:        100000,
			expectedErr: nil,
		},
		{
			name:        "fractional_amount_zero_int",
			amount:      "0.10",
			want:        10,
			expectedErr: nil,
		},
		{
			name:        "fractional_amount",
			amount:      "12.3",
			want:        1230,
			expectedErr: nil,
		},
		{
			name:        "zero_amount",
			amount:      "0",
			want:        0,
			expectedErr: ErrAmountShouldBeGreaterZero,
		},
		{
			name:        "negative_amount",
			amount:      "-1",
			want:        0,
			expectedErr: ErrAmountShouldBeGreaterZero,
		},
		{
			name:        "invalid_format",
			amount:      "0.001",
			want:        0,
			expectedErr: ErrFractionalPart,
		},
		{
			name:        "out_of_range",
			amount:      "92233720368547758.08",
			want:        0,
			expectedErr: strconv.ErrRange,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseAmount(test.amount)
			if !errors.Is(err, test.expectedErr) {
				t.Errorf("Expected error %v, got %v", test.expectedErr, err)
			}
			if test.want != got {
				t.Errorf("Expecetd %d, got %d", test.want, got)
			}
		})
	}
}
