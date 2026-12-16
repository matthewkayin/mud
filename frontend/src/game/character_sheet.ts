import { type CharacterSheet, type SheetValue } from './socket_message';
import { VIEW_WIDTH, formatViewHeader, wrapEntries } from './view_format';

// Each line's label is padded to this width, so the values line up
const LABEL_WIDTH = 'Experience'.length;

// The indent for lines that continue a labelled line, the width of a label and its ' : '
const CONTINUATION_INDENT = ' '.repeat(LABEL_WIDTH + 3);

const STAT_COLUMN_COUNT = 2;
// Between a stat's padded name and its number
const STAT_NAME_GAP = '   ';
// Between the stat columns
const STAT_COLUMN_GAP = '      ';

// Stats shown under a different name than the server sends
const STAT_DISPLAY_NAMES: Record<string, string> = {
  Damage: 'Bonus Damage',
};

const getStatDisplayName = (name: string): string => STAT_DISPLAY_NAMES[name] ?? name;

const formatLabel = (label: string, value: string): string => `${label.padEnd(LABEL_WIDTH)} : ${value}`;

const formatSheetNumber = (sheetValue: SheetValue): string => `${sheetValue.value}${sheetValue.percent ? '%' : ''}`;

const formatSheetValue = (sheetValue: SheetValue): string => `${sheetValue.name} ${formatSheetNumber(sheetValue)}`;

// The stats in STAT_COLUMN_COUNT columns. In each column the names are padded to the widest name
// and the numbers are right-aligned to the widest number, so the numbers line up
const formatStatLines = (stats: SheetValue[]): string[] => {
  const numbers = stats.map(formatSheetNumber);
  const nameWidths = Array<number>(STAT_COLUMN_COUNT).fill(0);
  const numberWidths = Array<number>(STAT_COLUMN_COUNT).fill(0);
  stats.forEach((stat, index) => {
    const column = index % STAT_COLUMN_COUNT;
    nameWidths[column] = Math.max(nameWidths[column], getStatDisplayName(stat.name).length);
    numberWidths[column] = Math.max(numberWidths[column], numbers[index].length);
  });

  const entries = stats.map((stat, index) => {
    const column = index % STAT_COLUMN_COUNT;
    return `${getStatDisplayName(stat.name).padEnd(nameWidths[column])}${STAT_NAME_GAP}${numbers[index].padStart(numberWidths[column])}`;
  });

  const lines: string[] = [];
  for (let index = 0; index < entries.length; index += STAT_COLUMN_COUNT) {
    const row = entries.slice(index, index + STAT_COLUMN_COUNT).join(STAT_COLUMN_GAP);
    lines.push(index === 0 ? formatLabel('Stats', row) : CONTINUATION_INDENT + row);
  }

  return lines;
};

// The skills as a comma-separated list, wrapped onto more lines so none is wider than VIEW_WIDTH
const formatSkillLines = (skills: string[]): string[] => {
  if (skills.length === 0) {
    return [formatLabel('Skills', 'None')];
  }

  const entries = skills.map((skill, index) => (index === skills.length - 1 ? skill : `${skill},`));
  const rows = wrapEntries(entries, ' ', VIEW_WIDTH - CONTINUATION_INDENT.length);
  return rows.map((rowText, index) => index === 0 ? formatLabel('Skills', rowText) : CONTINUATION_INDENT + rowText);
};

// Builds the view panel's stats mode, one string per line, with a VIEW_WIDTH header
export const formatCharacterSheet = (sheet: CharacterSheet): string[] => [
  formatViewHeader('Stats', VIEW_WIDTH),
  formatLabel('Name', `<y>${sheet.name}</y>, Level ${sheet.level} ${sheet.race} ${getCharacterClassAndJob(sheet)}`),
  formatLabel('Experience', `${sheet.exp} / ${sheet.expNext}`),
  '\n',
  formatLabel('Attributes', sheet.attributes.map(formatSheetValue).join(' | ')),
  '\n',
  ...formatStatLines(sheet.stats),
  '\n',
  ...formatSkillLines(sheet.skills),
];

const getCharacterClassAndJob = (sheet: CharacterSheet): string => {
  if (sheet.job === '') {
    return sheet.class;
  }
  return `${sheet.class} and ${sheet.job}`;
}
