import { parseLine } from './parser';
import { TEXT_COLOR_VALUES } from './text_color';

// Renders a line of color-tagged text as a terminal-styled paragraph
// When onDialogClick is given, NPC dialog subjects are clickable and call it with the subject
export const textLineToParagraph = (line: string, index: number, onDialogClick?: (subject: string) => void) => {
  const tokens = parseLine(line);

  return (
    <p key={index} className="terminal-text">
      {tokens.map((token, tokenIndex) => {
        const style = { color: TEXT_COLOR_VALUES[token.color] };
        if (token.isDialog && onDialogClick) {
          return (
            <span key={tokenIndex} className="terminal-dialog-link" style={style} onClick={() => onDialogClick(token.text)}>
              {token.text}
            </span>
          );
        }
        return (<span key={tokenIndex} style={style}>{token.text}</span>);
      })}
    </p>
  );
};
