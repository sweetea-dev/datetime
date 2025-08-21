// Package datetime provides Python-like datetime functionality for Go
package datetime

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DateTime represents a date and time with optional timezone information
// Similar to Python's datetime.datetime
type DateTime struct {
	year        int        `json:"year" gorm:"column:year"`
	month       time.Month `json:"month" gorm:"column:month"`
	day         int        `json:"day" gorm:"column:day"`
	hour        int        `json:"hour" gorm:"column:hour"`
	minute      int        `json:"minute" gorm:"column:minute"`
	second      int        `json:"second" gorm:"column:second"`
	microsecond int        `json:"microsecond" gorm:"column:microsecond"`
	tzinfo      *TimeZone  `json:"tzinfo,omitempty" gorm:"-"`
}

// NewDateTime creates a new DateTime instance
func NewDateTime(year, month, day, hour, minute, second, microsecond int, tzinfo *TimeZone) *DateTime {
	return &DateTime{
		year:        year,
		month:       time.Month(month),
		day:         day,
		hour:        hour,
		minute:      minute,
		second:      second,
		microsecond: microsecond,
		tzinfo:      tzinfo,
	}
}

// Now returns the current local date and time
func Now() *DateTime {
	now := time.Now()
	return &DateTime{
		year:        now.Year(),
		month:       now.Month(),
		day:         now.Day(),
		hour:        now.Hour(),
		minute:      now.Minute(),
		second:      now.Second(),
		microsecond: now.Nanosecond() / 1000,
		tzinfo:      nil, // naive datetime
	}
}

// UtcNow returns the current UTC date and time
func UtcNow() *DateTime {
	now := time.Now().UTC()
	utc := &TimeZone{name: "UTC", offset: TimeDelta{0, 0, 0}}
	return &DateTime{
		year:        now.Year(),
		month:       now.Month(),
		day:         now.Day(),
		hour:        now.Hour(),
		minute:      now.Minute(),
		second:      now.Second(),
		microsecond: now.Nanosecond() / 1000,
		tzinfo:      utc,
	}
}

// String returns string representation of DateTime
func (dt *DateTime) String() string {
	if dt.tzinfo != nil {
		return fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d.%06d%s",
			dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond, dt.tzinfo.name)
	}
	return fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d.%06d",
		dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond)
}

// Year returns the year
func (dt *DateTime) Year() int { return dt.year }

// Month returns the month
func (dt *DateTime) Month() int { return int(dt.month) }

// Day returns the day
func (dt *DateTime) Day() int { return dt.day }

// Hour returns the hour
func (dt *DateTime) Hour() int { return dt.hour }

// Minute returns the minute
func (dt *DateTime) Minute() int { return dt.minute }

// Second returns the second
func (dt *DateTime) Second() int { return dt.second }

// Microsecond returns the microsecond
func (dt *DateTime) Microsecond() int { return dt.microsecond }

// TzInfo returns the timezone info
func (dt *DateTime) TzInfo() *TimeZone { return dt.tzinfo }

// Date returns the date part as a Date object
func (dt *DateTime) Date() *Date {
	return NewDate(dt.year, int(dt.month), dt.day)
}

// Time returns the time part as a Time object
func (dt *DateTime) Time() *Time {
	return NewTime(dt.hour, dt.minute, dt.second, dt.microsecond, dt.tzinfo)
}

// Replace returns a new DateTime with specified fields replaced
func (dt *DateTime) Replace(year, month, day, hour, minute, second, microsecond *int, tzinfo *TimeZone) *DateTime {
	newYear := dt.year
	newMonth := dt.month
	newDay := dt.day
	newHour := dt.hour
	newMinute := dt.minute
	newSecond := dt.second
	newMicrosecond := dt.microsecond
	newTzinfo := dt.tzinfo

	if year != nil {
		newYear = *year
	}
	if month != nil {
		newMonth = time.Month(*month)
	}
	if day != nil {
		newDay = *day
	}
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

	return NewDateTime(newYear, int(newMonth), newDay, newHour, newMinute, newSecond, newMicrosecond, newTzinfo)
}

// Add adds a TimeDelta to the datetime
func (dt *DateTime) Add(td *TimeDelta) *DateTime {
	t := time.Date(dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond*1000, time.UTC)
	t = t.AddDate(0, 0, td.days)
	t = t.Add(time.Duration(td.seconds) * time.Second)
	t = t.Add(time.Duration(td.microseconds) * time.Microsecond)

	return &DateTime{
		year:        t.Year(),
		month:       t.Month(),
		day:         t.Day(),
		hour:        t.Hour(),
		minute:      t.Minute(),
		second:      t.Second(),
		microsecond: t.Nanosecond() / 1000,
		tzinfo:      dt.tzinfo,
	}
}

// Sub subtracts another datetime and returns a TimeDelta
func (dt *DateTime) Sub(other *DateTime) *TimeDelta {
	t1 := time.Date(dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond*1000, time.UTC)
	t2 := time.Date(other.year, other.month, other.day, other.hour, other.minute, other.second, other.microsecond*1000, time.UTC)
	diff := t1.Sub(t2)

	days := int(diff.Hours() / 24)
	remaining := diff - time.Duration(days)*24*time.Hour
	seconds := int(remaining.Seconds())
	microseconds := int(remaining.Nanoseconds()/1000) % 1000000

	return &TimeDelta{
		days:         days,
		seconds:      seconds,
		microseconds: microseconds,
	}
}

// Equal checks if two datetimes are equal
func (dt *DateTime) Equal(other *DateTime) bool {
	return dt.year == other.year &&
		dt.month == other.month &&
		dt.day == other.day &&
		dt.hour == other.hour &&
		dt.minute == other.minute &&
		dt.second == other.second &&
		dt.microsecond == other.microsecond
}

// Before checks if this datetime is before another datetime
func (dt *DateTime) Before(other *DateTime) bool {
	if dt.year != other.year {
		return dt.year < other.year
	}
	if dt.month != other.month {
		return int(dt.month) < int(other.month)
	}
	if dt.day != other.day {
		return dt.day < other.day
	}
	if dt.hour != other.hour {
		return dt.hour < other.hour
	}
	if dt.minute != other.minute {
		return dt.minute < other.minute
	}
	if dt.second != other.second {
		return dt.second < other.second
	}
	return dt.microsecond < other.microsecond
}

// After checks if this datetime is after another datetime
func (dt *DateTime) After(other *DateTime) bool {
	return !dt.Before(other) && !dt.Equal(other)
}

// Weekday returns the day of the week (0=Monday, 6=Sunday)
func (dt *DateTime) Weekday() int {
	t := time.Date(dt.year, dt.month, dt.day, 0, 0, 0, 0, time.UTC)
	return int(t.Weekday())
}

// IsoWeekday returns the day of the week (1=Monday, 7=Sunday)
func (dt *DateTime) IsoWeekday() int {
	weekday := dt.Weekday()
	if weekday == 0 {
		return 7 // Sunday
	}
	return weekday
}

// IsoFormat returns the datetime in ISO format
func (dt *DateTime) IsoFormat() string {
	if dt.microsecond == 0 {
		if dt.tzinfo != nil {
			return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d%s",
				dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.tzinfo.FormatOffset())
		}
		return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d",
			dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second)
	}

	if dt.tzinfo != nil {
		return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%06d%s",
			dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond, dt.tzinfo.FormatOffset())
	}
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%06d",
		dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond)
}

// MarshalJSON implements json.Marshaler interface
func (dt *DateTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(dt.IsoFormat())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (dt *DateTime) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	parsed, err := ParseISOFormat(str)
	if err != nil {
		return err
	}

	*dt = *parsed
	return nil
}

// Value implements driver.Valuer interface for GORM
func (dt *DateTime) Value() (driver.Value, error) {
	if dt == nil {
		return nil, nil
	}
	return dt.IsoFormat(), nil
}

// Scan implements sql.Scanner interface for GORM
func (dt *DateTime) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case string:
		parsed, err := ParseISOFormat(v)
		if err != nil {
			return err
		}
		*dt = *parsed
	case []byte:
		parsed, err := ParseISOFormat(string(v))
		if err != nil {
			return err
		}
		*dt = *parsed
	case time.Time:
		dt.year = v.Year()
		dt.month = v.Month()
		dt.day = v.Day()
		dt.hour = v.Hour()
		dt.minute = v.Minute()
		dt.second = v.Second()
		dt.microsecond = v.Nanosecond() / 1000
		dt.tzinfo = nil
	default:
		return fmt.Errorf("cannot scan %T into DateTime", value)
	}
	return nil
}

// Timestamp returns the Unix timestamp (seconds since epoch)
func (dt *DateTime) Timestamp() int64 {
	t := time.Date(dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, dt.microsecond*1000, time.UTC)
	return t.Unix()
}

// FromTimestamp creates a DateTime from a Unix timestamp (seconds since epoch)
func FromTimestamp(timestamp int64, tzinfo *TimeZone) *DateTime {
	t := time.Unix(timestamp, 0)
	if tzinfo != nil {
		t = t.In(tzinfo.Location())
	}
	return &DateTime{
		year:        t.Year(),
		month:       t.Month(),
		day:         t.Day(),
		hour:        t.Hour(),
		minute:      t.Minute(),
		second:      t.Second(),
		microsecond: t.Nanosecond() / 1000,
		tzinfo:      tzinfo,
	}
}

// FromIsoFormat creates a DateTime from an ISO format string
// Supports formats like: "2023-12-25T15:30:45", "2023-12-25T15:30:45.123456", "2023-12-25T15:30:45+08:00"
func FromIsoFormat(isoString string) (*DateTime, error) {
	// Remove timezone info for parsing
	var tzinfo *TimeZone
	dateTimeStr := isoString
	
	// Check for timezone offset
	if strings.Contains(isoString, "+") || strings.LastIndex(isoString, "-") > 10 {
		// Find timezone part
		var offsetStr string
		if plusIdx := strings.LastIndex(isoString, "+"); plusIdx != -1 {
			offsetStr = isoString[plusIdx:]
			dateTimeStr = isoString[:plusIdx]
		} else if minusIdx := strings.LastIndex(isoString, "-"); minusIdx > 10 {
			offsetStr = isoString[minusIdx:]
			dateTimeStr = isoString[:minusIdx]
		}
		
		if offsetStr != "" {
			// Parse timezone offset
			if tz, err := ParseTimeZone(offsetStr); err == nil {
				tzinfo = tz
			}
		}
	}
	
	// Split date and time parts
	parts := strings.Split(dateTimeStr, "T")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid ISO format: %s", isoString)
	}
	
	// Parse date part
	dateParts := strings.Split(parts[0], "-")
	if len(dateParts) != 3 {
		return nil, fmt.Errorf("invalid date format: %s", parts[0])
	}
	
	year, err := strconv.Atoi(dateParts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid year: %s", dateParts[0])
	}
	
	month, err := strconv.Atoi(dateParts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid month: %s", dateParts[1])
	}
	
	day, err := strconv.Atoi(dateParts[2])
	if err != nil {
		return nil, fmt.Errorf("invalid day: %s", dateParts[2])
	}
	
	// Parse time part
	timePart := parts[1]
	microsecond := 0
	
	// Check for microseconds
	if strings.Contains(timePart, ".") {
		timeAndMicro := strings.Split(timePart, ".")
		timePart = timeAndMicro[0]
		if len(timeAndMicro[1]) > 0 {
			// Pad or truncate to 6 digits
			microStr := timeAndMicro[1]
			if len(microStr) > 6 {
				microStr = microStr[:6]
			} else {
				for len(microStr) < 6 {
					microStr += "0"
				}
			}
			microsecond, err = strconv.Atoi(microStr)
			if err != nil {
				return nil, fmt.Errorf("invalid microsecond: %s", timeAndMicro[1])
			}
		}
	}
	
	timeParts := strings.Split(timePart, ":")
	if len(timeParts) != 3 {
		return nil, fmt.Errorf("invalid time format: %s", timePart)
	}
	
	hour, err := strconv.Atoi(timeParts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid hour: %s", timeParts[0])
	}
	
	minute, err := strconv.Atoi(timeParts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid minute: %s", timeParts[1])
	}
	
	second, err := strconv.Atoi(timeParts[2])
	if err != nil {
		return nil, fmt.Errorf("invalid second: %s", timeParts[2])
	}
	
	return NewDateTime(year, month, day, hour, minute, second, microsecond, tzinfo), nil
}
