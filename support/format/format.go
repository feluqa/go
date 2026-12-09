package format

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ToString converts a value to the string form used by serialized Feluqa data.
func ToString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "1"
		}
		return ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(value)
	}
}

var dateFormats = map[string]string{"date": "Y-m-d", "datetime": "Y-m-d H:i:s", "time": "H:i"}

// ApplyKindFormat formats date, number, and money values for serialized display.
func ApplyKindFormat(kind string, meta map[string]any, value any, loc *time.Location) any {
	if value == nil || value == "" {
		return value
	}
	if layout, ok := dateFormats[kind]; ok {
		if format, ok := meta["format"].(string); ok {
			layout = format
		}

		return formatPHPDate(loc, value, layout)
	}
	switch kind {
	case "number":
		decimals, ok := meta["decimals"].(int)
		n, numeric := ToFloat(value)
		if ok && numeric {
			return NumberFormat(n, decimals)
		}
	case "money":
		currency, ok := meta["currency"].(string)
		n, numeric := ToFloat(value)
		if ok && numeric {
			return NumberFormat(n/100, 2) + " " + currency
		}
	}

	return value
}

// NumberFormat is PHP number_format(): half away from zero, "," thousands, "." decimals.
func NumberFormat(value float64, decimals int) string {
	factor := math.Pow(10, float64(decimals))
	rounded := math.Copysign(math.Round(math.Abs(value)*factor+1e-9), value) / factor
	text := strconv.FormatFloat(math.Abs(rounded), 'f', decimals, 64)
	whole, fraction, _ := strings.Cut(text, ".")
	var grouped strings.Builder
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	sign := ""
	if rounded < 0 {
		sign = "-"
	}
	if fraction == "" {
		return sign + grouped.String()
	}

	return sign + grouped.String() + "." + fraction
}

func ToFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f, err == nil
	}

	return 0, false
}

var dateTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999Z0700",
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999-0700",
	"2006-01-02 15:04:05.999999999 -0700",
}

var naiveLayouts = []string{
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
}

// parseMoment reads a value the way Carbon::parse does for the values panel
// records hold: a naive string is a wall clock in the app timezone, a value
// with an offset keeps its own, a time.Time is read in the app timezone.
func ParseMoment(loc *time.Location, value any) (time.Time, bool) {
	if loc == nil {
		loc = time.UTC
	}
	switch v := value.(type) {
	case time.Time:
		return v.In(loc), !v.IsZero()
	case *time.Time:
		if v == nil {
			return time.Time{}, false
		}
		return v.In(loc), true
	case string:
		text := strings.TrimSpace(v)
		for _, layout := range dateTimeLayouts {
			if t, err := time.Parse(layout, text); err == nil {
				return t.In(loc), true
			}
		}
		for _, layout := range naiveLayouts {
			if t, err := time.ParseInLocation(layout, text, loc); err == nil {
				return t, true
			}
		}
		for _, layout := range []string{"15:04:05", "15:04"} {
			if t, err := time.ParseInLocation(layout, text, loc); err == nil {
				now := time.Now().In(loc)
				return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc), true
			}
		}
	}

	return time.Time{}, false
}

// formatPHPDate is Carbon::parse($value)->format($format); unparseable values pass through.
func formatPHPDate(loc *time.Location, value any, format string) any {
	t, ok := ParseMoment(loc, value)
	if !ok {
		return value
	}

	return PHPDate(t, format)
}

// PHPDate formats t with a PHP date() format string.
func PHPDate(t time.Time, format string) string {
	var out strings.Builder
	runes := []rune(format)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		if ch == '\\' {
			if i+1 < len(runes) {
				i++
				out.WriteRune(runes[i])
			}
			continue
		}
		out.WriteString(phpToken(t, ch))
	}

	return out.String()
}

func phpToken(t time.Time, ch rune) string {
	_, offset := t.Zone()
	switch ch {
	case 'd':
		return fmt.Sprintf("%02d", t.Day())
	case 'D':
		return t.Weekday().String()[:3]
	case 'j':
		return strconv.Itoa(t.Day())
	case 'l':
		return t.Weekday().String()
	case 'N':
		return strconv.Itoa((int(t.Weekday())+6)%7 + 1)
	case 'S':
		return ordinalSuffix(t.Day())
	case 'w':
		return strconv.Itoa(int(t.Weekday()))
	case 'z':
		return strconv.Itoa(t.YearDay() - 1)
	case 'W':
		_, week := t.ISOWeek()
		return fmt.Sprintf("%02d", week)
	case 'F':
		return t.Month().String()
	case 'm':
		return fmt.Sprintf("%02d", int(t.Month()))
	case 'M':
		return t.Month().String()[:3]
	case 'n':
		return strconv.Itoa(int(t.Month()))
	case 't':
		return strconv.Itoa(time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day())
	case 'L':
		if y := t.Year(); (y%4 == 0 && y%100 != 0) || y%400 == 0 {
			return "1"
		}
		return "0"
	case 'o':
		year, _ := t.ISOWeek()
		return strconv.Itoa(year)
	case 'Y':
		return strconv.Itoa(t.Year())
	case 'y':
		return fmt.Sprintf("%02d", t.Year()%100)
	case 'a':
		return strings.ToLower(t.Format("PM"))
	case 'A':
		return t.Format("PM")
	case 'g':
		return t.Format("3")
	case 'G':
		return strconv.Itoa(t.Hour())
	case 'h':
		return t.Format("03")
	case 'H':
		return t.Format("15")
	case 'i':
		return t.Format("04")
	case 's':
		return t.Format("05")
	case 'u':
		return fmt.Sprintf("%06d", t.Nanosecond()/1000)
	case 'v':
		return fmt.Sprintf("%03d", t.Nanosecond()/1_000_000)
	case 'e':
		return t.Location().String()
	case 'O':
		return t.Format("-0700")
	case 'P':
		return t.Format("-07:00")
	case 'p':
		if offset == 0 {
			return "Z"
		}
		return t.Format("-07:00")
	case 'T':
		name, _ := t.Zone()
		return name
	case 'Z':
		return strconv.Itoa(offset)
	case 'U':
		return strconv.FormatInt(t.Unix(), 10)
	case 'c':
		return PHPDate(t, `Y-m-d\TH:i:sP`)
	case 'r':
		return PHPDate(t, "D, d M Y H:i:s O")
	}

	return string(ch)
}

func ordinalSuffix(day int) string {
	if day%100 >= 11 && day%100 <= 13 {
		return "th"
	}
	switch day % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	}

	return "th"
}
