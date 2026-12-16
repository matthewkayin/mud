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

func TestNameWithConditionListsInfusionsAfterDurabilityPrefix(t *testing.T) {
	itemType := &ItemType {
		Name: "Iron Sword",
		Kind: ITEM_KIND_SWORD_1H,
		Data: ItemDataEquipment {
			maxDurability: 100,
			reinforcedPrefix: "Sharpened",
		},
	}
	venom := &Infusion { Name: "Venom" }
	keen := &Infusion { Name: "Keen" }

	cases := []struct {
		durability int32
		infusions [INFUSION_SLOT_COUNT]*Infusion
		expected string
	} {
		{ durability: 100, infusions: [INFUSION_SLOT_COUNT]*Infusion { nil, nil }, expected: "Iron Sword" },
		{ durability: 100, infusions: [INFUSION_SLOT_COUNT]*Infusion { venom, nil }, expected: "Iron Sword (Venom)" },
		{ durability: 100, infusions: [INFUSION_SLOT_COUNT]*Infusion { nil, keen }, expected: "Iron Sword (Keen)" },
		{ durability: 10, infusions: [INFUSION_SLOT_COUNT]*Infusion { venom, keen }, expected: "Damaged Iron Sword (Venom, Keen)" },
		{ durability: 150, infusions: [INFUSION_SLOT_COUNT]*Infusion { venom, nil }, expected: "Sharpened Iron Sword (Venom)" },
	}
	for _, testCase := range cases {
		item := Item {
			ItemType: itemType,
			Amount: 1,
			Durability: testCase.durability,
			Infusions: testCase.infusions,
		}
		got := item.NameWithCondition()
		if got != testCase.expected {
			t.Errorf("NameWithCondition() with durability %d: expected %q, got %q", testCase.durability, testCase.expected, got)
		}
	}
}
