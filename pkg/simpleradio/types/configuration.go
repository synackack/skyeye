package types

import (
	"time"

	"github.com/dharmab/skyeye/pkg/coalitions"
)

// ClientConfiguration is configuration used to construct the audio and data clients.
type ClientConfiguration struct {
	// GUID corresponds to [ClientInfo.GUID].
	GUID string
	// Address is the network address of the SRS server, including port.
	Address string
	// ConnectionTimeout is the connection timeout for connecting to the SRS server.
	ConnectionTimeout time.Duration
	// ClientName corresponds to [ClientInfo.Name].
	ClientName string
	// ExternalAWACSModePassword is the password for External AWACS Mode
	ExternalAWACSModePassword string
	// Coalition corresponds to [ClientInfo.Coalition].
	Coalition coalitions.Coalition
	// Radio is the [Radio] to listen and talk on.
	Radios []Radio
	// AllowRecording corresponds to [ClientInfo.AllowRecording].
	AllowRecording bool
	// IgnoredClientNames are the names of clients that this client does not listen to, such as a text-to-speech program
	// that talks on the same frequencies. If any names are set, clients that the SRS server has not announced yet are
	// ignored too, because their names are not known.
	IgnoredClientNames []string
	// TransmitOnly is true if the client should not listen. It then talks over others, like a noise in the background.
	TransmitOnly bool
	// Mute is true if the client should not transmit.
	Mute bool
}
