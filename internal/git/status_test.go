package git

import (
	"strings"
	"testing"
)

func TestParseStatus(t *testing.T) {
	recs := []string{
		"# branch.oid 1234",
		"# branch.head main",
		"# branch.upstream origin/main",
		"# branch.ab +2 -1",
		"1 M. N... 100644 100644 100644 aaa bbb staged.go",
		"1 .M N... 100644 100644 100644 aaa bbb dir/with space.go",
		"1 MM N... 100644 100644 100644 aaa bbb both.go",
		"2 R. N... 100644 100644 100644 aaa bbb R100 new.go", "old.go",
		"u UU N... 100644 100644 100644 100644 a b c conflict.go",
		"? notes.txt",
		"",
	}
	st := ParseStatus([]byte(strings.Join(recs, "\x00")))
	if st.Branch != "main" || st.Upstream != "origin/main" || st.Ahead != 2 || st.Behind != 1 {
		t.Fatalf("branch info wrong: %+v", st)
	}
	want := []Change{
		{Path: "staged.go", Area: Staged, Code: 'M'},
		{Path: "dir/with space.go", Area: Unstaged, Code: 'M'},
		{Path: "both.go", Area: Staged, Code: 'M'},
		{Path: "both.go", Area: Unstaged, Code: 'M'},
		{Path: "new.go", OrigPath: "old.go", Area: Staged, Code: 'R'},
		{Path: "conflict.go", Area: Conflicted, Code: 'U'},
		{Path: "notes.txt", Area: Untracked, Code: '?'},
	}
	if len(st.Changes) != len(want) {
		t.Fatalf("got %d changes, want %d: %+v", len(st.Changes), len(want), st.Changes)
	}
	for i, c := range want {
		if st.Changes[i] != c {
			t.Errorf("change %d: got %+v, want %+v", i, st.Changes[i], c)
		}
	}
	codes := st.PathCodes()
	if codes["both.go"] != 'M' || codes["notes.txt"] != '?' || codes["conflict.go"] != 'U' {
		t.Errorf("path codes wrong: %v", codes)
	}
}
