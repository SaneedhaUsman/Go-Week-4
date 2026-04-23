package math

import "testing"

func checkEqual(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d,want %d", got, want)
	}
}

func TestAdd_Helper(t *testing.T) {

	result := Add(2, 7)
	checkEqual(t, result, 9)

}
