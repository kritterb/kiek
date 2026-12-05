// Package tree builds a collapsible file tree from a flat list of paths.
package tree

import (
	"path"
	"sort"
	"strings"
)

// Node is a file or directory.
type Node struct {
	Name     string
	Path     string // slash separated, relative to the repository root
	Dir      bool
	Children []*Node
	Parent   *Node
	Open     bool
	Depth    int
	Code     byte // git status code of a file; for dirs: non-zero if anything below changed
}

// Build makes a tree of the given files. Directories that were open in prev
// stay open.
func Build(files []string, codes map[string]byte, open map[string]bool) *Node {
	root := &Node{Dir: true, Open: true, Depth: -1}
	dirs := map[string]*Node{"": root}
	var mkdir func(p string) *Node
	mkdir = func(p string) *Node {
		if n, ok := dirs[p]; ok {
			return n
		}
		parent := mkdir(parentDir(p))
		n := &Node{Name: path.Base(p), Path: p, Dir: true, Parent: parent, Depth: parent.Depth + 1, Open: open[p]}
		parent.Children = append(parent.Children, n)
		dirs[p] = n
		return n
	}
	for _, f := range files {
		parent := mkdir(parentDir(f))
		n := &Node{Name: path.Base(f), Path: f, Parent: parent, Depth: parent.Depth + 1, Code: codes[f]}
		parent.Children = append(parent.Children, n)
		if n.Code != 0 {
			for p := parent; p != nil; p = p.Parent {
				if p.Code == 0 {
					p.Code = '*'
				}
			}
		}
	}
	sortTree(root)
	return root
}

func parentDir(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i]
	}
	return ""
}

func sortTree(n *Node) {
	sort.Slice(n.Children, func(i, j int) bool {
		a, b := n.Children[i], n.Children[j]
		if a.Dir != b.Dir {
			return a.Dir
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	for _, c := range n.Children {
		if c.Dir {
			sortTree(c)
		}
	}
}

// Visible lists the nodes shown when walking the tree, root excluded.
func Visible(root *Node) []*Node {
	var out []*Node
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			out = append(out, c)
			if c.Dir && c.Open {
				walk(c)
			}
		}
	}
	walk(root)
	return out
}

// OpenDirs records which directories are open, to keep them open across rebuilds.
func OpenDirs(root *Node) map[string]bool {
	m := map[string]bool{}
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			if c.Dir {
				if c.Open {
					m[c.Path] = true
				}
				walk(c)
			}
		}
	}
	walk(root)
	return m
}

// Reveal opens every directory above path.
func Reveal(root *Node, p string) {
	n := Find(root, p)
	for n != nil && n.Parent != nil {
		n = n.Parent
		n.Open = true
	}
}

// Find returns the node at path, or nil.
func Find(root *Node, p string) *Node {
	n := root
	for _, part := range strings.Split(p, "/") {
		var next *Node
		for _, c := range n.Children {
			if c.Name == part {
				next = c
				break
			}
		}
		if next == nil {
			return nil
		}
		n = next
	}
	return n
}
