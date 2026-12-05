// Package diff parses unified diffs as printed by git diff.
package diff

import (
	"strconv"
	"strings"
)

// Kind classifies a diff line.
type Kind int

const (
	Meta Kind = iota // diff --git, index, ---, +++, mode lines
	Hunk             // @@ -a,b +c,d @@
	Context
	Added
	Removed
	NoNewline // \ No newline at end of file
)

// Line is one line of a diff. Text excludes the +/-/space prefix.
type Line struct {
	Kind Kind
	Text string
	Old  int // line number in the old file, 0 if none
	New  int // line number in the new file, 0 if none
}

// File is a parsed diff of one file.
type File struct {
	Lines   []Line
	Binary  bool
	Added   int
	Removed int
}

// Parse parses the output of git diff for a single file. Combined diffs of
// merge conflicts (@@@) are understood well enough to show them.
func Parse(out string) *File {
	f := &File{}
	out = strings.TrimSuffix(out, "\n")
	if out == "" {
		return f
	}
	parents := 0 // number of prefix columns; 0 until the first hunk
	var oldN, newN int
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "@@"):
			parents = strings.IndexFunc(l, func(r rune) bool { return r != '@' }) - 1
			if parents < 1 {
				parents = 1
			}
			oldN, newN = hunkStart(l, parents)
			f.Lines = append(f.Lines, Line{Kind: Hunk, Text: l})
		case parents == 0:
			if strings.HasPrefix(l, "Binary files ") || strings.HasPrefix(l, "GIT binary patch") {
				f.Binary = true
			}
			f.Lines = append(f.Lines, Line{Kind: Meta, Text: l})
		case strings.HasPrefix(l, `\`):
			f.Lines = append(f.Lines, Line{Kind: NoNewline, Text: l})
		case strings.HasPrefix(l, "diff "):
			// A second file section (should not happen for single-path diffs).
			parents = 0
			f.Lines = append(f.Lines, Line{Kind: Meta, Text: l})
		default:
			prefix, text := l, ""
			if len(l) >= parents {
				prefix, text = l[:parents], l[parents:]
			}
			switch {
			case strings.Contains(prefix, "+"):
				f.Lines = append(f.Lines, Line{Kind: Added, Text: text, New: newN})
				newN++
				f.Added++
			case strings.Contains(prefix, "-"):
				f.Lines = append(f.Lines, Line{Kind: Removed, Text: text, Old: oldN})
				oldN++
				f.Removed++
			default:
				f.Lines = append(f.Lines, Line{Kind: Context, Text: text, Old: oldN, New: newN})
				oldN++
				newN++
			}
		}
	}
	if parents > 1 { // line numbers of combined diffs are not tracked per parent
		for i := range f.Lines {
			f.Lines[i].Old = 0
		}
	}
	return f
}

// hunkStart reads the first old and the new start line from a hunk header.
func hunkStart(h string, parents int) (old, new int) {
	fields := strings.Fields(h)
	for i, fl := range fields {
		if i == 0 {
			continue
		}
		if strings.HasPrefix(fl, "@") {
			break
		}
		n, _ := strconv.Atoi(strings.SplitN(fl[1:], ",", 2)[0])
		if fl[0] == '-' && old == 0 {
			old = n
		} else if fl[0] == '+' {
			new = n
		}
	}
	return old, new
}

// FromContent builds a diff that adds every line of content, used for
// untracked files.
func FromContent(content string) *File {
	f := &File{}
	content = strings.TrimSuffix(content, "\n")
	if content == "" {
		return f
	}
	for i, l := range strings.Split(content, "\n") {
		f.Lines = append(f.Lines, Line{Kind: Added, Text: l, New: i + 1})
		f.Added++
	}
	return f
}
