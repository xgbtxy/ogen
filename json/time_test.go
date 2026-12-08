package json

import (
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"
)

func BenchmarkEncodeTimeLayout(b *testing.B) {
	t := time.Now()
	e := jx.GetEncoder()
	// Preallocate internal buffer.
	EncodeTimeFormat(e, t, time.RFC3339)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		e.Reset()
		EncodeTimeFormat(e, t, time.RFC3339)
	}
}

func BenchmarkEncodeDuration(b *testing.B) {
	t := time.Nanosecond +
		time.Microsecond +
		time.Millisecond +
		time.Second +
		time.Minute +
		time.Hour

	e := jx.GetEncoder()
	// Preallocate internal buffer.
	EncodeDuration(e, t)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		e.Reset()
		EncodeDuration(e, t)
	}
}

func TestTimeRFC3339(t *testing.T) {
	// RFC 3339, section 5.6:
	//
	//	full-time = partial-time time-offset
	//	time-offset = "Z" / time-numoffset
	//
	// The offset is mandatory, so a bare partial-time is not a valid
	// representation of the "time" format defined by JSON Schema 2020-12.
	invalid := []string{
		"12:00:00",      // missing time-offset
		"12:00:00.123",  // missing time-offset
		"12:00:00+3:00", // time-numoffset requires a two-digit hour
	}
	for _, input := range invalid {
		t.Run("invalid/"+input, func(t *testing.T) {
			_, err := DecodeTime(jx.DecodeStr(strconv.Quote(input)))
			require.Error(t, err)
		})
	}

	valid := []string{
		"12:00:00Z",
		"12:00:00+00:00",
		"12:00:00-07:00",
		"12:00:00.123Z",
		"12:00:00.123456789+03:30",
	}
	for _, input := range valid {
		t.Run("valid/"+input, func(t *testing.T) {
			_, err := DecodeTime(jx.DecodeStr(strconv.Quote(input)))
			require.NoError(t, err)
		})
	}

	// Values with a zero offset are canonicalized to "Z", which denotes the
	// same instant. Sub-second digits are dropped by the layout, as for
	// "date-time". Go's time.Parse rejects lower-case "z" and leap seconds
	// (":60"), which RFC 3339 permits; supporting them requires a custom
	// parser and is out of scope here.
	t.Run("RoundTrip", func(t *testing.T) {
		for _, input := range []string{
			"12:00:00Z",
			"12:00:00-07:00",
			"00:00:00+14:00",
		} {
			v, err := DecodeTime(jx.DecodeStr(strconv.Quote(input)))
			require.NoError(t, err, input)

			e := jx.GetEncoder()
			EncodeTime(e, v)
			require.Equal(t, strconv.Quote(input), e.String(), input)
		}
	})
}

func TestEncodeTimeRFC3339(t *testing.T) {
	t.Run("UTC", func(t *testing.T) {
		e := jx.GetEncoder()
		EncodeTime(e, time.Date(0, 1, 1, 12, 0, 0, 0, time.UTC))
		require.Equal(t, `"12:00:00Z"`, e.String())
	})
	t.Run("Offset", func(t *testing.T) {
		e := jx.GetEncoder()
		EncodeTime(e, time.Date(0, 1, 1, 12, 0, 0, 0, time.FixedZone("", 3*60*60)))
		require.Equal(t, `"12:00:00+03:00"`, e.String())
	})
}

func TestEncodeDuration(t *testing.T) {
	tests := []time.Duration{
		0,
		10,
		time.Nanosecond,
		time.Microsecond,
		time.Millisecond,
		time.Second,
		time.Minute,
		time.Hour,
		time.Nanosecond +
			time.Microsecond +
			time.Millisecond +
			time.Second +
			time.Minute +
			time.Hour,
		// Tests from stdlib.
		1100 * time.Nanosecond,
		2200 * time.Microsecond,
		3300 * time.Millisecond,
		4*time.Minute + 5*time.Second,
		4*time.Minute + 5001*time.Millisecond,
		5*time.Hour + 6*time.Minute + 7001*time.Millisecond,
		8*time.Minute + 1*time.Nanosecond,
		1<<63 - 1,
		-1 << 63,
	}
	for _, tt := range tests {
		expected := tt.String()
		t.Run(expected, func(t *testing.T) {
			e := jx.GetEncoder()
			EncodeDuration(e, tt)
			require.Equal(t, strconv.Quote(tt.String()), e.String())
		})
	}
}
