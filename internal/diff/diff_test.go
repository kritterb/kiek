package diff

import "testing"

const sample = `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -10,4 +10,5 @@ func main() {
 	a := 1
-	b := 2
+	b := 3
+	c := 4
 	return
\ No newline at end of file
`

func TestParse(t *testing.T) {
	f := Parse(sample)
	if f.Added != 2 || f.Removed != 1 {
		t.Fatalf("added/removed = %d/%d", f.Added, f.Removed)
	}
	want := []Line{
		{Kind: Hunk},
		{Kind: Context, Text: "\ta := 1", Old: 10, New: 10},
		{Kind: Removed, Text: "\tb := 2", Old: 11},
		{Kind: Added, Text: "\tb := 3", New: 11},
		{Kind: Added, Text: "\tc := 4", New: 12},
		{Kind: Context, Text: "\treturn", Old: 12, New: 13},
		{Kind: NoNewline},
	}
	got := f.Lines[4:]
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Kind != w.Kind || (w.Text != "" && g.Text != w.Text) || g.Old != w.Old || g.New != w.New {
			t.Errorf("line %d: got %+v, want %+v", i, g, w)
		}
	}
}

func TestParseBinary(t *testing.T) {
	f := Parse("diff --git a/x.png b/x.png\nindex 1..2 100644\nBinary files a/x.png and b/x.png differ\n")
	if !f.Binary {
		t.Fatal("expected binary")
	}
}

func TestParseCombined(t *testing.T) {
	f := Parse("diff --cc a.txt\n@@@ -1,1 -1,1 +1,5 @@@\n++<<<<<<< HEAD\n +ours\n++=======\n+ theirs\n++>>>>>>> b\n")
	if f.Added != 5 {
		t.Fatalf("added = %d, want 5", f.Added)
	}
	if f.Lines[2].Text != "<<<<<<< HEAD" || f.Lines[2].New != 1 {
		t.Errorf("unexpected line: %+v", f.Lines[2])
	}
}
