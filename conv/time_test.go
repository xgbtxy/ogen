package conv

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTimeRFC3339(t *testing.T) {
	// RFC 3339, section 5.6:
	//
	//	full-time = partial-time time-offset
	//	time-offset = "Z" / time-numoffset
	//
	// The offset is mandatory, so a bare partial-time is not a valid
	// representation of the "time" format defined by JSON Schema 2020-12.
	t.Run("Invalid", func(t *testing.T) {
		for _, input := range []string{
			"12:00:00",      // missing time-offset
			"12:00:00.123",  // missing time-offset
			"12:00:00+3:00", // time-numoffset requires a two-digit hour
		} {
			_, err := ToTime(input)
			require.Error(t, err, input)
		}
	})

	t.Run("Valid", func(t *testing.T) {
		v, err := ToTime("12:00:00+03:00")
		require.NoError(t, err)
		require.Equal(t, 12, v.Hour())
		require.Equal(t, 0, v.Minute())
		require.Equal(t, "12:00:00+03:00", TimeToString(v))

		v, err = ToTime("12:00:00Z")
		require.NoError(t, err)
		require.Equal(t, "12:00:00Z", TimeToString(v))
	})

	t.Run("Encode", func(t *testing.T) {
		require.Equal(t,
			"12:00:00Z",
			TimeToString(time.Date(0, 1, 1, 12, 0, 0, 0, time.UTC)),
		)
		require.Equal(t,
			"12:00:00+03:00",
			TimeToString(time.Date(0, 1, 1, 12, 0, 0, 0, time.FixedZone("", 3*60*60))),
		)
	})

	// Values with a zero offset are canonicalized to "Z", which denotes the
	// same instant.
	t.Run("RoundTrip", func(t *testing.T) {
		for _, input := range []string{
			"12:00:00Z",
			"12:00:00-07:00",
			"00:00:00+14:00",
		} {
			v, err := ToTime(input)
			require.NoError(t, err, input)
			require.Equal(t, input, TimeToString(v), input)
		}
	})
}
