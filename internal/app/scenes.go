package app

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

func (s *service) desk(c *ctx) (string, Row, error) {
	db := s.a.DB
	rs, err := db.All("SELECT s.*,t.name AS story FROM scenes s JOIN stories t ON t.id=s.story_id WHERE s.workspace_id=? AND "+open+" ORDER BY s.status DESC,s.updated_at DESC LIMIT 8", c.WSID(), c.UID(), c.UID())
	if err != nil {
		return "", nil, err
	}
	turns, going := []Row{}, []Row{}
	names, _ := people(db, c.WSID())
	for _, r := range rs {
		e, err := fill(db, r)
		if err != nil {
			return "", nil, err
		}
		p, here := e.path(e.branch(e.I("main_id")).I("tip"))
		r["Count"], r["Tokens"] = count(p), s.tokens(e)
		for _, l := range slices.Backward(p) {
			if l.Kind == Remark {
				continue
			}
			r["Last"] = l.Text
			if l.Char != 0 {
				r["Who"] = e.name(l.Char)
			}
			break
		}
		if r.S("status") == "open" {
			n, why := e.next(p, here)
			if q := e.part(n); q != nil {
				r["Next"], r["Why"] = q.Name, why
				if q.Player == c.UID() {
					turns = append(turns, r)
				} else if q.Player != 0 {
					r["Waits"] = names[q.Player]
				}
			}
		}
		going = append(going, r)
	}
	cast, err := db.All("SELECT id,name,shape,color FROM characters WHERE workspace_id=? AND retired=0 ORDER BY name LIMIT 14", c.WSID())
	if err != nil {
		return "", nil, err
	}
	dress(cast...)
	st, err := db.All("SELECT * FROM stories WHERE workspace_id=? ORDER BY id DESC LIMIT 6", c.WSID())
	return "desk", Row{"Title": "Rehearsal room", "Turns": turns, "Scenes": going, "Cast": cast, "Stories": st, "Model": s.model(c.WSID()).Ready(), "Write": c.Can("editor")}, err
}

func (s *service) tokens(e *Scene) []Row {
	out := []Row{}
	for _, p := range e.Cast {
		r, _ := s.a.DB.One("SELECT id,name,shape,color FROM characters WHERE id=?", p.Char)
		if r != nil {
			dress(r)
			out = append(out, r)
		}
	}
	return out
}

func (s *service) storyRoutes() {
	a, db := s.a, s.a.DB
	a.Member("GET /app/stories", "viewer", func(c *ctx) error {
		rs, err := db.All("SELECT t.*,(SELECT COUNT(*) FROM scenes s WHERE s.story_id=t.id AND "+open+") AS scenes FROM stories t WHERE t.workspace_id=? ORDER BY t.id DESC", c.UID(), c.UID(), c.WSID())
		if err != nil {
			return err
		}
		return c.Render("stories", Row{"Title": "Stories", "Rows": rs, "Write": c.Can("editor")})
	})
	read := func(c *ctx) (string, string, error) {
		n, about := c.F("name"), c.F("about")
		if n == "" || len([]rune(n)) > 120 || len([]rune(about)) > 2000 {
			return "", "", platform.UserError("A story needs a name of up to 120 characters. The description can have 2,000.")
		}
		return n, about, s.house(db, c.WSID()).allowed(n, about)
	}
	a.Member("POST /app/stories", "editor", func(c *ctx) error {
		n, about, err := read(c)
		if err != nil {
			return err
		}
		id, err := db.Insert("stories", Row{"workspace_id": c.WSID(), "user_id": c.UID(), "name": n, "about": about, "created_at": platform.Now()})
		if err != nil {
			return err
		}
		c.Audit("story.create", strconv.FormatInt(id, 10))
		return c.Go(fmt.Sprintf("/app/stories/%d", id), "Now add the first scene.")
	})
	a.Member("GET /app/stories/{id}", "viewer", func(c *ctx) error {
		st, err := a.Record("stories", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		rs, err := db.All("SELECT s.* FROM scenes s WHERE s.workspace_id=? AND s.story_id=? AND "+open+" ORDER BY s.pos,s.id", c.WSID(), st.I("id"), c.UID(), c.UID())
		if err != nil {
			return err
		}
		order, cells := []int64{}, map[int64]map[int]Row{}
		for i, r := range rs {
			e, err := fill(db, r)
			if err != nil {
				return err
			}
			p, _ := e.path(e.branch(e.I("main_id")).I("tip"))
			all := count(p)
			r["No"], r["Count"], r["Branches"] = i+1, all, len(e.Branches)
			if pl, _ := db.One("SELECT name FROM places WHERE id=? AND workspace_id=?", r.I("place_id"), c.WSID()); pl != nil {
				r["Place"] = pl.S("name")
			}
			for _, q := range e.Cast {
				heard, spoke := 0, 0
				for _, l := range p {
					if slices.Contains(l.Heard, q.Char) {
						heard++
					}
					if l.Char == q.Char && l.Kind == Say {
						spoke++
					}
				}
				if cells[q.Char] == nil {
					cells[q.Char] = map[int]Row{}
					order = append(order, q.Char)
				}
				share := 0
				if all > 0 {
					share = heard * 100 / all
				}
				cells[q.Char][i] = Row{"Heard": heard, "Spoke": spoke, "Share": share, "All": all}
			}
		}
		grid := []Row{}
		for _, id := range order {
			ch, _ := db.One("SELECT id,name,shape,color FROM characters WHERE id=?", id)
			if ch == nil {
				continue
			}
			dress(ch)
			row := make([]Row, len(rs))
			for i := range rs {
				row[i] = cells[id][i]
			}
			ch["Cells"] = row
			grid = append(grid, ch)
		}
		return c.Render("story", Row{"Title": st.S("name"), "St": st, "Scenes": rs, "Grid": grid, "Write": c.Can("editor"), "Mine": st.I("user_id") == c.UID() || c.Can("manager")})
	})
	a.Member("POST /app/stories/{id}", "editor", func(c *ctx) error {
		n, about, err := read(c)
		if err != nil {
			return err
		}
		if err := gone(db.Changed("UPDATE stories SET name=?,about=? WHERE id=? AND workspace_id=? AND (user_id=? OR ?)", n, about, c.ID("id"), c.WSID(), c.UID(), c.Can("manager"))); err != nil {
			return err
		}
		return c.Go("/app/stories/"+c.R.PathValue("id"), "Saved.")
	})
	a.Member("POST /app/stories/{id}/delete", "editor", func(c *ctx) error {
		st, err := a.Record("stories", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		if st.I("user_id") != c.UID() && !c.Can("manager") {
			return platform.ErrForbidden
		}
		n, err := db.Changed("DELETE FROM stories WHERE id=?1 AND NOT EXISTS(SELECT 1 FROM scenes WHERE story_id=?1)", st.I("id"))
		if err != nil {
			return err
		}
		if n == 0 {
			return platform.UserError("Delete its scenes first. Some of them may be private to a colleague.")
		}
		_, _ = db.Run("DELETE FROM told WHERE story_id=?", st.I("id"))
		c.Audit("story.delete", st.S("id"))
		return c.Go("/app/stories", "Deleted.")
	})
	a.Member("GET /app/stories/{id}/scene", "editor", func(c *ctx) error {
		st, err := a.Record("stories", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		return s.sceneForm(c, st, nil)
	})
	a.Member("POST /app/stories/{id}/scene", "editor", func(c *ctx) error {
		st, err := a.Record("stories", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		v, err := s.sceneValues(c)
		if err != nil {
			return err
		}
		cast := []int64{}
		for _, x := range c.R.PostForm["cast"] {
			cast = append(cast, ids(x)...)
		}
		if len(cast) == 0 || len(cast) > 12 {
			return platform.UserError("Choose 1 to 12 characters for the scene.")
		}
		if err := a.Spend(c.WSID(), "scenes", 1); err != nil {
			return err
		}
		var id int64
		if err := s.tx(func(t store) error {
			v["workspace_id"], v["story_id"], v["user_id"], v["created_at"], v["updated_at"] = c.WSID(), st.I("id"), c.UID(), platform.Now(), platform.Now()
			v["pos"] = t.Int("SELECT COALESCE(MAX(pos),0)+1 FROM scenes WHERE story_id=?", st.I("id"))
			var err error
			if id, err = newScene(t, v, cast); err != nil {
				return err
			}
			return s.invite(t, c, id)
		}); err != nil {
			a.Meter(c.WSID(), "scenes", -1)
			return err
		}
		c.Audit("scene.create", strconv.FormatInt(id, 10))
		return c.Go(fmt.Sprintf("/app/scenes/%d", id), "The scene is ready. Write the first line, or let a character begin.")
	})
}

// newScene stores a scene with its cast and an empty main branch.
func newScene(t store, v Row, cast []int64) (int64, error) {
	id, err := t.Insert("scenes", v)
	if err != nil {
		return 0, err
	}
	for i, ch := range cast {
		if err := addPart(t, v["workspace_id"], id, ch, i+1, true); err != nil {
			return 0, err
		}
	}
	b, err := t.Insert("branches", Row{"scene_id": id, "name": "Main", "created_at": platform.Now()})
	if err != nil {
		return 0, err
	}
	return id, t.Run("UPDATE scenes SET main_id=? WHERE id=?", b, id)
}

func addPart(t store, ws any, scene, char int64, pos int, starts bool) error {
	r, err := t.One("SELECT n FROM characters WHERE id=? AND workspace_id=?", char, ws)
	if err != nil {
		return err
	}
	if r == nil {
		return platform.UserError("A character does not exist any more.")
	}
	n, err := t.Changed("INSERT OR IGNORE INTO parts(scene_id,character_id,pos,sheet_n,starts) VALUES(?,?,?,?,?)", scene, char, pos, r.I("n"), starts)
	if err == nil && n == 0 {
		err = platform.UserError("This character is in the scene already.")
	}
	return err
}

func (s *service) sceneForm(c *ctx, st Row, sc *Scene) error {
	db := s.a.DB
	cast, err := db.All("SELECT id,name,shape,color FROM characters WHERE workspace_id=? AND retired=0 ORDER BY name", c.WSID())
	if err != nil {
		return err
	}
	dress(cast...)
	places, err := db.All("SELECT id,name FROM places WHERE workspace_id=? ORDER BY name", c.WSID())
	if err != nil {
		return err
	}
	_, team := people(db, c.WSID())
	d := Row{"Title": "New scene", "St": st, "Places": places, "Rules": ruleList(), "Sc": Row{"rule": "named", "title": "", "premise": "", "aim": "", "place_id": 0, "private": 0}}
	mine := []Row{}
	in := map[int64]bool{}
	if sc != nil {
		d["Title"], d["Sc"], d["Tab"] = sc.S("title"), sc.Row, "set"
		rs, _ := db.All("SELECT user_id FROM invited WHERE scene_id=?", sc.I("id"))
		for _, r := range rs {
			in[r.I("user_id")] = true
		}
		ps := []Row{}
		free := []Row{}
		for _, ch := range cast {
			if sc.part(ch.I("id")) == nil {
				free = append(free, ch)
			}
		}
		for i, p := range sc.Cast {
			r, _ := db.One("SELECT id,name,shape,color,n FROM characters WHERE id=?", p.Char)
			dress(r)
			r["P"], r["First"], r["Last"] = p, i == 0, i == len(sc.Cast)-1
			ps = append(ps, r)
		}
		d["Parts"], d["Lines"], cast = ps, len(sc.Lines), free
		if err := s.head(c, sc, d); err != nil {
			return err
		}
	}
	for _, p := range team {
		if p.I("id") != c.UID() {
			p["In"] = in[p.I("id")]
			mine = append(mine, p)
		}
	}
	d["Cast"], d["Team"], d["All"] = cast, mine, team
	return c.Render("sceneform", d)
}

func ruleList() []Row {
	return []Row{{"Key": "named", "Name": "Whoever is named", "Text": "The last line decides. If it names nobody, the one who spoke before answers."}, {"Key": "order", "Name": "Turn order", "Text": "One after the other, in the order of the cast."}, {"Key": "director", "Name": "The director chooses", "Text": "Nobody speaks before the person who made the scene has chosen."}}
}

func (s *service) sceneValues(c *ctx) (Row, error) {
	v := Row{"title": c.F("title"), "premise": strings.ReplaceAll(c.F("premise"), "\r", ""), "aim": strings.ReplaceAll(c.F("aim"), "\r", ""), "rule": c.F("rule"), "private": c.F("private") == "1", "place_id": Row{"n": c.F("place")}.I("n")}
	if v.S("title") == "" || len([]rune(v.S("title"))) > 140 || len([]rune(v.S("premise"))) > 4000 || len([]rune(v.S("aim"))) > 4000 {
		return nil, platform.UserError("A scene needs a title of up to 140 characters. The other texts can have 4,000.")
	}
	if Rules[v.S("rule")] == "" {
		return nil, platform.UserError("Choose who speaks next.")
	}
	if v.I("place_id") != 0 {
		if _, err := s.a.Record("places", c.WSID(), v.I("place_id")); err != nil {
			return nil, platform.UserError("This place does not exist any more.")
		}
	}
	return v, s.house(s.a.DB, c.WSID()).allowed(v.S("title"), v.S("premise"), v.S("aim"))
}

// invite stores who may open a private scene. Only people of the workspace count.
func (s *service) invite(t store, c *ctx, id int64) error {
	if err := t.Run("DELETE FROM invited WHERE scene_id=?", id); err != nil {
		return err
	}
	for _, x := range c.R.PostForm["who"] {
		if err := t.Run("INSERT OR IGNORE INTO invited(scene_id,user_id) SELECT ?,user_id FROM members WHERE workspace_id=? AND user_id=?", id, c.WSID(), Row{"n": x}.I("n")); err != nil {
			return err
		}
	}
	return nil
}

// owner loads a scene that this person directs.
func (s *service) owned(c *ctx, db reader) (*Scene, error) {
	sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
	if err == nil && sc.I("user_id") != c.UID() {
		err = platform.UserError("Only the person who made this scene can do that.")
	}
	return sc, err
}

// head adds what the top of every scene page needs.
func (s *service) head(c *ctx, sc *Scene, d Row) error {
	names, _ := people(s.a.DB, c.WSID())
	st, err := s.a.DB.One("SELECT id,name FROM stories WHERE id=?", sc.I("story_id"))
	if err != nil {
		return err
	}
	d["Sc"], d["St"], d["Owner"], d["Mine"], d["Director"] = sc.Row, st, sc.I("user_id") == c.UID(), sc.I("user_id") == c.UID(), names[sc.I("user_id")]
	if d.S("Director") == "" {
		d["Director"] = "a former member"
	}
	d["Write"] = c.Can("editor")
	return nil
}

func (s *service) sceneRoutes() {
	a, db := s.a, s.a.DB
	a.Member("GET /app/scenes/{id}/set", "editor", func(c *ctx) error {
		sc, err := s.owned(c, db)
		if err != nil {
			return err
		}
		st, err := a.Record("stories", c.WSID(), sc.I("story_id"))
		if err != nil {
			return err
		}
		return s.sceneForm(c, st, sc)
	})
	to := func(c *ctx, more string) string { return "/app/scenes/" + c.R.PathValue("id") + more }
	a.Member("POST /app/scenes/{id}/set", "editor", func(c *ctx) error {
		v, err := s.sceneValues(c)
		if err != nil {
			return err
		}
		if err := s.tx(func(t store) error {
			sc, err := s.owned(c, t)
			if err != nil {
				return err
			}
			if err := t.Run("UPDATE scenes SET title=?,premise=?,aim=?,rule=?,place_id=?,private=?,updated_at=? WHERE id=?", v["title"], v["premise"], v["aim"], v["rule"], v["place_id"], v["private"], platform.Now(), sc.I("id")); err != nil {
				return err
			}
			return s.invite(t, c, sc.I("id"))
		}); err != nil {
			return err
		}
		s.tell(c.ID("id"))
		return c.Go(to(c, "/set"), "Saved.")
	})
	a.Member("POST /app/scenes/{id}/cast", "editor", func(c *ctx) error {
		char := Row{"n": c.F("character")}.I("n")
		msg := "Saved."
		if err := s.tx(func(t store) error {
			sc, err := s.owned(c, t)
			if err != nil {
				return err
			}
			p := sc.part(char)
			if c.F("do") != "add" && p == nil {
				return platform.ErrNotFound
			}
			switch c.F("do") {
			case "add":
				if len(sc.Cast) >= 12 {
					return platform.UserError("A scene has room for 12 characters.")
				}
				fresh := len(sc.Lines) == 0
				if !fresh {
					msg = "Added to the cast. The character is not there yet: write a line in which it enters."
				}
				return addPart(t, c.WSID(), sc.I("id"), char, len(sc.Cast)+1, fresh)
			case "remove":
				for _, l := range sc.Lines {
					if l.Char == char || slices.Contains(l.To, char) {
						return platform.UserError(p.Name + " has lines in this scene. Let the character leave instead.")
					}
				}
				return t.Run("DELETE FROM parts WHERE scene_id=? AND character_id=?", sc.I("id"), char)
			case "up", "down":
				i := slices.IndexFunc(sc.Cast, func(x Part) bool { return x.Char == char })
				j := i + map[string]int{"up": -1, "down": 1}[c.F("do")]
				if j >= 0 && j < len(sc.Cast) {
					sc.Cast[i], sc.Cast[j] = sc.Cast[j], sc.Cast[i]
				}
				for n, x := range sc.Cast {
					if err := t.Run("UPDATE parts SET pos=? WHERE scene_id=? AND character_id=?", n+1, sc.I("id"), x.Char); err != nil {
						return err
					}
				}
				return nil
			case "save":
				who, want := Row{"n": c.F("player")}.I("n"), c.F("want")
				if who != 0 && t.Int("SELECT COUNT(*) FROM members WHERE workspace_id=? AND user_id=? AND role<>'viewer'", c.WSID(), who) == 0 {
					return platform.UserError("Only a member who can write can play a character.")
				}
				if who != 0 && sc.B("private") && who != c.UID() && t.Int("SELECT COUNT(*) FROM invited WHERE scene_id=? AND user_id=?", sc.I("id"), who) == 0 {
					return platform.UserError("This person cannot open the scene. Invite them first.")
				}
				if len([]rune(want)) > 1000 {
					return platform.UserError("What the character wants can have up to 1,000 characters.")
				}
				if err := s.house(t, c.WSID()).allowed(want); err != nil {
					return err
				}
				starts := c.F("starts") == "1"
				if len(sc.Lines) > 0 {
					starts = p.Starts // the script decides who is there once it has begun
				}
				n := p.SheetN
				if c.F("latest") == "1" {
					n = t.Int("SELECT n FROM characters WHERE id=?", char)
				}
				return t.Run("UPDATE parts SET player=?,by_model=?,starts=?,want=?,sheet_n=? WHERE scene_id=? AND character_id=?", who, who == 0 && c.F("model") == "1", starts, want, n, sc.I("id"), char)
			}
			return platform.UserError("Choose what to do.")
		}); err != nil {
			return err
		}
		s.tell(c.ID("id"))
		return c.Go(to(c, "/set#cast"), msg)
	})
	a.Member("POST /app/scenes/{id}/move", "editor", func(c *ctx) error {
		var story int64
		if err := s.tx(func(t store) error {
			sc, err := scene(t, c.WSID(), c.UID(), c.ID("id"))
			if err != nil {
				return err
			}
			story = sc.I("story_id")
			rs, err := t.All("SELECT id FROM scenes WHERE story_id=? ORDER BY pos,id", story)
			if err != nil {
				return err
			}
			// a person moves a scene past the next one they can see. Scenes that they cannot see keep their place between.
			seen, err := t.All("SELECT s.id FROM scenes s WHERE s.story_id=? AND "+open+" ORDER BY s.pos,s.id", story, c.UID(), c.UID())
			if err != nil {
				return err
			}
			at := func(rs []Row, id int64) int {
				return slices.IndexFunc(rs, func(r Row) bool { return r.I("id") == id })
			}
			i := at(seen, sc.I("id"))
			j := i + 1
			if c.F("do") == "up" {
				j = i - 1
			}
			if j < 0 || j >= len(seen) {
				return nil
			}
			me := rs[at(rs, sc.I("id"))]
			rs = slices.Delete(rs, at(rs, sc.I("id")), at(rs, sc.I("id"))+1)
			k := at(rs, seen[j].I("id"))
			if j > i {
				k++
			}
			rs = slices.Insert(rs, k, me)
			for n, r := range rs {
				if err := t.Run("UPDATE scenes SET pos=? WHERE id=?", n+1, r.I("id")); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
		return c.Go(fmt.Sprintf("/app/stories/%d", story), "The order of the story decides what characters bring along.")
	})
	a.Member("POST /app/scenes/{id}/next", "editor", func(c *ctx) error {
		sc, err := s.owned(c, db)
		if err != nil {
			return err
		}
		n := Row{"n": c.F("character")}.I("n")
		if n != 0 && sc.part(n) == nil {
			return platform.ErrNotFound
		}
		if _, err := db.Run("UPDATE scenes SET next_id=? WHERE id=?", n, sc.I("id")); err != nil {
			return err
		}
		s.tell(sc.I("id"))
		return c.Go(to(c, "?branch="+Row{"n": Row{"n": c.F("branch")}.I("n")}.S("n")+"#end"), "")
	})
	state := func(path, from, now, msg string) {
		a.Member("POST /app/scenes/{id}/"+path, "editor", func(c *ctx) error {
			sc, err := s.owned(c, db)
			if err != nil {
				return err
			}
			if _, err := db.Run("UPDATE scenes SET status=?,updated_at=? WHERE id=? AND status=?", now, platform.Now(), sc.I("id"), from); err != nil {
				return err
			}
			s.tell(sc.I("id"))
			return c.Go(to(c, ""), msg)
		})
	}
	state("finish", "open", "finished", "Finished. The script is closed and can be shared as a reading page.")
	state("reopen", "finished", "open", "Open again. Reading links do not work until the scene is finished.")
	a.Member("POST /app/scenes/{id}/delete", "editor", func(c *ctx) error {
		var story int64
		if err := s.tx(func(t store) error {
			sc, err := s.owned(c, t)
			if err != nil {
				return err
			}
			story = sc.I("story_id")
			// requests of later scenes may contain lines of this one
			if err := t.Run("UPDATE asks SET prompt='',answer='',note='A text in this request was deleted, so the request is not kept.',status=CASE WHEN status IN('asking','stopping') THEN 'void' WHEN status IN('waiting','held','unsure') THEN 'dropped' ELSE status END WHERE id IN(SELECT u.ask_id FROM used u JOIN script l ON l.id=u.line_id WHERE l.scene_id=?)", sc.I("id")); err != nil {
				return err
			}
			return t.Run("DELETE FROM scenes WHERE id=?", sc.I("id"))
		}); err != nil {
			return err
		}
		c.Audit("scene.delete", c.R.PathValue("id"))
		return c.Go(fmt.Sprintf("/app/stories/%d", story), "Deleted, with everything the characters knew from it.")
	})
	a.Member("GET /app/house", "manager", func(c *ctx) error {
		h, err := db.One("SELECT * FROM house WHERE workspace_id=?", c.WSID())
		if err != nil {
			return err
		}
		return c.Render("house", Row{"Title": "House rules", "H": h, "Default": defaultHelp})
	})
	a.Member("POST /app/house", "manager", func(c *ctx) error {
		n, w, h := strings.Join(list(c.F("names")), "\n"), strings.Join(list(c.F("words")), "\n"), c.F("help")
		if len(n) > 20000 || len(w) > 20000 || len(h) > 2000 {
			return platform.UserError("One of the lists is too long.")
		}
		if _, err := db.Run("INSERT INTO house(workspace_id,names,words,help) VALUES(?1,?2,?3,?4) ON CONFLICT(workspace_id) DO UPDATE SET names=?2,words=?3,help=?4", c.WSID(), n, w, h); err != nil {
			return err
		}
		c.Audit("house.save", "")
		return c.Go("/app/house", "Saved.")
	})
}
