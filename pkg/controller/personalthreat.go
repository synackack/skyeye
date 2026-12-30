package controller

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/callsigns"
	"github.com/dharmab/skyeye/pkg/trackfiles"
	"github.com/martinlindhe/unit"
	"github.com/rs/zerolog/log"
)

const (
	// minCheckInRange and maxCheckInRange limit the range that a player can ask for.
	minCheckInRange = 5 * unit.NauticalMile
	maxCheckInRange = 100 * unit.NauticalMile
	// threatExitMargin is how far beyond the player's range a threat must go before it can be called again. It prevents
	// repeated calls for a threat that flies along the edge of the range.
	threatExitMargin = 5 * unit.NauticalMile
	// landedCheckOutDelay is how long an aircraft must stay on the ground after a flight before its check in ends. It lets
	// helicopters make short stops.
	landedCheckOutDelay = 2 * time.Minute
)

// checkIn is the state of a player who checked in.
type checkIn struct {
	// threatRange is the range within which the player wants threat calls.
	threatRange unit.Length
	// called contains the IDs of the threats which are in range and were already called to the player.
	called map[uint64]struct{}
	// hasFlown is true once the player was in flight after checking in.
	hasFlown bool
	// landedAt is when the player was first seen on the ground after flying. It is zero in flight.
	landedAt time.Time
}

// checkInTracker tracks which aircraft checked in, by unit ID. A player who changes aircraft has to check in again.
type checkInTracker struct {
	lock     sync.Mutex
	checkIns map[uint64]*checkIn
}

func newCheckInTracker() *checkInTracker {
	return &checkInTracker{checkIns: make(map[uint64]*checkIn)}
}

func (t *checkInTracker) add(id uint64, threatRange unit.Length) {
	t.lock.Lock()
	defer t.lock.Unlock()
	t.checkIns[id] = &checkIn{threatRange: threatRange, called: make(map[uint64]struct{})}
}

func (t *checkInTracker) remove(id uint64) {
	t.lock.Lock()
	defer t.lock.Unlock()
	delete(t.checkIns, id)
}

func (t *checkInTracker) contains(id uint64) bool {
	t.lock.Lock()
	defer t.lock.Unlock()
	_, ok := t.checkIns[id]
	return ok
}

func (t *checkInTracker) ids() []uint64 {
	t.lock.Lock()
	defer t.lock.Unlock()
	return slices.Sorted(maps.Keys(t.checkIns))
}

func (t *checkInTracker) reset() {
	t.lock.Lock()
	defer t.lock.Unlock()
	t.checkIns = make(map[uint64]*checkIn)
}

// updateFlight records whether the aircraft is in flight. It returns false if the check in ended because the aircraft landed.
func (t *checkInTracker) updateFlight(id uint64, inFlight bool, now time.Time) bool {
	t.lock.Lock()
	defer t.lock.Unlock()
	c, ok := t.checkIns[id]
	if !ok {
		return false
	}
	switch {
	case inFlight:
		c.hasFlown = true
		c.landedAt = time.Time{}
	case c.hasFlown && c.landedAt.IsZero():
		c.landedAt = now
	case c.hasFlown && now.Sub(c.landedAt) > landedCheckOutDelay:
		delete(t.checkIns, id)
		return false
	}
	return true
}

// updateThreat records the range from the player to a group of threats, and returns true if the group should be called.
func (t *checkInTracker) updateThreat(id uint64, threatIDs []uint64, _range unit.Length) bool {
	t.lock.Lock()
	defer t.lock.Unlock()
	c, ok := t.checkIns[id]
	if !ok {
		return false
	}
	if _range > c.threatRange+threatExitMargin {
		for _, threatID := range threatIDs {
			delete(c.called, threatID)
		}
		return false
	}
	if _range > c.threatRange {
		return false
	}
	isNew := false
	for _, threatID := range threatIDs {
		if _, ok := c.called[threatID]; !ok {
			isNew = true
			c.called[threatID] = struct{}{}
		}
	}
	return isNew
}

// EnableCheckIn makes automatic calls personal. Players receive THREAT, MERGED and FADED calls only between CHECK IN and
// CHECK OUT, and choose their own threat range. It should be called before Run.
func (c *Controller) EnableCheckIn(defaultRange unit.Length) {
	c.checkIns = newCheckInTracker()
	c.defaultCheckInRange = defaultRange
}

// wantsCalls returns true if automatic calls should be broadcast to the given friendly aircraft.
func (c *Controller) wantsCalls(id uint64) bool {
	return c.checkIns == nil || c.checkIns.contains(id)
}

// isInFlight returns true if the aircraft is in the air. Helicopters are in flight when they move, however low they are.
func isInFlight(trackfile *trackfiles.Trackfile) bool {
	if agl := trackfile.LastKnown().AGL; agl != nil && *agl > 10*unit.Meter {
		return true
	}
	return trackfile.Speed() > 50*unit.Knot
}

// broadcastPersonalThreats broadcasts THREAT calls to the players who checked in, each within their own range.
func (c *Controller) broadcastPersonalThreats(ctx context.Context, now time.Time) {
	receivers := make([]uint64, 0)
	for _, id := range c.checkIns.ids() {
		trackfile := c.scope.FindUnit(id)
		if trackfile == nil {
			c.checkIns.remove(id)
			continue
		}
		inFlight := isInFlight(trackfile)
		if !c.checkIns.updateFlight(id, inFlight, now) {
			log.Info().Uint64("id", id).Msg("ended check in because the aircraft landed")
			continue
		}
		if !inFlight {
			continue
		}
		if c.threatMonitoringRequiresSRS && !c.srsClient.IsOnFrequency(trackfile.Contact.Name) {
			continue
		}
		receivers = append(receivers, id)
	}

	for hostileGroup, ranges := range c.scope.ThreatRanges(c.coalition.Opposite(), receivers) {
		friendIDs := make([]uint64, 0, len(ranges))
		for _, id := range slices.Sorted(maps.Keys(ranges)) {
			shouldCall := c.checkIns.updateThreat(id, hostileGroup.ObjectIDs(), ranges[id])
			if shouldCall && !c.isGroupMergedWithFriendly(hostileGroup, id) {
				friendIDs = append(friendIDs, id)
			}
		}
		if len(friendIDs) > 0 {
			c.broadcastPersonalThreat(ctx, hostileGroup, friendIDs)
		}
	}
}

func (c *Controller) broadcastPersonalThreat(ctx context.Context, hostileGroup brevity.Group, friendIDs []uint64) {
	c.scope.AddressThreat(hostileGroup, friendIDs)
	hostileGroup.SetDeclaration(brevity.Hostile)
	c.fillInMergeDetails(hostileGroup)
	hostileGroup.SetThreat(true)

	call := brevity.ThreatCall{Callsigns: make([]string, 0, len(friendIDs)), Group: hostileGroup}
	for _, id := range friendIDs {
		trackfile := c.scope.FindUnit(id)
		if trackfile == nil {
			continue
		}
		callsign, ok := callsigns.ParsePilotCallsign(trackfile.Contact.Name)
		if ok && !slices.Contains(call.Callsigns, callsign) {
			call.Callsigns = append(call.Callsigns, callsign)
		}
	}
	if len(call.Callsigns) == 0 {
		return
	}
	call.Callsigns = collateCallsigns(call.Callsigns, c.getFriendlyCallsigns())
	log.Info().Any("call", call).Msg("broadcasting threat call to checked in players")
	c.calls <- NewCall(ctx, call)
}
