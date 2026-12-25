package app

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/agent"
	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

// trial writes the request for one question on the test bench: the sheet, the question and nothing else.
func trial(t store, r Row) (string, []agent.Message, error) {
	v, err := t.One("SELECT h.doc,c.name FROM sheets h JOIN characters c ON c.id=h.character_id WHERE h.character_id=? AND h.n=?", r.I("character_id"), r.I("sheet_n"))
	if err != nil {
		return "", nil, err
	}
	q, err := t.One("SELECT text FROM questions WHERE id=? AND workspace_id=?", r.I("question_id"), r.I("workspace_id"))
	if err != nil {
		return "", nil, err
	}
	if v == nil || q == nil {
		return "", nil, platform.UserError("The question or the version does not exist any more.")
	}
	b, err := json.MarshalIndent(map[string]any{"character": sheetFor(v.S("name"), sheetOf(v.S("doc"))), "scene": map[string]any{"what_everyone_sees": "A quiet room. Somebody asks a question."}, "others_here": []any{}, "heard_in_this_scene": []heard{{Who: "Somebody", How: "says", Text: q.S("text")}}}, "", "  ")
	return v.S("name"), []agent.Message{{Role: "system", Content: manners}, {Role: "user", Content: string(b)}}, err
}

func (s *service) keepTrial(r Row, text string) {
	err := s.tx(func(t store) error {
		if t.Int("SELECT COUNT(*) FROM asks WHERE id=?", r.I("id")) == 0 {
			return nil
		}
		if err := t.Run("INSERT INTO trials(character_id,question_id,sheet_n,text,origin,user_id,created_at) VALUES(?1,?2,?3,?4,'model',?5,?6) ON CONFLICT(character_id,question_id,sheet_n) DO UPDATE SET text=?4,origin='model',user_id=?5,created_at=?6", r.I("character_id"), r.I("question_id"), r.I("sheet_n"), text, r.I("user_id"), platform.Now()); err != nil {
			return err
		}
		return t.Run("UPDATE asks SET status='done',ended_at=? WHERE id=?", platform.Now(), r.I("id"))
	})
	if err != nil {
		slog.Error("test answer not stored", "ask", r.I("id"), "err", err)
		s.end(r, "failed", "", "The answer could not be stored.")
	}
}

func (s *service) benchRoutes() {
	a, db := s.a, s.a.DB
	pair := func(c *ctx, ch Row) (int64, int64) {
		x, y := Row{"n": c.F("a")}.I("n"), Row{"n": c.F("b")}.I("n")
		if y < 1 || y > ch.I("n") {
			y = ch.I("n")
		}
		if x < 1 || x > ch.I("n") {
			x = max(1, y-1)
		}
		return x, y
	}
	to := func(c *ctx, x, y int64) string {
		return fmt.Sprintf("/app/cast/%d/bench?a=%d&b=%d", c.ID("id"), x, y)
	}
	a.Member("GET /app/cast/{id}/bench", "viewer", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		x, y := pair(c, ch)
		qs, err := db.All("SELECT * FROM questions WHERE workspace_id=? ORDER BY id LIMIT 60", c.WSID())
		if err != nil {
			return err
		}
		open, bad := 0, [2]int{}
		rs := []Row{}
		for _, q := range qs {
			cells := []Row{}
			for i, n := range []int64{x, y} {
				if i == 1 && x == y {
					break
				}
				cell := Row{"V": n, "Q": q.I("id")}
				v, err := db.One("SELECT t.*,h.doc FROM trials t JOIN sheets h ON h.character_id=t.character_id AND h.n=t.sheet_n WHERE t.character_id=? AND t.question_id=? AND t.sheet_n=?", ch.I("id"), q.I("id"), n)
				if err != nil {
					return err
				}
				if v != nil {
					fs := answer(ch.S("name"), sheetOf(v.S("doc")), q, v.S("text"))
					cell["Text"], cell["Origin"], cell["Findings"] = v.S("text"), v.S("origin"), fs
					bad[i] += len(fs)
				}
				j, err := db.One("SELECT id,status,note FROM asks WHERE kind='trial' AND character_id=? AND question_id=? AND sheet_n=? ORDER BY id DESC LIMIT 1", ch.I("id"), q.I("id"), n)
				if err != nil {
					return err
				}
				switch j.S("status") {
				case "waiting", "asking", "stopping":
					cell["Busy"] = true
					open++
				case "failed", "unsure":
					cell["Note"] = j.S("note")
				}
				cells = append(cells, cell)
			}
			rs = append(rs, Row{"Text": q.S("text"), "Cells": cells})
		}
		all := []int64{}
		for i := ch.I("n"); i > 0; i-- {
			all = append(all, i)
		}
		dress(ch)
		return c.Render("bench", Row{"Title": ch.S("name"), "Ch": ch, "Tab": "bench", "A": x, "Z": y, "Same": x == y, "All": all, "Rows": rs, "Open": open, "BadA": bad[0], "BadZ": bad[1], "Model": s.model(c.WSID()).Ready(), "Write": c.Can("editor")})
	})
	a.Member("POST /app/cast/{id}/bench/run", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		if !s.model(c.WSID()).Ready() {
			return platform.UserError("No language model is connected. You can still write the answers yourself, as you want the character to give them.")
		}
		x, y := pair(c, ch)
		redo, n := c.F("again") == "1", int64(0)
		if err := s.tx(func(t store) error {
			for _, v := range []int64{x, y} {
				k, err := t.Changed(`INSERT INTO asks(workspace_id,user_id,kind,character_id,question_id,sheet_n,created_at) SELECT ?1,?2,'trial',?3,q.id,?4,?5 FROM questions q WHERE q.workspace_id=?1
					AND NOT EXISTS(SELECT 1 FROM asks a WHERE a.kind='trial' AND a.character_id=?3 AND a.question_id=q.id AND a.sheet_n=?4 AND a.status IN('waiting','asking','stopping','void'))
					AND (?6 OR NOT EXISTS(SELECT 1 FROM trials t WHERE t.character_id=?3 AND t.question_id=q.id AND t.sheet_n=?4)) AND NOT EXISTS(SELECT 1 FROM trials t WHERE t.character_id=?3 AND t.question_id=q.id AND t.sheet_n=?4 AND t.origin='person') ORDER BY q.id LIMIT 60`,
					c.WSID(), c.UID(), ch.I("id"), v, platform.Now(), redo)
				if err != nil {
					return err
				}
				n += k
			}
			return nil
		}); err != nil {
			return err
		}
		nudge(s.wake)
		msg := fmt.Sprintf("%d questions are on their way.", n)
		if n == 0 {
			msg = "Every question has an answer already."
		} else if n == 1 {
			msg = "One question is on its way."
		}
		return c.Go(to(c, x, y), msg)
	})
	a.Member("POST /app/cast/{id}/bench/stop", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		x, y := pair(c, ch)
		if _, err := db.Run("UPDATE asks SET status='dropped' WHERE kind='trial' AND character_id=? AND status='waiting'", ch.I("id")); err != nil {
			return err
		}
		return c.Go(to(c, x, y), "Stopped. Requests that are out already still bring their answer.")
	})
	a.Member("POST /app/cast/{id}/bench/answer", "editor", func(c *ctx) error {
		ch, err := s.character(c)
		if err != nil {
			return err
		}
		x, y := pair(c, ch)
		v, q, t := Row{"n": c.F("v")}.I("n"), Row{"n": c.F("question")}.I("n"), c.F("text")
		if v < 1 || v > ch.I("n") {
			return platform.ErrNotFound
		}
		if _, err := a.Record("questions", c.WSID(), q); err != nil {
			return err
		}
		if t == "" {
			if _, err := db.Run("DELETE FROM trials WHERE character_id=? AND question_id=? AND sheet_n=?", ch.I("id"), q, v); err != nil {
				return err
			}
			return c.Go(to(c, x, y), "The answer is removed.")
		}
		if len([]rune(t)) > lineMax {
			return platform.UserError("An answer can have up to 4,000 characters.")
		}
		if err := s.house(db, c.WSID()).allowed(t); err != nil {
			return err
		}
		if _, err := db.Run("INSERT INTO trials(character_id,question_id,sheet_n,text,origin,user_id,created_at) VALUES(?1,?2,?3,?4,'person',?5,?6) ON CONFLICT(character_id,question_id,sheet_n) DO UPDATE SET text=?4,origin='person',user_id=?5,created_at=?6", ch.I("id"), q, v, t, c.UID(), platform.Now()); err != nil {
			return err
		}
		return c.Go(to(c, x, y), "Saved.")
	})
}
