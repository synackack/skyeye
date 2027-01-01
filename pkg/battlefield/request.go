// Package battlefield understands voice requests to an airborne battlefield controller, and hands them to a script in the
// running mission, which decides on them and answers.
package battlefield

import (
	"slices"
	"strings"

	"github.com/dharmab/numwords"
	"github.com/dharmab/skyeye/internal/normalize"
	"github.com/dharmab/skyeye/pkg/callsigns"
	fuzz "github.com/hbollon/go-edlib"
)

// Kind is what a pilot asks the controller for. The mission script uses the same words.
type Kind string

const (
	// Tasking asks for a new task.
	Tasking Kind = "tasking"
	// SayTasking asks for the current task again.
	SayTasking Kind = "say_tasking"
	// CancelTasking gives the current task back.
	CancelTasking Kind = "cancel_tasking"
	// Targets asks for the nearest target.
	Targets Kind = "targets"
	// Jamming asks for a jammer aircraft.
	Jamming Kind = "jamming"
	// Smoke asks for smoke on the nearest enemy vehicles.
	Smoke Kind = "smoke"
	// RadioCheck asks whether the controller hears the pilot.
	RadioCheck Kind = "radio_check"
	// SayLast asks for the last answer again.
	SayLast Kind = "say_last"
	// SayAgain means that the pilot called the controller, but the request was not understood.
	SayAgain Kind = "say_again"
)

// Request is a call to the controller.
type Request struct {
	// Callsign is the callsign the pilot used, or empty if none was heard.
	Callsign string
	// Kind is what the pilot asks for.
	Kind Kind
	// Task narrows a [Tasking] request down to one kind of task. It is empty if the controller should choose. In a [FAC]
	// request it is the call to the forward air controller.
	Task string
	// Args is everything after the callsign in lower case, for example to find the name of a sector.
	Args string
}

// CorrectCallsign replaces a misheard callsign with the one in the name of the player who made the call.
func (r *Request) CorrectCallsign(player string) {
	own, ok := callsigns.ParsePilotCallsign(player)
	if ok && r.Callsign != "" && callsigns.IsAlike(r.Callsign, own) {
		r.Callsign = own
	}
}

const (
	similarityThreshold = 0.7
	// looseWakeThreshold is enough for the controller's callsign at the very start of a call that is clear otherwise.
	looseWakeThreshold = 0.5
	// minFuzzyLength is the length from which a word may differ a little from the expected one. Shorter words must match.
	minFuzzyLength = 5
	// maxWakeIndex is the last position at which the controller's callsign may start.
	maxWakeIndex = 1
)

// similarity returns how alike two words are, from 0.0 to 1.0. Short words are either equal or have nothing in common.
func similarity(a, b string) float32 {
	if a == b {
		return 1
	}
	if len(a) < minFuzzyLength || len(b) < minFuzzyLength {
		return 0
	}
	v, err := fuzz.StringsSimilarity(a, b, fuzz.Levenshtein)
	if err != nil {
		return 0
	}
	return v
}

func isSimilar(a, b string) bool {
	return similarity(a, b) >= similarityThreshold
}

// taskWords are the kinds of tasks, in the order in which they are searched, and words that name them.
var taskWords = []struct {
	task    string
	phrases []string
}{
	{"sead", []string{"sead", "seed", "see tasking", "seat tasking", "air defense", "air defenses", "air defence", "air defences", "sam", "sams", "wild weasel", "missile site"}},
	{"front", []string{"front", "close air support", "cas", "troops"}},
	{"column", []string{"column", "columns", "convoy", "convoys", "interdiction", "armor"}},
	{"air", []string{"air patrol", "patrol", "cap", "intercept", "air to air", "escort"}},
	{"haul", []string{"supply", "supplies", "cargo", "rescue", "csar", "transport"}},
	{"strike", []string{"strike", "deep strike"}},
}

// acknowledgements are words that need no answer when there is no request beside them.
var acknowledgements = []string{"roger", "wilco", "copy", "copied", "thanks", "thank", "affirm", "affirmative", "negative", "standby", "out"}

// triggers are words which end the callsign.
var triggers = []string{
	"request", "requesting", "requests", "say", "cancel", "drop", "need", "needs", "want", "wants", "looking", "ready",
	"radio", "comm", "comms", "how", "repeat", "roger", "wilco", "copy", "thanks", "thank", "check", "checking", "with",
	"tasking", "nearest", "closest", "jamming", "music", "smoke", "what", "whats", "where", "wheres", "target", "targets",
}

type words []string

// has returns true if the phrase is in the text, allowing for small errors in long words.
func (w words) has(phrases ...string) bool {
	return slices.ContainsFunc(phrases, func(phrase string) bool {
		parts := strings.Fields(phrase)
		for i := 0; i+len(parts) <= len(w); i++ {
			if slices.EqualFunc(w[i:i+len(parts)], parts, isSimilar) {
				return true
			}
		}
		return false
	})
}

// Parser finds requests to a controller in recognized speech.
type Parser struct {
	callsign string
}

// NewParser creates a parser for calls to a controller with the given callsign.
func NewParser(callsign string) *Parser {
	return &Parser{callsign: strings.ReplaceAll(strings.ToLower(callsign), " ", "")}
}

// afterCallsign returns the words after the controller's callsign, and whether the callsign was only just recognized. The callsign must be near the start, because "Hitman 1 1,
// Cricket" is the controller talking, not a pilot.
func (p *Parser) afterCallsign(fields words) (rest words, isLoose, ok bool) {
	for i := range min(len(fields), maxWakeIndex+1) {
		if i > 0 && normalize.HasDigits(fields[i-1]) {
			return nil, false, false
		}
		one := similarity(fields[i], p.callsign)
		// Speech recognition can split the callsign, e.g. "crick it".
		if i+1 < len(fields) {
			two := similarity(fields[i]+fields[i+1], p.callsign)
			if two > one && two >= similarityThreshold {
				return fields[i+2:], false, true
			}
		}
		if one >= similarityThreshold {
			return fields[i+1:], false, true
		}
	}
	if len(fields) > 0 && similarity(fields[0], p.callsign) >= looseWakeThreshold {
		return fields[1:], true, true
	}
	return nil, false, false
}

// Parse returns the request in the text, or nil if the text is not a call to the controller or needs no answer.
func (p *Parser) Parse(text string) *Request {
	text = normalize.Normalize(text)
	// Whisper can repeat its prompt when it hears only noise. That must not become a request.
	if strings.Contains(text, promptMarker) {
		return nil
	}
	fields := words(strings.Fields(text))
	rest, isLoose, ok := p.afterCallsign(fields)
	if !ok {
		return nil
	}
	end := slices.IndexFunc(rest, func(word string) bool { return slices.Contains(triggers, word) })
	if end < 0 {
		end = len(rest)
	}
	request := &Request{Args: strings.Join(rest[end:], " ")}
	if end > 0 {
		request.Callsign, _ = callsigns.ParsePilotCallsign(numwords.ParseString(strings.Join(rest[:end], " ")))
	}
	request.Kind, request.Task = classify(rest[end:])
	if request.Kind == SayAgain && rest[end:].has(acknowledgements...) {
		return nil
	}
	if isLoose && (request.Kind == SayAgain || !normalize.HasDigits(request.Callsign)) {
		return nil
	}
	return request
}

func classify(w words) (Kind, string) {
	isTasking := w.has("tasking", "task", "tasks", "tasked", "mission")
	switch {
	case isTasking && w.has("cancel", "drop", "abort", "scrub"):
		return CancelTasking, ""
	case isTasking && w.has("say", "repeat", "what", "whats") && !w.has("request"):
		return SayTasking, ""
	case w.has("jamming", "jammer", "jam", "music", "electronic"):
		return Jamming, ""
	case w.has("smoke", "mark target", "mark targets", "mark the target"):
		return Smoke, ""
	case w.has("target", "targets"), w.has("say nearest", "say closest") && !w.has("tanker", "airfield", "field", "base"):
		return Targets, ""
	}
	if isTasking || w.has("request", "requesting") {
		for _, q := range taskWords {
			if w.has(q.phrases...) {
				return Tasking, q.task
			}
		}
	}
	switch {
	case isTasking:
		return Tasking, ""
	case w.has("radio check", "comm check", "comms check", "com check", "mic check", "how copy", "how do you read", "how do you hear"):
		return RadioCheck, ""
	case w.has("say again", "repeat"):
		return SayLast, ""
	}
	return SayAgain, ""
}
