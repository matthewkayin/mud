package world

import "testing"

func TestCriticalModifierStringRoundsDown(t *testing.T) {
	cases := map[int32]string {
		0: "1.0",
		20: "1.2",
		21: "1.2",
		29: "1.2",
		100: "2.0",
		125: "2.2",
		200: "3.0",
	}
	for criticalMultiplier, expected := range cases {
		got := CriticalModifierString(criticalMultiplier)
		if got != expected {
			t.Errorf("CriticalModifierString(%d): expected %q, got %q", criticalMultiplier, expected, got)
		}
	}
}
