package main

import "go-currency/internal/currency"

import "testing"

func TestConvert(t *testing.T) {
	if v, e := currency.Convert(10, "usd"); e != nil || v != 1.51 {
		t.Fatal(v, e)
	}
	if _, e := currency.Convert(-1, "JPY"); e == nil {
		t.Fatal("negative value")
	}
}
