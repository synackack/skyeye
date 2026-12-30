package controller

import (
	"slices"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/traces"
	"github.com/dharmab/skyeye/pkg/trackfiles"
	"github.com/martinlindhe/unit"
	"github.com/paulmach/orb"
	"github.com/rs/zerolog/log"
)

var fadeBroadcastRadius = 55 * unit.NauticalMile

func (c *Controller) handleStarted() {
	c.merges.reset()
	c.threatCooldowns.reset()
	c.mergeCooldowns.reset()
	if c.checkIns != nil {
		c.checkIns.reset()
	}
	c.wasLastPictureClean = false
}

func (c *Controller) handleFaded(location orb.Point, group brevity.Group, coalition coalitions.Coalition) {
	for _, id := range group.ObjectIDs() {
		c.remove(id)
	}
	isHostile := coalition == c.coalition.Opposite()
	areHumansOnFrequency := c.srsClient.HumansOnFrequency() > 0
	nearbyFriendlies := c.scope.FindNearbyGroupsWithBullseye(
		location,
		lowestAltitude,
		highestAltitude,
		fadeBroadcastRadius,
		c.coalition,
		brevity.Aircraft,
		[]uint64{},
	)
	isNearFriendly := slices.ContainsFunc(nearbyFriendlies, func(friendly brevity.Group) bool {
		return slices.ContainsFunc(friendly.ObjectIDs(), c.wantsCalls)
	})

	if isHostile && isNearFriendly && areHumansOnFrequency {
		log.Info().Stringer("group", group).Msg("broadcasting FADED call")
		group.SetDeclaration(brevity.Hostile)
		c.calls <- NewCall(traces.NewRequestContext(), brevity.FadedCall{Group: group})
	} else {
		log.Debug().
			Bool("isHostile", isHostile).
			Bool("isNearFriendly", isNearFriendly).
			Bool("areHumansOnFrequency", areHumansOnFrequency).
			Msg("skipping FADED call because broadcast criteria are not met")
	}
}

func (c *Controller) handleRemoved(trackfile *trackfiles.Trackfile) {
	c.remove(trackfile.Contact.ID)
}

func (c *Controller) remove(id uint64) {
	log.Debug().Uint64("id", id).Msg("removing ID from controller state tracking")
	c.threatCooldowns.remove(id)
	c.mergeCooldowns.remove(id)
	c.merges.remove(id)
	if c.checkIns != nil {
		c.checkIns.remove(id)
	}
}
