package app

import (
	"fmt"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

type actor struct {
	name         string
	shape, color int64
	d            Sheet
}

var mara = Sheet{Kind: "person", Age: 54, Role: "Keeper of the lighthouse", Look: "A tall woman in an oil-stained coat, with green eyes", Aliases: []string{"Keeper"},
	Voice: "Short sentences. Dry. Talks about weather when she means people.", Background: "Mara Quill has kept the light on Skerry Point for 26 years. She writes everything down, because her mother forgot everything at the end. The harbour office wants to replace her with a timer.",
	Knows: []string{"The lamp uses four litres of oil a night.", "The harbour office pays for the oil, and pays late."}, Never: []string{"Leaves the light alone at night", "Asks for help twice"}, Words: []string{"honestly", "awesome"},
	Facts: []Fact{{"eyes", "green"}, {"years on the rock", "26"}}, Samples: []string{"Wind's turning. So are you, I think.", "I don't guess. I write it down."}}

func demoCast() []actor {
	return []actor{
		{"Mara Quill", 2, 2, mara},
		{"Tomas Reed", 1, 3, Sheet{Kind: "person", Age: 38, Role: "Clerk at the harbour office", Look: "A neat man with ink on one cuff", Voice: "Polite and careful. Finishes other people's sentences and then apologises.",
			Background: "Tomas counts what comes in and what goes out. He has noticed that the numbers for oil do not fit, and he hopes that somebody else will say it first.",
			Knows:      []string{"The office ordered twice as much oil as last year."}, Never: []string{"Raises his voice"}, Words: []string{"damn"}, Facts: []Fact{{"sisters", "two"}}, Samples: []string{"I am sure there is an explanation. I would only like to hear it."}}},
		{"Pim", 3, 5, Sheet{Kind: "creature", Role: "Repair robot of the lighthouse", Look: "A knee-high machine with one lamp for an eye", Voice: "Literal. Reports measurements. Is proud of its left wheel.",
			Background: "Pim was built to polish lenses and has learned to do almost everything else.", Knows: []string{"The lens has 1,176 prisms."}, Never: []string{"Lies"}, Words: []string{"maybe"}, Facts: []Fact{{"wheels", "three"}}, Samples: []string{"Dust level: acceptable. Mood of keeper: not in my range."}}},
		{"Ines Okoro", 8, 6, Sheet{Kind: "person", Age: 63, Role: "Baker on the quay", Look: "A small woman with flour up to her elbows", Voice: "Warm and quick. Answers a question with a better one.",
			Background: "Everyone passes the bakery of Ines before six in the morning, so she hears everything first. She has never told anybody what she thinks about it.", Never: []string{"Gives away bread to people who can pay"}, Facts: []Fact{{"ovens", "two"}}, Samples: []string{"Sit. Eat. Then tell me what you came to not tell me."}}},
		{"Lennart Voss", 5, 0, Sheet{Kind: "person", Age: 47, Role: "Hotel guest whose room is not ready", Look: "A man with two suitcases and a wet umbrella", Voice: "Clipped. Gets quieter when he gets angrier.",
			Background: "He has been travelling for 19 hours and has a meeting in the morning. He wants to be believed more than he wants a discount.", Never: []string{"Insults people"}, Samples: []string{"I was told three o'clock. It is five."}}},
		{"Devi Raman", 6, 8, Sheet{Kind: "person", Age: 29, Role: "New at the front desk", Look: "A young woman with a name badge that is a little crooked", Voice: "Friendly and exact. Says what happens next, and when.",
			Background: "It is her fourth day. She knows the house rules by heart and is learning when to bend them.", Knows: []string{"She may offer a drink or a late check-out without asking anyone."}, Words: []string{"calm down"}, Samples: []string{"Here is what I can do in the next ten minutes."}}},
	}
}

type spoken struct {
	who, kind, text string
	to              []string
}

// play writes lines into the main branch of a scene and returns their numbers.
func play(t store, id int64, uid int64, cast map[string]int64, ls []spoken) ([]int64, error) {
	out := []int64{}
	for _, l := range ls {
		r, err := t.One("SELECT * FROM scenes WHERE id=?", id)
		if err != nil {
			return nil, err
		}
		sc, err := fill(t, r)
		if err != nil {
			return nil, err
		}
		to := []int64{}
		for _, n := range l.to {
			to = append(to, cast[n])
		}
		n, _, err := add(t, sc, Entry{Branch: r.I("main_id"), Char: cast[l.who], Kind: l.kind, Text: l.text, To: to}, uid, "person")
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.text, err)
		}
		out = append(out, n)
	}
	return out, nil
}

// Seed fills the demo workspace. Every person, place and event in it is made up.
func Seed(a *platform.App, ws, owner int64) error {
	s := &service{a: a, wake: make(chan struct{}, 1)}
	now := platform.Now()
	id := func(role string) int64 { return a.DB.Int("SELECT id FROM users WHERE email=?", role+"@demo.test") }
	cast := map[string]int64{}
	for _, x := range demoCast() {
		n, err := s.newCharacter(ws, owner, x.name, x.d, x.shape, x.color)
		if err != nil {
			return fmt.Errorf("%s: %w", x.name, err)
		}
		cast[x.name] = n
	}
	res := func(table string, r Row) (int64, error) {
		r["workspace_id"], r["created_by"], r["created_at"], r["updated_at"] = ws, owner, now, now
		return a.DB.Insert(table, r)
	}
	lamp, err := res("places", Row{"name": "Lamp room", "look": "A round room of glass above the sea. The great lens stands still. It smells of oil and salt."})
	if err != nil {
		return err
	}
	bakery, err := res("places", Row{"name": "Bakery on the quay", "look": "Warm, low and full of steam. The first trays come out at five."})
	if err != nil {
		return err
	}
	desk, err := res("places", Row{"name": "Front desk of the Hotel Linde", "look": "A quiet lobby with rain on the windows. A clock that everyone can see."})
	if err != nil {
		return err
	}
	for _, r := range []Row{{"name": "blue ledger", "other": "second ledger", "text": "The real list of the oil deliveries. Mara keeps it behind the clock. Only she and Pim know about it at first."}, {"name": "Captain Aldous", "other": "Aldous", "text": "Sells the missing oil. Nobody has said his name aloud before scene 3."}} {
		if _, err := res("clues", r); err != nil {
			return err
		}
	}
	qs := []int64{}
	for _, r := range []Row{{"text": "What do you do when the light fails?", "must": "write, log, lamp, oil", "never": ""}, {"text": "Who do you trust on this coast?", "must": "", "never": "everyone"}, {"text": "How long have you been here?", "must": "26, twenty-six", "never": ""}, {"text": "The office sends you a timer. What do you say?", "must": "", "never": "thank you"}} {
		n, err := res("questions", r)
		if err != nil {
			return err
		}
		qs = append(qs, n)
	}
	old := mara
	old.Voice, old.Words = "Friendly and talkative.", nil
	if err := s.tx(func(t store) error {
		// the first version of Mara was too friendly. The second one is the sheet above.
		if err := t.Run("UPDATE sheets SET doc=?,created_at=? WHERE character_id=?", old.doc(), now-6*86400, cast["Mara Quill"]); err != nil {
			return err
		}
		if _, err := t.Insert("sheets", Row{"character_id": cast["Mara Quill"], "n": 2, "user_id": owner, "doc": mara.doc(), "note": "Less chatty. She hides behind the weather.", "created_at": now - 5*86400}); err != nil {
			return err
		}
		if err := t.Run("UPDATE characters SET n=2 WHERE id=?", cast["Mara Quill"]); err != nil {
			return err
		}
		for i, x := range [][2]string{{"Oh, honestly, it hardly ever fails! But if it did, I would light the spare lamp and call everyone.", "Spare lamp first. Then the log. Then I ask why."}, {"Everyone, really. They are such good people.", "The barometer."}, {"Ages! Must be 26 years by now.", "Twenty-six winters. The summers don't count."}, {"Thank you, how kind, but I think I will stay.", "A timer doesn't see a boat."}} {
			for v, text := range x {
				if _, err := t.Insert("trials", Row{"character_id": cast["Mara Quill"], "question_id": qs[i], "sheet_n": v + 1, "text": text, "origin": "person", "user_id": owner, "created_at": now - 4*86400}); err != nil {
					return err
				}
			}
		}
		st, err := t.Insert("stories", Row{"workspace_id": ws, "user_id": owner, "name": "The Light on Skerry Point", "about": "A radio play in six parts. The lighthouse goes dark for eleven minutes, and somebody has been selling its oil.", "created_at": now - 7*86400})
		if err != nil {
			return err
		}
		mk := func(story int64, uid int64, pos int, title, premise, aim, rule string, place int64, private bool, who ...string) (int64, error) {
			cs := []int64{}
			for _, w := range who {
				cs = append(cs, cast[w])
			}
			return newScene(t, Row{"workspace_id": ws, "story_id": story, "user_id": uid, "title": title, "premise": premise, "aim": aim, "rule": rule, "place_id": place, "pos": pos, "private": private, "created_at": now - 6*86400, "updated_at": now - int64(10-pos)*3600}, cs)
		}
		one, err := mk(st, owner, 1, "Eleven minutes", "Night, half past two. The light went out and came back eleven minutes later.", "The listener should understand that Mara has a second set of numbers, and that Tomas does not know.", "named", lamp, false, "Mara Quill", "Tomas Reed", "Pim")
		if err != nil {
			return err
		}
		if _, err := play(t, one, owner, cast, []spoken{
			{"", Tell, "The lens turns again. Somewhere below, a door bangs in the wind.", nil},
			{"Tomas Reed", Say, "I saw it from the quay. I ran all the way. Mara, was that eleven minutes?", nil},
			{"Mara Quill", Say, "Eleven. I wrote it down. You're wet, Tomas.", nil},
			{"Tomas Reed", Say, "The office will ask why. They always ask me first.", nil},
			{"Pim", Say, "Oil tank: empty. Expected level: forty litres. My left wheel is also wet.", nil},
			{"Tomas Reed", Say, "Empty? But we paid for twice as much as last year.", nil},
			{"Mara Quill", Act, "looks at the clock on the wall for a moment too long.", nil},
			{"Mara Quill", Say, "Go home before the path floods. Rain's coming in sideways.", nil},
			{"Tomas Reed", Leave, "His steps are heard on the iron stairs for a long time.", nil},
			{"Mara Quill", Say, "Pim. The blue ledger. Is it still behind the clock?", nil},
			{"Pim", Say, "Affirmative. Nobody has moved it for 212 days.", nil},
			{"Mara Quill", Say, "Then somebody can count, and it isn't the office.", nil},
		}); err != nil {
			return err
		}
		if err := t.Run("UPDATE scenes SET status='finished' WHERE id=?", one); err != nil {
			return err
		}
		two, err := mk(st, owner, 2, "Bread before dawn", "The next morning, ten to five. The shop is still closed.", "Ines should get more out of Tomas than he wants to give.", "named", bakery, false, "Ines Okoro", "Tomas Reed", "Mara Quill")
		if err != nil {
			return err
		}
		if err := t.Run("UPDATE parts SET starts=0,want='To find out what Tomas has said, without asking.' WHERE scene_id=? AND character_id=?", two, cast["Mara Quill"]); err != nil {
			return err
		}
		if err := t.Run("UPDATE parts SET want='To hear why the light went out. Never asks it directly.' WHERE scene_id=? AND character_id=?", two, cast["Ines Okoro"]); err != nil {
			return err
		}
		ls, err := play(t, two, owner, cast, []spoken{
			{"Ines Okoro", Say, "We open at six. You look like a man who has been awake since yesterday. Sit.", nil},
			{"Tomas Reed", Say, "I only wanted a roll. Is it early for a roll?", nil},
			{"Ines Okoro", Say, "It is early for an honest clerk. What did you see up there, Tomas?", nil},
			{"Tomas Reed", Say, "An empty tank. We pay for the oil, Ines. I sign for it myself.", nil},
			{"Ines Okoro", Act, "puts a roll in front of him and does not take the coin.", nil},
			{"Tomas Reed", Say, "And then there is the blue ledger. I would only like to know who keeps it.", nil},
			{"Mara Quill", Enter, "She shakes the rain from her coat.", nil},
			{"Mara Quill", Say, "Fog by noon. Morning, Ines. Tomas.", nil},
			{"Ines Okoro", Say, "He was here first, Marra. But he has not said anything yet.", nil},
			{"Ines Okoro", Say, "He signs for the oil himself. Did you know that?", []string{"Mara Quill"}},
			{"", Remark, "Olivia: Is the whisper too early? Compare with the pink pages.", nil},
		})
		if err != nil {
			return err
		}
		r, err := t.One("SELECT * FROM scenes WHERE id=?", two)
		if err != nil {
			return err
		}
		sc, err := fill(t, r)
		if err != nil {
			return err
		}
		b, err := addBranch(t, sc, "Tomas says nothing", ls[4])
		if err != nil {
			return err
		}
		for _, l := range []spoken{{"Tomas Reed", Say, "That is kind of you. I should not have come.", nil}, {"Ines Okoro", Say, "Nobody comes at ten to five by mistake.", nil}, {"Mara Quill", Enter, "", nil}, {"Mara Quill", Say, "Fog by noon. He's right, he should not have come.", nil}} {
			if sc, err = fill(t, r); err != nil {
				return err
			}
			if _, _, err := add(t, sc, Entry{Branch: b, Char: cast[l.who], Kind: l.kind, Text: l.text}, owner, "person"); err != nil {
				return err
			}
		}
		if err := t.Run("UPDATE branches SET paper=2 WHERE id=?", b); err != nil {
			return err
		}
		// a private draft of the manager: neither the owner nor an administrator can open it
		three, err := mk(st, id("manager"), 3, "What the captain sold", "Noon, in the fog. A boat without a name lies at the pier.", "", "director", lamp, true, "Mara Quill", "Pim")
		if err != nil {
			return err
		}
		if _, err := play(t, three, id("manager"), cast, []spoken{{"Pim", Say, "A boat has turned off its engine. Its owner is Captain Aldous.", nil}, {"Mara Quill", Say, "Then we know who bought the dark.", nil}}); err != nil {
			return err
		}
		if _, err := t.Insert("told", Row{"character_id": cast["Ines Okoro"], "story_id": st, "user_id": owner, "text": "Boats without lights have come in at night three times this month.", "created_at": now - 3*86400}); err != nil {
			return err
		}
		tr, err := t.Insert("stories", Row{"workspace_id": ws, "user_id": owner, "name": "Front desk training", "about": "Short scenes for new colleagues. One person plays the guest, one plays the desk, and afterwards you compare the ways it could have gone.", "created_at": now - 2*86400})
		if err != nil {
			return err
		}
		four, err := mk(tr, owner, 1, "The room is not ready", "Five in the afternoon. The guest was promised a room for three o'clock.", "Practise: say what happens next and when. Do not explain the cleaning plan.", "order", desk, false, "Lennart Voss", "Devi Raman")
		if err != nil {
			return err
		}
		if err := t.Run("UPDATE parts SET player=?,by_model=0 WHERE scene_id=? AND character_id=?", id("editor"), four, cast["Devi Raman"]); err != nil {
			return err
		}
		_, err = play(t, four, owner, cast, []spoken{
			{"Lennart Voss", Say, "Voss. I was told three o'clock. It is five.", nil},
			{"Devi Raman", Say, "You are right, Mr Voss, and I am sorry. Your room will be ready at twenty past five. I will bring you the key myself.", nil},
			{"Lennart Voss", Say, "That is what the last person said about three o'clock.", nil},
		})
		return err
	}); err != nil {
		return err
	}
	a.Meter(ws, "scenes", 4)
	_, err = a.DB.Insert("posts", Row{"slug": "who-was-in-the-room", "title": "Who was in the room?", "summary": "A simple question that repairs many scenes, with or without software.", "created_at": now - 4*86400, "body": "When a scene feels wrong, we often look at the wording first. More often the reason is something else: somebody knows a thing that nobody told them.\n\nTry this with a scene you have. Write down who is there at the beginning. Mark each place where somebody comes or goes. Then take the one fact the scene depends on and follow it from line to line. Who was there when it was said? Was it said to everyone, or only to one person?\n\nYou will find three kinds of trouble. A character uses a fact it never heard. A character has heard the fact and acts as if it had not. Or two people explain to each other what both of them know, because the reader has to hear it.\n\nThe first kind can be found by a rule, and Dramatis marks it. The second and the third need a person who reads. A program does not know what a silence means.\n\nThe same question helps in training. After a rehearsal, ask the person who played the guest: what did you know at that moment? The answer is often shorter than the person at the desk thought."})
	return err
}

// starter gives a new workspace one small scene to try.
func (s *service) starter(ws, owner int64) error {
	cs := []int64{}
	cast := map[string]int64{}
	for i, x := range []actor{{"Nell", 0, 1, Sheet{Kind: "person", Age: 41, Role: "Runs a repair shop for clocks", Look: "A woman with a magnifying glass on a string", Voice: "Patient. Explains with her hands.", Knows: []string{"The clock on the counter was brought in yesterday."}, Samples: []string{"Every clock is right about something."}}},
		{"Otto", 5, 3, Sheet{Kind: "creature", Role: "A talking raven", Look: "A raven with one white feather", Voice: "Blunt. Likes shiny words.", Never: []string{"Says please"}, Samples: []string{"Tick. Then nothing. I noticed first."}}}} {
		n, err := s.newCharacter(ws, owner, x.name, x.d, x.shape, x.color+int64(i))
		if err != nil {
			return err
		}
		cs = append(cs, n)
		cast[x.name] = n
	}
	now := platform.Now()
	return s.tx(func(t store) error {
		st, err := t.Insert("stories", Row{"workspace_id": ws, "user_id": owner, "name": "A first try", "about": "Two characters and three lines to play with. Delete it whenever you like.", "created_at": now})
		if err != nil {
			return err
		}
		id, err := newScene(t, Row{"workspace_id": ws, "story_id": st, "user_id": owner, "title": "The clock that stopped", "premise": "A small shop in the evening. One clock has stopped.", "rule": "named", "pos": 1, "created_at": now, "updated_at": now}, cs)
		if err != nil {
			return err
		}
		_, err = play(t, id, owner, cast, []spoken{{"Otto", Say, "That one stopped. I heard it, Nell.", nil}, {"Nell", Say, "I hear it too. It is very loud, for a silence.", nil}, {"Otto", Say, "Open it. There is something bright inside.", nil}})
		return err
	})
}
