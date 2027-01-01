package battlefield

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const (
	// missionFile is written by the mission script every few seconds while it takes requests.
	missionFile = "mission.txt"
	// maxMissionAge is the age of the mission file at which no mission is listening.
	maxMissionAge = 45 * time.Second
	fileMode      = 0o600
)

// ErrNoMission means that no running mission takes requests.
var ErrNoMission = errors.New("no running mission takes requests")

// Caller is the SRS client that sent a request.
type Caller struct {
	// Name is the client's name in SRS, which is the player's name in DCS.
	Name string
	// UnitID is the in-game ID of the client's aircraft, or zero.
	UnitID uint64
	// Frequency is the frequency of the call in MHz, or zero if it is unknown.
	Frequency float64
}

// Link hands requests to the mission script as small text files in a folder that both can reach.
type Link struct {
	folder string
	serial int
}

// NewLink creates a link through the given folder. The mission script creates the folder.
func NewLink(folder string) *Link {
	return &Link{folder: folder}
}

// clean removes everything that could end a line of the file.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// Send writes a request, made at the given time, for the mission script. It returns [ErrNoMission] if no mission takes it.
func (l *Link) Send(at time.Time, caller Caller, request *Request) error {
	info, err := os.Stat(filepath.Join(l.folder, missionFile))
	if err != nil || time.Since(info.ModTime()) > maxMissionAge {
		return ErrNoMission
	}
	l.serial++
	content := fmt.Sprintf("at=%d\nplayer=%s\nunit=%d\ncallsign=%s\nrequest=%s\nkind=%s\nargs=%s\nfreq=%.3f\n",
		at.Unix(), clean(caller.Name), caller.UnitID, clean(request.Callsign), request.Kind, request.Task, clean(request.Args), caller.Frequency)
	path := filepath.Join(l.folder, fmt.Sprintf("request-%d-%d.txt", at.UnixMilli(), l.serial))
	// The script must never see half a file, so the file gets its real name when it is complete.
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, []byte(content), fileMode); err != nil {
		return fmt.Errorf("failed to write request: %w", err)
	}
	if err := os.Rename(temporary, path); err != nil {
		return fmt.Errorf("failed to hand over request: %w", err)
	}
	return nil
}
