package dbx

import "testing"

func TestBoolInt(t *testing.T) {
	if BoolInt[int64](true) != 1 || BoolInt[int64](false) != 0 || BoolInt[int](true) != 1 {
		t.Fatal("unexpected mapping")
	}
}
