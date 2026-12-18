package inventory

import "testing"

func TestValid(t *testing.T) {
	inv := Inventory{Schema: "aadn-inventory/1", Coverage: "partial", Entries: []Entry{{Product: "X"}}}
	if err := inv.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidCapability(t *testing.T) {
	inv := Inventory{
		Schema: "aadn-inventory/1", Coverage: "partial",
		Entries: []Entry{{Product: "X", CapabilitiesDeclared: &Capabilities{Read: "maybe"}}},
	}
	if err := inv.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestControlCharProduct(t *testing.T) {
	inv := Inventory{
		Schema: "aadn-inventory/1", Coverage: "partial",
		Entries: []Entry{{Product: "X\nY"}},
	}
	if err := inv.Validate(); err == nil {
		t.Fatal("expected error")
	}
}
