package parser

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dharmab/numwords"
	"github.com/martinlindhe/unit"
)

// checkPhrase is the kind of CHECK phrase found in a transmission.
type checkPhrase int

const (
	noCheckPhrase checkPhrase = iota
	checkInPhrase
	checkOutPhrase
)

// findCheckPhrase searches for the two-word phrases CHECK IN and CHECK OUT. It returns the kind of phrase and the index
// of the word "check". It ignores phrases such as "radio check in the blind".
func findCheckPhrase(fields []string) (checkPhrase, int) {
	for i := range len(fields) - 1 {
		if fields[i] != "check" {
			continue
		}
		if i > 0 && slices.ContainsFunc([]string{alphaCheck, radioCheck, comm}, func(word string) bool {
			return isSimilar(word, fields[i-1])
		}) {
			continue
		}
		switch fields[i+1] {
		case "in":
			return checkInPhrase, i
		case "out":
			return checkOutPhrase, i
		}
	}
	return noCheckPhrase, 0
}

var (
	// rangeUnits are words which can follow a range.
	rangeUnits = []string{"mile", "miles", "nautical", "nauticals", "nm"}
	// rangePrefixes are words which can precede a range that has no unit.
	rangePrefixes = []string{"range", "at"}
)

// parseCheckInRange searches the words after CHECK IN for a range. A number counts as a range if it is followed by a unit,
// follows a word such as "range", or is the first word. Returns zero if there is no range.
func parseCheckInRange(fields []string) unit.Length {
	fields = strings.Fields(numwords.ParseString(strings.Join(fields, " ")))
	for i := 0; i < len(fields); i++ {
		// Join digits which were spoken separately, e.g. "4 0 miles".
		start := i
		var digits strings.Builder
		hasUnit := false
		for ; i < len(fields) && !hasUnit; i++ {
			word, isSuffixed := strings.CutSuffix(fields[i], "nm")
			if _, err := strconv.Atoi(word); err != nil {
				break
			}
			digits.WriteString(word)
			hasUnit = isSuffixed
		}
		nm, err := strconv.Atoi(digits.String())
		if err != nil {
			continue
		}
		hasUnit = hasUnit || i < len(fields) && slices.Contains(rangeUnits, fields[i])
		if hasUnit || start == 0 || slices.Contains(rangePrefixes, fields[start-1]) {
			return unit.Length(nm) * unit.NauticalMile
		}
	}
	return 0
}
