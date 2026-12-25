// Package app contains the product modules.
package app

import "github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Dramatis", Tagline: "A cast that knows only what it heard",
	Description: "Dramatis is a self-hosted studio for invented characters and the scenes they share. Several characters and several people write one scene together. Each character knows only what it was told or was there to hear, and one page shows exactly what that is.",
	Repo:        "https://github.com/imranbru99/kindroid-ai-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "users", Title: "A cast with sheets", Text: "Voice, background, facts, what a character never does or says, and sample lines. Every change is a numbered version that you can compare and bring back."},
		{Icon: "chat", Title: "Scenes for many", Text: "Up to 12 characters and any number of colleagues in one scene. A person can play a character, and two people can write at the same moment without losing a line."},
		{Icon: "brain", Title: "Knowledge you can check", Text: "A character hears a line only while it is there, and an aside only when it is meant. See every line it remembers, correct it or let it be forgotten."},
		{Icon: "play", Title: "A clear next speaker", Text: "Whoever is named, turn order or the choice of the director. The page always says who is next and why."},
		{Icon: "layers", Title: "Branches on coloured paper", Text: "Try another way from any line, as film crews do with changed pages. Compare two branches side by side and choose the one that later scenes build on."},
		{Icon: "check", Title: "Checks without a model", Text: "Marks a character who mentions a clue it never heard, words it never says, facts that do not match its sheet, and misspelled names."},
		{Icon: "chart", Title: "A test bench for sheets", Text: "Ask two versions of a character the same questions and read the answers next to each other."},
		{Icon: "search", Title: "Nothing hidden in the request", Text: "Whoever made the scene can read the exact text that was sent to the language model, and what would be sent next."},
		{Icon: "file", Title: "Out as a script", Text: "Plain text, Markdown or HTML, characters as JSON, and a public reading page with an end date."},
	},
	FAQ: []platform.QA{
		{Q: "Do I need a language model?", A: "No. Cast, scenes, branches, knowledge, checks, timeline and exports work without one, and people write every line. With a model connected, characters can also answer by themselves. Any OpenAI-compatible service or a local one works."},
		{Q: "Is this a companion app?", A: "No. Dramatis is a tool for writers, game makers, teachers and trainers. There are no streaks, no messages that ask you to come back, and no character that belongs to you alone and waits for you."},
		{Q: "Can I make a character of a real person?", A: "No. Characters are invented, and you confirm that for each one. Names on a list kept by your managers and some typical phrases are refused. A list cannot know every person, so reading pages also have a button to report them."},
		{Q: "What about sexual content?", A: "It is not allowed. A word check runs on what people write, on each request before it leaves the server and on each answer. Such a check is not complete: it misses things and sometimes stops something harmless."},
		{Q: "What happens when somebody writes about hurting themselves?", A: "The line is not stored. The page shows a note with a pointer to local help, outside the scene and never spoken by a character. Nobody else is told. If the line belongs to the story, the writer can say so and add it."},
		{Q: "Who can read a private scene?", A: "Its maker and the people invited to it. Owners, managers and platform administrators do not see it in the app, and what characters learn there does not reach scenes that others can open. Whoever runs the server can read its database."},
		{Q: "Is it connected to Kindroid?", A: "No. Dramatis is independent software. It is not made or endorsed by the makers of Kindroid."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Table read", Blurb: "For trying it out alone or as a pair.", Limits: map[string]int64{"scenes": 10, "asks": 100, "seats": 2}, Perks: []string{"10 new scenes a month", "100 lines by a model a month", "2 seats", "All checks and exports"}},
		{Key: "company", Name: "Company", Blurb: "For a writing room or a class.", Price: 1600, Limits: map[string]int64{"scenes": 200, "asks": 4000, "seats": 15}, Perks: []string{"200 new scenes a month", "4,000 lines by a model a month", "15 seats", "All checks and exports"}},
		{Key: "house", Name: "Full house", Blurb: "For studios and training teams.", Price: 6900, Limits: map[string]int64{"scenes": -1, "asks": -1, "seats": -1}, Perks: []string{"Unlimited scenes", "Unlimited lines by a model", "Unlimited seats", "All checks and exports"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/stories", Label: "Stories", Icon: "book", Min: "viewer"}, {Href: "/app/cast", Label: "Cast", Icon: "users", Min: "viewer"}, {Href: "/app/places", Label: "Places", Icon: "home", Min: "viewer"}, {Href: "/app/clues", Label: "Clues", Icon: "search", Min: "viewer"}, {Href: "/app/questions", Label: "Test questions", Icon: "help", Min: "viewer"}, {Href: "/app/house", Label: "House rules", Icon: "shield", Min: "manager"},
	},
	Metrics:   map[string]string{"scenes": "new scenes", "asks": "lines by a model"},
	About:     []string{"In a printed play, the list of the characters stands on the first page: dramatis personae. This app begins there too.", "Most tools for invented characters give the model everything and hope that nobody notices. We wanted a cast you can reason about: who was in the room, who heard it, and who cannot know it yet."},
	DocsIntro: "Read scenes, add lines, and ask what a character knows from your own programs, for example from a game or a course.",
}
