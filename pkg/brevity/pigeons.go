package brevity

// PigeonsRequest is a request for the magnetic bearing and range to home plate.
type PigeonsRequest struct {
	Callsign string
	// Destination is the ship or airfield the player named, "mother" for the parent ship, or empty for home plate.
	Destination string
}

func (r PigeonsRequest) String() string {
	return "PIGEONS " + r.Destination + " for " + r.Callsign
}

// DivertRequest is a request for the magnetic bearing and range to the nearest friendly place where the aircraft can
// land.
type DivertRequest struct {
	Callsign string
}

func (r DivertRequest) String() string {
	return "DIVERT for " + r.Callsign
}

// PigeonsStatus describes the outcome of a PIGEONS or DIVERT request.
type PigeonsStatus int

const (
	// PigeonsUnavailable means the controller has no current data about airfields and ships.
	PigeonsUnavailable PigeonsStatus = iota
	// PigeonsNegativeContact means the callsign was not found on the scope.
	PigeonsNegativeContact
	// PigeonsNoHomePlate means it is not known where the player took off.
	PigeonsNoHomePlate
	// PigeonsUnknownDestination means the ship or airfield the player named was not found.
	PigeonsUnknownDestination
	// PigeonsNoDivert means there is no friendly airfield.
	PigeonsNoDivert
	// PigeonsHome means Name and Vector give the requested ship or airfield.
	PigeonsHome
	// PigeonsDivert means Name and Vector give the nearest friendly place where the aircraft can land.
	PigeonsDivert
)

// PigeonsResponse is a response to a PIGEONS or DIVERT request.
type PigeonsResponse struct {
	Callsign string
	Status   PigeonsStatus
	// LostHomePlate is the name of the player's home plate if it has been captured or destroyed, otherwise empty.
	LostHomePlate string
	// IsShortRunway is true if no friendly runway is long enough for the aircraft, and Name is the longest one.
	IsShortRunway bool
	// Name of the ship or airfield.
	Name string
	// Vector to the ship or airfield.
	Vector *Vector
}
