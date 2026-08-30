package main

import "strings"

// escapedNewline is what the shell passes through for "\n" inside double
// quotes: a literal backslash followed by the letter n, not a newline byte.
const escapedNewline = `\n`

// render turns input into ASCII art using the given banner lines.
// The input is split on escaped newlines into segments; each non-empty
// segment becomes a block of 8 rows, and the blocks are joined with a
// single newline between them.
func render(input string, lines []string) (string, error) {
	segments := strings.Split(input, escapedNewline)
	blocks := make([]string, 0, len(segments))
	drewArt := false

	for _, segment := range segments {
		block, err := renderSegment(segment, lines)
		if err != nil {
			return "", err
		}
		if block != "" {
			drewArt = true
		}
		blocks = append(blocks, block)
	}

	out := strings.Join(blocks, "\n")
	if !drewArt {
		// Only blank lines: the separators already terminate them all, so
		// adding another newline would produce one line too many.
		return out, nil
	}
	// The last row of art has no terminator yet.
	return out + "\n", nil
}

// renderSegment draws one line of text as 8 rows of art.
// An empty segment produces an empty string, which the caller turns into
// a blank line by joining it with its neighbours.
func renderSegment(segment string, lines []string) (string, error) {
	if segment == "" {
		return "", nil
	}

	rows := make([]string, 0, charHeight)
	for row := 0; row < charHeight; row++ {
		var sb strings.Builder
		for _, r := range segment {
			art, err := artLine(lines, r, row)
			if err != nil {
				return "", err
			}
			sb.WriteString(art)
		}
		rows = append(rows, sb.String())
	}
	return strings.Join(rows, "\n"), nil
}
