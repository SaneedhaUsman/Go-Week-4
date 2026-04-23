package utils

import (
	"testing"
)

func TestDivide(t *testing.T) {

	Result, err := Divide(34, 2)

	if err != nil {

		t.Errorf("Unexpected error %v", err)

	}

	if Result != 17 {

		t.Errorf("Expected 17, got %d", Result)

	}

}

func TestDivide_Byzero(t *testing.T) {

	_, err := Divide(34, 0)

	if err == nil {
		t.Errorf("Expected error but got nil")
	}

}
