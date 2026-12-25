<p align="center"><img src="web/static/icon.svg" width="72" alt="Dramatis logo"></p>
<h1 align="center">Dramatis: Kindroid alternative in Go</h1>
<p align="center">A self-hosted studio for invented characters who share scenes, and who know only what they heard.<br>Full source code: public site, user panel, team roles, billing, support desk and admin.</p>

![A scene as a script, with listeners and marked places in the margin and the next speaker below](docs/screenshots/scene.jpg)

## What it does

Kindroid is known for AI characters that you create and talk to. Dramatis takes the part that writers, game makers, teachers and trainers need: a cast, scenes with several characters and several people, and a clear answer to the question “can this character know that?”

It is a tool for making scenes and not a companion. There are no streaks, no messages that ask you to come back, and no character that waits for you.

- **Cast**: a sheet for each character with voice, background, facts, what it knows, what it never does or says, and sample lines. Every change is a numbered version
- **Scenes**: up to 12 characters, with entrances, exits, asides, narration and notes for the team. People can write every line, or play one character each
- **Knowledge**: a character hears a line only while it is there, and an aside only when it is meant. One page shows everything it knows and from which scene. Correct a memory, let it be forgotten, or delete the line and it is gone from every head
- **Who speaks next**: whoever is named, turn order or the choice of the director. The page always gives the reason, and nothing is left to chance
- **Branches**: go another way from any line, on its own coloured paper, and compare two branches side by side. A new wording keeps the earlier one
- **Checks without a model**: a character mentions a clue it was never told, a word it never says, a number or colour that does not fit its sheet, a misspelled name
- **Test bench**: two versions of a sheet answer the same questions next to each other
- **Open requests**: whoever made the scene can read the exact text that went to the language model, and what would be sent next
- **Out**: text, Markdown, HTML, characters as JSON, a REST API, and a public reading page with an end date

| What a character knows | Two branches side by side |
| --- | --- |
| ![Everything Tomas heard, line by line, with the number of lines he missed](docs/screenshots/knows.jpg) | ![Two branches of a scene on white and pink paper](docs/screenshots/compare.jpg) |

| The story: who was there for how much | Test bench for two versions |
| --- | --- |
| ![Characters and scenes in a grid with bars](docs/screenshots/story.jpg) | ![The same questions answered by version 1 and version 2](docs/screenshots/bench.jpg) |

| The exact request | Public reading page |
| --- | --- |
| ![Rules and material of the next request](docs/screenshots/sent.jpg) | ![A finished scene as a page for readers](docs/screenshots/read.jpg) |

| Cast | Versions of a sheet |
| --- | --- |
| ![Six characters with their signs and a sample line](docs/screenshots/cast.jpg) | ![Old and new voice of a character](docs/screenshots/versions.jpg) |

| Home page | On a phone |
| --- | --- |
| ![Home page](docs/screenshots/home.jpg) | <img src="docs/screenshots/mobile.jpg" width="280" alt="The script on a phone"> |

| Billing | Team | Administration |
| --- | --- | --- |
| ![Plans, usage and invoices](docs/screenshots/billing.jpg) | ![Members and roles](docs/screenshots/team.jpg) | ![Platform overview](docs/screenshots/admin.jpg) |

## Rules for characters

These rules are enforced by the server, for the pages and for the API:

- Characters are invented. You confirm that for each one, names on a list kept by your managers are refused, and public pages have a button to report a real person
- Human characters are adults, and lines written by a model are always labelled
- Sexual content is refused in what people write, in every request before it leaves the server, and in every answer
- When a line reads as if somebody may be hurting themselves, the app shows a note with local help. The note is never spoken by a character, the line is not stored, and nobody else is told

The checks look for words and phrases. **They are not complete**: they miss things, and sometimes stop something harmless. People still have to look.

## Private scenes

A private scene opens only for its maker and the people invited to it. Owners, managers and platform administrators do not see it in the app. What characters hear there does not reach scenes that other people can open. Whoever runs the server can still read its database.

## Example: ask what a character may know

```bash
curl http://127.0.0.1:8080/api/v1/scenes/2/knows/2 \
  -H "Authorization: Bearer $API_KEY"
```

Create the key under **API keys**. In the demo, this is Tomas in the second scene. More examples are on the `/docs` page.

## Business features in every workspace

| Area | What is included |
| --- | --- |
| Public site | Home, features, pricing, about, FAQ, blog, contact, status, API docs, terms, privacy, sitemap |
| Accounts | Sign-up, sign-in, password reset, device list, rate limits |
| Teams | Several workspaces per user, email invitations, seat limits |
| Billing | Plans with enforced limits, invoices, manual payment approval, Stripe Checkout with signed webhooks |
| Support | Ticket threads between customers and staff |
| API | REST API, scoped keys (read-only or read and write), 120 requests a minute per key |
| Data | Search, filters and CSV export in every module |
| Administration | Users, workspaces, invoices, support desk, messages, blog, email log, audit log, settings |
| Live updates | Notifications over server-sent events |

## Roles

| Role | Access |
| --- | --- |
| Owner | Everything in the workspace, including plan and payments |
| Manager | Team, API keys, model connection, activity log, all modules |
| Editor | Create and change records, start work |
| Viewer | Read and export |
| Support (platform) | Users and workspaces (read), tickets, contact messages |
| Administrator (platform) | The whole installation |

## Quick start

You need Go 1.27 or newer, or Docker.

```bash
git clone https://github.com/imranbru99/kindroid-ai-alternative-source-code.git
cd kindroid-ai-alternative-source-code
go run . -demo
```

Open http://127.0.0.1:8080 and sign in with `owner@demo.test` and `demo-pass-2026`. The same password works for `admin@`, `support@`, `manager@`, `editor@` and `viewer@demo.test`. The `-demo` flag is for local testing only.

### Production

```bash
cp .env.example .env
# set BASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD in .env
docker compose up -d --build
```

Put a reverse proxy with HTTPS in front of port 8080 and set `TRUST_PROXY=true` in `.env`, so that limits count each visitor and not the proxy. The proxy has to add the visitor's address to `X-Forwarded-For`, and port 8080 should be reachable only through it. Back up the `data` volume: it holds the database and the encryption key.

## Connecting a language model

**You do not need one to begin.** People write the lines, and everything except answers by the characters themselves works: cast, scenes, knowledge, checks, branches, exports.

With an OpenAI-compatible service or a local server such as Ollama or llama.cpp, a character can answer by itself. A request goes out only when somebody asks for it. It contains the sheet, the scene and the lines this character heard, and never the team notes. If the server stops while a request is out, the request is not sent again until a person decides that. The release was tested with a stand-in for a model and not with a real one, so try your model on the test bench first.

Set it for the whole server with `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`, or per workspace under **Settings**. Keys are stored encrypted with AES-GCM.

To let workspaces use a model on a private address, set `ALLOW_PRIVATE_NETWORK=true`. It is off by default so that users cannot reach your internal network.

## Technology

- Go with the standard library HTTP server, router and templates
- SQLite in WAL mode through a pure Go driver, so there is no CGO and no separate database
- Server-rendered pages with a small amount of plain JavaScript, no front-end build step
- One binary with every template and asset embedded
- PBKDF2 password hashing, cross-origin request protection, content security policy, private-address blocking for outgoing requests

```
main.go              start-up and shutdown
internal/platform    accounts, roles, billing, support, administration, module engine
internal/agent       model client and network safety
internal/app         product modules
web                  templates, styles, scripts
```

Run the checks with `go vet ./... && go test ./...`.

## Known limits

- The checks compare words. They do not understand hints, irony or other languages well. Numbers in words and colours are read in English.
- Deleting a line removes it from the knowledge of every character. Later lines that repeat its content stay, because somebody else wrote them.
- A private scene of a person who has left the team cannot be opened by the others.
- Long scenes are shortened for the model: it gets the newest lines that fit, and the page says how many are left out.
- One server process per database. SQLite suits small and medium teams, not multi-server clusters.
- Paid plans last one month and are renewed by a new payment. There is no automatic card renewal.
- The Docker files are provided as a starting point and were not run in the release checks.
- Stripe and email need your own accounts and keys. Test them with your credentials before launch.
- The terms and privacy pages are templates and need legal review.

## License

[MIT](LICENSE)

## Independence

Dramatis is independent software. It is not affiliated with, endorsed by or derived from Kindroid. The name Kindroid is used only to describe what kind of product this is an alternative to and belongs to its owner.

## Contact

Built and maintained by **Imran Ahmed**. For custom development, installation, integrations or a tailored version of this project:

- Contact: https://imrandev.bd/contact
- Website: https://imrandev.bd
- GitHub: https://github.com/imranbru99
