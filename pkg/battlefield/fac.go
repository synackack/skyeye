package battlefield

import (
	"regexp"
	"slices"
	"strings"

	"github.com/dharmab/numwords"
	"github.com/dharmab/skyeye/internal/normalize"
	"github.com/dharmab/skyeye/pkg/callsigns"
)

// FAC is the [Request.Kind] of every call in an attack with a forward air controller. [Request.Task] holds the call, which
// is one of the FAC constants.
const FAC Kind = "fac"

// Calls to a forward air controller. The mission script uses the same words.
const (
	// FACRequest asks for a controller and an attack.
	FACRequest = "request"
	// FACCheckIn is a flight that reports to the controller.
	FACCheckIn = "checkin"
	// FACReady asks for the nine-line.
	FACReady = "ready"
	// FACAgain asks for the nine-line again.
	FACAgain = "again"
	// FACCopy confirms what the controller said, with or without a readback.
	FACCopy = "copy"
	// FACIP reports that the flight leaves the initial point.
	FACIP = "ip"
	// FACIn reports the start of an attack run, and asks for clearance.
	FACIn = "in"
	// FACOff reports the end of an attack run.
	FACOff = "off"
	// FACTally reports that the pilot sees the target or its mark.
	FACTally = "tally"
	// FACNoJoy reports that the pilot does not see the target.
	FACNoJoy = "nojoy"
	// FACSmoke asks for a new mark.
	FACSmoke = "smoke"
	// FACSALTA asks for the situation report.
	FACSALTA = "salta"
	// FACLast asks for the last answer again.
	FACLast = "last"
	// FACAbort reports a broken off attack.
	FACAbort = "abort"
	// FACCheckOut is a flight that leaves the controller.
	FACCheckOut = "checkout"
	// FACRadioCheck asks whether the controller hears the pilot.
	FACRadioCheck = "radio_check"
	// FACUnknown means that the pilot called the controller by name, but the call was not understood.
	FACUnknown = "unknown"
)

// FACs finds calls to forward air controllers in recognized speech. Their calls are short, and on their own frequencies
// pilots often leave the controller's name out.
type FACs struct {
	parser *Parser
	names  []string
}

// NewFACs creates a parser for calls to forward air controllers with the given names. The callsign is that of the
// controller who sends pilots to them.
func NewFACs(callsign string, names []string) *FACs {
	f := &FACs{parser: NewParser(callsign)}
	for _, name := range names {
		f.names = append(f.names, strings.ToLower(strings.TrimSpace(name)))
	}
	return f
}

// facAliases are words that speech recognition hears instead of a controller's name.
var facAliases = map[string][]string{
	"lobo":   {"lobos", "lobe", "lowbow", "lobow", "logo", "globo", "bobo", "hobo", "robo"},
	"boxer":  {"boxers", "boxcar"},
	"swamp":  {"swap", "swan", "swam", "swamps", "swump", "wamp", "dwamp", "stomp", "swarm"},
	"gator":  {"gater", "gaiter", "gators", "gate"},
	"bison":  {"byson", "bisons", "ison", "vison"},
	"beaver": {"beavers", "beever", "fever", "viewer"},
}

// afterName returns the words after the name of a forward air controller, which must be near the start.
func (f *FACs) afterName(fields words) (words, bool) {
	for i := range min(len(fields), maxWakeIndex+1) {
		if i > 0 && normalize.HasDigits(fields[i-1]) {
			break
		}
		if slices.ContainsFunc(f.names, func(name string) bool {
			return isSimilar(fields[i], name) || slices.Contains(facAliases[name], fields[i])
		}) {
			return fields[i+1:], true
		}
	}
	return fields, false
}

// facTriggers are words which end the callsign in a call to a forward air controller, besides [triggers].
var facTriggers = []string{
	"in", "inn", "is", "im", "on", "off", "rolling", "turning", "coming", "going", "running", "starting", "leaving", "departing", "departed", "pushing",
	"passing", "over", "at", "ip", "i", "initial", "inbound", "outbound", "egress", "egressing", "tally", "visual", "contact", "no", "negative",
	"good", "abort", "aborting", "send", "go", "give", "new", "next", "another", "salta", "salter", "situation", "rtb", "bingo",
	"winchester", "mark", "affirm", "standby", "elevation", "flight", "nine", "9", "line", "lines", "again", "ill", "will", "well",
	"remarks", "restrictions", "attack", "dry", "target", "see", "eyes", "holding", "hold", "established", "the", "and", "a", "we", "are",
}

// Parse returns the call in the text, or nil if it is no call to a forward air controller. On a controller's own
// frequency the name can be left out, but then a text that is not understood is left alone: pilots may talk to each other.
func (f *FACs) Parse(text string, isOwnFrequency bool) *Request {
	text = normalize.Normalize(text)
	if strings.Contains(text, promptMarker) || strings.Contains(text, facPromptMarker) {
		return nil
	}
	fields := words(strings.Fields(text))
	rest, isNamed := f.afterName(fields)
	isFAC := isNamed || isOwnFrequency
	if !isNamed {
		after, isLoose, ok := f.parser.afterCallsign(fields)
		switch {
		case ok && !isLoose:
			rest, isNamed = after, true
		case !isOwnFrequency:
			return nil
		}
	}
	// Without a name, the call starts with the pilot's callsign.
	end := 0
	for end < len(rest) && !slices.Contains(triggers, rest[end]) && !slices.Contains(facTriggers, rest[end]) {
		end++
	}
	// "nine" is a trigger for nine-line, but it can also be the last digit of a callsign.
	for end < len(rest) && rest[end] == "9" && (end+1 >= len(rest) || !strings.HasPrefix(rest[end+1], "li")) {
		end++
		for end < len(rest) && !slices.Contains(triggers, rest[end]) && !slices.Contains(facTriggers, rest[end]) {
			end++
		}
	}
	request := &Request{Kind: FAC, Args: strings.Join(rest[end:], " ")}
	if end > 0 {
		pilot := rest[:end]
		if !isNamed && len(pilot) > 1 && !normalize.HasDigits(pilot[0]) && !normalize.HasDigits(pilot[1]) {
			pilot = pilot[1:] // the controller's name, misheard
		}
		request.Callsign, _ = callsigns.ParsePilotCallsign(numwords.ParseString(strings.Join(pilot, " ")))
	}
	call := rest[end:]
	if !isFAC {
		// On the other controller's frequency only the calls that lead to a forward air controller count.
		request.Task = classifyReferral(call)
		if request.Task == "" {
			return nil
		}
		return request
	}
	request.Task = classifyFAC(call)
	if request.Task == "" && isNamed && !call.has(acknowledgements...) {
		request.Task = FACUnknown
	}
	if request.Task == "" {
		return nil
	}
	return request
}

// nineLine are ways in which "nine-line" is heard.
var nineLine = []string{"9 line", "9 lines", "9 lying", "9 lion", "9 lane", "9 lie", "9liner", "9 liner", "99", "ninaline", "nineline", "night line", "mine line"}

var (
	checkIn  = []string{"checking in", "check in", "checked in", "checking and", "checking on", "check and", "checking him"}
	checkOut = []string{"checking out", "check out", "checkout", "checked out", "rtb", "r t b", "return to base", "returning to base", "bingo", "winchester", "going home"}
)

// classifyReferral returns the call in a text for the controller who sends pilots to forward air controllers, or an empty
// string if it is about something else.
func classifyReferral(w words) string {
	switch {
	case w.has("checking out", "check out", "checkout"):
		return FACCheckOut
	case w.has(checkIn...), slices.Contains(w, "checkin"):
		return FACCheckIn
	case w.has(nineLine...), w.has("forward air controller", "fac", "f a c"):
		return FACRequest
	}
	return ""
}

// startsRun finds the start of an attack run. "In" alone is too common, for example in "in position".
var startsRun = regexp.MustCompile(`(^|\b(is|im|i am|were|we are|flight|lead|rolling|turning|tipping|running|coming|going|back|now|target|smoke|tally|copy|roger|visual|contact|cleared) )inn?( (from|hot|with|now|heading|north|south|east|west|northeast|northwest|southeast|southwest|for|on|dry|guns|bombs|rockets|over)\b| ?\d|$)`)

// startsIP finds a flight that leaves the initial point.
var startsIP = regexp.MustCompile(`\b(ip|i p|i pee|eye p|initial point|battle position)\b.*\b(inbound|in bound|outbound|now|departing|leaving|departed|pushing|push)\b|\b(leaving|departing|departed|pushing|passing|past|off|over|from|at)( the)? (ip|i p|initial point|battle position)\b|^(ip|i p)$|^(inbound|in bound)\b|\bis inbound\b`)

// promises are readbacks of an instruction that is not carried out yet, e.g. "roger, will call IP inbound".
var promises = []string{"will call", "ill call", "well call", "call you", "call ip", "call i p", "call in", "call off"}

func classifyFAC(w words) string { //nolint:cyclop // one flat list, in which the order matters
	text := strings.Join(w, " ")
	isAgain := w.has("again", "repeat", "once more")
	switch {
	case w.has("abort", "aborting", "aborted", "off dry", "off dried", "going around", "breaking off"):
		return FACAbort
	case w.has(checkOut...):
		return FACCheckOut
	case w.has(checkIn...), slices.Contains(w, "checkin"):
		return FACCheckIn
	case w.has("radio check", "comm check", "comms check", "com check", "mic check", "how copy", "how do you read", "how do you hear"):
		return FACRadioCheck
	case isAgain && (w.has(nineLine...) || w.has("line", "lines", "elevation", "heading", "location", "coordinates", "grid")):
		return FACAgain
	case w.has("salta", "salter", "salsa", "salt a", "salute", "situation", "sitrep", "sit rep") && !w.has("good copy"):
		return FACSALTA
	case isAgain:
		return FACLast
	case w.has(nineLine...), w.has("ready to copy", "ready for remarks", "ready for next", "ready for the next", "ready for tasking", "send it", "send your", "go ahead", "next target", "new target", "another target", "more targets", "ready for target", "ready for your", "ready for"):
		return FACReady
	case w.has("no joy", "no joe", "no joey", "new joy", "no tally", "negative tally", "negative contact", "no contact", "negative visual", "dont see", "do not see", "cant see", "cannot see", "not in sight"):
		return FACNoJoy
	case w.has("call") && w.has(promises...):
		return FACCopy
	case w.has("request", "requesting", "need") && w.has("smoke", "mark"), w.has("new mark", "new smoke", "no smoke", "mark the target", "mark target", "mark it", "remark"):
		return FACSmoke
	case startsIP.MatchString(text):
		return FACIP
	case startsRun.MatchString(text):
		return FACIn
	case w.has("off", "egressing", "egress", "outbound", "off target") && !w.has("cleared off"):
		return FACOff
	case w.has("tally", "tallyho", "tele", "telly", "talley", "in sight", "insight", "contact", "see the", "see your", "see it", "got the", "eyes on", "visual", "captured", "capture"):
		return FACTally
	case w.has("request", "requesting") && w.has("close air support", "cas", "target", "targets", "tasking", "task"):
		return FACRequest
	case w.has("copy", "copied", "copies", "copy that", "roger", "wilco", "good copy"), w.has("elevation") && normalize.HasDigits(text):
		return FACCopy
	case w.has("smoke"):
		return FACSmoke
	}
	return ""
}
