package plural

import (
	"math"
	"reflect"
	"testing"
)

func TestNewOperands(t *testing.T) {
	tests := []struct {
		input interface{}
		ops   *Operands
		err   bool
	}{
		{int64(0), &Operands{0.0, 0, 0, 0, 0, 0, 0}, false},
		{int64(1), &Operands{1.0, 1, 0, 0, 0, 0, 0}, false},
		{int(-1), &Operands{1.0, 1, 0, 0, 0, 0, 0}, false},
		{int8(math.MinInt8), &Operands{-math.MinInt8, -math.MinInt8, 0, 0, 0, 0, 0}, false},
		{int16(math.MinInt16), &Operands{-math.MinInt16, -math.MinInt16, 0, 0, 0, 0, 0}, false},
		{int32(math.MinInt32), &Operands{-math.MinInt32, -math.MinInt32, 0, 0, 0, 0, 0}, false},
		{uint(1), &Operands{1.0, 1, 0, 0, 0, 0, 0}, false},
		{uint8(math.MaxUint8), &Operands{math.MaxUint8, math.MaxUint8, 0, 0, 0, 0, 0}, false},
		{uint16(math.MaxUint16), &Operands{math.MaxUint16, math.MaxUint16, 0, 0, 0, 0, 0}, false},
		{uint32(math.MaxUint32), &Operands{math.MaxUint32, math.MaxUint32, 0, 0, 0, 0, 0}, false},
		{uint64(math.MaxInt64), &Operands{math.MaxInt64, math.MaxInt64, 0, 0, 0, 0, 0}, false},
		{uint64(math.MaxInt64) + 1, nil, true},
		{int64(math.MinInt64 + 1), &Operands{math.MaxInt64, math.MaxInt64, 0, 0, 0, 0, 0}, false},
		{int64(math.MinInt64), nil, true},
		{"0", &Operands{0.0, 0, 0, 0, 0, 0, 0}, false},
		{"1", &Operands{1.0, 1, 0, 0, 0, 0, 0}, false},
		{"-1", &Operands{1.0, 1, 0, 0, 0, 0, 0}, false},
		{"1.0", &Operands{1.0, 1, 1, 0, 0, 0, 0}, false},
		{"1.00", &Operands{1.0, 1, 2, 0, 0, 0, 0}, false},
		{".5", &Operands{0.5, 0, 1, 1, 5, 5, 0}, false},
		{"-.050", &Operands{0.05, 0, 3, 2, 50, 5, 0}, false},
		{"+.30e0", &Operands{0.3, 0, 2, 1, 30, 3, 0}, false},
		{"1.3", &Operands{1.3, 1, 1, 1, 3, 3, 0}, false},
		{"1.30", &Operands{1.3, 1, 2, 1, 30, 3, 0}, false},
		{"1.03", &Operands{1.03, 1, 2, 2, 3, 3, 0}, false},
		{"1.230", &Operands{1.23, 1, 3, 2, 230, 23, 0}, false},
		{"20.0230", &Operands{20.023, 20, 4, 3, 230, 23, 0}, false},
		{20.0230, nil, true},

		{"1200", &Operands{1200, 1200, 0, 0, 0, 0, 0}, false},
		{"1.2e3", &Operands{1200, 1200, 0, 0, 0, 0, 3}, false},
		{"1.2E3", &Operands{1200, 1200, 0, 0, 0, 0, 3}, false},

		{"1234", &Operands{1234, 1234, 0, 0, 0, 0, 0}, false},
		{"1234e0", &Operands{1234, 1234, 0, 0, 0, 0, 0}, false},
		{"123.4e1", &Operands{1234, 1234, 0, 0, 0, 0, 1}, false},
		{"12.34e2", &Operands{1234, 1234, 0, 0, 0, 0, 2}, false},
		{"1.234e3", &Operands{1234, 1234, 0, 0, 0, 0, 3}, false},
		{"0.1234e4", &Operands{1234, 1234, 0, 0, 0, 0, 4}, false},
		{"0.01234e5", &Operands{1234, 1234, 0, 0, 0, 0, 5}, false},

		{"1234.0", &Operands{1234, 1234, 1, 0, 0, 0, 0}, false},
		{"12340e-1", &Operands{1234, 1234, 1, 0, 0, 0, -1}, false},

		{"1200.5", &Operands{1200.5, 1200, 1, 1, 5, 5, 0}, false},
		{"1.2005e3", &Operands{1200.5, 1200, 1, 1, 5, 5, 3}, false},

		{"1200e3", &Operands{1200000, 1200000, 0, 0, 0, 0, 3}, false},

		{"0.0012340", &Operands{0.001234, 0, 7, 6, 12340, 1234, 0}, false},
		{"0.012340e-1", &Operands{0.001234, 0, 7, 6, 12340, 1234, -1}, false},
		{"0.12340e-2", &Operands{0.001234, 0, 7, 6, 12340, 1234, -2}, false},
		{"1.2340e-3", &Operands{0.001234, 0, 7, 6, 12340, 1234, -3}, false},
		{"12.340e-4", &Operands{0.001234, 0, 7, 6, 12340, 1234, -4}, false},
		{"123.40e-5", &Operands{0.001234, 0, 7, 6, 12340, 1234, -5}, false},
		{"1234.0e-6", &Operands{0.001234, 0, 7, 6, 12340, 1234, -6}, false},
		{"12340e-7", &Operands{0.001234, 0, 7, 6, 12340, 1234, -7}, false},

		{"+1e-1", &Operands{0.1, 0, 1, 1, 1, 1, -1}, false},
		{"+1.20e-2", &Operands{0.012, 0, 4, 3, 120, 12, -2}, false},

		{"", nil, true},
		{".", nil, true},
		{"--1", nil, true},
		{"-+1", nil, true},
		{"-", nil, true},
		{"0e30", &Operands{0, 0, 0, 0, 0, 0, 30}, false},
		{"0e31", nil, true},
		{"0e-31", nil, true},
		{"0e300000000", nil, true},
		{"1e-300000000", nil, true},
	}
	for _, test := range tests {
		ops, err := NewOperands(test.input)
		if err != nil && !test.err {
			t.Errorf("NewOperands(%#v) unexpected error: %s", test.input, err)
		} else if err == nil && test.err {
			t.Errorf("NewOperands(%#v) returned %#v; expected error", test.input, ops)
		} else if !reflect.DeepEqual(ops, test.ops) {
			t.Errorf("NewOperands(%#v) returned %#v; expected %#v", test.input, ops, test.ops)
		}
	}
}

func BenchmarkNewOperand(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := NewOperands("1234.56780000"); err != nil {
			b.Fatal(err)
		}
	}
}
