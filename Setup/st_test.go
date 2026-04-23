package mutils

import "testing"

func TestWithSetup(t *testing.T) {

	value := setup()

	x := Add(value, 5)

	if x != 15 {

		t.Errorf(
			"Expected 15, got %d", x)

	}

}
