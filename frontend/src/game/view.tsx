import { useEffect, useRef } from 'react';
import { textLineToParagraph } from './text_line';
import { type ViewMode } from './view_mode';
import { formatInventoryTable, getInventoryTableWidth } from './inventory_table';
import { formatEquipmentTable } from './equipment_table';
import { formatMobTable } from './mob_table';
import { formatCharacterSheet } from './character_sheet';
import { formatSpellTables } from './spell_table';
import { VIEW_WIDTH, formatListTable, formatViewHeader } from './view_format';
import { type EquipmentSlot, type Inventory, type RoomMob, type CharacterSheet, type Spells } from './socket_message';

const VIEW_TITLES: Record<ViewMode, string> = {
  help: 'Help',
  chat: 'Chat',
  inventory: 'Inventory',
  mobs: 'Mobs',
  stats: 'Stats',
  spells: 'Spells',
  recipes: 'Recipes',
};

const VIEW_HELP_LINES = [
  "This is the view panel. Type 'view <mode>' to change what it shows.",
  "\n",
  "The view modes are:",
  "  help      - the screen you're looking at right now",
  "  chat      - a history of chat messages",
  "  inventory - your items and equipment",
  "  mobs      - the mobs in your room, their condition and who they are targeting",
  "  stats     - your character sheet",
  "  spells    - your prepared and known spells",
  "  recipes   - the crafting recipes you know",
  "\n",
  "You can also use 'view equipment' and 'view inv' to access the 'inventory' mode.",
];

type ViewProps = {
  mode: ViewMode;
  isInWorld: boolean;
  chatLines: string[];
  inventory: Inventory | null;
  equipment: EquipmentSlot[] | null;
  roomMobs: RoomMob[] | null;
  characterSheet: CharacterSheet | null;
  spells: Spells | null;
  recipes: string[] | null;
};

export const View = ({ mode, isInWorld, chatLines, inventory, equipment, roomMobs, characterSheet, spells, recipes }: ViewProps) => {
  // A ref rather than state, since changing it never needs a re-render
  const shouldScrollToBottomRef = useRef(true);
  const containerRef = useRef<HTMLDivElement>(null);

  let lines: string[] = [];
  if (mode === 'help') {
    lines = VIEW_HELP_LINES;
  } else if (mode === 'chat') {
    lines = chatLines;
  } else if (mode === 'inventory' && inventory !== null && equipment !== null) {
    // The equipment table on top, stretched to the inventory table's width
    lines = [...formatEquipmentTable(equipment, getInventoryTableWidth(inventory)), ...formatInventoryTable(inventory)];
  } else if (mode === 'mobs' && roomMobs !== null) {
    lines = formatMobTable(roomMobs);
  } else if (mode === 'stats' && characterSheet !== null) {
    lines = formatCharacterSheet(characterSheet);
  } else if (mode === 'spells' && spells !== null) {
    lines = formatSpellTables(spells);
  } else if (mode === 'recipes' && recipes !== null) {
    lines = formatListTable('Known Recipes', recipes);
  }

  // Tables and the character sheet include their own header
  const isTable = mode === 'inventory' || mode === 'mobs' || mode === 'stats' || mode === 'spells' || mode === 'recipes';

  // Start the tables and the character sheet scrolled to the top, so the first rows (such as the equipment) stay visible, and every other mode scrolled to the bottom
  useEffect(() => {
    shouldScrollToBottomRef.current = !isTable;
    const container = containerRef.current;
    if (isTable && container !== null) {
      container.scrollTop = 0;
    }
  }, [mode, isTable]);

  // Outside the tables, keep following new lines while scrolled to the bottom
  useEffect(() => {
    const container = containerRef.current;
    if (container === null || isTable) {
      return;
    }

    // Set scrollTop directly rather than using scrollIntoView, which would also scroll the page
    if (shouldScrollToBottomRef.current) {
      container.scrollTop = container.scrollHeight;
    }
  }, [mode, isTable, isInWorld, chatLines, inventory, equipment, roomMobs, characterSheet, spells, recipes]);

  const onScroll = (event: React.UIEvent<HTMLDivElement>) => {
    const { scrollTop, scrollHeight, clientHeight } = event.currentTarget;
    // scrollTop can be fractional on displays with a non-integer pixel ratio, so allow a small tolerance
    const distanceFromBottom = scrollHeight - clientHeight - scrollTop;
    shouldScrollToBottomRef.current = distanceFromBottom < 2;
  };

  return (
    <div className="view" ref={containerRef} onScroll={onScroll}>
      {isInWorld && !isTable && <div className="view-preformatted">{textLineToParagraph(formatViewHeader(VIEW_TITLES[mode], VIEW_WIDTH), 0)}</div>}
      {isInWorld && !isTable && lines.map((line, index) => textLineToParagraph(line, index))}
      {isInWorld && isTable && <div className="view-preformatted">{lines.map((line, index) => textLineToParagraph(line, index))}</div>}
    </div>
  );
};
