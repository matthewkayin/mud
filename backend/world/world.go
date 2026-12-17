package world

import (
	"io"
	"log"
	"io/fs"
	"math/rand/v2"
	"slices"
	"strings"
	"github.com/mmcdole/lunar"
)

const WORLD_SECONDS_PER_UPDATE = 3

type World struct {
	Mobs MobArray
	MessagePlayer func(playerKey string, message string)
	// Called when the world changes a player's inventory, so the game can update the player's inventory view
	PlayerInventoryChanged func(playerKey string)
	// Called when a player moves, so the game can update the player's minimap
	PlayerMinimapChanged func(playerKey string)
	Tick uint32
	// Every random roll in the world (combat, loot, initiative) uses this, so tests can seed it
	Random *rand.Rand
	// Results that tests forced for the next pass/fail checks of each type, used in order by rollCheck
	forcedCheckResults [CHECK_TYPE_COUNT][]bool
	// How many checks of each type rollCheck has made, forced or not, so tests can tell whether a check happened
	checkCounts [CHECK_TYPE_COUNT]int

	dataFolder fs.FS
	// Where scripts that call print write to
	scriptStdout io.Writer
	luaState *lua.State
	mobHandleType *lua.UserDataType[MobHandle]

	// The folder character saves are read from and written to. Defaults to CHARACTER_SAVES_FOLDER
	CharacterSavesFolder string
	Characters map[string]*Character
	PlayerCharacters map[string][]string

	RaceData map[string]*RaceData
	ClassData map[string]*ClassData
	JobData map[string]*JobData

	Spells map[string]*Spell
	ConditionTypes map[string]*ConditionType
	Infusions map[string]*Infusion

	ItemTypes map[string]*ItemType
	NextItemId ItemId
	ItemGold *ItemType

	Recipes map[string]*Recipe

	NpcData map[string]*NpcData

	// The name of every room file that parsed, keyed by its path relative to the rooms folder.
	// Filled even when the layout has errors
	RoomFileNames map[string]string
	Rooms []Room
	RoomPositionToIndex map[RoomPosition]int
	StartRoom int
}

// Loads the world's script data from the data folder. Characters are loaded separately with LoadCharacters.
// Every problem found in the data is returned. The world is returned even if some of those problems are errors,
// in which case the files with errors are left out of it. The error is only for failures unrelated to the data.
// scriptStdout is where scripts that call print write to
func NewWorld(dataFolder fs.FS, scriptStdout io.Writer) (*World, []ScriptProblem, error) {
	world := &World{
		dataFolder: dataFolder,
		scriptStdout: scriptStdout,
		Random: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		CharacterSavesFolder: CHARACTER_SAVES_FOLDER,
	}

	// Init script state
	err := world.scriptInit()
	if err != nil {
		world.scriptQuit()
		return nil, nil, err
	}

	// Load script data
	problems := make([]ScriptProblem, 0)
	loaders := []func() []ScriptProblem {
		world.loadConditions,
		world.loadInfusionData,
		world.loadSpells,
		world.loadItemTypes,
		world.loadRecipes,
		world.loadNpcData,
		world.loadRaceData,
		world.loadClassData,
		world.loadJobData,
		world.loadRoomData,
	}
	for _, loader := range loaders {
		problems = append(problems, loader()...)
	}

	// Init mob array
	world.Mobs = NewMobArray()

	return world, problems, nil
}

func (world *World) Quit() {
	world.scriptQuit()
}

// Character Management

func (world *World) GetCharacterIfExists(name string) (*Character, bool) {
	character, exists := world.Characters[strings.ToLower(name)]
	return character, exists
}

func (world *World) AddCharacter(playerKey string, character *Character) {
	world.Characters[strings.ToLower(character.Name)] = character

	// Alloc a characters list for this player if it does not exist
	_, exists := world.PlayerCharacters[playerKey]
	if !exists {
		world.PlayerCharacters[playerKey] = make([]string, 0, 1)
	}

	// Add the character to the player's characters list
	oldCharacterList := world.PlayerCharacters[playerKey]
	world.PlayerCharacters[playerKey] = append(oldCharacterList, character.Name)
}

func (world *World) RemoveCharacter(character *Character) {
	// Find the index of the character's name in the PlayerCharacters[playerKey] array
	playerCharacters := world.PlayerCharacters[character.PlayerKey]
	index := slices.IndexFunc(playerCharacters, func (characterName string) bool {
		return characterName == character.Name
	})

	// Remove the character's name at the index we just found, using ordered removal
	if index < len(world.PlayerCharacters[character.PlayerKey]) {
		world.PlayerCharacters[character.PlayerKey] = append(playerCharacters[:index], playerCharacters[index + 1:]...)
	} else {
		log.Printf("warn: character %s is being removed but does not exist in playerCharacters list for player %s.", character.Name, character.PlayerKey)
	}

	delete(world.Characters, strings.ToLower(character.Name))
	world.deleteCharacter(character)
}

func (world *World) MessageRoom(roomIndex int, message string) {
	room := &world.Rooms[roomIndex]
	for _, handle := range room.Occupants {
		mob := world.Mobs.Get(handle)
		mob.Message(world, message)
	}
}

func (world *World) Update() {
	// Reset rooms, writing this check here means that we only need to check the tick once for all rooms
	if world.Tick % ROOM_RESET_FREQUENCY == 0 {
		for index := range len(world.Rooms) {
			world.Rooms[index].Reset(world)
		}
	}

	for index := range len(world.Rooms) {
		world.Rooms[index].update(world)
	}

	world.Tick++
}
