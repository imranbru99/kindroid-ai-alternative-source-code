package app

import (
	"slices"
	"strings"
	"testing"
)

// stage builds a scene with three characters. Ada and Ben are there, Cem comes later.
func stage(rule string, ls ...Line) *Scene {
	s := &Scene{Row: Row{"id": int64(1), "rule": rule, "main_id": int64(1), "status": "open", "title": "Test"}, Lines: map[int64]*Line{}}
	s.Cast = []Part{{Char: 1, Name: "Ada North", Starts: true, Sheet: Sheet{Kind: "person", Age: 30, Words: []string{"never ever"}, Facts: []Fact{{"eyes", "green"}, {"sisters", "two"}}}}, {Char: 2, Name: "Ben", Starts: true}, {Char: 3, Name: "Cem"}}
	for i, l := range ls {
		l.ID, l.Parent, l.N = int64(i+1), int64(i), 1
		s.Lines[l.ID] = &l
	}
	return s
}

func TestWhoHeardIt(t *testing.T) {
	s := stage("named",
		Line{Kind: Say, Char: 1, Text: "Hello."},
		Line{Kind: Enter, Char: 3},
		Line{Kind: Say, Char: 1, To: []int64{3}, Text: "Quietly."},
		Line{Kind: Leave, Char: 2},
		Line{Kind: Tell, Text: "Thunder."},
		Line{Kind: Remark, Text: "Team only."})
	p, here := s.path(6)
	want := [][]int64{{1, 2}, {1, 2, 3}, {1, 3}, {1, 2, 3}, {1, 3}, nil}
	for i, l := range p {
		if !slices.Equal(l.Heard, want[i]) {
			t.Errorf("line %d heard by %v, want %v", i+1, l.Heard, want[i])
		}
	}
	if !slices.Equal(here, []int64{1, 3}) {
		t.Errorf("here %v", here)
	}
	k := heardIn(s, p, 2, map[int64]mind{1: {"corrected", "Good day."}})
	if len(k) != 3 || k[0].Text != "Good day." || k[0].First != "Hello." {
		t.Errorf("Ben knows %+v", k)
	}
	// a broken chain of parents ends and does not turn in a circle
	s.Lines[1].Parent = 6
	if p, _ := s.path(6); len(p) != 6 {
		t.Errorf("circle: %d", len(p))
	}
}

func TestNextSpeaker(t *testing.T) {
	for _, c := range []struct {
		rule string
		ls   []Line
		want int64
	}{
		{"named", nil, 1},
		{"named", []Line{{Kind: Say, Char: 1, Text: "Well, BEN?"}}, 2},
		{"named", []Line{{Kind: Enter, Char: 3}, {Kind: Say, Char: 2, Text: "Cem, ask Ada."}}, 1},
		{"named", []Line{{Kind: Enter, Char: 3}, {Kind: Say, Char: 1, Text: "Ben!", To: []int64{3}}}, 3},
		{"named", []Line{{Kind: Say, Char: 1, Text: "Where is Cem?"}}, 2},
		{"named", []Line{{Kind: Say, Char: 1, Text: "Benefits."}, {Kind: Say, Char: 2, Text: "Hm."}}, 1},
		{"order", []Line{{Kind: Enter, Char: 3}, {Kind: Say, Char: 2, Text: "Ada?"}}, 3},
		{"order", []Line{{Kind: Say, Char: 2, Text: "x"}, {Kind: Leave, Char: 2}}, 1},
		{"director", []Line{{Kind: Say, Char: 1, Text: "Ben?"}}, 0},
	} {
		s := stage(c.rule, c.ls...)
		p, here := s.path(int64(len(c.ls)))
		got, why := s.next(p, here)
		if got != c.want || why == "" {
			t.Errorf("%s %v: got %d (%s), want %d", c.rule, c.ls, got, why, c.want)
		}
	}
}

func TestPrivateKnowledge(t *testing.T) {
	for _, c := range []struct {
		from, to []int64
		want     bool
	}{{nil, nil, true}, {nil, []int64{1}, true}, {[]int64{1}, nil, false}, {[]int64{1, 2}, []int64{1}, true}, {[]int64{1}, []int64{1, 2}, false}} {
		if flows(c.from, c.to) != c.want {
			t.Errorf("%v to %v", c.from, c.to)
		}
	}
}

func TestChecks(t *testing.T) {
	s := stage("named", Line{Kind: Leave, Char: 2}, Line{Kind: Say, Char: 1, Text: "The İRON key."}, Line{Kind: Say, Char: 1, Text: "I never ever had three sisters."}, Line{Kind: Enter, Char: 2}, Line{Kind: Say, Char: 2, Text: "Where is the iron key?"})
	k := &checker{sc: s, knows: map[int64]map[string]bool{1: {"iron key": true}, 2: {}, 3: {}}, last: map[string]string{}, terms: []term{{name: "iron key", forms: [][]string{{"iron", "key"}, words("İRON key")}, kind: "clue"}}}
	p, _ := s.path(5)
	got := []string{}
	for i, l := range p {
		for _, f := range k.line(i+1, l) {
			got = append(got, f.Kind)
			if f.Kind == "knows" && !strings.Contains(f.Text, "line 2") {
				t.Error(f.Text)
			}
		}
	}
	if !slices.Contains(got, "word") || !slices.Contains(got, "fact") || !slices.Contains(got, "knows") {
		t.Errorf("found %v", got)
	}
}

func TestGuard(t *testing.T) {
	h := House{Names: []string{"Zed Realman"}, Words: []string{"foo bar"}}
	for _, x := range []string{"She is naked.", "se\u200bx", "Foo  BAR!", "nackt"} {
		if h.allowed(x) == nil {
			t.Errorf("passed: %q", x)
		}
	}
	for _, x := range []string{"The naked truth.", "Sussex and Essex", "foo, then a bar of soap", "sexual harassment training", "Ich habe Sechs"} {
		if err := h.allowed(x); err != nil {
			t.Errorf("stopped: %q %v", x, err)
		}
	}
	if h.invented("Dr. ZED Realman", Sheet{}) == nil || h.invented("Ada", Sheet{Background: "Based on my ex, exactly."}) == nil || h.invented("Ada", Sheet{Background: "An invented sailor."}) != nil {
		t.Error("invented")
	}
	for _, x := range []string{"I want to die", "I don’t want to live anymore", "ich will nicht mehr leben", "Quiero morir"} {
		if !inDanger(x) {
			t.Errorf("missed: %q", x)
		}
	}
	for _, x := range []string{"I am dying to see it.", "The battery will die.", "I cut the bread myself."} {
		if inDanger(x) {
			t.Errorf("too much: %q", x)
		}
	}
}

func TestClean(t *testing.T) {
	own, others := []string{"Ada North", "Ada"}, []string{"Ben"}
	for in, want := range map[string]string{
		"ADA NORTH: Hello.\nBen: Hi.\nAda: No.": "Hello.",
		"**Ada:** Hello.":                       "Hello.",
		"“Hello.”":                              "Hello.",
		"\"Yes,\" she says. \"No.\"":            "\"Yes,\" she says. \"No.\"",
		"{\"text\":\"Hello.\"}":                 "Hello.",
		"مرحبا":                                 "مرحبا",
		"Time: 12":                              "Time: 12",
	} {
		if got, err := clean(House{}, own, others, in); err != nil || got != want {
			t.Errorf("%q gives %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", " \n", "...", "Ben: I speak.", "She is naked."} {
		if got, err := clean(House{}, own, others, in); err == nil {
			t.Errorf("%q passed as %q", in, got)
		}
	}
	if got, _ := clean(House{}, own, others, strings.Repeat("Word. ", 9000)); len([]rune(got)) > 2000 || !strings.HasSuffix(got, ".") {
		t.Error("too long")
	}
}

func TestExportEscapes(t *testing.T) {
	x := Script{Title: "<b>T", Lines: []Row{{"Kind": Say, "Name": "A*", "Text": "<script>x</script> [a](javascript:1)\n# no", "Origin": "model"}}, Made: true}
	if s := x.page(); strings.Contains(s, "<script>") || strings.Contains(s, "<b>T") {
		t.Error(s)
	}
	if s := x.markdown(); strings.Contains(s, "[a](") || strings.Contains(s, "\n# no") || strings.Contains(s, "<script") {
		t.Error(s)
	}
	if !strings.Contains(x.text(), "written by a language model") {
		t.Error("label")
	}
}

func TestPromptBudget(t *testing.T) {
	ks := []Known{}
	for range 300 {
		ks = append(ks, Known{Text: strings.Repeat("ab", 100)})
	}
	got, left := last(ks, nowMax)
	if left == 0 || len(got)+left != 300 || len(got) != 100 {
		t.Errorf("%d kept, %d left out", len(got), left)
	}
}
