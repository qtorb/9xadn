package strict_test

import (
	"aadn/internal/domain/inventory"
	"aadn/internal/domain/strict"
	"testing"
)

func FuzzInventory(f *testing.F) {
	f.Add([]byte(`{"schema":"aadn-inventory/1","coverage":"unknown","entries":[]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		var i inventory.Inventory
		if len(b) <= inventory.MaxBytes && strict.Decode(b, &i) == nil {
			_ = i.Validate()
		}
	})
}
