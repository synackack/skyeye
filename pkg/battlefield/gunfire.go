package battlefield

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// maxOrderAge is the age at which an order is no longer carried out, because the voice it belongs to is over.
	maxOrderAge = 15 * time.Second
	// maxGunfire is the longest gunfire that is played.
	maxGunfire = 45 * time.Second
	// gunfireLevel keeps the gunfire well below the voice. It is the peak of the loudest shot, where 1.0 is full scale.
	gunfireLevel = 0.16
)

// Gunfire is an order of the mission script to play the sound of a firefight, behind the voice of a controller whose troops
// are in contact.
type Gunfire struct {
	// Duration of the sound.
	Duration time.Duration
	// Frequencies to play it on, such as "267.000AM".
	Frequencies []string
}

var errOrder = errors.New("order is not complete")

func parseGunfire(content string, now time.Time) (*Gunfire, error) {
	// The script writes the file in one go, but it may be read before all of it is there.
	if !strings.HasSuffix(content, "\n") {
		return nil, errOrder
	}
	values := map[string]string{}
	for line := range strings.Lines(content) {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			values[key] = value
		}
	}
	seconds, err := strconv.ParseFloat(values["seconds"], 64)
	if err != nil || math.IsNaN(seconds) || seconds <= 0 || values["frequencies"] == "" {
		return nil, errOrder
	}
	at, err := strconv.ParseInt(values["at"], 10, 64)
	if err != nil {
		return nil, errOrder
	}
	if now.Sub(time.Unix(at, 0)).Abs() > maxOrderAge {
		return nil, nil //nolint:nilnil // an old order is complete, but there is nothing to do
	}
	return &Gunfire{
		Duration:    min(time.Duration(seconds*float64(time.Second)), maxGunfire),
		Frequencies: strings.Split(values["frequencies"], ","),
	}, nil
}

// TakeGunfire returns the newest order for gunfire, or nil if there is none, and removes all orders from the folder.
func (l *Link) TakeGunfire(now time.Time) (*Gunfire, error) {
	paths, err := filepath.Glob(filepath.Join(l.folder, "gunfire-*.txt"))
	if err != nil {
		return nil, fmt.Errorf("failed to look for orders: %w", err)
	}
	var newest *Gunfire
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			continue // the script may still have it open
		}
		order, err := parseGunfire(string(content), now)
		if err != nil && now.Sub(info.ModTime()) < maxOrderAge {
			continue
		}
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("failed to remove order: %w", err)
		}
		if order != nil {
			newest = order
		}
	}
	return newest, nil
}

// Sound makes a firefight as it is heard over a radio handset: rifles and machine guns in bursts, near and far, and now and
// then a heavy gun. It is made here, so that no recording is needed.
func (g *Gunfire) Sound(sampleRate int, random *rand.Rand) []float32 {
	samples := make([]float64, int(g.Duration.Seconds()*float64(sampleRate)))
	rate := float64(sampleRate)
	// shot adds one shot: a burst of noise that dies out, through a filter that makes distant shots dull.
	shot := func(at, decay, cutoff, level float64) {
		smooth := 1 - math.Exp(-2*math.Pi*cutoff/rate)
		var low float64
		start := int(at * rate)
		for i := 0; i < int(decay*6*rate) && start+i < len(samples); i++ {
			low += smooth * ((random.Float64()*2 - 1) - low)
			samples[start+i] += low * level * math.Exp(-float64(i)/(decay*rate))
		}
	}
	between := func(low, high float64) float64 { return low + random.Float64()*(high-low) }
	seconds := g.Duration.Seconds()
	// Two or three guns overlap, each with its own distance.
	for range 3 {
		decay, cutoff, level := between(0.02, 0.05), between(700, 2600), between(0.35, 1)
		for at := between(0, 1.5); at < seconds; at += between(0.6, 3) {
			interval := between(0.07, 0.11)
			for range 2 + random.IntN(8) {
				shot(at, decay, cutoff, level*between(0.8, 1))
				at += interval
			}
		}
	}
	for at := between(1, 4); at < seconds; at += between(3, 7) {
		shot(at, 0.28, 160, between(3, 5))
	}
	var peak float64
	for _, sample := range samples {
		peak = max(peak, math.Abs(sample))
	}
	sound := make([]float32, len(samples))
	fade := 0.3 * rate
	for i, sample := range samples {
		edge := min(1, float64(i)/fade, float64(len(samples)-i)/fade)
		sound[i] = float32(sample / max(peak, 1e-9) * gunfireLevel * edge)
	}
	return sound
}
