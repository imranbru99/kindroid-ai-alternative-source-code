package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/agent"
	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

type (
	// Row is a database record.
	Row = platform.Row
	ctx = platform.Ctx
)

const schema = `
CREATE TABLE IF NOT EXISTS stories(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE, user_id INTEGER NOT NULL, name TEXT NOT NULL, about TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS characters(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE, user_id INTEGER NOT NULL, name TEXT NOT NULL, n INTEGER NOT NULL DEFAULT 1, shape INTEGER NOT NULL DEFAULT 0, color INTEGER NOT NULL DEFAULT 0, retired INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_characters ON characters(workspace_id,name);
CREATE TABLE IF NOT EXISTS sheets(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, n INTEGER NOT NULL, user_id INTEGER NOT NULL, doc TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, UNIQUE(character_id,n));
CREATE TABLE IF NOT EXISTS scenes(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE, story_id INTEGER NOT NULL REFERENCES stories(id), user_id INTEGER NOT NULL, title TEXT NOT NULL, premise TEXT NOT NULL DEFAULT '', aim TEXT NOT NULL DEFAULT '', place_id INTEGER NOT NULL DEFAULT 0, pos INTEGER NOT NULL DEFAULT 0, rule TEXT NOT NULL DEFAULT 'named', next_id INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'open', private INTEGER NOT NULL DEFAULT 0, main_id INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_scenes ON scenes(workspace_id,story_id,pos);
CREATE TABLE IF NOT EXISTS invited(scene_id INTEGER NOT NULL REFERENCES scenes(id) ON DELETE CASCADE, user_id INTEGER NOT NULL, PRIMARY KEY(scene_id,user_id));
CREATE TABLE IF NOT EXISTS parts(scene_id INTEGER NOT NULL REFERENCES scenes(id) ON DELETE CASCADE, character_id INTEGER NOT NULL REFERENCES characters(id), pos INTEGER NOT NULL, sheet_n INTEGER NOT NULL DEFAULT 0, player INTEGER NOT NULL DEFAULT 0, by_model INTEGER NOT NULL DEFAULT 1, starts INTEGER NOT NULL DEFAULT 1, want TEXT NOT NULL DEFAULT '', PRIMARY KEY(scene_id,character_id));
CREATE TABLE IF NOT EXISTS branches(id INTEGER PRIMARY KEY AUTOINCREMENT, scene_id INTEGER NOT NULL REFERENCES scenes(id) ON DELETE CASCADE, name TEXT NOT NULL, paper INTEGER NOT NULL DEFAULT 0, tip INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_branches ON branches(scene_id);
CREATE TABLE IF NOT EXISTS script(id INTEGER PRIMARY KEY AUTOINCREMENT, scene_id INTEGER NOT NULL REFERENCES scenes(id) ON DELETE CASCADE, parent INTEGER NOT NULL DEFAULT 0, kind TEXT NOT NULL, character_id INTEGER NOT NULL DEFAULT 0, user_id INTEGER NOT NULL DEFAULT 0, origin TEXT NOT NULL DEFAULT 'person', text TEXT NOT NULL DEFAULT '', to_ids TEXT NOT NULL DEFAULT '', n INTEGER NOT NULL DEFAULT 1, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_script ON script(scene_id);
CREATE TABLE IF NOT EXISTS earlier(id INTEGER PRIMARY KEY AUTOINCREMENT, line_id INTEGER NOT NULL REFERENCES script(id) ON DELETE CASCADE, n INTEGER NOT NULL, text TEXT NOT NULL, user_id INTEGER NOT NULL, origin TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_earlier ON earlier(line_id);
CREATE TABLE IF NOT EXISTS told(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, story_id INTEGER NOT NULL DEFAULT 0, user_id INTEGER NOT NULL, text TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_told ON told(character_id);
CREATE TABLE IF NOT EXISTS minds(character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, line_id INTEGER NOT NULL REFERENCES script(id) ON DELETE CASCADE, state TEXT NOT NULL, text TEXT NOT NULL DEFAULT '', user_id INTEGER NOT NULL, created_at INTEGER NOT NULL, PRIMARY KEY(character_id,line_id));
CREATE TABLE IF NOT EXISTS asks(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE, user_id INTEGER NOT NULL, kind TEXT NOT NULL DEFAULT 'line', scene_id INTEGER REFERENCES scenes(id) ON DELETE CASCADE, branch_id INTEGER REFERENCES branches(id) ON DELETE CASCADE, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, question_id INTEGER NOT NULL DEFAULT 0, sheet_n INTEGER NOT NULL DEFAULT 0, more INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'waiting', why TEXT NOT NULL DEFAULT '', prompt TEXT NOT NULL DEFAULT '', answer TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '', tip INTEGER NOT NULL DEFAULT 0, line_id INTEGER NOT NULL DEFAULT 0, model TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, ended_at INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS ix_asks ON asks(status);
CREATE INDEX IF NOT EXISTS ix_asks_scene ON asks(scene_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_asks ON asks(branch_id) WHERE kind='line' AND status IN('waiting','asking','stopping','void','unsure','held');
CREATE TABLE IF NOT EXISTS used(ask_id INTEGER NOT NULL REFERENCES asks(id) ON DELETE CASCADE, line_id INTEGER NOT NULL DEFAULT 0, told_id INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(ask_id,line_id,told_id));
CREATE INDEX IF NOT EXISTS ix_used ON used(line_id);
CREATE TABLE IF NOT EXISTS trials(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, question_id INTEGER NOT NULL, sheet_n INTEGER NOT NULL, text TEXT NOT NULL, origin TEXT NOT NULL, user_id INTEGER NOT NULL, created_at INTEGER NOT NULL, UNIQUE(character_id,question_id,sheet_n));
CREATE TABLE IF NOT EXISTS readlinks(id INTEGER PRIMARY KEY AUTOINCREMENT, scene_id INTEGER NOT NULL REFERENCES scenes(id) ON DELETE CASCADE, branch_id INTEGER NOT NULL REFERENCES branches(id) ON DELETE CASCADE, user_id INTEGER NOT NULL, hash TEXT NOT NULL UNIQUE, tail TEXT NOT NULL, until INTEGER NOT NULL, closed INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS reports(id INTEGER PRIMARY KEY AUTOINCREMENT, link_id INTEGER NOT NULL, address TEXT NOT NULL, reason TEXT NOT NULL, text TEXT NOT NULL DEFAULT '', status TEXT NOT NULL DEFAULT 'new', created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS house(workspace_id INTEGER PRIMARY KEY REFERENCES workspaces(id) ON DELETE CASCADE, names TEXT NOT NULL DEFAULT '', words TEXT NOT NULL DEFAULT '', help TEXT NOT NULL DEFAULT '');
`

type service struct {
	a    *platform.App
	bg   context.Context
	wake chan struct{}
}

func nudge(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// reader is a database or a transaction.
type reader interface {
	All(q string, args ...any) ([]Row, error)
	One(q string, args ...any) (Row, error)
	Int(q string, args ...any) int64
}

// store offers the same helpers inside a transaction.
type store struct{ tx *sql.Tx }

func (s store) All(q string, args ...any) ([]Row, error) {
	rows, err := s.tx.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []Row{}
	for rows.Next() {
		vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		r := Row{}
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				r[c] = string(b)
			} else {
				r[c] = vals[i]
			}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s store) One(q string, args ...any) (Row, error) {
	rs, err := s.All(q, args...)
	if err != nil || len(rs) == 0 {
		return nil, err
	}
	return rs[0], nil
}

func (s store) Int(q string, args ...any) int64 {
	var n sql.NullInt64
	if s.tx.QueryRow(q, args...).Scan(&n) != nil {
		return 0
	}
	return n.Int64
}

func (s store) Run(q string, args ...any) error { _, err := s.tx.Exec(q, args...); return err }

func (s store) Changed(q string, args ...any) (int64, error) {
	r, err := s.tx.Exec(q, args...)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func (s store) Insert(table string, r Row) (int64, error) {
	cols, marks, args := []string{}, []string{}, []any{}
	for k, v := range r {
		cols, marks, args = append(cols, k), append(marks, "?"), append(args, v)
	}
	res, err := s.tx.Exec("INSERT INTO "+table+"("+strings.Join(cols, ",")+") VALUES("+strings.Join(marks, ",")+")", args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// tx runs fn in a transaction. fn must only use the store it is given: asking the pool for a second connection could wait forever.
func (s *service) tx(fn func(store) error) error {
	t, err := s.a.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = t.Rollback() }()
	if err := fn(store{t}); err != nil {
		return err
	}
	return t.Commit()
}

// open says which scenes a person may open: open ones, their own and those they were invited to. Nobody else can,
// whatever their role. The two marks are the person, twice.
const open = "(s.private=0 OR s.user_id=? OR EXISTS(SELECT 1 FROM invited i WHERE i.scene_id=s.id AND i.user_id=?))"

// scene loads a scene for a person, or says that it does not exist.
func scene(db reader, ws, uid, id int64) (*Scene, error) {
	r, err := db.One("SELECT s.* FROM scenes s WHERE s.id=? AND s.workspace_id=? AND "+open, id, ws, uid, uid)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, platform.ErrNotFound
	}
	return fill(db, r)
}

// fill reads the cast, the lines and the branches of a scene.
func fill(db reader, r Row) (*Scene, error) {
	s := &Scene{Row: r, Lines: map[int64]*Line{}}
	ps, err := db.All("SELECT p.*,c.name,c.n AS latest,(SELECT doc FROM sheets h WHERE h.character_id=c.id AND h.n=CASE p.sheet_n WHEN 0 THEN c.n ELSE p.sheet_n END) AS doc FROM parts p JOIN characters c ON c.id=p.character_id WHERE p.scene_id=? ORDER BY p.pos,p.character_id", r.I("id"))
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		n := p.I("sheet_n")
		if n == 0 {
			n = p.I("latest")
		}
		s.Cast = append(s.Cast, Part{Char: p.I("character_id"), SheetN: n, Player: p.I("player"), Name: p.S("name"), Want: p.S("want"), Model: p.B("by_model"), Starts: p.B("starts"), Sheet: sheetOf(p.S("doc"))})
	}
	ls, err := db.All("SELECT * FROM script WHERE scene_id=?", r.I("id"))
	if err != nil {
		return nil, err
	}
	for _, l := range ls {
		s.Lines[l.I("id")] = &Line{ID: l.I("id"), Parent: l.I("parent"), Char: l.I("character_id"), User: l.I("user_id"), At: l.I("created_at"), Kind: l.S("kind"), Origin: l.S("origin"), Text: l.S("text"), To: ids(l.S("to_ids")), N: l.I("n")}
	}
	s.Branches, err = db.All("SELECT * FROM branches WHERE scene_id=? ORDER BY id", r.I("id"))
	return s, err
}

// tell lets the open pages of everyone who may open a scene know that something changed. It never carries text.
func (s *service) tell(id int64) {
	r, _ := s.a.DB.One("SELECT id,workspace_id,user_id,private FROM scenes WHERE id=?", id)
	if r == nil {
		return
	}
	if !r.B("private") {
		s.a.Hub.Publish(fmt.Sprintf("ws:%d", r.I("workspace_id")), "scene", Row{"id": id})
		return
	}
	who, _ := s.a.DB.All("SELECT user_id FROM invited WHERE scene_id=?", id)
	for _, w := range append(who, Row{"user_id": r.I("user_id")}) {
		s.a.Hub.Publish(fmt.Sprintf("user:%d", w.I("user_id")), "scene", Row{"id": id})
	}
}

func (s *service) model(ws int64) agent.Model {
	t := .8
	w, _ := s.a.DB.One("SELECT * FROM workspaces WHERE id=?", ws)
	if w.S("llm_base") != "" && w.S("llm_model") != "" {
		return agent.Model{Base: w.S("llm_base"), Name: w.S("llm_model"), Key: s.a.Open(w.S("llm_key")), AllowPrivate: s.a.Cfg.AllowPrivateNet, Temperature: &t, MaxTokens: 700}
	}
	return agent.Model{Base: s.a.Cfg.LLMBase, Name: s.a.Cfg.LLMModel, Key: s.a.Cfg.LLMKey, AllowPrivate: true, Temperature: &t, MaxTokens: 700}
}

// people returns the names of everyone in a workspace.
func people(db reader, ws int64) (map[int64]string, []Row) {
	rs, _ := db.All("SELECT u.id,u.name,m.role FROM members m JOIN users u ON u.id=m.user_id WHERE m.workspace_id=? ORDER BY u.name", ws)
	m := map[int64]string{}
	for _, r := range rs {
		m[r.I("id")] = r.S("name")
	}
	return m, rs
}

// Setup adds the product to the platform.
func Setup(bg context.Context, a *platform.App) error {
	s := &service{a: a, bg: bg, wake: make(chan struct{}, 1)}
	if _, err := a.DB.Exec(schema); err != nil {
		return err
	}
	check := func(c *ctx, r Row) error {
		h := s.house(a.DB, c.WSID())
		for _, k := range []string{"name", "other", "look", "text"} {
			if err := h.allowed(r.S(k)); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range []*platform.Resource{
		{Key: "places", Title: "Places", Singular: "place", Icon: "home", Order: "name", Check: check,
			Desc: "Where scenes happen. Everyone on the scene can see what is written here.",
			Fields: []platform.Field{
				{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
				{Name: "look", Label: "What everyone there sees and hears", Type: "textarea", List: true},
			}},
		{Key: "clues", Title: "Clues", Singular: "clue", Icon: "search", Order: "name", Check: check,
			Desc: "Things that not everybody knows. When a character mentions a clue it was never told about, the line is marked.",
			Fields: []platform.Field{
				{Name: "name", Label: "Clue", Type: "text", Required: true, List: true, Help: "The word or name that gives it away, such as: blue ledger"},
				{Name: "other", Label: "Other words for it", Type: "text", List: true, Help: "Separate them with commas."},
				{Name: "text", Label: "Why it matters", Type: "textarea", Help: "For the people who write. It is never sent to a language model."},
			}},
		{Key: "questions", Title: "Test questions", Singular: "question", Icon: "help", Order: "id", Check: check,
			Desc: "Fixed questions for the test bench. Every version of a sheet gets the same ones.",
			Fields: []platform.Field{
				{Name: "text", Label: "Question", Type: "text", Required: true, List: true},
				{Name: "must", Label: "The answer should contain one of", Type: "text", List: true, Help: "Separate words with commas. Leave it empty if there is nothing to check."},
				{Name: "never", Label: "The answer must not contain", Type: "text", List: true},
			}},
	} {
		if err := a.AddResource(r); err != nil {
			return err
		}
	}
	s.storyRoutes()
	s.sceneRoutes()
	s.lineRoutes()
	s.castRoutes()
	s.mindRoutes()
	s.askRoutes()
	s.benchRoutes()
	s.outRoutes()
	s.apiRoutes()
	a.Dashboard = s.desk
	a.Starter = s.starter
	s.start(bg)
	return nil
}

func isUser(err error) bool { return errors.As(err, new(platform.UserError)) }

func gone(n int64, err error) error {
	if err == nil && n == 0 {
		err = platform.ErrNotFound
	}
	return err
}

// list splits lines and commas into trimmed, non-empty entries.
func list(s string) []string {
	return keep(strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' || r == ';' }))
}

func rows(s string) []string { return keep(strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")) }

func keep(in []string) []string {
	out := []string{}
	for _, x := range in {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}
