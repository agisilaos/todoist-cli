package reminders

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func ParseBeforeMinutes(value string) (int, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return 0, errors.New("duration is required")
	}
	total, seconds := 0, 0
	first := true
	for len(raw) > 0 {
		n, i := 0, 0
		for i < len(raw) && raw[i]-'0' <= 9 {
			n = n*10 + int(raw[i]-'0')
			i++
		}
		if i == 0 {
			return 0, fmt.Errorf("invalid duration: %s", value)
		}
		// Reparse potentially overflowing numbers, including long runs of leading zeros.
		var err error
		if i >= 19 || (strconv.IntSize == 32 && i >= 10) {
			n, err = strconv.Atoi(raw[:i])
		}
		if first && i == len(raw) {
			if err != nil || n == 0 {
				return 0, errors.New("duration must be positive")
			}
			return n, nil
		}
		first = false
		raw = raw[i:]
		for len(raw) > 0 && unitSpace(raw[0]) {
			raw = raw[1:]
		}
		if len(raw) == 0 {
			return 0, fmt.Errorf("invalid duration: %s", value)
		}
		unit := raw[0] | 0x20 // Fold ASCII unit letters to lowercase.
		raw = raw[1:]
		switch unit {
		case 'h':
			if n > math.MaxInt/60 {
				return 0, fmt.Errorf("duration is too large: %s", value)
			}
			n *= 60
			if len(raw) > 0 && raw[0] >= 'A' {
				raw = trimUnitSuffix(raw, "our", "r")
			}
		case 'm':
			if len(raw) > 0 && raw[0] >= 'A' {
				raw = trimUnitSuffix(raw, "inute", "in")
			}
		case 's':
			seconds += n % 60
			n = n/60 + seconds/60
			seconds %= 60
		default:
			return 0, fmt.Errorf("invalid duration: %s", value)
		}
		if err != nil || n > math.MaxInt-total {
			return 0, fmt.Errorf("duration is too large: %s", value)
		}
		total += n
		for len(raw) > 0 && raw[0] == ' ' {
			raw = raw[1:]
		}
		if len(raw) > 0 && raw[0]-'0' > 9 {
			raw = strings.TrimSpace(raw)
		}
	}
	// Todoist offsets use whole minutes. Round the complete duration up once.
	if seconds > 0 {
		if total == math.MaxInt {
			return 0, fmt.Errorf("duration is too large: %s", value)
		}
		total++
	}
	if total <= 0 {
		return 0, fmt.Errorf("invalid duration: %s", value)
	}
	return total, nil
}

// Inside a number-unit pair only ASCII regexp \s is allowed.
// Between pairs, TrimSpace also accepts Unicode whitespace.
func unitSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}

// Match longest first. Preserve Unicode lowercasing (e.g. MİNUTES)
// without allocating a lowercased copy of the duration.
func trimUnitSuffix(raw string, suffixes ...string) string {
next:
	for _, suffix := range suffixes {
		if len(raw) < len(suffix) {
			continue
		}
		rest := raw
		for i := 0; i < len(suffix); i++ {
			if len(rest) == 0 {
				continue next
			}
			if rest[0] < utf8.RuneSelf {
				if rest[0]|0x20 != suffix[i] {
					continue next
				}
				rest = rest[1:]
				continue
			}
			r, size := utf8.DecodeRuneInString(rest)
			if unicode.ToLower(r) != rune(suffix[i]) {
				continue next
			}
			rest = rest[size:]
		}
		raw = rest
		if len(raw) > 0 && raw[0]|0x20 == 's' {
			raw = raw[1:]
		}
		return raw
	}
	return raw
}

func ParseAtDate(value string) (string, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return "", errors.New("at datetime is required")
	}
	if _, err := time.Parse(time.RFC3339, raw); err == nil {
		return raw, nil
	}
	if t, err := time.Parse("2006-01-02 15:04", raw); err == nil {
		return t.Format("2006-01-02T15:04:05"), nil
	}
	if _, err := time.Parse("2006-01-02", raw); err == nil {
		return raw, nil
	}
	return "", fmt.Errorf("invalid datetime: %s", value)
}

func ValidateTimeChoice(before, at string) error {
	hasBefore := strings.TrimSpace(before) != ""
	hasAt := strings.TrimSpace(at) != ""
	if !hasBefore && !hasAt {
		return errors.New("must provide either --before or --at")
	}
	if hasBefore && hasAt {
		return errors.New("--before and --at are mutually exclusive")
	}
	return nil
}
