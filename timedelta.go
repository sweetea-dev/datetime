package datetime

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// TimeDelta represents a duration, the difference between two dates or times
type TimeDelta struct {
	days         int `json:"days" gorm:"column:days"`
	seconds      int `json:"seconds" gorm:"column:seconds"`
	microseconds int `json:"microseconds" gorm:"column:microseconds"`
}

// NewTimeDelta creates a new TimeDelta instance
func NewTimeDelta(days, seconds, microseconds int) *TimeDelta {
	// Normalize the values
	td := &TimeDelta{
		days:         days,
		seconds:      seconds,
		microseconds: microseconds,
	}
	td.normalize()
	return td
}

// NewTimeDeltaFromWeeks creates a TimeDelta from weeks
func NewTimeDeltaFromWeeks(weeks int) *TimeDelta {
	return NewTimeDelta(weeks*7, 0, 0)
}

// NewTimeDeltaFromHours creates a TimeDelta from hours
func NewTimeDeltaFromHours(hours int) *TimeDelta {
	return NewTimeDelta(0, hours*3600, 0)
}

// NewTimeDeltaFromMinutes creates a TimeDelta from minutes
func NewTimeDeltaFromMinutes(minutes int) *TimeDelta {
	return NewTimeDelta(0, minutes*60, 0)
}

// NewTimeDeltaFromMilliseconds creates a TimeDelta from milliseconds
func NewTimeDeltaFromMilliseconds(milliseconds int) *TimeDelta {
	return NewTimeDelta(0, 0, milliseconds*1000)
}

// normalize adjusts the TimeDelta to ensure proper ranges
func (td *TimeDelta) normalize() {
	// Convert excess microseconds to seconds
	if td.microseconds >= 1000000 {
		extraSeconds := td.microseconds / 1000000
		td.seconds += extraSeconds
		td.microseconds %= 1000000
	} else if td.microseconds < 0 {
		extraSeconds := (-td.microseconds + 999999) / 1000000
		td.seconds -= extraSeconds
		td.microseconds += extraSeconds * 1000000
	}
	
	// Convert excess seconds to days
	if td.seconds >= 86400 {
		extraDays := td.seconds / 86400
		td.days += extraDays
		td.seconds %= 86400
	} else if td.seconds < 0 {
		extraDays := (-td.seconds + 86399) / 86400
		td.days -= extraDays
		td.seconds += extraDays * 86400
	}
}

// String returns string representation of TimeDelta
func (td *TimeDelta) String() string {
	if td.days == 0 {
		if td.microseconds == 0 {
			return fmt.Sprintf("%d:%02d:%02d", td.seconds/3600, (td.seconds%3600)/60, td.seconds%60)
		}
		return fmt.Sprintf("%d:%02d:%02d.%06d", td.seconds/3600, (td.seconds%3600)/60, td.seconds%60, td.microseconds)
	}
	
	if td.microseconds == 0 {
		return fmt.Sprintf("%d day%s, %d:%02d:%02d", 
			td.days, pluralSuffix(td.days), td.seconds/3600, (td.seconds%3600)/60, td.seconds%60)
	}
	return fmt.Sprintf("%d day%s, %d:%02d:%02d.%06d", 
		td.days, pluralSuffix(td.days), td.seconds/3600, (td.seconds%3600)/60, td.seconds%60, td.microseconds)
}

// helper function for plural suffix
func pluralSuffix(n int) string {
	if n == 1 || n == -1 {
		return ""
	}
	return "s"
}

// Days returns the days component
func (td *TimeDelta) Days() int { return td.days }

// Seconds returns the seconds component
func (td *TimeDelta) Seconds() int { return td.seconds }

// Microseconds returns the microseconds component
func (td *TimeDelta) Microseconds() int { return td.microseconds }

// TotalSeconds returns the total duration in seconds
func (td *TimeDelta) TotalSeconds() float64 {
	return float64(td.days)*86400 + float64(td.seconds) + float64(td.microseconds)/1000000
}

// Add adds two TimeDelta objects
func (td *TimeDelta) Add(other *TimeDelta) *TimeDelta {
	return NewTimeDelta(
		td.days+other.days,
		td.seconds+other.seconds,
		td.microseconds+other.microseconds,
	)
}

// Sub subtracts another TimeDelta
func (td *TimeDelta) Sub(other *TimeDelta) *TimeDelta {
	return NewTimeDelta(
		td.days-other.days,
		td.seconds-other.seconds,
		td.microseconds-other.microseconds,
	)
}

// Mul multiplies TimeDelta by a number
func (td *TimeDelta) Mul(factor float64) *TimeDelta {
	totalMicroseconds := float64(td.days)*86400*1000000 + float64(td.seconds)*1000000 + float64(td.microseconds)
	totalMicroseconds *= factor
	
	days := int(totalMicroseconds / (86400 * 1000000))
	remaining := int(totalMicroseconds) % (86400 * 1000000)
	seconds := remaining / 1000000
	microseconds := remaining % 1000000
	
	return NewTimeDelta(days, seconds, microseconds)
}

// Div divides TimeDelta by a number
func (td *TimeDelta) Div(divisor float64) *TimeDelta {
	if divisor == 0 {
		panic("division by zero")
	}
	return td.Mul(1.0 / divisor)
}

// Abs returns the absolute value of TimeDelta
func (td *TimeDelta) Abs() *TimeDelta {
	if td.days < 0 || (td.days == 0 && td.seconds < 0) || (td.days == 0 && td.seconds == 0 && td.microseconds < 0) {
		return NewTimeDelta(-td.days, -td.seconds, -td.microseconds)
	}
	return NewTimeDelta(td.days, td.seconds, td.microseconds)
}

// Equal checks if two TimeDelta objects are equal
func (td *TimeDelta) Equal(other *TimeDelta) bool {
	return td.days == other.days && td.seconds == other.seconds && td.microseconds == other.microseconds
}

// Less checks if this TimeDelta is less than another
func (td *TimeDelta) Less(other *TimeDelta) bool {
	if td.days != other.days {
		return td.days < other.days
	}
	if td.seconds != other.seconds {
		return td.seconds < other.seconds
	}
	return td.microseconds < other.microseconds
}

// Greater returns true if this TimeDelta is greater than other
func (td *TimeDelta) Greater(other *TimeDelta) bool {
	return !td.Less(other) && !td.Equal(other)
}

// MarshalJSON implements json.Marshaler interface
func (td *TimeDelta) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"days":         td.days,
		"seconds":      td.seconds,
		"microseconds": td.microseconds,
	})
}

// UnmarshalJSON implements json.Unmarshaler interface
func (td *TimeDelta) UnmarshalJSON(data []byte) error {
	var temp struct {
		Days         int `json:"days"`
		Seconds      int `json:"seconds"`
		Microseconds int `json:"microseconds"`
	}
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}
	td.days = temp.Days
	td.seconds = temp.Seconds
	td.microseconds = temp.Microseconds
	td.normalize()
	return nil
}

// Value implements driver.Valuer interface for GORM
func (td *TimeDelta) Value() (driver.Value, error) {
	if td == nil {
		return nil, nil
	}
	// Store as total seconds for database compatibility
	return td.TotalSeconds(), nil
}

// Scan implements sql.Scanner interface for GORM
func (td *TimeDelta) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	switch v := value.(type) {
	case float64:
		// Convert total seconds back to TimeDelta
		totalSeconds := int(v)
		days := totalSeconds / 86400
		seconds := totalSeconds % 86400
		td.days = days
		td.seconds = seconds
		td.microseconds = 0
	case int64:
		totalSeconds := int(v)
		days := totalSeconds / 86400
		seconds := totalSeconds % 86400
		td.days = days
		td.seconds = seconds
		td.microseconds = 0
	case string:
		// Try to parse as total seconds
		var totalSeconds float64
		if _, err := fmt.Sscanf(v, "%f", &totalSeconds); err != nil {
			return err
		}
		days := int(totalSeconds) / 86400
		seconds := int(totalSeconds) % 86400
		td.days = days
		td.seconds = seconds
		td.microseconds = 0
	default:
		return fmt.Errorf("cannot scan %T into TimeDelta", value)
	}
	return nil
}