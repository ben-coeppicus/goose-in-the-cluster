package ptr

import "testing"

func TestTo(t *testing.T) {
	if p := To(5); p == nil || *p != 5 {
		t.Fatalf("To(5) = %v", p)
	}
}

func TestDeref(t *testing.T) {
	if Deref[string](nil) != "" {
		t.Fatal("nil should deref to zero")
	}
	s := "x"
	if Deref(&s) != "x" {
		t.Fatal("deref value")
	}
}

func TestOrNil(t *testing.T) {
	if OrNil("") != nil || OrNil(0) != nil {
		t.Fatal("zero should be nil")
	}
	if p := OrNil("a"); p == nil || *p != "a" {
		t.Fatalf("OrNil(a) = %v", p)
	}
}

func TestSliceOrNil(t *testing.T) {
	if SliceOrNil[string](nil) != nil || SliceOrNil([]string{}) != nil {
		t.Fatal("empty should be nil")
	}
	if p := SliceOrNil([]string{"a"}); p == nil || len(*p) != 1 {
		t.Fatalf("got %v", p)
	}
}
