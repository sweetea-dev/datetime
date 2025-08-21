package datetime

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TimeZone represents a timezone
type TimeZone struct {
	name   string    `json:"name" gorm:"column:name"`
	offset TimeDelta `json:"offset" gorm:"column:offset"` // offset from UTC
}

// NewTimeZone creates a new TimeZone instance
func NewTimeZone(name string, offset *TimeDelta) *TimeZone {
	return &TimeZone{
		name:   name,
		offset: *offset,
	}
}

// UTC returns the UTC timezone
func UTC() *TimeZone {
	return &TimeZone{
		name:   "UTC",
		offset: TimeDelta{0, 0, 0},
	}
}

// NewFixedOffset creates a timezone with a fixed offset from UTC
func NewFixedOffset(name string, hours, minutes int) *TimeZone {
	offsetSeconds := hours*3600 + minutes*60
	return &TimeZone{
		name:   name,
		offset: TimeDelta{0, offsetSeconds, 0},
	}
}

// String returns string representation of TimeZone
func (tz *TimeZone) String() string {
	return tz.name
}

// Name returns the timezone name
func (tz *TimeZone) Name() string {
	return tz.name
}

// Offset returns the timezone offset as TimeDelta
func (tz *TimeZone) Offset() *TimeDelta {
	return &tz.offset
}

// UtcOffset returns the UTC offset in seconds
func (tz *TimeZone) UtcOffset() int {
	return tz.offset.days*86400 + tz.offset.seconds
}

// FormatOffset returns the offset in +/-HHMM format
func (tz *TimeZone) FormatOffset() string {
	offsetSeconds := tz.UtcOffset()
	if offsetSeconds == 0 {
		return "+0000"
	}
	
	sign := "+"
	if offsetSeconds < 0 {
		sign = "-"
		offsetSeconds = -offsetSeconds
	}
	
	hours := offsetSeconds / 3600
	minutes := (offsetSeconds % 3600) / 60
	
	return fmt.Sprintf("%s%02d%02d", sign, hours, minutes)
}

// MarshalJSON implements json.Marshaler interface
func (tz *TimeZone) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"name":   tz.name,
		"offset": &tz.offset,
	})
}

// UnmarshalJSON implements json.Unmarshaler interface
func (tz *TimeZone) UnmarshalJSON(data []byte) error {
	var temp struct {
		Name   string    `json:"name"`
		Offset TimeDelta `json:"offset"`
	}
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}
	tz.name = temp.Name
	tz.offset = temp.Offset
	return nil
}

// Value implements driver.Valuer interface for GORM
func (tz *TimeZone) Value() (driver.Value, error) {
	if tz == nil {
		return nil, nil
	}
	data, err := json.Marshal(tz)
	return string(data), err
}

// Scan implements sql.Scanner interface for GORM
func (tz *TimeZone) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	switch v := value.(type) {
	case string:
		return json.Unmarshal([]byte(v), tz)
	case []byte:
		return json.Unmarshal(v, tz)
	default:
		return fmt.Errorf("cannot scan %T into TimeZone", value)
	}
}

// Common timezone instances
// Location returns a time.Location for this timezone
func (tz *TimeZone) Location() *time.Location {
	offsetSeconds := tz.offset.TotalSeconds()
	return time.FixedZone(tz.name, int(offsetSeconds))
}

// ParseTimeZone parses a timezone offset string like "+08:00" or "-05:00"
func ParseTimeZone(offsetStr string) (*TimeZone, error) {
	if len(offsetStr) < 3 {
		return nil, fmt.Errorf("invalid timezone offset: %s", offsetStr)
	}
	
	sign := 1
	if offsetStr[0] == '-' {
		sign = -1
	} else if offsetStr[0] != '+' {
		return nil, fmt.Errorf("invalid timezone offset sign: %s", offsetStr)
	}
	
	// Remove the sign
	offsetStr = offsetStr[1:]
	
	// Split hours and minutes
	parts := strings.Split(offsetStr, ":")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid timezone offset format: %s", offsetStr)
	}
	
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid hours in timezone offset: %s", parts[0])
	}
	
	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid minutes in timezone offset: %s", parts[1])
	}
	
	// Create timezone name
	name := fmt.Sprintf("UTC%+03d:%02d", sign*hours, minutes)
	
	return NewFixedOffset(name, sign*hours, sign*minutes), nil
}

var (
	// UTC timezone
	UTCTimeZone = UTC()
	
	// Common timezone offsets
	EST = NewFixedOffset("EST", -5, 0)  // Eastern Standard Time
	CST = NewFixedOffset("CST", -6, 0)  // Central Standard Time
	MST = NewFixedOffset("MST", -7, 0)  // Mountain Standard Time
	PST = NewFixedOffset("PST", -8, 0)  // Pacific Standard Time
	GMT = NewFixedOffset("GMT", 0, 0)   // Greenwich Mean Time
	CET = NewFixedOffset("CET", 1, 0)   // Central European Time
	JST = NewFixedOffset("JST", 9, 0)   // Japan Standard Time
)