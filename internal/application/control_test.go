package application

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/stretchr/testify/assert"
)

func TestCheckInFollowUp(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name                      string
		followUp                  any
		enabled, checkIn, request bool
	}{
		{"check in", nil, true, true, false},
		{"check in when disabled", nil, false, true, false},
		{"check in with alpha check is one reply", &brevity.AlphaCheckRequest{}, true, true, false},
		{"alpha check when disabled", &brevity.AlphaCheckRequest{}, false, false, true},
		{"check in with picture", &brevity.PictureRequest{}, true, true, true},
		{"picture when disabled", &brevity.PictureRequest{}, false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			request := &brevity.CheckInRequest{FollowUp: test.followUp}
			assert.Equal(t, test.checkIn, shouldAnswerCheckIn(request, test.enabled))
			assert.Equal(t, test.request, shouldAnswerFollowUp(request, test.enabled))
		})
	}
}
