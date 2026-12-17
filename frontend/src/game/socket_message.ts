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

// The attack a weapon makes, with STR and the off-hand penalty already applied to damage
// criticalModifier is the crit damage multiplier as text, such as '1.2'
export type EquipmentWeapon = {
  damage: number;
  penetration: number;
  criticalModifier: string;
};

// An infusion or enchantment on a piece of equipment
// slot is 'Infusion' for a temporary infusion or 'Enchantment'
// usesRemaining is the temporary infusion's remaining uses, and 0 for an enchantment
// effects is one line per effect, such as '30% chance Poison on hit' or '+2 Resistance'
export type EquipmentInfusion = {
  slot: string;
  name: string;
  usesRemaining: number;
  effects: string[];
};

// name is empty when nothing is equipped in the slot
// While a two-handed weapon is equipped, the main hand's slot is 'Both Hands' and the off hand's slot and name are empty
// weapon is set for an equipped weapon, and for the first empty hand when the character attacks unarmed
// stats are the item's own stat bonuses, such as '+10% Deflection Amount', without its infusions' effects
// infusions are in slot order: the temporary infusion, then the enchantment
export type EquipmentSlot = {
  slot: string;
  name: string;
  weapon?: EquipmentWeapon;
  stats: string[];
  infusions: EquipmentInfusion[];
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
