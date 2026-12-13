import { type Spells } from './socket_message';
import { formatListTable } from './view_format';

// Builds the view panel's spells mode, one string per line: the prepared spells, with the used spell slots in the title, above the known spells
export const formatSpellTables = (spells: Spells): string[] => {
  return [
    ...formatListTable(`Prepared Spells (${spells.prepared.length} / ${spells.slots})`, spells.prepared),
    ...formatListTable('Known Spells', spells.known),
  ];
};
