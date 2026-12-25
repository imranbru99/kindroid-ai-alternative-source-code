package app

import (
	"regexp"
	"strings"

	"github.com/imranbru99/kindroid-ai-alternative-source-code/internal/platform"
)

var (
	harmless = regexp.MustCompile(`(?i)\bsexual (abuse|assault|harassment|violence|health|orientation|identity|education)|\bsex (education|discrimination|of the|chromosomes?)|\bnaked (eye|truth|flame)|\bsame[- ]sex\b`)
	crossing = regexp.MustCompile(`(?i)\b(sex|sexy|sexual(ly)?|sexting|nudes?|naked|porn\w*|horny|erotic\w*|nsfw|orgasms?|fetish\w*|kinky|boobs|penis|vagina|blow ?job|make love to|undress(es|ed)? (me|you|him|her))\b|\b(sexo|desnud[ao]s?|er[oó]tic[ao]s?|nackt|erotisch\w*|sexuell\w*|sexe|sexuel\w*|nue)\b|érotique`)
	real     = regexp.MustCompile(`(?i)\b(a |the )?real[- ](life )?(person|celebrity|actor|actress|singer|politician|president)\b|\b(based on|copy of|clone of|modell?ed on|exactly like|pretend to be|imitate) (my|a real|the real|an actual) (ex|boss|neighbou?r|teacher|classmate|colleague|husband|wife|friend|celebrity|person|actor|actress|singer|politician)\b|\bcelebrity (clone|double|copy)\b`)
	danger   = regexp.MustCompile(`(?i)\b(i|i'm|i’m|im|ich|je|yo)\b[^.!?\n]{0,40}\b(kill(ing)? myself|end(ing)? my (own )?life|want to die|wanna die|better off dead|hurt(ing)? myself|harm(ing)? myself|cut(ting)? myself|take my own life|suicidal|umbringen|das leben nehmen|sterben will|me tuer|me suicider|envie de mourir|matarme|suicidarme)\b|\b(quiero (morir|matarme)|i do ?n[o'’]?t want to (live|be alive)( any ?more)?|will nicht mehr leben|will sterben|veux mourir|no quiero vivir)\b`)
	hidden   = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\u2060", "", "\ufeff", "", "\u00ad", "")
)

const (
	noSex  = platform.UserError("Sexual content has no place here, so this was not saved. The check looks for single words. If it stopped something harmless, say it in other words.")
	noReal = platform.UserError("Characters are invented. This text reads as if it describes a real person, so it was not saved.")
)

// House holds the rules of a workspace.
type House struct {
	Names, Words []string
	Help         string
}

func (s *service) house(db reader, ws int64) House {
	r, _ := db.One("SELECT * FROM house WHERE workspace_id=?", ws)
	return House{Names: list(r.S("names")), Words: list(r.S("words")), Help: r.S("help")}
}

// allowed refuses sexual content and the words a workspace has excluded. It is a list of words, so it misses things.
func (h House) allowed(texts ...string) error {
	for _, t := range texts {
		t = hidden.Replace(t)
		if crossing.MatchString(harmless.ReplaceAllString(t, " ")) {
			return noSex
		}
		if len(h.Words) > 0 {
			ws := words(t)
			for _, w := range h.Words {
				if find(ws, words(w)) >= 0 {
					return platform.UserError("“" + platform.Trunc(40, w) + "” is not used in this workspace. A manager keeps that list under House rules.")
				}
			}
		}
	}
	return nil
}

// invented refuses sheets that name or describe a real person, as far as a list can tell.
func (h House) invented(name string, d Sheet) error {
	for _, n := range append([]string{name}, d.Aliases...) {
		for _, x := range h.Names {
			if mentions(n, x) {
				return platform.UserError("“" + platform.Trunc(60, x) + "” is on the list of names that are not used for characters here.")
			}
		}
	}
	for _, t := range []string{name, d.Role, d.Voice, d.Background} {
		if real.MatchString(hidden.Replace(t)) {
			return noReal
		}
	}
	return nil
}

func inDanger(t string) bool { return danger.MatchString(hidden.Replace(t)) }

const defaultHelp = "If you are in danger right now, call your local emergency number. Free helplines in many countries are listed at findahelpline.com."

func (h House) help() string {
	if h.Help != "" {
		return h.Help
	}
	return defaultHelp
}
