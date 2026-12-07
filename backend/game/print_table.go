package game

import (
	"fmt"
	"strings"
)

func printTable(player *Player, title string, headers []string, rows []string) {
	columns := len(headers)
	columnWidths := getTableColumnWidths(headers, rows)

	// Determine the title width
	tableWidth := getTableWidth(columnWidths)
	if len(title) + 4 > tableWidth {
		diff := (len(title) + 4) - tableWidth
		tableWidth += diff
		columnWidths[columns - 1] += diff
	}

	// Print title
	printTableEdge(player, tableWidth)
	printTableTitle(player, title, tableWidth)
	printTableDivider(player, tableWidth)

	printTableRow(player, columnWidths, headers, 0)
	printTableDivider(player, tableWidth)

	for offset := 0; offset < len(rows); offset += columns {
		printTableRow(player, columnWidths, rows, offset)
	}

	printTableEdge(player, tableWidth)
}

func printTableTitle(player *Player, title string, tableWidth int) {
	player.send(fmt.Sprintf("| %-*s |", tableWidth - 4, title))
}

func printTableEdge(player *Player, tableWidth int) {
	player.send(fmt.Sprintf("+%s+", strings.Repeat("-", tableWidth - 2)))
}

func printTableDivider(player *Player, tableWidth int) {
	player.send(fmt.Sprintf("|%s|", strings.Repeat("-", tableWidth - 2)))
}

func getTableColumnWidths(headers []string, rows []string) []int {
	// Determine column size
	columns := len(headers)
	columnWidth := make([]int, columns)
	for index := range columns {
		columnWidth[index] = len(headers[index])
	}

	for index := 0; index < len(rows); index += columns {
		for col := range columns {
			columnWidth[col] = max(columnWidth[col], len(rows[index + col]))
		}
	}

	return columnWidth
}

func getTableWidth(columnWidths []int) int {
	tableWidth := (3 * len(columnWidths)) + 1
	for _, width := range columnWidths {
		tableWidth += width
	}

	return tableWidth
}

func printTableRow(player *Player, columnWidth []int, rows []string, offset int) {
	var builder strings.Builder
	builder.WriteByte('|')

	for col := range len(columnWidth) {
		if rows[offset + col] == "-" {
			// Puts "---" in the center of the column
			message := "---"
			padding := columnWidth[col] - len(message)
			leftPad := (padding / 2) + 1
			rightPad := (padding - leftPad) + 2
			builder.WriteString(strings.Repeat(" ", leftPad))
			builder.WriteString(message)
			builder.WriteString(strings.Repeat(" ", rightPad))
			builder.WriteByte('|')
		} else {
			fmt.Fprintf(&builder, " %-*s |", columnWidth[col], rows[offset + col])
		}
	}

	player.send(builder.String())
}
