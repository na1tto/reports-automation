package format

import "testing"

func TestBRL(t *testing.T) {
	got := BRL(145000)
	want := "R$ 1.450,00"

	if got != want {
		t.Fatalf("BRL() = %q, want %q", got, want)
	}
}
