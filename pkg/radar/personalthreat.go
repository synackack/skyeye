package radar

import (
	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/spatial"
	"github.com/dharmab/skyeye/pkg/trackfiles"
	"github.com/martinlindhe/unit"
	"github.com/paulmach/orb"
)

// ThreatRanges returns the armed groups of the given coalition. Each group is mapped to its range from each of the given
// friendly aircraft that it could threaten. Helicopters are not a threat to fixed-wing aircraft.
func (r *Radar) ThreatRanges(coalition coalitions.Coalition, friendIDs []uint64) map[brevity.Group]map[uint64]unit.Length {
	friends := r.findTrackfiles(friendIDs)
	threats := make(map[brevity.Group]map[uint64]unit.Length)
	if len(friends) == 0 {
		return threats
	}
	for _, grp := range r.enumerateGroups(coalition) {
		if !grp.isArmed() {
			continue
		}
		ranges := make(map[uint64]unit.Length)
		for _, friend := range friends {
			friendIsPlane := (&group{contacts: []*trackfiles.Trackfile{friend}}).category() == brevity.FixedWing
			if grp.category() == brevity.RotaryWing && friendIsPlane {
				continue
			}
			ranges[friend.Contact.ID] = spatial.Distance(friend.LastKnown().Point, grp.point(), r.withProjection())
		}
		if len(ranges) > 0 {
			threats[grp] = ranges
		}
	}
	return threats
}

// AddressThreat sets the group's location in the format that best serves the given friendly aircraft: BRAA for a single
// aircraft or a tight formation, otherwise bullseye.
func (r *Radar) AddressThreat(hostile brevity.Group, friendIDs []uint64) {
	grp, ok := hostile.(*group)
	if !ok {
		return
	}
	r.setThreatFormat(grp, r.findTrackfiles(friendIDs))
}

// setThreatFormat picks a call format that best serves the receivers:
//   - 1 receiver                → BRAA from that receiver.
//   - tightly-grouped receivers → BRAA from the geographic midpoint, usable by all of them.
//   - otherwise                 → bullseye (default from enumerateGroups).
func (r *Radar) setThreatFormat(grp *group, receivers []*trackfiles.Trackfile) {
	if len(receivers) == 1 {
		r.setGroupBRAA(grp, receivers[0].LastKnown().Point)
		return
	}
	if origin, ok := r.getGroupBRAAOrigin(grp, receivers); ok {
		r.setGroupBRAA(grp, origin)
	}
}

func (r *Radar) findTrackfiles(ids []uint64) []*trackfiles.Trackfile {
	found := make([]*trackfiles.Trackfile, 0, len(ids))
	for _, id := range ids {
		if trackfile, ok := r.contacts.getByID(id); ok && trackfile.LastKnown().Point != (orb.Point{}) {
			found = append(found, trackfile)
		}
	}
	return found
}
