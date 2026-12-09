package engine

import (
	"math"
	"testing"
)

func TestCapacityBudgetBoundaryAndOverflow(t *testing.T) {
	for _, test := range []struct {
		name                      string
		capacity, used, estimated int64
		allowed                   bool
	}{
		{"exact budget", 10000000, 1000000, 9000000 - 1000000 - 1048576, true},
		{"over budget", 10000000, 1000000, 9000000 - 1000000 - 1048576 + 1, false},
		{"maximum capacity", math.MaxInt64, 0, 1, true},
		{"used beyond budget", 10000000, math.MaxInt64, 1, false},
		{"unknown capacity", 0, 0, 1, false},
		{"negative estimate", 10000000, 0, -1, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if allowed := CheckCapacityBudget(test.capacity, test.used, test.estimated) == nil; allowed != test.allowed {
				t.Fatalf("allowed=%t want %t", allowed, test.allowed)
			}
		})
	}
}
