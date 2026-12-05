package git

import (
	"strconv"
	"strings"
)

// Area says where a change lives.
type Area int

const (
	Conflicted Area = iota
	Staged
	Unstaged
	Untracked
)

func (a Area) String() string {
	switch a {
	case Conflicted:
		return "Conflicts"
	case Staged:
		return "Staged"
	case Unstaged:
		return "Unstaged"
	default:
		return "Untracked"
	}
}

// Change is one file in one area. A file that is both staged and modified
// again shows up twice, once per area.
type Change struct {
	Path     string
	OrigPath string // set for renames and copies
	Area     Area
	Code     byte // M A D R C T U ?
}

// Key identifies a change across refreshes.
func (c Change) Key() string { return c.Area.String() + "\x00" + c.Path }

// Status is the parsed output of git status.
type Status struct {
	Branch   string
	Upstream string
	Ahead    int
	Behind   int
	Changes  []Change
	Raw      []byte // unparsed output, used to detect changes cheaply
}

// Status runs git status.
func (r *Repo) Status() (*Status, error) {
	out, err := r.Run("status", "--porcelain=v2", "-z", "--branch", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	st := ParseStatus(out)
	return st, nil
}

// ParseStatus parses `git status --porcelain=v2 -z --branch`.
func ParseStatus(out []byte) *Status {
	st := &Status{Raw: out}
	recs := strings.Split(string(out), "\x00")
	for i := 0; i < len(recs); i++ {
		rec := recs[i]
		if rec == "" {
			continue
		}
		switch rec[0] {
		case '#':
			f := strings.Fields(rec)
			if len(f) < 3 {
				continue
			}
			switch f[1] {
			case "branch.head":
				st.Branch = f[2]
			case "branch.upstream":
				st.Upstream = f[2]
			case "branch.ab":
				if len(f) >= 4 {
					st.Ahead, _ = strconv.Atoi(strings.TrimPrefix(f[2], "+"))
					st.Behind, _ = strconv.Atoi(strings.TrimPrefix(f[3], "-"))
				}
			}
		case '1':
			f := strings.SplitN(rec, " ", 9)
			if len(f) == 9 {
				st.addXY(f[1], f[8], "")
			}
		case '2':
			f := strings.SplitN(rec, " ", 10)
			orig := ""
			if i+1 < len(recs) {
				i++
				orig = recs[i]
			}
			if len(f) == 10 {
				st.addXY(f[1], f[9], orig)
			}
		case 'u':
			f := strings.SplitN(rec, " ", 11)
			if len(f) == 11 {
				st.Changes = append(st.Changes, Change{Path: f[10], Area: Conflicted, Code: 'U'})
			}
		case '?':
			st.Changes = append(st.Changes, Change{Path: rec[2:], Area: Untracked, Code: '?'})
		}
	}
	return st
}

func (st *Status) addXY(xy, path, orig string) {
	if len(xy) != 2 {
		return
	}
	if x := xy[0]; x != '.' {
		st.Changes = append(st.Changes, Change{Path: path, OrigPath: orig, Area: Staged, Code: x})
	}
	if y := xy[1]; y != '.' {
		c := Change{Path: path, Area: Unstaged, Code: y}
		st.Changes = append(st.Changes, c)
	}
}

// ByArea returns the changes of one area, in git's order (sorted by path).
func (st *Status) ByArea(a Area) []Change {
	var out []Change
	for _, c := range st.Changes {
		if c.Area == a {
			out = append(out, c)
		}
	}
	return out
}

// PathCodes maps each changed path to the code shown in the file tree. Working
// tree state wins over staged state, conflicts win over both.
func (st *Status) PathCodes() map[string]byte {
	m := map[string]byte{}
	prio := map[Area]int{Staged: 1, Untracked: 2, Unstaged: 3, Conflicted: 4}
	best := map[string]int{}
	for _, c := range st.Changes {
		if p := prio[c.Area]; p > best[c.Path] {
			best[c.Path] = p
			m[c.Path] = c.Code
		}
	}
	return m
}
