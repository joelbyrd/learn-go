package hello

import "testing"

func TestGreet(t *testing.T) {
	got := Greet("Joel")
	want := "Hello, Joel"
	if got != want {
		t.Errorf("Greet() = %q, want %q", got, want)
	}
}