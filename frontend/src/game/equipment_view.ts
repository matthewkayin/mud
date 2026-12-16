import { type EquipmentInfusion, type EquipmentSlot, type EquipmentWeapon } from './socket_message';
import { VIEW_WIDTH, formatViewHeader, truncate, wrapEntries } from './view_format';

// Shown in place of the item name for an empty slot
const EMPTY_SLOT_TEXT = '---';

// Effect lines are indented this much further than the infusion they belong to
const EFFECT_INDENT = '  ';

const formatWeaponNumbers = (weapon: EquipmentWeapon): string =>
  `Damage ${weapon.damage} | Penetration ${weapon.penetration} | Critical Modifier ${weapon.criticalModifier}`;

const formatInfusionHeading = (infusion: EquipmentInfusion): string => {
  if (infusion.usesRemaining <= 0) {
    return `${infusion.slot} - ${infusion.name}`;
  }
  const usesText = infusion.usesRemaining === 1 ? 'use' : 'uses';
  return `${infusion.slot} - ${infusion.name} (${infusion.usesRemaining} ${usesText} left)`;
};

const getItemText = (slot: EquipmentSlot): string => {
  if (slot.name !== '') {
    return slot.name;
  }
  return slot.weapon === undefined ? EMPTY_SLOT_TEXT : `${EMPTY_SLOT_TEXT} (Unarmed)`;
};

// One slot's lines: the slot and item on the first, then the weapon's numbers, the item's stats wrapped to fit,
// and each infusion with its effects, all lined up under the item name
const formatSlotLines = (slot: EquipmentSlot, labelWidth: number): string[] => {
  const indent = ' '.repeat(labelWidth + 3);
  const valueWidth = VIEW_WIDTH - indent.length;

  const rows: string[] = [truncate(getItemText(slot), valueWidth)];
  if (slot.weapon !== undefined) {
    rows.push(formatWeaponNumbers(slot.weapon));
  }
  rows.push(...wrapEntries(slot.stats, ' | ', valueWidth));
  slot.infusions.forEach((infusion) => {
    rows.push(truncate(formatInfusionHeading(infusion), valueWidth));
    infusion.effects.forEach((effect) => rows.push(EFFECT_INDENT + effect));
  });

  return rows.map((row, index) => (index === 0 ? `${slot.slot.padEnd(labelWidth)} : ${row}` : indent + row));
};

// Builds the view panel's equipment mode, one string per line, with a VIEW_WIDTH header
// The blank off hand entry sent while a two-handed weapon is equipped is left out
export const formatEquipmentView = (equipment: EquipmentSlot[]): string[] => {
  const shownSlots = equipment.filter((slot) => slot.slot !== '');
  const labelWidth = Math.max(0, ...shownSlots.map((slot) => slot.slot.length));

  return [
    formatViewHeader('Equipment', VIEW_WIDTH),
    ...shownSlots.flatMap((slot) => formatSlotLines(slot, labelWidth)),
  ];
};
