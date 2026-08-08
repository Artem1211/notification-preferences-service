package evaluation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"notification-preferences-service/internal/preferences"
)

func TestIsInQuietHours_SameDayRange(t *testing.T) {
	qh := preferences.QuietHours{Start: "13:00", End: "18:00", Timezone: "UTC"}

	inside, err := isInQuietHours(qh, "2026-05-21T15:00:00Z")
	require.NoError(t, err)
	assert.True(t, inside)

	outside, err := isInQuietHours(qh, "2026-05-21T20:00:00Z")
	require.NoError(t, err)
	assert.False(t, outside)
}

func TestIsInQuietHours_WrapsAroundMidnight(t *testing.T) {
	qh := preferences.QuietHours{Start: "22:00", End: "08:00", Timezone: "UTC"}

	lateNight, err := isInQuietHours(qh, "2026-05-21T23:30:00Z")
	require.NoError(t, err)
	assert.True(t, lateNight)

	earlyMorning, err := isInQuietHours(qh, "2026-05-22T06:00:00Z")
	require.NoError(t, err)
	assert.True(t, earlyMorning)

	daytime, err := isInQuietHours(qh, "2026-05-21T12:00:00Z")
	require.NoError(t, err)
	assert.False(t, daytime)
}

func TestIsInQuietHours_RespectsTimezone(t *testing.T) {
	qh := preferences.QuietHours{Start: "22:00", End: "08:00", Timezone: "Europe/Kyiv"}

	inside, err := isInQuietHours(qh, "2026-05-21T21:30:00Z")
	require.NoError(t, err)
	assert.True(t, inside)
}
