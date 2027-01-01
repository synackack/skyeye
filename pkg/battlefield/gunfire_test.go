package battlefield

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTakeGunfire(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	now := time.Now()
	link := NewLink(folder)
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(folder, name), []byte(content), fileMode))
	}
	order, err := link.TakeGunfire(now)
	require.NoError(t, err)
	assert.Nil(t, order)

	at := "at=" + strconv.FormatInt(now.Unix(), 10)
	write("gunfire-1-1.txt", at+"\nseconds=12\nfrequencies=267.000AM,131.500AM,31.000FM\n")
	order, err = link.TakeGunfire(now)
	require.NoError(t, err)
	require.NotNil(t, order)
	assert.Equal(t, 12*time.Second, order.Duration)
	assert.Equal(t, []string{"267.000AM", "131.500AM", "31.000FM"}, order.Frequencies)
	order, err = link.TakeGunfire(now)
	require.NoError(t, err)
	assert.Nil(t, order, "an order counts once")

	// An old order is removed, and half an order is left until it is complete.
	write("gunfire-1-2.txt", "at="+strconv.FormatInt(now.Unix()-600, 10)+"\nseconds=12\nfrequencies=267.000AM\n")
	write("gunfire-1-3.txt", at+"\nseco")
	write("request-1-4.txt", "at=1\n")
	order, err = link.TakeGunfire(now)
	require.NoError(t, err)
	assert.Nil(t, order)
	assert.NoFileExists(t, filepath.Join(folder, "gunfire-1-2.txt"))
	assert.FileExists(t, filepath.Join(folder, "gunfire-1-3.txt"))
	assert.FileExists(t, filepath.Join(folder, "request-1-4.txt"))
	write("gunfire-1-3.txt", at+"\nseconds=900\nfrequencies=267.000AM\n")
	order, err = link.TakeGunfire(now)
	require.NoError(t, err)
	require.NotNil(t, order)
	assert.Equal(t, maxGunfire, order.Duration)

	for _, seconds := range []string{"NaN", "-3", "x", ""} {
		write("gunfire-1-5.txt", at+"\nseconds="+seconds+"\nfrequencies=267.000AM\n")
		order, err = link.TakeGunfire(now.Add(time.Minute))
		require.NoError(t, err)
		assert.Nil(t, order)
		assert.NoFileExists(t, filepath.Join(folder, "gunfire-1-5.txt"))
	}
}

func TestSound(t *testing.T) {
	t.Parallel()
	order := &Gunfire{Duration: 10 * time.Second}
	sound := order.Sound(16000, rand.New(rand.NewPCG(1, 2)))
	require.Len(t, sound, 160000)
	var peak float64
	for _, sample := range sound {
		require.False(t, math.IsNaN(float64(sample)))
		peak = max(peak, math.Abs(float64(sample)))
	}
	assert.LessOrEqual(t, peak, gunfireLevel+1e-6)
	assert.Greater(t, peak, gunfireLevel/2)
}
