package controller

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/traces"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleRadioCheck_CallsignOnRadar(t *testing.T) {
	t.Parallel()
	h := newControllerTestHarness(t, nil)
	h.insertAircraft(t, "Eagle 1 Reaper", acmiF15C, coalitions.Blue, orb.Point{30.1, 40.1})

	h.ctrl.HandleRadioCheck(h.ctx, &brevity.RadioCheckRequest{Callsign: "eagle 1"})
	got := h.expectResponse(t)
	resp, ok := got.(brevity.RadioCheckResponse)
	require.True(t, ok)
	assert.Equal(t, "eagle 1", resp.Callsign)
	assert.True(t, resp.RadarContact)
}

func TestHandleRadioCheck_CallsignNotOnRadar(t *testing.T) {
	t.Parallel()
	h := newControllerTestHarness(t, nil)

	h.ctrl.HandleRadioCheck(h.ctx, &brevity.RadioCheckRequest{Callsign: "eagle 1"})
	got := h.expectResponse(t)
	resp, ok := got.(brevity.RadioCheckResponse)
	require.True(t, ok)
	assert.False(t, resp.RadarContact)
	assert.Equal(t, "eagle 1", resp.Callsign)
}

func TestHandleRadioCheck_CallsignMisheard(t *testing.T) {
	t.Parallel()
	h := newControllerTestHarness(t, nil)
	h.insertAircraft(t, "Sickle 71 | Someone", acmiF16C, coalitions.Blue, orb.Point{30.1, 40.1})
	h.insertAircraft(t, "Hitman 11", acmiF16C, coalitions.Blue, orb.Point{30.1, 40.2})

	ctx := traces.WithClientName(h.ctx, "Sickle 71 | Someone")
	h.ctrl.HandleRadioCheck(ctx, &brevity.RadioCheckRequest{Callsign: "pico 7 1"})
	assert.Equal(t, brevity.RadioCheckResponse{Callsign: "sickle 7 1", RadarContact: true}, h.expectResponse(t))

	// Without the speaker's name, nobody is taken for somebody else.
	h.ctrl.HandleRadioCheck(h.ctx, &brevity.RadioCheckRequest{Callsign: "pico 7 1"})
	assert.Equal(t, brevity.RadioCheckResponse{Callsign: "pico 7 1"}, h.expectResponse(t))
}
