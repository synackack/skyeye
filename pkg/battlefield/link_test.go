package battlefield

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func requestFiles(t *testing.T, folder string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(folder, "request-*"))
	require.NoError(t, err)
	return files
}

func TestSend(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, missionFile), []byte("cricket=1\n"), fileMode))
	link := NewLink(folder)
	at := time.UnixMilli(1_798_000_000_123)
	caller := Caller{Name: "Vi\nper | 1=2", UnitID: 16777300, Frequency: 267}
	require.NoError(t, link.Send(at, caller, &Request{Callsign: "hitman 1 1", Kind: Tasking, Task: "sead", Args: "request sead"}))
	require.NoError(t, link.Send(at, caller, &Request{Kind: RadioCheck}))

	files := requestFiles(t, folder)
	require.Len(t, files, 2)
	assert.Equal(t, "request-1798000000123-1.txt", filepath.Base(files[0]))
	content, err := os.ReadFile(files[0])
	require.NoError(t, err)
	assert.Equal(t, "at=1798000000\nplayer=Viper | 1=2\nunit=16777300\ncallsign=hitman 1 1\nrequest=tasking\nkind=sead\nargs=request sead\nfreq=267.000\n", string(content))
}

func TestSendWithoutMission(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	link := NewLink(folder)
	require.ErrorIs(t, link.Send(time.Now(), Caller{}, &Request{}), ErrNoMission)

	path := filepath.Join(folder, missionFile)
	require.NoError(t, os.WriteFile(path, nil, fileMode))
	old := time.Now().Add(-2 * maxMissionAge)
	require.NoError(t, os.Chtimes(path, old, old))
	require.ErrorIs(t, link.Send(time.Now(), Caller{}, &Request{}), ErrNoMission)
	assert.Empty(t, requestFiles(t, folder))
}
