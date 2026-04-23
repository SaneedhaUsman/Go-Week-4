package mathutils

import (
	"testing"
)

func TestAdd(t *testing.T) {

	Result := Add(3, 7)

	if Result != 10 {

		t.Errorf("Expected 10 got %d", Result)

	}

}
