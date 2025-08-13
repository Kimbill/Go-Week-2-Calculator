package calc

import "testing"

func almostEqual(a, b float64) bool {
	const eps = 1e-9
	d := a - b
	return d < eps && d > -eps
}

func TestAdd(t *testing.T) {
	if got := Add([]float64{2, 3, 4.5}); !almostEqual(got, 9.5) {
		t.Fatalf("Add got %v, want 9.5", got)
	}
}

func TestSubtract(t *testing.T) {
	if got := Subtract([]float64{20.54, 7.65, 2.897}); !almostEqual(got, 9.993) {
		t.Fatalf("Subtract got %v, want 9.993", got)
	}
}

func TestMultiply(t *testing.T) {
	if got := Multiply([]float64{2, 3, 4, 5}); !almostEqual(got, 120) {
		t.Fatalf("Multiply got %v, want 120", got)
	}
}

func TestDivide(t *testing.T) {
	// The spec's "Multiply [25,5,2] should return 2.5" is clearly division.
	if got := Divide([]float64{25, 5, 2}); !almostEqual(got, 2.5) {
		t.Fatalf("Divide got %v, want 2.5", got)
	}
}

func TestCalculate_Examples(t *testing.T) {
	got, err := Calculate(
		"2*3*4*5",
		"25/5/2",
		"2+3+4+5.9+6+7.8",
		"20.54-7.65-2.897",
	)
	if err != nil {
		t.Fatalf("Calculate error: %v", err)
	}
	want := []float64{120, 2.5, 28.7, 9.993}
	if len(got) != len(want) {
		t.Fatalf("length mismatch: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if !almostEqual(got[i], want[i]) {
			t.Fatalf("result[%d]=%v, want %v", i, got[i], want[i])
		}
	}
}

func TestCalculate_Errors(t *testing.T) {
	if _, err := Calculate("2+3*4"); err == nil {
		t.Fatal("expected error for mixed operators")
	}
	if _, err := Calculate("  "); err == nil {
		t.Fatal("expected error for empty expression")
	}
	if _, err := Calculate("123"); err == nil {
		t.Fatal("expected error for expression without operator")
	}
}