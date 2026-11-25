package main

import "testing"

func TestConvert(t *testing.T) {
	if v, e := convert(10, "usd"); e != nil || v != 1.51 {
		t.Fatal(v, e)
	}
	if _, e := convert(-1, "JPY"); e == nil {
		t.Fatal("negative value")
	}
}
