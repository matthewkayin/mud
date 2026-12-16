// The view panel's standard line width, which is also the inventory table's width for the default capacity
export const VIEW_WIDTH = 70;

// Wide enough for "Damaged Sword of the Forgotten Kingdom"; longer item names in the view panel's tables are truncated
export const MAX_ITEM_NAME_WIDTH = 38;

const TRUNCATION_SUFFIX = '...';

// A '+---- Title ----+' line, width columns wide, with the title centered
export const formatViewHeader = (title: string, width: number): string => {
  const paddedTitle = ` ${title} `;
  const dashCount = Math.max(width - 2 - paddedTitle.length, 0);
  const leftDashCount = Math.floor(dashCount / 2);
  const rightDashCount = dashCount - leftDashCount;
  return `+${'-'.repeat(leftDashCount)}${paddedTitle}${'-'.repeat(rightDashCount)}+`;
};

// Cuts text longer than width off with a trailing '...'
export const truncate = (text: string, width: number): string => {
  if (text.length <= width) {
    return text;
  }
  return text.slice(0, width - TRUNCATION_SUFFIX.length) + TRUNCATION_SUFFIX;
};

// Pads text with spaces on both sides to width columns, with any odd space on the right
export const centerText = (text: string, width: number): string => {
  const leftPadding = Math.floor(Math.max(width - text.length, 0) / 2);
  return (' '.repeat(leftPadding) + text).padEnd(width);
};

// A '| cell | cell |' table row, with each cell left-aligned in its column's width
export const formatRow = (cells: string[], widths: number[]): string => {
  const paddedCells = cells.map((cell, index) => ` ${cell.padEnd(widths[index])} `);
  return `|${paddedCells.join('|')}|`;
};

// The one-column table has a '|' and a space of padding on each side of its column
const LIST_COLUMN_WIDTH = VIEW_WIDTH - 4;

// A one-column bordered table of names, VIEW_WIDTH columns wide, with its title in the top border and a '(none)' row when names is empty
export const formatListTable = (title: string, names: string[]): string[] => {
  const widths = [LIST_COLUMN_WIDTH];

  const lines = [formatViewHeader(title, VIEW_WIDTH)];
  if (names.length === 0) {
    lines.push(formatRow(['(none)'], widths));
  }
  for (const name of names) {
    lines.push(formatRow([truncate(name, LIST_COLUMN_WIDTH)], widths));
  }
  lines.push(`+${'-'.repeat(VIEW_WIDTH - 2)}+`);

  return lines;
};

// Joins entries with separator into rows no wider than width, starting a new row before an entry that wouldn't fit
// An entry wider than width gets a row of its own
export const wrapEntries = (entries: string[], separator: string, width: number): string[] => {
  const rows: string[] = [];
  let row = '';
  entries.forEach((entry) => {
    if (row !== '' && row.length + separator.length + entry.length > width) {
      rows.push(row);
      row = entry;
    } else {
      row = row === '' ? entry : `${row}${separator}${entry}`;
    }
  });
  if (row !== '') {
    rows.push(row);
  }

  return rows;
};
