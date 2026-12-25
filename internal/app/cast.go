package app

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

// character loads the character of an address with its present sheet.
func (s *service) character(c *ctx) (Row, error) {
	r, err := s.a.DB.One("SELECT c.*,(SELECT doc FROM sheets h WHERE h.character_id=c.id AND h.n=c.n) AS doc FROM characters c WHERE c.id=? AND c.workspace_id=?", c.ID("id"), c.WSID())
	if err == nil && r == nil {
		err = platform.ErrNotFound
	}
	return r, err
}

// newCharacter checks and stores a character with the first version of its sheet.
func (s *service) newCharacter(ws, uid int64, name string, d Sheet, shape, color int64) (int64, error) {
	if err := d.tidy(name); err != nil {
		return 0, err
	}
	h := s.house(s.a.DB, ws)
	if err := h.allowed(append(d.texts(), name)...); err != nil {
		return 0, err
	}
	if err := h.invented(name, d); err != nil {
		return 0, err
	}
	var id int64
	err := s.tx(func(t store) error {
		if t.Int("SELECT COUNT(*) FROM characters WHERE workspace_id=?", ws) >= 1000 {
			return platform.UserError("A workspace has room for 1,000 characters.")
		}
		var err error
		now := platform.Now()
		if id, err = t.Insert("characters", Row{"workspace_id": ws, "user_id": uid, "name": name, "shape": wrap(shape, len(Shapes)), "color": wrap(color, len(Colors)), "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		_, err = t.Insert("sheets", Row{"character_id": id, "n": 1, "user_id": uid, "doc": d.doc(), "created_at": now})
		return err
	})
	return id, err
}

func wrap(n int64, l int) int64 { return (n%int64(l) + int64(l)) % int64(l) }

const promise = platform.UserError("Please confirm that this character is invented and is not a real person.")

// Card is a character in a file.
type Card struct {
	Format   string `json:"format"`
	Name     string `json:"name"`
	Shape    int64  `json:"shape"`
	Color    int64  `json:"color"`
	Invented bool   `json:"invented"`
	Sheet    Sheet  `json:"sheet"`
}

const cardFormat = "dramatis.character/1"

func readCard(b []byte) (Card, error) {
	k := Card{}
	if err := json.Unmarshal(b, &k); err != nil {
		return k, platform.UserError("This is not a character file: the JSON cannot be read.")
	}
	if k.Format != cardFormat {
		return k, platform.UserError("This is not a character file of this app. Its “format” should be " + cardFormat + ".")
	}
	k.Name = strings.Join(strings.Fields(k.Name), " ")
	return k, nil
}

func (s *service) castRoutes() {
	a, db := s.a, s.a.DB
	a.Member("GET /app/cast", "viewer", func(c *ctx) error {
		q := c.F("q")
		rs, err := db.All("SELECT c.*,(SELECT doc FROM sheets h WHERE h.character_id=c.id AND h.n=c.n) AS doc FROM characters c WHERE c.workspace_id=? AND c.name LIKE ? ORDER BY c.retired,c.name LIMIT 300", c.WSID(), "%"+q+"%")
		if err != nil {
			return err
		}
		dress(rs...)
		for _, r := range rs {
			d := sheetOf(r.S("doc"))
			r["Role"], r["Voice"] = d.Role, d.Voice
			if len(d.Samples) > 0 {
				r["Sample"] = d.Samples[0]
			}
		}
		return c.Render("cast", Row{"Title": "Cast", "Rows": rs, "Q": q, "Write": c.Can("editor")})
	})
	form := func(c *ctx, ch Row, d Sheet) error {
		toks := []Row{}
		for i, n := range Shapes {
			toks = append(toks, Row{"N": i, "Name": n, "Token": token(ch.I("id"), int64(i), ch.I("color"))})
		}
		cols := []Row{}
		for i, x := range Colors {
			cols = append(cols, Row{"N": i, "Hex": x})
		}
		return c.Render("sheetform", Row{"Title": map[bool]string{true: "Change the sheet", false: "New character"}[ch.I("id") > 0], "Ch": ch, "V": d.Text(), "Shapes": toks, "Colors": cols})
	}
	a.Member("GET /app/cast/add", "editor", func(c *ctx) error {
		return form(c, Row{"name": "", "shape": 0, "color": 1}, Sheet{Kind: "person"})
	})
	a.Member("POST /app/cast", "editor", func(c *ctx) error {
		name, d, err := sheetForm(c)
		if err != nil {
			return err
		}
		if c.F("invented") != "1" {
			return promise
		}
		id, err := s.newCharacter(c.WSID(), c.UID(), name, d, Row{"n": c.F("shape")}.I("n"), Row{"n": c.F("color")}.I("n"))
		if err != nil {
			return err
		}
		c.Audit("character.create", strconv.FormatInt(id, 10))
		return c.Go(fmt.Sprintf("/app/cast/%d", id), "The character is in the cast.")
	})
	a.Member("POST /app/cast/import", "editor", func(c *ctx) error {
		text := []byte(c.F("card"))
		if f, _, err := c.R.FormFile("file"); err == nil {
			defer f.Close()
			if text, err = io.ReadAll(io.LimitReader(f, 1<<20)); err != nil {
				return err
			}
		}
		k, err := readCard(text)
		if err != nil {
			return err
		}
		if c.F("invented") != "1" {
			return promise
		}
		id, err := s.newCharacter(c.WSID(), c.UID(), k.Name, k.Sheet, k.Shape, k.Color)
		if err != nil {
			return err
		}
		c.Audit("character.import", strconv.FormatInt(id, 10))
		return c.Go(fmt.Sprintf("/app/cast/%d", id), "Imported.")
	})
	a.Member("GET /app/cast/{id}", "viewer", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		dress(ch)
		vs, err := db.All("SELECT h.n,h.note,h.created_at,u.name AS who FROM sheets h LEFT JOIN users u ON u.id=h.user_id WHERE h.character_id=? ORDER BY h.n DESC", ch.I("id"))
		if err != nil {
			return err
		}
		in, err := db.All("SELECT s.id,s.title,s.private,p.sheet_n FROM scenes s JOIN parts p ON p.scene_id=s.id WHERE p.character_id=? AND "+open+" ORDER BY s.story_id,s.pos", ch.I("id"), c.UID(), c.UID())
		if err != nil {
			return err
		}
		return c.Render("character", Row{"Title": ch.S("name"), "Ch": ch, "Tab": "sheet", "D": sheetOf(ch.S("doc")), "Versions": vs, "Scenes": in, "Write": c.Can("editor"), "Mine": ch.I("user_id") == c.UID() || c.Can("manager")})
	})
	a.Member("GET /app/cast/{id}/edit", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		return form(c, ch, sheetOf(ch.S("doc")))
	})
	a.Member("POST /app/cast/{id}", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		name, d, err := sheetForm(c)
		if err != nil {
			return err
		}
		h, note := s.house(db, c.WSID()), platform.Trunc(200, c.F("note"))
		if err := h.allowed(append(d.texts(), name, note)...); err != nil {
			return err
		}
		if err := h.invented(name, d); err != nil {
			return err
		}
		n, base := int64(0), Row{"n": c.F("n")}.I("n")
		if err := s.tx(func(t store) error {
			now, err := t.One("SELECT n FROM characters WHERE id=?", ch.I("id"))
			if err != nil {
				return err
			}
			if base != 0 && now.I("n") != base {
				return platform.UserError(fmt.Sprintf("Version %d was saved by somebody else in the meantime. Nothing of yours was saved: go back in the browser, copy your changes and start from the new version.", now.I("n")))
			}
			old, err := t.One("SELECT doc FROM sheets WHERE character_id=? AND n=?", ch.I("id"), now.I("n"))
			if err != nil {
				return err
			}
			if err := t.Run("UPDATE characters SET name=?,shape=?,color=?,updated_at=? WHERE id=?", name, wrap(Row{"n": c.F("shape")}.I("n"), len(Shapes)), wrap(Row{"n": c.F("color")}.I("n"), len(Colors)), platform.Now(), ch.I("id")); err != nil {
				return err
			}
			if old.S("doc") == d.doc() {
				return nil
			}
			n = now.I("n") + 1
			if _, err := t.Insert("sheets", Row{"character_id": ch.I("id"), "n": n, "user_id": c.UID(), "doc": d.doc(), "note": note, "created_at": platform.Now()}); err != nil {
				return err
			}
			return t.Run("UPDATE characters SET n=? WHERE id=?", n, ch.I("id"))
		}); err != nil {
			return err
		}
		c.Audit("character.save", ch.S("id"))
		msg := "Saved."
		if n > 0 {
			msg = fmt.Sprintf("Saved as version %d. Scenes keep the version they started with until you change it there.", n)
		}
		return c.Go("/app/cast/"+ch.S("id"), msg)
	})
	version := func(id, n int64) (Row, error) {
		r, err := db.One("SELECT * FROM sheets WHERE character_id=? AND n=?", id, n)
		if err == nil && r == nil {
			err = platform.ErrNotFound
		}
		return r, err
	}
	a.Member("GET /app/cast/{id}/versions", "viewer", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		x, y := Row{"n": c.F("a")}.I("n"), Row{"n": c.F("b")}.I("n")
		if y == 0 {
			y = ch.I("n")
		}
		if x == 0 {
			x = max(1, y-1)
		}
		p, err := version(ch.I("id"), x)
		if err != nil {
			return err
		}
		q, err := version(ch.I("id"), y)
		if err != nil {
			return err
		}
		all := []int64{}
		for i := ch.I("n"); i > 0; i-- {
			all = append(all, i)
		}
		dress(ch)
		return c.Render("versions", Row{"Title": ch.S("name"), "Ch": ch, "Tab": "versions", "A": x, "Z": y, "All": all, "Changes": changes(sheetOf(p.S("doc")), sheetOf(q.S("doc"))), "Note": q.S("note"), "Write": c.Can("editor")})
	})
	a.Member("POST /app/cast/{id}/versions/{n}/restore", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		v, err := version(ch.I("id"), c.ID("n"))
		if err != nil {
			return err
		}
		if err := s.tx(func(t store) error {
			n := t.Int("SELECT n+1 FROM characters WHERE id=?", ch.I("id"))
			if _, err := t.Insert("sheets", Row{"character_id": ch.I("id"), "n": n, "user_id": c.UID(), "doc": v.S("doc"), "note": fmt.Sprintf("Version %d again", v.I("n")), "created_at": platform.Now()}); err != nil {
				return err
			}
			return t.Run("UPDATE characters SET n=?,updated_at=? WHERE id=?", n, platform.Now(), ch.I("id"))
		}); err != nil {
			return err
		}
		return c.Go("/app/cast/"+ch.S("id"), "Brought back as a new version.")
	})
	a.Member("GET /app/cast/{id}/export", "viewer", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		b, err := json.MarshalIndent(Card{cardFormat, ch.S("name"), ch.I("shape"), ch.I("color"), true, sheetOf(ch.S("doc"))}, "", "  ")
		if err != nil {
			return err
		}
		return file(c, ch.S("name"), "json", "application/json; charset=utf-8", b)
	})
	a.Member("POST /app/cast/{id}/retire", "editor", func(c *ctx) error {
		if err := gone(db.Changed("UPDATE characters SET retired=1-retired,updated_at=? WHERE id=? AND workspace_id=?", platform.Now(), c.ID("id"), c.WSID())); err != nil {
			return err
		}
		return c.Go("/app/cast/"+c.R.PathValue("id"), "Saved. Scenes that use the character are not changed.")
	})
	a.Member("POST /app/cast/{id}/delete", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		if ch.I("user_id") != c.UID() && !c.Can("manager") {
			return platform.ErrForbidden
		}
		n, err := db.Changed("DELETE FROM characters WHERE id=?1 AND NOT EXISTS(SELECT 1 FROM parts WHERE character_id=?1)", ch.I("id"))
		if err != nil {
			return err
		}
		if n == 0 {
			return platform.UserError("The character is in a scene, perhaps in one that is private to a colleague. Retire it instead: it then stays out of new scenes.")
		}
		c.Audit("character.delete", ch.S("id"))
		return c.Go("/app/cast", "Deleted.")
	})
}
