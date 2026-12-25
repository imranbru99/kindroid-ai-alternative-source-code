package app

import (
	"encoding/json"
	"fmt"
	"html/template"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

// Fact is something about a character that lines are compared with.
type Fact struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Sheet is what is written down about a character.
type Sheet struct {
	Kind       string   `json:"kind"` // person or creature
	Age        int      `json:"age"`
	Role       string   `json:"role"`
	Look       string   `json:"look"`
	Aliases    []string `json:"other_names"`
	Voice      string   `json:"voice"`
	Background string   `json:"background"`
	Knows      []string `json:"knows"`
	Never      []string `json:"never_does"`
	Words      []string `json:"never_says"`
	Facts      []Fact   `json:"facts"`
	Samples    []string `json:"sample_lines"`
}

func sheetOf(doc string) Sheet {
	d := Sheet{}
	_ = json.Unmarshal([]byte(doc), &d)
	return d
}

func (d Sheet) doc() string { b, _ := json.Marshal(d); return string(b) }

func (d Sheet) texts() []string {
	out := []string{d.Role, d.Look, d.Voice, d.Background}
	for _, l := range [][]string{d.Aliases, d.Knows, d.Never, d.Samples} {
		out = append(out, l...)
	}
	for _, f := range d.Facts {
		out = append(out, f.Key+" "+f.Value)
	}
	return out
}

// tidy trims a sheet and checks its limits.
func (d *Sheet) tidy(name string) error {
	if name == "" || utf8.RuneCountInString(name) > 60 || strings.ContainsAny(name, "\n\r:") {
		return platform.UserError("A character needs a name of up to 60 characters, without a colon.")
	}
	if len(words(name)) == 0 {
		return platform.UserError("The name needs at least one letter or digit.")
	}
	switch d.Kind {
	case "person":
		if d.Age < 18 || d.Age > 150 {
			return platform.UserError("People in this app are adults. Enter an age from 18 to 150, or choose “animal, robot or other being”.")
		}
	case "creature":
		if d.Age < 0 || d.Age > 1000000 {
			return platform.UserError("This age is not possible.")
		}
	default:
		return platform.UserError("Choose whether the character is a person or another being.")
	}
	for _, x := range []*string{&d.Role, &d.Look, &d.Voice, &d.Background} {
		*x = strings.TrimSpace(strings.ReplaceAll(*x, "\r", ""))
	}
	if utf8.RuneCountInString(d.Role) > 200 || utf8.RuneCountInString(d.Look) > 600 || utf8.RuneCountInString(d.Voice) > 2000 || utf8.RuneCountInString(d.Background) > 6000 {
		return platform.UserError("A text is too long. Role: 200 characters, look: 600, voice: 2,000, background: 6,000.")
	}
	for _, x := range []*[]string{&d.Aliases, &d.Knows, &d.Never, &d.Words, &d.Samples} {
		*x = keep(*x)
		if len(*x) > 60 {
			return platform.UserError("A list on the sheet can have up to 60 entries.")
		}
		for _, l := range *x {
			if utf8.RuneCountInString(l) > 500 {
				return platform.UserError("An entry in a list can have up to 500 characters.")
			}
		}
	}
	fs := []Fact{}
	for _, f := range d.Facts {
		f.Key, f.Value = strings.TrimSpace(f.Key), strings.TrimSpace(f.Value)
		if f.Key == "" || f.Value == "" || len(f.Key) > 100 || len(f.Value) > 300 {
			return platform.UserError("Write each fact as word: value, for example eyes: green")
		}
		fs = append(fs, f)
	}
	if d.Facts = fs; len(fs) > 60 {
		return platform.UserError("A sheet can have up to 60 facts.")
	}
	return nil
}

func sheetForm(c *ctx) (string, Sheet, error) {
	age, _ := strconv.Atoi(c.F("age"))
	d := Sheet{Kind: c.F("kind"), Age: age, Role: c.F("role"), Look: c.F("look"), Aliases: list(c.F("aliases")), Voice: c.F("voice"), Background: c.F("background"), Knows: rows(c.F("knows")), Never: rows(c.F("never")), Words: list(c.F("words")), Samples: rows(c.F("samples"))}
	for _, l := range rows(c.F("facts")) {
		k, v, _ := strings.Cut(l, ":")
		d.Facts = append(d.Facts, Fact{k, v})
	}
	name := strings.Join(strings.Fields(c.F("name")), " ")
	return name, d, d.tidy(name)
}

// Text returns the sheet as form values.
func (d Sheet) Text() Row {
	fs := []string{}
	for _, f := range d.Facts {
		fs = append(fs, f.Key+": "+f.Value)
	}
	age := ""
	if d.Age > 0 {
		age = strconv.Itoa(d.Age)
	}
	return Row{"kind": d.Kind, "age": age, "role": d.Role, "look": d.Look, "aliases": strings.Join(d.Aliases, ", "), "voice": d.Voice, "background": d.Background, "knows": strings.Join(d.Knows, "\n"), "never": strings.Join(d.Never, "\n"), "words": strings.Join(d.Words, ", "), "facts": strings.Join(fs, "\n"), "samples": strings.Join(d.Samples, "\n")}
}

// Parts of a sheet in the order they are shown.
var sheetParts = [][2]string{{"role", "Role"}, {"kind", "Kind"}, {"age", "Age"}, {"aliases", "Other names"}, {"look", "What others see"}, {"voice", "Voice"}, {"background", "Background"}, {"knows", "Knows from the start"}, {"never", "Never does"}, {"words", "Never says"}, {"facts", "Facts"}, {"samples", "Sample lines"}}

// changes compares two versions of a sheet, part by part.
func changes(a, b Sheet) []Row {
	out := []Row{}
	if reflect.DeepEqual(a, b) {
		return out
	}
	x, y := a.Text(), b.Text()
	for _, p := range sheetParts {
		if x.S(p[0]) != y.S(p[0]) {
			out = append(out, Row{"Label": p[1], "Old": x.S(p[0]), "New": y.S(p[0])})
		}
	}
	return out
}

// Colors are dark enough to be read as text on white.
var Colors = []string{"#b3261e", "#0b6b3a", "#1a5fa8", "#8a4b00", "#7a2f9c", "#00706b", "#a81d63", "#5a6300", "#4640bd", "#5c5047"}

// Shapes for the tokens of characters.
var Shapes = []string{"circle", "square", "arch", "hexagon", "drop", "diamond", "leaf", "shield", "clover", "slab"}

var outlines = []string{
	"M20 3a17 17 0 1 0 0 34a17 17 0 1 0 0-34z", "M7 4h26a3 3 0 0 1 3 3v26a3 3 0 0 1-3 3H7a3 3 0 0 1-3-3V7a3 3 0 0 1 3-3z", "M4 37V20a16 16 0 0 1 32 0v17z",
	"M11 4h18l9 16-9 16H11L2 20z", "M20 2c7 9 14 14 14 22a14 14 0 0 1-28 0c0-8 7-13 14-22z", "M20 2l18 18-18 18L2 20z", "M4 4h18a14 14 0 0 1 14 14v18H18A14 14 0 0 1 4 22z",
	"M4 4h32v16c0 9-7 14-16 18C11 34 4 29 4 20z", "M13 4a9 9 0 0 1 7 4 9 9 0 0 1 15 8 9 9 0 0 1 0 8 9 9 0 0 1-15 8 9 9 0 0 1-15-8 9 9 0 0 1 0-8 9 9 0 0 1 8-12z", "M9 5h28l-6 30H3z",
}

var marks = []string{
	`<circle cx="20" cy="20" r="6"/>`, `<path d="M10 20h20M20 10v20" fill="none" stroke="#fff" stroke-width="4"/>`, `<path d="M9 25l11-10 11 10" fill="none" stroke="#fff" stroke-width="4"/>`,
	`<path d="M10 15h20M10 21h20M10 27h12" fill="none" stroke="#fff" stroke-width="3"/>`, `<path d="M20 11l3 6 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1z"/>`, `<path d="M11 28a9 9 0 0 1 18 0z"/>`, `<circle cx="14" cy="20" r="3.4"/><circle cx="26" cy="20" r="3.4"/>`,
}

// token draws the sign of a character from simple shapes. It is never a picture of a person.
func token(id, shape, color int64) template.HTML {
	m := func(n int64, l int) int64 { return (n%int64(l) + int64(l)) % int64(l) }
	return template.HTML(fmt.Sprintf(`<svg class="token" viewBox="0 0 40 40" aria-hidden="true"><path d="%s" fill="%s"/><g fill="#fff">%s</g></svg>`, outlines[m(shape, len(outlines))], Colors[m(color, len(Colors))], marks[m(id, len(marks))]))
}

func dress(rs ...Row) {
	for _, r := range rs {
		id := r.I("character_id")
		if id == 0 {
			id = r.I("id")
		}
		r["Token"] = token(id, r.I("shape"), r.I("color"))
		r["Ink"] = template.CSS("color:" + Colors[r.I("color")%int64(len(Colors))])
	}
}
