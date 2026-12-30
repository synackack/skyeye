package application

import (
	"context"
	"errors"
	"sync"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/controller"
	"github.com/dharmab/skyeye/pkg/traces"
	"github.com/rs/zerolog/log"
)

// control runs the GCI controller and routes requests to the controller.
func (a *Application) control(ctx context.Context, wg *sync.WaitGroup, in <-chan Message[any], out chan<- controller.Call) {
	log.Info().Msg("running controller")
	wg.Go(func() {
		a.controller.Run(ctx, out)
	})
	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("stopping controller request routing due to context cancellation")
			return
		case message := <-in:
			a.handleRequest(message.Context, message.Data)
		}
	}
}

// handleRequest routes the given request to the controller's appropriate handler.
func (a *Application) handleRequest(ctx context.Context, r any) {
	logger := log.With().Type("type", a).Logger()
	logger.Info().Msg("routing request to controller")
	switch request := r.(type) {
	case *brevity.AlphaCheckRequest:
		a.controller.HandleAlphaCheck(ctx, request)
	case *brevity.BogeyDopeRequest:
		a.controller.HandleBogeyDope(ctx, request)
	case *brevity.CheckInRequest:
		a.handleCheckIn(ctx, request)
	case *brevity.CheckOutRequest:
		a.controller.HandleCheckOut(ctx, request)
	case *brevity.CommitRequest:
		logger.Info().Str("callsign", request.Callsign).Msg("ignoring COMMIT")
		a.trace(ctx)
	case *brevity.DeclareRequest:
		a.controller.HandleDeclare(ctx, request)
	case *brevity.DivertRequest:
		a.controller.HandleDivert(ctx, request)
	case *brevity.PictureRequest:
		a.controller.HandlePicture(ctx, request)
	case *brevity.PigeonsRequest:
		a.controller.HandlePigeons(ctx, request)
	case *brevity.RadioCheckRequest:
		a.controller.HandleRadioCheck(ctx, request)
	case *brevity.ShoppingRequest:
		a.controller.HandleShopping(ctx, request)
	case *brevity.SnaplockRequest:
		a.controller.HandleSnaplock(ctx, request)
	case *brevity.SpikedRequest:
		a.controller.HandleSpiked(ctx, request)
	case *brevity.StrobeRequest:
		a.controller.HandleStrobe(ctx, request)
	case *brevity.TripwireRequest:
		a.controller.HandleTripwire(ctx, request)
	case *brevity.VectorRequest:
		a.controller.HandleVector(ctx, request)
	case *brevity.UnableToUnderstandRequest:
		a.controller.HandleUnableToUnderstand(ctx, request)
	default:
		logger.Error().Any("request", request).Msg("unable to route request to handler")
		a.trace(traces.WithRequestError(ctx, errors.New("no route for request")))
	}
}

// handleCheckIn routes a CHECK IN, and any request that was made in the same transmission.
func (a *Application) handleCheckIn(ctx context.Context, request *brevity.CheckInRequest) {
	if shouldAnswerCheckIn(request, a.controller.IsCheckInEnabled()) {
		a.controller.HandleCheckIn(ctx, request)
	}
	if shouldAnswerFollowUp(request, a.controller.IsCheckInEnabled()) {
		a.handleRequest(ctx, request.FollowUp)
	}
}

// shouldAnswerCheckIn returns false if CHECK IN is only a greeting before another request.
func shouldAnswerCheckIn(request *brevity.CheckInRequest, isCheckInEnabled bool) bool {
	return isCheckInEnabled || request.FollowUp == nil
}

// shouldAnswerFollowUp returns false if there is no other request, or if the reply to the CHECK IN already answers it.
func shouldAnswerFollowUp(request *brevity.CheckInRequest, isCheckInEnabled bool) bool {
	switch request.FollowUp.(type) {
	case nil:
		return false
	case *brevity.AlphaCheckRequest, *brevity.RadioCheckRequest:
		return !isCheckInEnabled
	default:
		return true
	}
}
