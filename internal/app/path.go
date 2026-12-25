package app

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Kinds of lines. A note is for the people who work on the scene: no character hears it and it is never sent or published.
const (
	Say    = "say"
	Act    = "act"
	Tell   = "tell"
	Enter  = "enter"
	Leave  = "leave"
	Remark = "note"
)

// Line is one line of a scene. Lines form a tree: a branch is the way from its last line back to the first.
type Line struct {
	ID, Parent, Char, User, At int64
	Kind, Origin, Text         string
	To                         []int64 // for an aside: the only characters who hear it besides the speaker
	N                          int64   // which wording this is
	Heard                      []int64 // worked out by walk, never stored
}

// Part is a character in a scene.
type Part struct {
	Char, SheetN, Player int64
	Name, Want           string
	Model, Starts        bool
	Sheet                Sheet
}

// Scene is a scene with everything needed to work out who heard what.
type Scene struct {
	Row
	Cast     []Part
	Lines    map[int64]*Line
	Branches []Row
}

func (s *Scene) part(id int64) *Part {
	for i := range s.Cast {
		if s.Cast[i].Char == id {
			return &s.Cast[i]
		}
	}
	return nil
}

func (s *Scene) branch(id int64) Row {
	for _, b := range s.Branches {
		if b.I("id") == id {
			return b
		}
	}
	return nil
}

func (s *Scene) name(id int64) string {
	if p := s.part(id); p != nil {
		return p.Name
	}
	return "Someone"
}

// path returns the lines from the first one to tip, and who is there after the last one.
func (s *Scene) path(tip int64) ([]*Line, []int64) {
	out := []*Line{}
	for seen := map[int64]bool{}; tip != 0 && !seen[tip]; {
		seen[tip] = true
		l := s.Lines[tip]
		if l == nil {
			break
		}
		out = append(out, l)
		tip = l.Parent
	}
	slices.Reverse(out)
	return out, s.walk(out)
}

// walk works out who heard each line. A character hears a line only while it is there, and an aside only when
// it is spoken to. Whoever leaves hears nothing after that until it comes back.
func (s *Scene) walk(path []*Line) []int64 {
	here := []int64{}
	for _, p := range s.Cast {
		if p.Starts {
			here = append(here, p.Char)
		}
	}
	for _, l := range path {
		if l.Kind == Enter && !slices.Contains(here, l.Char) && s.part(l.Char) != nil {
			here = append(slices.Clone(here), l.Char)
		}
		switch {
		case l.Kind == Remark:
			l.Heard = nil
		case len(l.To) > 0:
			l.Heard = []int64{}
			for _, c := range here {
				if c == l.Char || slices.Contains(l.To, c) {
					l.Heard = append(l.Heard, c)
				}
			}
		default:
			l.Heard = slices.Clone(here)
		}
		if l.Kind == Leave {
			here = slices.DeleteFunc(slices.Clone(here), func(c int64) bool { return c == l.Char })
		}
	}
	return here
}

// Rules for who speaks next.
var Rules = map[string]string{"named": "Whoever is named", "order": "Turn order", "director": "The director chooses"}

// next says who speaks next and why. The same lines always give the same answer.
func (s *Scene) next(path []*Line, here []int64) (int64, string) {
	order := []int64{}
	for _, p := range s.Cast {
		if slices.Contains(here, p.Char) {
			order = append(order, p.Char)
		}
	}
	if len(order) == 0 {
		return 0, "Nobody is on the scene."
	}
	if s.S("rule") == "director" {
		if n := s.I("next_id"); slices.Contains(order, n) {
			return n, "The director chose " + s.name(n) + "."
		}
		return 0, "The director has not chosen yet."
	}
	spoken := []*Line{}
	for _, l := range path {
		if (l.Kind == Say || l.Kind == Act) && l.Char != 0 {
			spoken = append(spoken, l)
		}
	}
	if len(spoken) == 0 {
		return order[0], s.name(order[0]) + " is first in the order."
	}
	last := spoken[len(spoken)-1]
	if s.S("rule") == "named" {
		if len(last.To) > 0 {
			for _, c := range last.To {
				if slices.Contains(order, c) && c != last.Char {
					return c, "The last line was for " + s.name(c) + " alone."
				}
			}
		}
		text, best, at := words(last.Text), int64(0), -1
		for _, c := range order {
			if c == last.Char {
				continue
			}
			for _, n := range s.part(c).names() {
				if i := find(text, words(n)); i > at {
					best, at = c, i
				}
			}
		}
		if best != 0 {
			return best, "The last line names " + s.name(best) + "."
		}
		for i := len(spoken) - 2; i >= 0; i-- {
			if c := spoken[i].Char; c != last.Char && slices.Contains(order, c) {
				return c, "Nobody is named, so " + s.name(c) + ", who spoke before, answers."
			}
		}
	}
	// the next one in the order of the cast, also when the last speaker has left
	from := slices.IndexFunc(s.Cast, func(p Part) bool { return p.Char == last.Char })
	for i := 1; i <= len(s.Cast); i++ {
		if c := s.Cast[(from+i+len(s.Cast))%len(s.Cast)].Char; slices.Contains(order, c) {
			return c, "In the order, " + s.name(c) + " comes after " + s.name(last.Char) + "."
		}
	}
	return 0, ""
}

func (p *Part) names() []string { return names(p.Name, p.Sheet) }

// names lists the ways a character is called: full name, first name and other names.
func names(name string, d Sheet) []string {
	out := []string{name}
	if f := strings.Fields(name); len(f) > 1 && len([]rune(f[0])) > 2 {
		switch strings.ToLower(f[0]) {
		case "the", "old", "little", "mrs", "miss", "madame", "captain", "doctor", "professor", "aunt", "uncle":
		default:
			out = append(out, f[0])
		}
	}
	return append(out, d.Aliases...)
}

// words splits a text into lower-case words. Comparing words and not positions keeps this right for letters
// whose lower case has another length.
func words(s string) []string {
	out := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && !unicode.Is(unicode.Mc, r)
	})
	for i := range out {
		out[i] = strings.ToLower(out[i])
	}
	return out
}

// find returns the last place where term stands in text, or -1.
func find(text, term []string) int {
	if len(term) == 0 {
		return -1
	}
	for i := len(text) - len(term); i >= 0; i-- {
		if slices.Equal(text[i:i+len(term)], term) {
			return i
		}
	}
	return -1
}

func mentions(text, term string) bool { return find(words(text), words(term)) >= 0 }

func ids(s string) []int64 {
	out := []int64{}
	for _, p := range strings.Split(s, ",") {
		if n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil && n > 0 && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func join(ns []int64) string {
	out := []string{}
	for _, n := range ns {
		out = append(out, strconv.FormatInt(n, 10))
	}
	return strings.Join(out, ",")
}
