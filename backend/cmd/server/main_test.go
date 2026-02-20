package main

import "testing"

func TestAdd(t *testing.T) {
	result := add(8, 12)

	expected := 20

	if result != expected {
		t.Errorf("Expected %d but got %d", expected, result)
	}
}
