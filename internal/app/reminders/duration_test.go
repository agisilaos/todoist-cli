package reminders

import (
	"math"
	"strconv"
	"testing"
)

func TestParseBeforeMinutesAllocations(t *testing.T) {
	for input, want := range map[string]int{
		"30": 30, "15m": 15, "1h30m": 90, "2 hours 5 minutes": 125,
		"15 MİNUTES": 15, "1h5MİNS": 65,
		"\u2003 1 HR\t30 MINS 30S30s ": 91,
	} {
		var got int
		var err error
		allocs := testing.AllocsPerRun(1000, func() {
			got, err = ParseBeforeMinutes(input)
		})
		if got != want || err != nil || allocs != 0 {
			t.Errorf("%q: got (%d, %v), %.1f allocations, want (%d, nil), zero allocations", input, got, err, allocs, want)
		}
	}
}

func BenchmarkParseBeforeMinutes(b *testing.B) {
	for _, input := range []string{"30", "15m", "1h30m", "2 hours 5 minutes", "30s30s", "1 HR 30 MINS"} {
		b.Run(input, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ParseBeforeMinutes(input)
			}
		})
	}
}

func TestParseBeforeMinutesBoundaries(t *testing.T) {
	max := strconv.Itoa(math.MaxInt)
	for _, tc := range []struct {
		input   string
		want    int
		message string
	}{
		{"1HrS\u20032MiN\f58S2s", 63, ""},
		{"1\u2003h", 0, "invalid duration: 1\u2003h"},
		{"1m 2", 0, "invalid duration: 1m 2"},
		{"0", 0, "duration must be positive"},
		{"0h", 0, "invalid duration: 0h"},
		{"000000000000000000000001m", 1, ""},
		{max + "m", math.MaxInt, ""},
		{max + "0", 0, "duration must be positive"},
		{max + "0x", 0, "invalid duration: " + max + "0x"},
		{max + "0s", 0, "duration is too large: " + max + "0s"},
		{max + "m1s", 0, "duration is too large: " + max + "m1s"},
		{max + "m1m", 0, "duration is too large: " + max + "m1m"},
	} {
		got, err := ParseBeforeMinutes(tc.input)
		if got != tc.want || (err == nil) != (tc.message == "") || (err != nil && err.Error() != tc.message) {
			t.Errorf("%q: got (%d, %v), want (%d, %q)", tc.input, got, err, tc.want, tc.message)
		}
	}
}
