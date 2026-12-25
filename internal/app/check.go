package app

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Finding is something about a line that a person should look at. It never changes the line.
type Finding struct{ Kind, Text string }

// term is a word that not everyone may know: a clue, a place or a person of the story.
type term struct {
	name  string
	forms [][]string
	char  int64
	kind  string
}

// checker compares lines with sheets and with what each character has heard. No language model is involved.
type checker struct {
	sc    *Scene
	terms []term
	knows map[int64]map[string]bool // character -> term it knows by now
	last  map[string]string         // term -> where it came up while somebody was away
	all   []string                  // every name that may stand in a text
}

func (s *service) checker(db reader, sc *Scene) (*checker, error) {
	k := &checker{sc: sc, knows: map[int64]map[string]bool{}, last: map[string]string{}}
	cs, err := db.All("SELECT name,other FROM clues WHERE workspace_id=? ORDER BY id LIMIT 500", sc.I("workspace_id"))
	if err != nil {
		return nil, err
	}
	add := func(kind string, char int64, name string, more []string) {
		t := term{name: name, char: char, kind: kind}
		for _, n := range append([]string{name}, more...) {
			if w := words(n); len(w) > 0 {
				t.forms = append(t.forms, w)
			}
		}
		if len(t.forms) > 0 {
			k.terms = append(k.terms, t)
		}
	}
	for _, r := range cs {
		add("clue", 0, r.S("name"), list(r.S("other")))
	}
	ps, err := db.All("SELECT name FROM places WHERE workspace_id=? AND id<>? ORDER BY id LIMIT 200", sc.I("workspace_id"), sc.I("place_id"))
	if err != nil {
		return nil, err
	}
	for _, r := range ps {
		k.all = append(k.all, words(r.S("name"))...)
	}
	for _, p := range sc.Cast {
		for _, n := range p.names() {
			k.all = append(k.all, words(n)...)
		}
	}
	cache := map[int64]*Scene{}
	for _, p := range sc.Cast {
		k.knows[p.Char] = map[string]bool{}
		for _, t := range append([]string{sc.S("premise"), p.Want}, p.Sheet.texts()...) {
			k.learn(p.Char, t)
		}
		ts, err := toldTo(db, p.Char, sc.I("story_id"))
		if err != nil {
			return nil, err
		}
		es, err := before(db, sc, p.Char, cache)
		if err != nil {
			return nil, err
		}
		for _, x := range append(ts, es...) {
			if x.State != "forgotten" {
				k.learn(p.Char, x.Text)
			}
		}
	}
	return k, nil
}

func (k *checker) learn(char int64, text string) {
	w := words(text)
	for _, t := range k.terms {
		if !k.knows[char][t.name] && slices.ContainsFunc(t.forms, func(f []string) bool { return find(w, f) >= 0 }) {
			k.knows[char][t.name] = true
		}
	}
}

// line returns the findings for one line and then lets everyone who heard it learn from it.
// Lines have to come in their order.
func (k *checker) line(no int, l *Line) []Finding {
	out := []Finding{}
	if l.Kind == Remark {
		return out
	}
	w := words(l.Text)
	if p := k.sc.part(l.Char); p != nil && l.Kind == Say {
		for _, t := range k.terms {
			if t.char == l.Char || k.knows[l.Char][t.name] || !slices.ContainsFunc(t.forms, func(f []string) bool { return find(w, f) >= 0 }) {
				continue
			}
			text := p.Name + " mentions “" + t.name + "”, but was never told about it."
			if at := k.last[t.name]; at != "" {
				text += " It came up in " + at + ", when " + p.Name + " did not hear it."
			}
			out = append(out, Finding{"knows", text})
		}
		for _, x := range p.Sheet.Words {
			if find(w, words(x)) >= 0 {
				out = append(out, Finding{"word", "The sheet says that " + p.Name + " never says “" + x + "”."})
			}
		}
	}
	for _, p := range k.sc.Cast {
		out = append(out, facts(p.Name, p.names(), p.Sheet, l.Text, l.Kind == Say && l.Char == p.Char)...)
	}
	out = append(out, k.spelling(l.Text)...)
	for _, c := range l.Heard {
		k.learn(c, l.Text)
	}
	for _, t := range k.terms {
		if slices.ContainsFunc(t.forms, func(f []string) bool { return find(w, f) >= 0 }) {
			k.last[t.name] = fmt.Sprintf("line %d", no)
		}
	}
	return out
}

var numbers = map[string]string{"one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10", "eleven": "11", "twelve": "12"}

var colors = []string{"black", "white", "grey", "gray", "brown", "blue", "green", "red", "yellow", "orange", "purple", "pink", "blond", "blonde", "golden", "silver", "hazel", "amber"}

func number(w string) string {
	if n, ok := numbers[w]; ok {
		return n
	}
	if _, err := strconv.Atoi(w); err == nil {
		return w
	}
	return ""
}

func sentences(t string) []string {
	return keep(strings.FieldsFunc(t, func(r rune) bool { return strings.ContainsRune(".!?\n;…。؟", r) }))
}

// facts compares a text with the numbers and colours on a sheet. It speaks up only when a sentence is about the
// character, names the fact and gives another number or colour.
func facts(name string, called []string, d Sheet, text string, own bool) []Finding {
	out := []Finding{}
	for _, s := range sentences(text) {
		w := words(s)
		about := slices.ContainsFunc(called, func(n string) bool { return find(w, words(n)) >= 0 })
		me := own && slices.ContainsFunc(w, func(x string) bool { return x == "i" || x == "my" || x == "me" })
		if !about && !me {
			continue
		}
		if d.Age > 0 {
			for i, x := range w {
				n := number(x)
				if n == "" || n == strconv.Itoa(d.Age) {
					continue
				}
				after := i+2 < len(w) && (w[i+1] == "years" || w[i+1] == "year") && w[i+2] == "old"
				plain := me && i+1 == len(w) && i > 0 && (w[i-1] == "am" || w[i-1] == "m") && len(w) <= 4
				if after || plain {
					out = append(out, Finding{"fact", fmt.Sprintf("The sheet says that %s is %d, not %s.", name, d.Age, n)})
				}
			}
		}
		for _, f := range d.Facts {
			key, val := words(f.Key), words(f.Value)
			if find(w, key) < 0 {
				continue
			}
			other := func(is func(string) string) {
				want := ""
				for _, v := range val {
					if x := is(v); x != "" {
						want = x
					}
				}
				if want == "" {
					return
				}
				got := ""
				for _, x := range w {
					if y := is(x); y == want {
						return
					} else if y != "" {
						got = y
					}
				}
				if got != "" {
					out = append(out, Finding{"fact", fmt.Sprintf("The sheet says “%s: %s” about %s. This line says %s.", f.Key, f.Value, name, got)})
				}
			}
			other(number)
			other(func(x string) string {
				switch {
				case x == "gray":
					return "grey"
				case x == "blonde":
					return "blond"
				case slices.Contains(colors, x):
					return x
				}
				return ""
			})
		}
	}
	return out
}

// spelling finds capitalised words that are one letter away from a name in the cast.
func (k *checker) spelling(text string) []Finding {
	out, seen := []Finding{}, map[string]bool{}
	for _, x := range strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) }) {
		r := []rune(x)
		if len(r) < 4 || !unicode.IsUpper(r[0]) || seen[x] {
			continue
		}
		seen[x] = true
		low := strings.ToLower(x)
		if slices.Contains(k.all, low) || slices.Contains(k.all, strings.TrimSuffix(low, "s")) {
			continue
		}
		for _, p := range k.sc.Cast {
			hit := false
			for _, n := range p.names() {
				for _, part := range strings.Fields(n) {
					if len([]rune(part)) >= 4 && near([]rune(low), []rune(strings.ToLower(part))) {
						out, hit = append(out, Finding{"name", "“" + x + "” looks like a misspelling of " + part + "."}), true
						break
					}
				}
				if hit {
					break
				}
			}
			if hit {
				break
			}
		}
	}
	return out
}

// near reports whether one changed, added, missing or swapped letter turns a into b.
func near(a, b []rune) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 || slices.Equal(a, b) {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) < len(b) {
		return slices.Equal(a[i:], b[i+1:])
	}
	return slices.Equal(a[i+1:], b[i+1:]) || i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && slices.Equal(a[i+2:], b[i+2:])
}

// answer checks one answer on the test bench.
func answer(name string, d Sheet, q Row, text string) []Finding {
	w, out := words(text), []Finding{}
	has := func(x string) bool { return find(w, words(x)) >= 0 }
	if m := list(q.S("must")); len(m) > 0 && !slices.ContainsFunc(m, has) {
		out = append(out, Finding{"word", "None of these is in the answer: " + strings.Join(m, ", ") + "."})
	}
	for _, x := range list(q.S("never")) {
		if has(x) {
			out = append(out, Finding{"word", "The answer contains “" + x + "”."})
		}
	}
	for _, x := range d.Words {
		if has(x) {
			out = append(out, Finding{"word", "The sheet says that " + name + " never says “" + x + "”."})
		}
	}
	return append(out, facts(name, names(name, d), d, text, true)...)
}
