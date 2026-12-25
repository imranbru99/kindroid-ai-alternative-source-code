package app

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

// file sends a download with a safe name.
func file(c *ctx, name, ext, typ string, b []byte) error {
	safe := strings.Trim(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '-'
	}, platform.Trunc(60, name)), "-")
	if safe == "" {
		safe = "dramatis"
	}
	c.W.Header().Set("Content-Type", typ)
	c.W.Header().Set("Content-Disposition", `attachment; filename="dramatis.`+ext+`"; filename*=UTF-8''`+url.PathEscape(safe+"."+ext))
	_, err := c.W.Write(b)
	return err
}

// Script is a scene as readers get it: without notes, wishes and anything about the people who wrote it.
type Script struct {
	Title, Story, Place, Premise string
	Cast                         []Row
	Lines                        []Row
	Made                         bool // some lines were written by a language model
}

func (s *service) scriptOf(sc *Scene, b Row) Script {
	db := s.a.DB
	st, _ := db.One("SELECT name FROM stories WHERE id=?", sc.I("story_id"))
	out := Script{Title: sc.S("title"), Story: st.S("name"), Premise: sc.S("premise")}
	if p, _ := db.One("SELECT name FROM places WHERE id=? AND workspace_id=?", sc.I("place_id"), sc.I("workspace_id")); p != nil {
		out.Place = p.S("name")
	}
	toks := map[int64]Row{}
	for _, t := range s.tokens(sc) {
		p := sc.part(t.I("id"))
		t["Role"] = p.Sheet.Role
		toks[t.I("id")] = t
		out.Cast = append(out.Cast, t)
	}
	path, _ := sc.path(b.I("tip"))
	for _, l := range s.view(sc, path, nil, nil, toks) {
		if l.S("Kind") == Remark {
			continue
		}
		delete(l, "Deaf")
		out.Made = out.Made || l.S("Origin") == "model"
		out.Lines = append(out.Lines, l)
	}
	return out
}

const aiNote = "All characters are invented."

func (x Script) note() string {
	if x.Made {
		return aiNote + " Lines marked with * were written by a language model."
	}
	return aiNote + " All lines were written by people."
}

func (x Script) text() string {
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	line("%s\n%s\n", strings.ToUpper(x.Title), x.Story)
	if x.Place != "" {
		line("%s", strings.ToUpper(x.Place))
	}
	if x.Premise != "" {
		line("%s\n", x.Premise)
	}
	for _, c := range x.Cast {
		if c.S("Role") != "" {
			line("  %s: %s", c.S("name"), c.S("Role"))
		} else {
			line("  %s", c.S("name"))
		}
	}
	line("")
	for _, l := range x.Lines {
		mark := ""
		if l.S("Origin") == "model" {
			mark = " *"
		}
		t := strings.ReplaceAll(l.S("Text"), "\r", "")
		aside := ""
		if l.S("To") != "" {
			aside = "\n          (to " + l.S("To") + ")"
		}
		switch l.S("Kind") {
		case Say:
			line("               %s%s%s\n     %s\n", strings.ToUpper(l.S("Name")), mark, aside, strings.ReplaceAll(t, "\n", "\n     "))
		case Act:
			line("%s %s%s\n", l.S("Name"), t, mark)
		case Tell:
			line("%s\n", t)
		case Enter, Leave:
			line("%s\n", moved(l))
		}
	}
	line("%s", x.note())
	return b.String()
}

func moved(l Row) string {
	t := l.S("Name") + map[string]string{Enter: " enters.", Leave: " leaves."}[l.S("Kind")]
	if l.S("Text") != "" {
		t += " " + l.S("Text")
	}
	return t
}

var mdSafe = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "`", "\\`", "[", `\[`, "]", `\]`, "<", "&lt;", ">", "&gt;", "#", `\#`, "|", `\|`)

func md(s string) string {
	s = mdSafe.Replace(strings.ReplaceAll(s, "\r", ""))
	return strings.ReplaceAll(s, "\n", "  \n")
}

func (x Script) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", md(x.Title), md(x.Story))
	if x.Place != "" {
		fmt.Fprintf(&b, "**%s**\n\n", md(x.Place))
	}
	if x.Premise != "" {
		fmt.Fprintf(&b, "%s\n\n", md(x.Premise))
	}
	for _, l := range x.Lines {
		mark := ""
		if l.S("Origin") == "model" {
			mark = ` \*`
		}
		to := ""
		if l.S("To") != "" {
			to = " (to " + md(l.S("To")) + ")"
		}
		switch l.S("Kind") {
		case Say:
			fmt.Fprintf(&b, "**%s**%s%s: %s\n\n", md(l.S("Name")), to, mark, md(l.S("Text")))
		case Act:
			fmt.Fprintf(&b, "*%s %s*%s\n\n", md(l.S("Name")), md(strings.ReplaceAll(l.S("Text"), "\n", " ")), mark)
		case Tell:
			fmt.Fprintf(&b, "*%s*\n\n", md(strings.ReplaceAll(l.S("Text"), "\n", " ")))
		default:
			fmt.Fprintf(&b, "*%s*\n\n", md(moved(l)))
		}
	}
	fmt.Fprintf(&b, "---\n\n%s\n", md(x.note()))
	return b.String()
}

func (x Script) page() string {
	e := func(s string) string {
		return strings.ReplaceAll(html.EscapeString(strings.ReplaceAll(s, "\r", "")), "\n", "<br>")
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title><style>body{font:16px/1.5 "Courier Prime","Courier New",monospace;max-width:640px;margin:48px auto;padding:0 20px}h1{font-size:1.3rem;text-transform:uppercase}.say{margin:0 auto 1.2em;max-width:440px}.say b{display:block;text-align:center;text-transform:uppercase}.say i{display:block;text-align:center}small{color:#555}</style><h1 dir="auto">%s</h1><p dir="auto">%s</p>`, e(x.Title), e(x.Title), e(x.Story))
	if x.Place != "" {
		fmt.Fprintf(&b, `<p dir="auto"><b>%s</b></p>`, e(x.Place))
	}
	if x.Premise != "" {
		fmt.Fprintf(&b, `<p dir="auto">%s</p>`, e(x.Premise))
	}
	for _, l := range x.Lines {
		mark := ""
		if l.S("Origin") == "model" {
			mark = " *"
		}
		switch l.S("Kind") {
		case Say:
			to := ""
			if l.S("To") != "" {
				to = "<i>(to " + e(l.S("To")) + ")</i>"
			}
			fmt.Fprintf(&b, `<div class="say" dir="auto"><b>%s%s</b>%s%s</div>`, e(l.S("Name")), mark, to, e(l.S("Text")))
		case Act:
			fmt.Fprintf(&b, `<p dir="auto">%s %s%s</p>`, e(l.S("Name")), e(l.S("Text")), mark)
		case Tell:
			fmt.Fprintf(&b, `<p dir="auto">%s</p>`, e(l.S("Text")))
		default:
			fmt.Fprintf(&b, `<p dir="auto">%s</p>`, e(moved(l)))
		}
	}
	fmt.Fprintf(&b, "<p><small>%s</small></p></html>\n", e(x.note()))
	return b.String()
}

// link finds the scene behind a reading link. It works only while the scene is finished, the link has not ended
// and nobody closed it.
func (s *service) link(token string) (Row, *Scene, Row, error) {
	db := s.a.DB
	l, err := db.One("SELECT * FROM readlinks WHERE hash=?", platform.Hash(token))
	if err != nil {
		return nil, nil, nil, err
	}
	if l == nil {
		return nil, nil, nil, platform.ErrNotFound
	}
	r, err := db.One("SELECT s.* FROM scenes s JOIN workspaces w ON w.id=s.workspace_id AND w.status='active' WHERE s.id=?", l.I("scene_id"))
	if err != nil {
		return nil, nil, nil, err
	}
	if r == nil || r.S("status") != "finished" || l.B("closed") || l.I("until") <= platform.Now() {
		return l, nil, nil, nil
	}
	sc, err := fill(db, r)
	if err != nil {
		return nil, nil, nil, err
	}
	b := sc.branch(l.I("branch_id"))
	if b == nil {
		return l, nil, nil, nil
	}
	return l, sc, b, nil
}

func (s *service) outRoutes() {
	a, db := s.a, s.a.DB
	a.Member("GET /app/scenes/{id}/export", "viewer", func(c *ctx) error {
		sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		b, err := sc.pick(Row{"n": c.F("branch")}.I("n"))
		if err != nil {
			return err
		}
		x := s.scriptOf(sc, b)
		switch c.F("as") {
		case "txt":
			return file(c, x.Title, "txt", "text/plain; charset=utf-8", []byte(x.text()))
		case "md":
			return file(c, x.Title, "md", "text/markdown; charset=utf-8", []byte(x.markdown()))
		case "html":
			return file(c, x.Title, "html", "text/html; charset=utf-8", []byte(x.page()))
		}
		return platform.ErrNotFound
	})
	a.Member("POST /app/scenes/{id}/links", "editor", func(c *ctx) error {
		sc, err := s.owned(c, db)
		if err != nil {
			return err
		}
		if sc.S("status") != "finished" {
			return platform.UserError("Finish the scene first. Only a finished scene can be read by others.")
		}
		b, err := sc.pick(Row{"n": c.F("branch")}.I("n"))
		if err != nil {
			return err
		}
		days := Row{"n": c.F("days")}.I("n")
		if days < 1 || days > 180 {
			return platform.UserError("A reading link works for 1 to 180 days.")
		}
		if db.Int("SELECT COUNT(*) FROM readlinks WHERE scene_id=? AND until>?", sc.I("id"), platform.Now()) >= 20 {
			return platform.UserError("This scene has 20 links already. End one first.")
		}
		tok := platform.Token(16)
		if _, err := db.Insert("readlinks", Row{"scene_id": sc.I("id"), "branch_id": b.I("id"), "user_id": c.UID(), "hash": platform.Hash(tok), "tail": tok[len(tok)-4:], "until": platform.Now() + days*86400, "created_at": platform.Now()}); err != nil {
			return err
		}
		c.Audit("scene.link", sc.S("id"))
		c.W.Header().Set("Cache-Control", "no-store")
		return c.Render("once", Row{"Title": "Reading link", "URL": a.Cfg.BaseURL + "/read/" + tok, "Until": platform.Now() + days*86400, "Scene": sc.I("id")})
	})
	a.Member("POST /app/scenes/{id}/links/{link}/end", "editor", func(c *ctx) error {
		sc, err := s.owned(c, db)
		if err != nil {
			return err
		}
		if err := gone(db.Changed("DELETE FROM readlinks WHERE id=? AND scene_id=?", c.ID("link"), sc.I("id"))); err != nil {
			return err
		}
		return c.Go(fmt.Sprintf("/app/scenes/%d", sc.I("id")), "The link does not work any more.")
	})
	ended := func(c *ctx) error {
		c.W.WriteHeader(410)
		return c.Render("error", Row{"Title": "This link has ended", "Text": "The scene is no longer open for reading. Ask the person who sent you the link.", "Code": 410})
	}
	a.Public("GET /read/{token}", func(c *ctx) error {
		c.W.Header().Set("Referrer-Policy", "no-referrer")
		c.W.Header().Set("X-Robots-Tag", "noindex")
		c.W.Header().Set("Cache-Control", "no-store")
		_, sc, b, err := s.link(c.R.PathValue("token"))
		if err != nil {
			return err
		}
		if sc == nil {
			return ended(c)
		}
		x := s.scriptOf(sc, b)
		return c.Render("read", Row{"Title": x.Title, "X": x, "Note": x.note(), "Token": c.R.PathValue("token"), "Paper": paper(b.I("paper"))})
	})
	a.Public("POST /read/{token}/report", func(c *ctx) error {
		l, sc, _, err := s.link(c.R.PathValue("token"))
		if err != nil {
			return err
		}
		if sc == nil {
			return ended(c)
		}
		back := "/read/" + c.R.PathValue("token")
		if !a.Allow("report:"+c.IP(), 5, time.Hour) {
			return c.Fail(back, "Too many reports from here. Try again later.")
		}
		why := c.F("reason")
		if why != "real person" && why != "sexual content" && why != "harmful" && why != "other" {
			return c.Fail(back, "Choose what is wrong with this page.")
		}
		if _, err := db.Insert("reports", Row{"link_id": l.I("id"), "address": back, "reason": why, "text": platform.Trunc(2000, c.F("text")), "created_at": platform.Now()}); err != nil {
			return err
		}
		staff, _ := db.All("SELECT id FROM users WHERE platform_role IN('admin','support') AND status='active'")
		for _, u := range staff {
			a.Notify(u.I("id"), "A reading page was reported", "/admin/reports")
		}
		return c.Go(back, "Thank you. The people who run this site will look at the page.")
	})
	a.Staff("GET /admin/reports", "support", func(c *ctx) error {
		rs, err := db.All("SELECT r.*,COALESCE(l.closed,2) AS closed FROM reports r LEFT JOIN readlinks l ON l.id=r.link_id ORDER BY r.status DESC,r.id DESC LIMIT 200")
		if err != nil {
			return err
		}
		return c.Render("reports", Row{"Title": "Reported pages", "Rows": rs})
	})
	a.Staff("POST /admin/reports/{id}/{do}", "support", func(c *ctx) error {
		r, err := db.One("SELECT * FROM reports WHERE id=?", c.ID("id"))
		if err != nil {
			return err
		}
		if r == nil {
			return platform.ErrNotFound
		}
		msg := "Marked as done."
		switch c.R.PathValue("do") {
		case "close":
			l, err := db.One("UPDATE readlinks SET closed=1 WHERE id=? AND closed=0 RETURNING user_id,scene_id", r.I("link_id"))
			if err != nil {
				return err
			}
			if l != nil {
				a.Notify(l.I("user_id"), "A reading link of yours was closed after a report", fmt.Sprintf("/app/scenes/%d", l.I("scene_id")))
			}
			msg = "The page is closed. Its maker was told."
		case "done":
		default:
			return platform.ErrNotFound
		}
		if _, err := db.Run("UPDATE reports SET status='done' WHERE id=?", r.I("id")); err != nil {
			return err
		}
		c.Audit("report."+c.R.PathValue("do"), r.S("id"))
		return c.Go("/admin/reports", msg)
	})
}

func (s *service) apiRoutes() {
	a, db := s.a, s.a.DB
	body := func(c *ctx, v any) error {
		if json.NewDecoder(c.R.Body).Decode(v) != nil {
			return platform.UserError("Send a JSON object.")
		}
		return nil
	}
	lines := func(sc *Scene, b Row) []Row {
		out := []Row{}
		path, _ := sc.path(b.I("tip"))
		for _, l := range path {
			r := Row{"id": l.ID, "kind": l.Kind, "text": l.Text, "written_by": l.Origin, "heard_by": l.Heard, "at": l.At}
			if l.Char != 0 {
				r["character"], r["name"] = l.Char, sc.name(l.Char)
			}
			if len(l.To) > 0 {
				r["to"] = l.To
			}
			if l.Kind == Remark {
				r["heard_by"] = []int64{}
			}
			out = append(out, r)
		}
		return out
	}
	a.API("GET /api/v1/scenes", "viewer", func(c *ctx) error {
		rs, err := db.All("SELECT s.id,s.story_id AS story,s.title,s.status,s.rule,s.private,s.main_id AS main_branch,s.updated_at FROM scenes s WHERE s.workspace_id=? AND "+open+" ORDER BY s.story_id,s.pos LIMIT 500", c.WSID(), c.UID(), c.UID())
		if err != nil {
			return err
		}
		for _, r := range rs {
			r["private"] = r.B("private")
		}
		return c.JSON(200, Row{"data": rs})
	})
	a.API("GET /api/v1/scenes/{id}", "viewer", func(c *ctx) error {
		sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		b, err := sc.pick(Row{"n": c.F("branch")}.I("n"))
		if err != nil {
			return err
		}
		path, here := sc.path(b.I("tip"))
		n, why := sc.next(path, here)
		bs := []Row{}
		for _, x := range sc.Branches {
			bs = append(bs, Row{"id": x.I("id"), "name": x.S("name"), "main": x.I("id") == sc.I("main_id")})
		}
		cs := []Row{}
		for _, p := range sc.Cast {
			cs = append(cs, Row{"character": p.Char, "name": p.Name, "sheet_version": p.SheetN})
		}
		return c.JSON(200, Row{"id": sc.I("id"), "title": sc.S("title"), "status": sc.S("status"), "branch": b.I("id"), "branches": bs, "cast": cs, "lines": lines(sc, b), "next": n, "why": why})
	})
	a.API("POST /api/v1/scenes/{id}/lines", "editor", func(c *ctx) error {
		in := struct {
			Branch    int64   `json:"branch"`
			Character int64   `json:"character"`
			Kind      string  `json:"kind"`
			Text      string  `json:"text"`
			To        []int64 `json:"to"`
			Story     bool    `json:"part_of_the_story"`
		}{Kind: Say}
		if err := body(c, &in); err != nil {
			return err
		}
		in.Text = strings.TrimSpace(in.Text)
		if inDanger(in.Text) && !in.Story {
			return c.JSON(422, Row{"error": "This line reads as if somebody may be in danger. It was not stored.", "help": s.house(db, c.WSID()).help(), "to_store_it": "Send part_of_the_story: true if it belongs to the story."})
		}
		id, prev, err := s.write(c, Entry{Branch: in.Branch, Char: in.Character, Kind: in.Kind, Text: in.Text, To: in.To})
		if err != nil {
			return err
		}
		return c.JSON(201, Row{"id": id, "after": prev})
	})
	a.API("GET /api/v1/characters", "viewer", func(c *ctx) error {
		rs, err := db.All("SELECT id,name,n AS sheet_version,retired FROM characters WHERE workspace_id=? ORDER BY name", c.WSID())
		if err != nil {
			return err
		}
		for _, r := range rs {
			r["retired"] = r.B("retired")
		}
		return c.JSON(200, Row{"data": rs})
	})
	a.API("GET /api/v1/characters/{id}", "viewer", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		return c.JSON(200, Card{cardFormat, ch.S("name"), ch.I("shape"), ch.I("color"), true, sheetOf(ch.S("doc"))})
	})
	a.API("POST /api/v1/characters", "editor", func(c *ctx) error {
		k := Card{}
		if err := body(c, &k); err != nil {
			return err
		}
		if !k.Invented {
			return platform.UserError("Send invented: true to confirm that this is not a real person.")
		}
		k.Name = strings.Join(strings.Fields(k.Name), " ")
		id, err := s.newCharacter(c.WSID(), c.UID(), k.Name, k.Sheet, k.Shape, k.Color)
		if err != nil {
			return err
		}
		return c.JSON(201, Row{"id": id, "name": k.Name})
	})
	// what a character brings into a scene and has heard there so far
	a.API("GET /api/v1/scenes/{id}/knows/{character}", "viewer", func(c *ctx) error {
		sc, err := scene(db, c.WSID(), c.UID(), c.ID("id"))
		if err != nil {
			return err
		}
		p := sc.part(c.ID("character"))
		if p == nil {
			return platform.ErrNotFound
		}
		b, err := sc.pick(Row{"n": c.F("branch")}.I("n"))
		if err != nil {
			return err
		}
		m, err := minds(db, p.Char)
		if err != nil {
			return err
		}
		e, err := before(db, sc, p.Char, nil)
		if err != nil {
			return err
		}
		told, err := toldTo(db, p.Char, sc.I("story_id"))
		if err != nil {
			return err
		}
		path, _ := sc.path(b.I("tip"))
		out := []Row{}
		for _, k := range append(append(told, e...), heardIn(sc, path, p.Char, m)...) {
			if k.State == "forgotten" {
				continue
			}
			r := Row{"from": k.From, "text": k.Text}
			if k.From == "heard" {
				r["scene"], r["line"], r["who"] = k.SceneID, k.Line, k.Speaker
			}
			out = append(out, r)
		}
		return c.JSON(200, Row{"character": p.Char, "name": p.Name, "sheet": p.Sheet.Knows, "knows": out})
	})
}
