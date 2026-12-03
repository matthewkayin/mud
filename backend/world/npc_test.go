package world

import (
	"testing"

	"github.com/mmcdole/lunar"
)

func TestInjectDialogSubjectsIntoString(test *testing.T) {
	npc := &Npc{
		data: &NpcData{
			dialog: map[string]*lua.Function{
				NPC_DIALOG_KEY_HAIL: nil,
				NPC_DIALOG_KEY_DEFAULT: nil,
				"ale": nil,
				"rumors": nil,
			},
		},
	}

	testCases := []struct {
		message string
		expected string
	}{
		{"Ask me about ale or rumors.", "Ask me about <d>ale</d> or <d>rumors</d>."},
		{"Rumors?", "<d>Rumors</d>?"},
		{"(ale),", "(<d>ale</d>),"},
		{"hail, ale's default ...", "hail, ale's default ..."},
		{"", ""},
	}

	for _, testCase := range testCases {
		result := npc.injectDialogSubjectsIntoString(testCase.message)
		if result != testCase.expected {
			test.Errorf("injectDialogSubjectsIntoString(%q) = %q, expected %q", testCase.message, result, testCase.expected)
		}
	}
}
