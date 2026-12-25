package app

import (
	"fmt"
	"html/template"
	"slices"
	"strings"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

// Papers colours the branches of a scene, as film crews do with changed pages.
var Papers = []string{"#ffffff", "#d9ebfb", "#fde0ea", "#fcf2b4", "#dcf2d4", "#f8dca6", "#e8defa", "#fbd3c3", "#cdeeee", "#efe5d6", "#e4e8ec", "#f0f5c8"}

const lineMax = 4000

func paper(n int64) template.CSS {
	return template.CSS("--paper:" + Papers[(n%int64(len(Papers))+int64(len(Papers)))%int64(len(Papers))])
}

// pick finds the branch an address asks for, or the main one.
func (s *Scene) pick(id int64) (Row, error) {
	if id == 0 {
		id = s.I("main_id")
	}
	b := s.branch(id)
	if b == nil {
		return nil, platform.ErrNotFound
	}
	return b, nil
}

// view prepares lines for a page.
func (s *service) view(sc *Scene, path []*Line, k *checker, names map[int64]string, toks map[int64]Row) []Row {
	out := []Row{}
	no := 0
	for _, l := range path {
		if l.Kind != Remark {
			no++
		}
		r := Row{"ID": l.ID, "No": no, "Kind": l.Kind, "Text": l.Text, "Origin": l.Origin, "N": l.N, "User": names[l.User], "UserID": l.User, "At": l.At, "Char": l.Char}
		if l.Char != 0 {
			r["Name"], r["Tok"] = sc.name(l.Char), toks[l.Char]
		}
		if len(l.To) > 0 {
			ns := []string{}
			for _, c := range l.To {
				ns = append(ns, sc.name(c))
			}
			r["To"] = strings.Join(ns, " and ")
		}
		if k != nil {
			r["Findings"] = k.line(no, l)
		}
		deaf := []Row{}
		if l.Kind != Remark {
			for _, p := range sc.Cast {
				if !slices.Contains(l.Heard, p.Char) {
					deaf = append(deaf, toks[p.Char])
				}
			}
		}
		r["Deaf"] = deaf
		out = append(out, r)
	}
	return out
}

func (s *service) lineRoutes() {
	a, db := s.a, s.a.DB
	a.Member("GET /app/scenes/{id}", "viewer", func(c *ctx) error {
		sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		b, err := sc.pick(Row{"n": c.F("branch")}.I("n"))
		if err != nil {
			return err
		}
		path, here := sc.path(b.I("tip"))
		k, err := s.checker(db, sc)
		if err != nil {
			return err
		}
		names, _ := people(db, c.WSID())
		toks := map[int64]Row{}
		for _, t := range s.tokens(sc) {
			toks[t.I("id")] = t
		}
		lines := s.view(sc, path, k, names, toks)
		hiddenLines := 0
		if len(lines) > 220 && c.F("all") == "" {
			hiddenLines = len(lines) - 200
			lines = lines[hiddenLines:]
		}
		d := Row{"Title": sc.S("title"), "Tab": "script", "Lines": lines, "Hidden": hiddenLines, "Br": b, "Paper": paper(b.I("paper")), "Count": len(path), "Model": s.model(c.WSID()).Ready(), "Rule": Rules[sc.S("rule")], "Tip": b.I("tip")}
		if err := s.head(c, sc, d); err != nil {
			return err
		}
		n, why := sc.next(path, here)
		d["Why"] = why
		on, off, can := []Row{}, []Row{}, []Row{}
		for _, p := range sc.Cast {
			t := toks[p.Char]
			x := Row{"id": p.Char, "Name": p.Name, "Token": t["Token"], "Ink": t["Ink"], "Player": names[p.Player], "PlayerID": p.Player, "Next": p.Char == n, "Model": p.Model, "Role": p.Sheet.Role}
			x["May"] = c.Can("editor") && (p.Player == 0 || p.Player == c.UID() || sc.I("user_id") == c.UID())
			if slices.Contains(here, p.Char) {
				on = append(on, x)
			} else {
				off = append(off, x)
			}
			if x.B("May") {
				can = append(can, x)
			}
			if p.Char == n {
				d["Next"] = x
			}
		}
		d["On"], d["Off"], d["May"] = on, off, can
		brs := []Row{}
		for _, x := range sc.Branches {
			p, _ := sc.path(x.I("tip"))
			brs = append(brs, Row{"id": x.I("id"), "name": x.S("name"), "Paper": paper(x.I("paper")), "Count": count(p), "Main": x.I("id") == sc.I("main_id"), "On": x.I("id") == b.I("id")})
		}
		d["Branches"] = brs
		if sc.I("place_id") != 0 {
			d["Place"], _ = db.One("SELECT id,name,look FROM places WHERE id=? AND workspace_id=?", sc.I("place_id"), c.WSID())
		}
		ask, err := db.One("SELECT a.*,c.name AS who FROM asks a JOIN characters c ON c.id=a.character_id WHERE a.branch_id=? AND a.kind='line' AND a.status<>'dropped' ORDER BY a.id DESC LIMIT 1", b.I("id"))
		if err != nil {
			return err
		}
		if ask != nil && (ask.S("status") == "done" || ask.S("status") == "failed" && platform.Now()-ask.I("ended_at") > 3600) {
			ask = nil
		}
		if ask != nil && ask.S("status") == "held" && ask.S("answer") == "" {
			ask = nil
		}
		d["Ask"] = ask
		found := 0
		for _, l := range lines {
			found += len(l["Findings"].([]Finding))
		}
		d["Found"] = found
		if d["Links"], err = db.All("SELECT l.*,b.name AS branch FROM readlinks l JOIN branches b ON b.id=l.branch_id WHERE l.scene_id=? AND l.until>? AND l.closed=0 ORDER BY l.id DESC", sc.I("id"), platform.Now()); err != nil {
			return err
		}
		return c.Render("scene", d)
	})
	to := func(c *ctx, b int64, more string) string {
		return fmt.Sprintf("/app/scenes/%d?branch=%d%s", c.ID("id"), b, more)
	}
	a.Member("POST /app/scenes/{id}/lines", "editor", func(c *ctx) error {
		in := Entry{Branch: Row{"n": c.F("branch")}.I("n"), Kind: c.F("kind"), Text: c.F("text"), Char: Row{"n": c.F("character")}.I("n")}
		_ = c.F("to")
		for _, x := range c.R.PostForm["to"] {
			in.To = append(in.To, ids(x)...)
		}
		if inDanger(in.Text) && c.F("story") != "1" {
			return s.care(c, to(c, in.Branch, "#end"), in.Text, "story", "1", "branch", c.F("branch"), "character", c.F("character"), "kind", in.Kind, "to", join(in.To), "seen", c.F("seen"))
		}
		_, prev, err := s.write(c, in)
		if err != nil {
			return err
		}
		msg := ""
		if seen := c.F("seen"); seen != "" && seen != fmt.Sprint(prev) {
			msg = "Somebody else wrote at the same time. Both lines are kept, and yours comes after theirs."
		}
		return c.Go(to(c, in.Branch, "#end"), msg)
	})
	a.Member("GET /app/scenes/{id}/lines/{line}", "viewer", func(c *ctx) error {
		sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		l := sc.Lines[c.ID("line")]
		if l == nil {
			return platform.ErrNotFound
		}
		path, _ := sc.path(l.ID)
		names, _ := people(db, c.WSID())
		toks := map[int64]Row{}
		for _, t := range s.tokens(sc) {
			toks[t.I("id")] = t
		}
		k, err := s.checker(db, sc)
		if err != nil {
			return err
		}
		vs := s.view(sc, path, k, names, toks)
		old, err := db.All("SELECT * FROM earlier WHERE line_id=? ORDER BY n DESC", l.ID)
		if err != nil {
			return err
		}
		for _, o := range old {
			o["User"] = names[o.I("user_id")]
		}
		heard := []Row{}
		for _, p := range sc.Cast {
			heard = append(heard, Row{"Name": p.Name, "Tok": toks[p.Char], "Yes": slices.Contains(l.Heard, p.Char), "id": p.Char})
		}
		n, in := 0, []string{}
		for _, b := range sc.Branches {
			p, _ := sc.path(b.I("tip"))
			if slices.Contains(p, l) {
				n++
				in = append(in, b.S("name"))
			}
		}
		br := Row{"n": c.F("branch")}.I("n")
		if sc.branch(br) == nil {
			br = sc.I("main_id")
		}
		d := Row{"Title": fmt.Sprintf("Line %d", vs[len(vs)-1].I("No")), "L": vs[len(vs)-1], "Old": old, "Heard": heard, "In": strings.Join(in, ", "), "Shared": n > 1, "Branch": br, "Open": sc.S("status") == "open", "Tab": "line", "May": s.mayChange(c, sc, l), "Next": sc.name(l.Char)}
		if err := s.head(c, sc, d); err != nil {
			return err
		}
		return c.Render("line", d)
	})
	a.Member("POST /app/scenes/{id}/lines/{line}/rewrite", "editor", func(c *ctx) error {
		text, br := c.F("text"), Row{"n": c.F("branch")}.I("n")
		if text == "" || len([]rune(text)) > lineMax {
			return platform.UserError("A line needs a text of up to 4,000 characters.")
		}
		if inDanger(text) && c.F("story") != "1" {
			return s.care(c, to(c, br, "#l"+c.R.PathValue("line")), text, "story", "1", "branch", c.F("branch"), "n", c.F("n"), "as", c.F("as"))
		}
		if err := s.house(db, c.WSID()).allowed(text); err != nil {
			return err
		}
		clash := false
		var line Row
		err := s.tx(func(t store) error {
			sc, l, err := s.lineFor(c, t)
			if err != nil {
				return err
			}
			if c.F("as") == "branch" {
				p, _ := sc.path(l.ID)
				id, err := t.Insert("script", Row{"scene_id": sc.I("id"), "parent": l.Parent, "kind": l.Kind, "character_id": l.Char, "user_id": c.UID(), "origin": "person", "text": text, "to_ids": join(l.To), "created_at": platform.Now()})
				if err != nil {
					return err
				}
				br, err = addBranch(t, sc, fmt.Sprintf("Line %d differently", len(p)), id)
				return err
			}
			if !s.mayChange(c, sc, l) {
				return platform.ErrForbidden
			}
			if l.Text == text {
				return nil
			}
			if n := (Row{"n": c.F("n")}).I("n"); n != 0 && n != l.N {
				clash, line = true, Row{"ID": l.ID, "Text": l.Text, "N": l.N}
				return nil
			}
			if err := t.Run("INSERT INTO earlier(line_id,n,text,user_id,origin,created_at) SELECT id,n,text,user_id,origin,? FROM script WHERE id=?", platform.Now(), l.ID); err != nil {
				return err
			}
			// a corrected memory of the old wording stays: it is what this character believes
			return t.Run("UPDATE script SET text=?,n=n+1,user_id=?,origin='person' WHERE id=?", text, c.UID(), l.ID)
		})
		if err != nil {
			return err
		}
		if clash {
			return c.Render("clash", Row{"Title": "Two wordings", "Scene": c.ID("id"), "L": line, "Mine": text, "Branch": br})
		}
		s.tell(c.ID("id"))
		return c.Go(to(c, br, "#l"+c.R.PathValue("line")), "Saved. The earlier wording is kept with the line.")
	})
	a.Member("POST /app/scenes/{id}/lines/{line}/delete", "editor", func(c *ctx) error {
		if err := s.tx(func(t store) error {
			sc, l, err := s.lineFor(c, t)
			if err != nil {
				return err
			}
			if !s.mayChange(c, sc, l) {
				return platform.ErrForbidden
			}
			return drop(t, sc.I("id"), l.ID, l.Parent)
		}); err != nil {
			return err
		}
		s.tell(c.ID("id"))
		return c.Go(to(c, Row{"n": c.F("branch")}.I("n"), "#end"), "Deleted. No character remembers it any more. Later lines that repeat it are still there.")
	})
	a.Member("POST /app/scenes/{id}/lines/{line}/branch", "editor", func(c *ctx) error {
		var id int64
		name := c.F("name")
		if err := s.house(db, c.WSID()).allowed(name); err != nil {
			return err
		}
		if err := s.tx(func(t store) error {
			sc, l, err := s.lineFor(c, t)
			if err != nil {
				return err
			}
			id, err = addBranch(t, sc, name, l.ID)
			return err
		}); err != nil {
			return err
		}
		s.tell(c.ID("id"))
		return c.Go(to(c, id, "#end"), "A new branch on its own paper. The other one stays as it is.")
	})
	a.Member("POST /app/scenes/{id}/branches/{branch}/{do}", "editor", func(c *ctx) error {
		do, now := c.R.PathValue("do"), c.ID("branch")
		name := c.F("name")
		if err := s.house(db, c.WSID()).allowed(name); err != nil {
			return err
		}
		if err := s.tx(func(t store) error {
			sc, err := s.owned(c, t)
			if err != nil {
				return err
			}
			b := sc.branch(now)
			if b == nil {
				return platform.ErrNotFound
			}
			switch do {
			case "name":
				if name == "" || len([]rune(name)) > 60 {
					return platform.UserError("A branch needs a name of up to 60 characters.")
				}
				return t.Run("UPDATE branches SET name=? WHERE id=?", name, now)
			case "main":
				return t.Run("UPDATE scenes SET main_id=? WHERE id=?", now, sc.I("id"))
			case "delete":
				if now == sc.I("main_id") {
					return platform.UserError("The main branch cannot be deleted. Make another one the main branch first.")
				}
				used := map[int64]bool{}
				for _, x := range sc.Branches {
					if x.I("id") != now {
						p, _ := sc.path(x.I("tip"))
						for _, l := range p {
							used[l.ID] = true
						}
					}
				}
				p, _ := sc.path(b.I("tip"))
				if err := t.Run("DELETE FROM branches WHERE id=?", now); err != nil {
					return err
				}
				for _, l := range slices.Backward(p) {
					if !used[l.ID] {
						if err := drop(t, sc.I("id"), l.ID, l.Parent); err != nil {
							return err
						}
					}
				}
				now = sc.I("main_id")
				return nil
			}
			return platform.ErrNotFound
		}); err != nil {
			return err
		}
		s.tell(c.ID("id"))
		return c.Go(to(c, now, ""), map[string]string{"name": "Saved.", "main": "This is the main branch now. Later scenes build on it.", "delete": "The branch is deleted."}[do])
	})
	a.Member("GET /app/scenes/{id}/compare", "viewer", func(c *ctx) error {
		sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		x, err := sc.pick(Row{"n": c.F("a")}.I("n"))
		if err != nil {
			return err
		}
		y := Row{"n": c.F("b")}.I("n")
		if y == 0 {
			for _, b := range sc.Branches {
				if b.I("id") != x.I("id") {
					y = b.I("id")
				}
			}
		}
		other := sc.branch(y)
		if other == nil {
			if len(sc.Branches) < 2 {
				d := Row{"Title": sc.S("title"), "Tab": "compare", "One": true}
				if err := s.head(c, sc, d); err != nil {
					return err
				}
				return c.Render("compare", d)
			}
			return platform.ErrNotFound
		}
		names, _ := people(db, c.WSID())
		toks := map[int64]Row{}
		for _, t := range s.tokens(sc) {
			toks[t.I("id")] = t
		}
		pa, _ := sc.path(x.I("tip"))
		pb, _ := sc.path(other.I("tip"))
		same := 0
		for same < len(pa) && same < len(pb) && pa[same] == pb[same] {
			same++
		}
		side := func(b Row, p []*Line) (Row, error) {
			k, err := s.checker(db, sc)
			if err != nil {
				return nil, err
			}
			ls := s.view(sc, p, k, names, toks)
			n, found, talk := 0, 0, map[int64]int{}
			for i, l := range p[same:] {
				n += len(words(l.Text))
				found += len(ls[same+i]["Findings"].([]Finding))
				if l.Kind == Say {
					talk[l.Char]++
				}
			}
			share := []Row{}
			for _, q := range sc.Cast {
				if talk[q.Char] > 0 {
					share = append(share, Row{"Tok": toks[q.Char], "Name": q.Name, "N": talk[q.Char]})
				}
			}
			return Row{"id": b.I("id"), "name": b.S("name"), "Main": b.I("id") == sc.I("main_id"), "Paper": paper(b.I("paper")), "Lines": ls[same:], "Words": n, "Found": found, "Talk": share}, nil
		}
		l, err := side(x, pa)
		if err != nil {
			return err
		}
		r, err := side(other, pb)
		if err != nil {
			return err
		}
		d := Row{"Title": sc.S("title"), "Tab": "compare", "A": l, "Z": r, "Same": same, "Branches": sc.Branches}
		if same > 0 {
			from := max(0, same-2)
			d["Shared"] = s.view(sc, pa[:same], nil, names, toks)[from:]
		}
		if err := s.head(c, sc, d); err != nil {
			return err
		}
		return c.Render("compare", d)
	})
}

// care answers a text that reads as if its writer may be in danger. It is shown at once and kept nowhere: not in
// the script, not in a log, not for colleagues. The writer can still say that the text belongs to the story.
func (s *service) care(c *ctx, back, text string, more ...string) error {
	c.W.Header().Set("Cache-Control", "no-store")
	fs := []Row{}
	for i := 0; i+1 < len(more); i += 2 {
		fs = append(fs, Row{"K": more[i], "V": more[i+1]})
	}
	return c.Render("care", Row{"Title": "Before this goes on", "Help": s.house(s.a.DB, c.WSID()).help(), "Back": back, "Action": c.R.URL.Path, "Fields": fs, "Text": text})
}

// count leaves out the notes of the team.
func count(p []*Line) int {
	n := 0
	for _, l := range p {
		if l.Kind != Remark {
			n++
		}
	}
	return n
}

// Entry is a line that a person writes.
type Entry struct {
	Branch, Char int64
	Kind, Text   string
	To           []int64
}

// write adds a line at the end of a branch and returns its number and the line before it. Two people who write
// at the same moment both keep their line: the second one is placed after the first.
func (s *service) write(c *ctx, in Entry) (int64, int64, error) {
	if len([]rune(in.Text)) > lineMax {
		return 0, 0, platform.UserError("A line can have up to 4,000 characters.")
	}
	if err := s.house(s.a.DB, c.WSID()).allowed(in.Text); err != nil {
		return 0, 0, err
	}
	var id, prev int64
	err := s.tx(func(t store) error {
		sc, err := scene(t, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		if in.Char != 0 {
			p := sc.part(in.Char)
			if p == nil {
				return platform.UserError("This character is not in the scene.")
			}
			if p.Player != 0 && p.Player != c.UID() && sc.I("user_id") != c.UID() {
				return platform.UserError("Somebody else plays " + p.Name + ".")
			}
		}
		id, prev, err = add(t, sc, in, c.UID(), "person")
		return err
	})
	if err == nil {
		s.tell(c.ID("id"))
	}
	return id, prev, err
}

// add puts a line at the end of a branch, inside a transaction.
func add(t store, sc *Scene, in Entry, uid int64, origin string) (int64, int64, error) {
	if sc.S("status") != "open" {
		return 0, 0, platform.UserError("This scene is finished. Its maker can open it again.")
	}
	b, err := sc.pick(in.Branch)
	if err != nil {
		return 0, 0, err
	}
	if len(sc.Lines) >= 20000 {
		return 0, 0, platform.UserError("This scene is very long. Go on in a new one.")
	}
	path, here := sc.path(b.I("tip"))
	there := slices.Contains(here, in.Char)
	switch in.Kind {
	case Say, Act:
		if in.Char == 0 {
			return 0, 0, platform.UserError("Choose who speaks.")
		}
		if !there {
			return 0, 0, platform.UserError(sc.name(in.Char) + " is not there at the moment. Let the character enter first.")
		}
	case Enter:
		if in.Char == 0 || there {
			return 0, 0, platform.UserError("Choose a character who is not there yet.")
		}
	case Leave:
		if !there {
			return 0, 0, platform.UserError("Only somebody who is there can leave.")
		}
	case Tell, Remark:
		in.Char = 0
	default:
		return 0, 0, platform.UserError("Choose what kind of line this is.")
	}
	if in.Text == "" && in.Kind != Enter && in.Kind != Leave {
		return 0, 0, platform.UserError("Write something first.")
	}
	if in.Kind != Say && in.Kind != Act {
		in.To = nil
	}
	in.To = slices.DeleteFunc(slices.Clone(in.To), func(x int64) bool { return x == in.Char })
	for _, x := range in.To {
		if !slices.Contains(here, x) {
			return 0, 0, platform.UserError(sc.name(x) + " is not there and cannot hear this.")
		}
	}
	if len(in.To) == len(here)-1 {
		in.To = nil // spoken to everybody
	}
	id, err := t.Insert("script", Row{"scene_id": sc.I("id"), "parent": b.I("tip"), "kind": in.Kind, "character_id": in.Char, "user_id": uid, "origin": origin, "text": in.Text, "to_ids": join(in.To), "created_at": platform.Now()})
	if err != nil {
		return 0, 0, err
	}
	if err := t.Run("UPDATE branches SET tip=? WHERE id=?", id, b.I("id")); err != nil {
		return 0, 0, err
	}
	prev := int64(0)
	if len(path) > 0 {
		prev = path[len(path)-1].ID
	}
	if in.Char == sc.I("next_id") && in.Char != 0 {
		if err := t.Run("UPDATE scenes SET next_id=0 WHERE id=?", sc.I("id")); err != nil {
			return 0, 0, err
		}
	}
	return id, prev, t.Run("UPDATE scenes SET updated_at=? WHERE id=?", platform.Now(), sc.I("id"))
}

func addBranch(t store, sc *Scene, name string, tip int64) (int64, error) {
	if len(sc.Branches) >= 12 {
		return 0, platform.UserError("A scene can have 12 branches. Delete one first.")
	}
	if name == "" {
		name = fmt.Sprintf("Branch %d", len(sc.Branches)+1)
	}
	if len([]rune(name)) > 60 {
		return 0, platform.UserError("A branch name can have up to 60 characters.")
	}
	taken := map[int64]bool{}
	for _, b := range sc.Branches {
		taken[b.I("paper")] = true
	}
	n := int64(0)
	for taken[n] {
		n++
	}
	return t.Insert("branches", Row{"scene_id": sc.I("id"), "name": name, "paper": n, "tip": tip, "created_at": platform.Now()})
}

// drop deletes a line. What followed it stays and joins the line before.
func drop(t store, scene, line, parent int64) error {
	if err := erase(t, "line_id=?", line); err != nil {
		return err
	}
	for _, q := range []string{"UPDATE script SET parent=? WHERE parent=? AND scene_id=?", "UPDATE branches SET tip=? WHERE tip=? AND scene_id=?"} {
		if err := t.Run(q, parent, line, scene); err != nil {
			return err
		}
	}
	return t.Run("DELETE FROM script WHERE id=? AND scene_id=?", line, scene)
}

func (s *service) lineFor(c *ctx, db reader) (*Scene, *Line, error) {
	sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
	if err != nil {
		return nil, nil, err
	}
	l := sc.Lines[c.ID("line")]
	if l == nil {
		return nil, nil, platform.ErrNotFound
	}
	if sc.S("status") != "open" {
		return nil, nil, platform.UserError("This scene is finished. Its maker can open it again.")
	}
	return sc, l, nil
}

// mayChange says who may rewrite or delete a line: whoever wrote it, whoever plays the character, and the director.
func (s *service) mayChange(c *ctx, sc *Scene, l *Line) bool {
	if !c.Can("editor") {
		return false
	}
	p := sc.part(l.Char)
	return sc.I("user_id") == c.UID() || l.User == c.UID() || p != nil && p.Player == c.UID()
}
