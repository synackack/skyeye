package main

import (
	"context"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/dharmab/skyeye/pkg/battlefield"
	"github.com/dharmab/skyeye/pkg/pcm/rate"
	"github.com/dharmab/skyeye/pkg/simpleradio"
	srs "github.com/dharmab/skyeye/pkg/simpleradio/types"
)

const (
	// gunfireInterval is how often the mission's orders for gunfire are looked for. They belong to a voice that starts soon.
	gunfireInterval = 250 * time.Millisecond
	// gunfireMargin is the time for connecting, and for the last packets to leave.
	gunfireMargin = 2 * time.Second
)

// gunfireRadios returns the frequencies of an order that this program is set up for. Any others are left out.
func gunfireRadios(order *battlefield.Gunfire, allowed []srs.Radio) []srs.Radio {
	radios := make([]srs.Radio, 0, len(order.Frequencies))
	for _, text := range order.Frequencies {
		frequency, err := simpleradio.ParseRadioFrequency(text)
		if err != nil {
			log.Warn().Err(err).Str("frequency", text).Msg("gunfire order has a bad frequency")
			continue
		}
		radio := srs.Radio{Frequency: frequency.Frequency.Hertz(), Modulation: frequency.Modulation}
		if slices.ContainsFunc(allowed, radio.IsSameFrequency) {
			radios = append(radios, radio)
		}
	}
	return radios
}

// playGunfire plays gunfire when the mission orders it. It connects to SRS for each order and leaves again, so that the
// client is only in the client list while there is something to hear.
func playGunfire(ctx context.Context, link *battlefield.Link, config srs.ClientConfiguration) {
	ticker := time.NewTicker(gunfireInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			order, err := link.TakeGunfire(now)
			if err != nil {
				log.Error().Err(err).Msg("error taking gunfire order")
			}
			if order == nil {
				continue
			}
			one := config
			if one.Radios = gunfireRadios(order, config.Radios); len(one.Radios) == 0 {
				continue
			}
			if err := play(ctx, order, one); err != nil {
				log.Error().Err(err).Msg("error playing gunfire")
			}
		}
	}
}

func play(ctx context.Context, order *battlefield.Gunfire, config srs.ClientConfiguration) error {
	ctx, cancel := context.WithTimeout(ctx, order.Duration+gunfireMargin)
	defer cancel()
	client, err := simpleradio.NewClient(config)
	if err != nil {
		return err
	}
	log.Info().Stringer("duration", order.Duration).Strs("frequencies", order.Frequencies).Msg("playing gunfire")
	sound := order.Sound(int(rate.Wideband.Hertz()), rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))) //nolint:gosec // it is only a noise
	var wg sync.WaitGroup
	wg.Go(func() { client.Transmit(simpleradio.Transmission{Audio: sound}) })
	err = client.Run(ctx, &wg)
	cancel()
	wg.Wait()
	return err
}
