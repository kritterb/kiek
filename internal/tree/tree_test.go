package tree

import "testing"

func TestBuild(t *testing.T) {
	root := Build([]string{"b.go", "a/z.go", "a/b/c.txt", "A.md"}, map[string]byte{"a/b/c.txt": 'M'}, nil)
	vis := Visible(root)
	var names []string
	for _, n := range vis {
		names = append(names, n.Path)
	}
	want := []string{"a", "A.md", "b.go"}
	if len(names) != len(want) {
		t.Fatalf("visible = %v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("visible = %v, want %v", names, want)
		}
	}
	if vis[0].Code != '*' {
		t.Errorf("dir a should be marked as changed")
	}
	Reveal(root, "a/b/c.txt")
	if n := len(Visible(root)); n != 6 {
		t.Errorf("after reveal %d visible, want 6", n)
	}
	if !OpenDirs(root)["a/b"] {
		t.Errorf("a/b should be open")
	}
}
