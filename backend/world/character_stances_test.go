package world

import (
	"slices"
	"testing"
)

func TestStanceNamesRoundTrip(t *testing.T) {
	for stance := range STANCE_COUNT {
		name := StanceToString(stance)
		found, ok := StanceFromString(name)
		if !ok || found != stance {
			t.Errorf("StanceFromString(%q) = %d, %v; expected %d", name, found, ok, stance)
		}
	}
}

func TestStanceFromStringIgnoresCase(t *testing.T) {
	found, ok := StanceFromString("gUaRd StAnCe")
	if !ok || found != STANCE_GUARD {
		t.Errorf("expected STANCE_GUARD, got %d, %v", found, ok)
	}
}

func TestStanceFromStringRejectsUnknownNames(t *testing.T) {
	for _, name := range []string{"", "sleepy", "guard", "Berzerker Stance!"} {
		if _, ok := StanceFromString(name); ok {
			t.Errorf("StanceFromString(%q) found a stance", name)
		}
	}
}

func TestLearnStanceAddsItOnce(t *testing.T) {
	character := &Character{}

	if character.HasStance(STANCE_GUARD) {
		t.Fatalf("a new character shouldn't know any stances")
	}
	if !character.LearnStance(STANCE_GUARD) {
		t.Errorf("learning a new stance should return true")
	}
	if !character.HasStance(STANCE_GUARD) {
		t.Errorf("the learned stance is missing")
	}
	if character.HasStance(STANCE_BERZERK) {
		t.Errorf("an unlearned stance is present")
	}
	if character.LearnStance(STANCE_GUARD) {
		t.Errorf("learning a known stance should return false")
	}

	expected := []Stance{STANCE_GUARD}
	if !slices.Equal(character.KnownStances, expected) {
		t.Errorf("expected %v, got %v", expected, character.KnownStances)
	}
}

func TestStanceNoneCantBeLearned(t *testing.T) {
	character := &Character{}

	if character.LearnStance(STANCE_NONE) {
		t.Errorf("learning STANCE_NONE should return false")
	}
	if len(character.KnownStances) != 0 {
		t.Errorf("expected no known stances, got %v", character.KnownStances)
	}
}
