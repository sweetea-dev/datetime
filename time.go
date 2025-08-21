package datetime

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// NewTime creates a new Time instance
func NewTime(hour, minute, second, microsecond int, tzinfo *TimeZone) *Time {
	return &Time{
		hour:        hour,
		minute:      minute,
		second:      second,
		microsecond: microsecond,
		tzinfo:      tzinfo,
	}
}

// String returns string representation of Time
func (t *Time) String() string {
	if t.tzinfo != nil {
		return fmt.Sprintf("%02d:%02d:%02d.%06d%s",
			t.hour, t.minute, t.second, t.microsecond, t.tzinfo.name)
	}
	return fmt.Sprintf("%02d:%02d:%02d.%06d",
		t.hour, t.minute, t.second, t.microsecond)
}

// Hour returns the hour
func (t *Time) Hour() int { return t.hour }

// Minute returns the minute
func (t *Time) Minute() int { return t.minute }

// Second returns the second
func (t *Time) Second() int { return t.second }

// Microsecond returns the microsecond
func (t *Time) Microsecond() int { return t.microsecond }

// TzInfo returns the timezone info
func (t *Time) TzInfo() *TimeZone { return t.tzinfo }

// Replace returns a new Time with specified fields replaced
func (t *Time) Replace(hour, minute, second, microsecond *int, tzinfo *TimeZone) *Time {
	newHour := t.hour
	newMinute := t.minute
	newSecond := t.second
	newMicrosecond := t.microsecond
	newTzinfo := t.tzinfo
	
	if hour != nil {
		newHour = *hour
	}
	if minute != nil {
		newMinute = *minute
	}
	if second != nil {
		newSecond = *second
	}
	if microsecond != nil {
		newMicrosecond = *microsecond
	}
	if tzinfo != nil {
		newTzinfo = tzinfo
	}
	
	return NewTime(newHour, newMinute, newSecond, newMicrosecond, newTzinfo)
}

// Equal checks if two times are equal
func (t *Time) Equal(other *Time) bool {
	return t.hour == other.hour &&
		t.minute == other.minute &&
		t.second == other.second &&
		t.microsecond == other.microsecond
}

// Before checks if this time is before another time
func (t *Time) Before(other *Time) bool {
	if t.hour != other.hour {
		return t.hour < other.hour
	}
	if t.minute != other.minute {
		return t.minute < other.minute
	}
	if t.second != other.second {
		return t.second < other.second
	}
	return t.microsecond < other.microsecond
}

// After checks if this time is after another time
func (t *Time) After(other *Time) bool {
	return !t.Before(other) && !t.Equal(other)
}

// IsoFormat returns the time in ISO format (HH:MM:SS.ffffff)
func (t *Time) IsoFormat() string {
	if t.microsecond == 0 {
		return fmt.Sprintf("%02d:%02d:%02d", t.hour, t.minute, t.second)
	}
	return fmt.Sprintf("%02d:%02d:%02d.%06d", t.hour, t.minute, t.second, t.microsecond)
}

// StrfTime formats the time according to a format string
func (t *Time) StrfTime(format string) string {
	// Basic implementation of common format codes
	result := format
	result = replaceFormatCode(result, "%H", fmt.Sprintf("%02d", t.hour))
	result = replaceFormatCode(result, "%M", fmt.Sprintf("%02d", t.minute))
	result = replaceFormatCode(result, "%S", fmt.Sprintf("%02d", t.second))
	result = replaceFormatCode(result, "%f", fmt.Sprintf("%06d", t.microsecond))
	return result
}

// Time represents a time of day
type Time struct {
	hour        int       `json:"hour" gorm:"column:hour"`
	minute      int       `json:"minute" gorm:"column:minute"`
	second      int       `json:"second" gorm:"column:second"`
	microsecond int       `json:"microsecond" gorm:"column:microsecond"`
	tzinfo      *TimeZone `json:"tzinfo,omitempty" gorm:"-"`
}

// MarshalJSON implements json.Marshaler interface
func (t *Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"hour":        t.hour,
		"minute":      t.minute,
		"second":      t.second,
		"microsecond": t.microsecond,
		"tzinfo":      t.tzinfo,
	})
}

// UnmarshalJSON implements json.Unmarshaler interface
func (t *Time) UnmarshalJSON(data []byte) error {
	var temp struct {
		Hour        int       `json:"hour"`
		Minute      int       `json:"minute"`
		Second      int       `json:"second"`
		Microsecond int       `json:"microsecond"`
		Tzinfo      *TimeZone `json:"tzinfo"`
	}
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}
	t.hour = temp.Hour
	t.minute = temp.Minute
	t.second = temp.Second
	t.microsecond = temp.Microsecond
	t.tzinfo = temp.Tzinfo
	return nil
}

// Value implements driver.Valuer interface for database storage
func (t *Time) Value() (driver.Value, error) {
	if t == nil {
		return nil, nil
	}
	return t.IsoFormat(), nil
}

// Scan implements sql.Scanner interface for database retrieval
func (t *Time) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		t.hour = v.Hour()
		t.minute = v.Minute()
		t.second = v.Second()
		t.microsecond = v.Nanosecond() / 1000
	case string:
		// Parse time string format HH:MM:SS or HH:MM:SS.ffffff
		parsed, err := time.Parse("15:04:05.999999", v)
		if err != nil {
			parsed, err = time.Parse("15:04:05", v)
			if err != nil {
				return err
			}
		}
		t.hour = parsed.Hour()
		t.minute = parsed.Minute()
		t.second = parsed.Second()
		t.microsecond = parsed.Nanosecond() / 1000
	default:
		return fmt.Errorf("cannot scan %T into Time", value)
	}
	return nil
}

// helper function for string replacement
func replaceFormatCode(s, old, new string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		if i < len(s)-1 && s[i:i+2] == old {
			result += new
			i++ // skip next character
		} else {
			result += string(s[i])
		}
	}
	return result
}