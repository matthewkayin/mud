export type PlayerStatus = {
  hp: number;
  maxHp: number;
  mp: number;
  maxMp: number;
  action: boolean;
  conditions: string[];
  hidden: boolean;
};

export type InventoryItem = {
  name: string;
  amount: number;
  size: number;
};

export type Inventory = {
  size: number;
  capacity: number;
  items: InventoryItem[];
};

// name is empty when nothing is equipped in the slot
export type EquipmentSlot = {
  slot: string;
  name: string;
};

// One mob in the player's room. name and target include the mob's fuzzy number when several mobs in the room share its name
// target is empty when the mob isn't targeting a mob in the room
export type RoomMob = {
  name: string;
  condition: string;
  target: string;
};

// A named number on the character sheet, such as an attribute or stat
// percent is true when the value is shown with a '%' after it
export type SheetValue = {
  name: string;
  value: number;
  percent: boolean;
};

// A weapon the character attacks with, with the damage and penetration of each of its attacks
// slot is 'Main Hand', 'Off Hand', 'Both Hands' for a two-handed weapon, or 'Unarmed', when name is empty
// criticalModifier is the crit damage multiplier as text, such as '1.2'
// attacks is how many attacks the weapon makes each round
export type SheetWeapon = {
  slot: string;
  name: string;
  damage: number;
  penetration: number;
  criticalModifier: string;
  attacks: number;
};

// exp is the experience earned toward the next level, out of expNext
export type CharacterSheet = {
  name: string;
  race: string;
  class: string;
  // Empty when the character has no job
  job: string;
  level: number;
  exp: number;
  expNext: number;
  attributes: SheetValue[];
  stats: SheetValue[];
  weapons: SheetWeapon[];
  skills: string[];
};

// The player's prepared and known spells, and slots, the number of spells they can have prepared at once
export type Spells = {
  prepared: string[];
  known: string[];
  slots: number;
};

export type SocketMessage = {
  message: string | null;
  status?: PlayerStatus;
  map?: number[];
  inv?: Inventory;
  equip?: EquipmentSlot[];
  mobs?: RoomMob[];
  sheet?: CharacterSheet;
  spells?: Spells;
  // The names of the character's known recipes
  recipes?: string[];
};
