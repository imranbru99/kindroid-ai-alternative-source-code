package app

import (
	"slices"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

// Known is one thing a character knows, with the place it comes from.
type Known struct {
	From                    string // sheet, told or heard
	Text, First             string // First is what was really said when somebody corrected it
	State                   string // "", corrected or forgotten
	Speaker, Kind, Scene    string
	Line, SceneID, Told, At int64
	Aside                   bool
}

// readers returns who may open a private scene. nil means the whole workspace.
func readers(db reader, sc Row) ([]int64, error) {
	if !sc.B("private") {
		return nil, nil
	}
	out := []int64{sc.I("user_id")}
	rs, err := db.All("SELECT user_id FROM invited WHERE scene_id=?", sc.I("id"))
	for _, r := range rs {
		out = append(out, r.I("user_id"))
	}
	return out, err
}

// flows says whether what happened in one scene may be used in another. Out of a private scene nothing goes to a
// scene that somebody else can open, because the lines of the characters would give it away.
func flows(from, to []int64) bool {
	if from == nil {
		return true
	}
	return to != nil && !slices.ContainsFunc(to, func(u int64) bool { return !slices.Contains(from, u) })
}

type mind struct{ state, text string }

func minds(db reader, char int64) (map[int64]mind, error) {
	rs, err := db.All("SELECT line_id,state,text FROM minds WHERE character_id=?", char)
	m := map[int64]mind{}
	for _, r := range rs {
		m[r.I("line_id")] = mind{r.S("state"), r.S("text")}
	}
	return m, err
}

func toldTo(db reader, char, story int64) ([]Known, error) {
	rs, err := db.All("SELECT * FROM told WHERE character_id=? AND (story_id=0 OR story_id=? OR ?=0) ORDER BY id", char, story, story)
	out := []Known{}
	for _, r := range rs {
		out = append(out, Known{From: "told", Text: r.S("text"), Told: r.I("id"), At: r.I("created_at"), SceneID: r.I("story_id")})
	}
	return out, err
}

// heardIn lists what a character heard on the main branch of a scene. Nothing is copied when a line is written:
// the list is worked out from the lines each time, so a deleted line is gone from every head at once.
func heardIn(sc *Scene, path []*Line, char int64, m map[int64]mind) []Known {
	out := []Known{}
	for _, l := range path {
		if !slices.Contains(l.Heard, char) || l.Kind == Enter && l.Char == char && l.Text == "" {
			continue
		}
		k := Known{From: "heard", Text: l.Text, Kind: l.Kind, Scene: sc.S("title"), SceneID: sc.I("id"), Line: l.ID, At: l.At, Aside: len(l.To) > 0}
		if l.Char != 0 {
			k.Speaker = sc.name(l.Char)
		}
		if x, ok := m[l.ID]; ok {
			if k.State = x.state; x.state == "corrected" {
				k.First, k.Text = k.Text, x.text
			}
		}
		out = append(out, k)
	}
	return out
}

// before returns what a character brings along from earlier scenes of the same story into sc.
func before(db reader, sc *Scene, char int64, cache map[int64]*Scene) ([]Known, error) {
	to, err := readers(db, sc.Row)
	if err != nil {
		return nil, err
	}
	m, err := minds(db, char)
	if err != nil {
		return nil, err
	}
	rs, err := db.All("SELECT s.* FROM scenes s JOIN parts p ON p.scene_id=s.id AND p.character_id=? WHERE s.workspace_id=? AND s.story_id=? AND s.pos<? ORDER BY s.pos,s.id", char, sc.I("workspace_id"), sc.I("story_id"), sc.I("pos"))
	if err != nil {
		return nil, err
	}
	out := []Known{}
	for _, r := range rs {
		e := cache[r.I("id")]
		if e == nil {
			from, err := readers(db, r)
			if err != nil {
				return nil, err
			}
			if !flows(from, to) {
				continue
			}
			if e, err = fill(db, r); err != nil {
				return nil, err
			}
			if cache != nil {
				cache[r.I("id")] = e
			}
		}
		p, _ := e.path(e.branch(e.I("main_id")).I("tip"))
		out = append(out, heardIn(e, p, char, m)...)
	}
	return out, nil
}

func (s *service) mindRoutes() {
	a, db := s.a, s.a.DB
	a.Member("GET /app/cast/{id}/knows", "viewer", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		stories, err := db.All("SELECT DISTINCT t.id,t.name FROM stories t JOIN scenes s ON s.story_id=t.id JOIN parts p ON p.scene_id=s.id WHERE p.character_id=? AND "+open+" ORDER BY t.id", ch.I("id"), c.UID(), c.UID())
		if err != nil {
			return err
		}
		story := Row{"n": c.F("story")}.I("n")
		if story == 0 && len(stories) > 0 {
			story = stories[0].I("id")
		}
		if story != 0 {
			if _, err := a.Record("stories", c.WSID(), story); err != nil {
				return err
			}
		}
		told, err := toldTo(db, ch.I("id"), story)
		if err != nil {
			return err
		}
		m, err := minds(db, ch.I("id"))
		if err != nil {
			return err
		}
		rs, err := db.All("SELECT s.*,EXISTS(SELECT 1 FROM parts p WHERE p.scene_id=s.id AND p.character_id=?) AS there FROM scenes s WHERE s.workspace_id=? AND s.story_id=? AND "+open+" ORDER BY s.pos,s.id", ch.I("id"), c.WSID(), story, c.UID(), c.UID())
		if err != nil {
			return err
		}
		blocks, total, missedAll := []Row{}, 0, 0
		for i, r := range rs {
			b := Row{"ID": r.I("id"), "No": i + 1, "Title": r.S("title"), "Private": r.B("private"), "There": r.B("there")}
			e, err := fill(db, r)
			if err != nil {
				return err
			}
			p, _ := e.path(e.branch(e.I("main_id")).I("tip"))
			missed := 0
			for _, l := range p {
				if l.Kind != Remark && !slices.Contains(l.Heard, ch.I("id")) {
					missed++
				}
			}
			if r.B("there") {
				ks := heardIn(e, p, ch.I("id"), m)
				b["Known"] = ks
				total += len(ks)
			}
			b["Missed"] = missed
			missedAll += missed
			blocks = append(blocks, b)
		}
		dress(ch)
		return c.Render("knows", Row{"Title": "What " + ch.S("name") + " knows", "Ch": ch, "Tab": "knows", "D": sheetOf(ch.S("doc")), "Told": told, "Blocks": blocks, "Stories": stories, "Story": story, "Total": total, "Missed": missedAll, "Write": c.Can("editor")})
	})
	back := func(c *ctx) string {
		return "/app/cast/" + c.R.PathValue("id") + "/knows?story=" + Row{"n": Row{"n": c.F("story")}.I("n")}.S("n")
	}
	a.Member("POST /app/cast/{id}/told", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		t, story := c.F("text"), Row{"n": c.F("only")}.I("n")
		if t == "" || len([]rune(t)) > 1000 {
			return platform.UserError("Write what the character is told, up to 1,000 characters.")
		}
		if inDanger(t) && c.F("story_text") != "1" {
			return s.care(c, back(c), t, "story", c.F("story"), "story_text", "1", "only", c.F("only"))
		}
		if err := s.house(db, c.WSID()).allowed(t); err != nil {
			return err
		}
		if story != 0 {
			if _, err := a.Record("stories", c.WSID(), story); err != nil {
				return err
			}
		}
		if db.Int("SELECT COUNT(*) FROM told WHERE character_id=?", ch.I("id")) >= 200 {
			return platform.UserError("A character can be told up to 200 things.")
		}
		if _, err := db.Insert("told", Row{"character_id": ch.I("id"), "story_id": story, "user_id": c.UID(), "text": t, "created_at": platform.Now()}); err != nil {
			return err
		}
		return c.Go(back(c), ch.S("name")+" knows it from now on.")
	})
	a.Member("POST /app/cast/{id}/told/{told}/delete", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		if err := s.tx(func(t store) error {
			if err := gone(t.Changed("DELETE FROM told WHERE id=? AND character_id=?", c.ID("told"), ch.I("id"))); err != nil {
				return err
			}
			return erase(t, "told_id=?", c.ID("told"))
		}); err != nil {
			return err
		}
		return c.Go(back(c), ch.S("name")+" does not know it any more.")
	})
	// a character can remember a line differently, or not at all. The script stays as it is.
	a.Member("POST /app/cast/{id}/mind/{line}", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		l, err := db.One("SELECT scene_id FROM script WHERE id=?", c.ID("line"))
		if err != nil {
			return err
		}
		sc, err := scene(db, c.WSID(), c.UID(), l.I("scene_id"))
		if err != nil {
			return err
		}
		p, _ := sc.path(c.ID("line"))
		if len(p) == 0 || !slices.Contains(p[len(p)-1].Heard, ch.I("id")) {
			return platform.ErrNotFound
		}
		state, text, msg := c.F("state"), "", ""
		switch state {
		case "forgotten":
			msg = ch.S("name") + " forgot it. The script is unchanged."
		case "corrected":
			if text = c.F("text"); text == "" || len([]rune(text)) > 2000 {
				return platform.UserError("Write how the character remembers it, up to 2,000 characters.")
			}
			if err := s.house(db, c.WSID()).allowed(text); err != nil {
				return err
			}
			msg = "This is how " + ch.S("name") + " remembers it."
		case "":
			if _, err := db.Run("DELETE FROM minds WHERE character_id=? AND line_id=?", ch.I("id"), c.ID("line")); err != nil {
				return err
			}
			return c.Go(back(c), ch.S("name")+" remembers it as it was said.")
		default:
			return platform.UserError("Choose what should happen with this memory.")
		}
		if _, err := db.Run("INSERT INTO minds(character_id,line_id,state,text,user_id,created_at) VALUES(?1,?2,?3,?4,?5,?6) ON CONFLICT(character_id,line_id) DO UPDATE SET state=?3,text=?4,user_id=?5,created_at=?6", ch.I("id"), c.ID("line"), state, text, c.UID(), platform.Now()); err != nil {
			return err
		}
		return c.Go(back(c), msg)
	})
}

// erase empties the stored requests that contained something which was deleted. where names one column of used.
func erase(t store, where string, id int64) error {
	return t.Run("UPDATE asks SET prompt='',answer='',note='A text in this request was deleted, so the request is not kept.',status=CASE WHEN status IN('asking','stopping') THEN 'void' WHEN status IN('waiting','held','unsure') THEN 'dropped' ELSE status END WHERE id IN(SELECT ask_id FROM used WHERE "+where+")", id)
}
