package pricing

import "testing"

func TestTenPercentOff(t *testing.T) {
	got, err := ApplyDiscount(200, 10)
	if err != nil || got != 180 {
		t.Fatalf("ApplyDiscount(200, 10) = %v, %v; want 180", got, err)
	}
}

func TestNoDiscount(t *testing.T) {
	got, err := ApplyDiscount(19.99, 0)
	if err != nil || got != 19.99 {
		t.Fatalf("ApplyDiscount(19.99, 0) = %v, %v; want 19.99", got, err)
	}
}

func TestOrderTotalWithDiscount(t *testing.T) {
	got, err := OrderTotal([]float64{50, 50}, 25)
	if err != nil || got != 75 {
		t.Fatalf("OrderTotal = %v, %v; want 75", got, err)
	}
}

func TestRejectsBadPercent(t *testing.T) {
	if _, err := ApplyDiscount(10, 150); err == nil {
		t.Fatal("want an error for 150%")
	}
}
