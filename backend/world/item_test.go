package world

import "testing"

func TestCriticalModifierStringRoundsDown(t *testing.T) {
	cases := map[int32]string {
		100: "1.0",
		120: "1.2",
		121: "1.2",
		129: "1.2",
		200: "2.0",
		225: "2.2",
		300: "3.0",
	}
	for criticalMultiplier, expected := range cases {
		got := CriticalModifierString(criticalMultiplier)
		if got != expected {
			t.Errorf("CriticalModifierString(%d): expected %q, got %q", criticalMultiplier, expected, got)
		}
	}
}
