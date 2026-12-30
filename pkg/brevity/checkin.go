package brevity

import (
	"fmt"

	"github.com/martinlindhe/unit"
)

// CheckInRequest is a CHECK IN. When personal threat calls are enabled, it asks the controller to warn the player about
// threats within a given range. Otherwise, it is ambiguous.
type CheckInRequest struct {
	Callsign string
	// Range within which the player wants THREAT calls. Zero if the player did not say a range.
	Range unit.Length
	// FollowUp is another request made in the same transmission, or nil.
	FollowUp any
}

func (r CheckInRequest) String() string {
	return fmt.Sprintf("CHECK-IN for %s, range %.0f", r.Callsign, r.Range.NauticalMiles())
}

// CheckInResponse is sarcasm.
type CheckInResponse struct {
	Callsign string
}

// ThreatCheckInResponse acknowledges a CHECK IN when personal threat calls are enabled.
type ThreatCheckInResponse struct {
	Callsign string
	// Location of the aircraft relative to bullseye.
	Location *Bullseye
	// Range within which the player will receive THREAT calls.
	Range unit.Length
}

// CheckOutRequest is a CHECK OUT, which stops the player's THREAT calls.
type CheckOutRequest struct {
	Callsign string
}

func (r CheckOutRequest) String() string {
	return "CHECK-OUT for " + r.Callsign
}

// CheckOutResponse acknowledges a CHECK OUT.
type CheckOutResponse struct {
	Callsign string
}
