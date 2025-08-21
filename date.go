package datetime

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// Date represents a date (year, month, day)
type Date struct {
	year  int        `json:"year" gorm:"column:year"`
	month time.Month `json:"month" gorm:"column:month"`
	day   int        `json:"day" gorm:"column:day"`
}

// NewDate creates a new Date instance
func NewDate(year, month, day int) *Date {
	return &Date{
		year:  year,
		month: time.Month(month),
		day:   day,
	}
}

// Today returns the current date
func Today() *Date {
	now := time.Now()
	return &Date{
		year:  now.Year(),
		month: now.Month(),
		day:   now.Day(),
	}
}

// String returns string representation of Date
func (d *Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.year, d.month, d.day)
}

// Year returns the year
func (d *Date) Year() int { return d.year }

// Month returns the month
func (d *Date) Month() int {
	return int(d.month)
}

// Day returns the day
func (d *Date) Day() int { return d.day }

// Weekday returns the day of the week (0=Monday, 6=Sunday)
func (d *Date) Weekday() int {
	t := time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC)
	return int(t.Weekday())
}

// IsoWeekday returns the day of the week (1=Monday, 7=Sunday)
func (d *Date) IsoWeekday() int {
	weekday := d.Weekday()
	if weekday == 0 {
		return 7 // Sunday
	}
	return weekday
}

// Replace returns a new Date with specified fields replaced
func (d *Date) Replace(year, month, day *int) *Date {
	newYear := d.year
	newMonth := int(d.month)
	newDay := d.day
	
	if year != nil {
		newYear = *year
	}
	if month != nil {
		newMonth = *month
	}
	if day != nil {
		newDay = *day
	}
	
	return NewDate(newYear, newMonth, newDay)
}

// Add adds a TimeDelta to the date
func (d *Date) Add(td *TimeDelta) *Date {
	t := time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC)
	t = t.AddDate(0, 0, td.days)
	t = t.Add(time.Duration(td.seconds) * time.Second)
	t = t.Add(time.Duration(td.microseconds) * time.Microsecond)
	
	return &Date{
		year:  t.Year(),
		month: t.Month(),
		day:   t.Day(),
	}
}

// Sub subtracts another date and returns a TimeDelta
func (d *Date) Sub(other *Date) *TimeDelta {
	t1 := time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(other.year, other.month, other.day, 0, 0, 0, 0, time.UTC)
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

// Equal checks if two dates are equal
func (d *Date) Equal(other *Date) bool {
	return d.year == other.year && d.month == other.month && d.day == other.day
}

// Before checks if this date is before another date
func (d *Date) Before(other *Date) bool {
	if d.year != other.year {
		return d.year < other.year
	}
	if d.month != other.month {
		return d.month < other.month
	}
	return d.day < other.day
}

// After checks if this date is after another date
func (d *Date) After(other *Date) bool {
	return !d.Before(other) && !d.Equal(other)
}

// IsoFormat returns the ISO 8601 formatted date string (YYYY-MM-DD)
func (d *Date) IsoFormat() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.year, d.month, d.day)
}

// MarshalJSON implements json.Marshaler interface
func (d *Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.IsoFormat())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (d *Date) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	
	parsed, err := time.Parse("2006-01-02", str)
	if err != nil {
		return err
	}
	
	d.year = parsed.Year()
			d.month = parsed.Month()
			d.day = parsed.Day()
	return nil
}

// Value implements driver.Valuer interface for GORM
func (d *Date) Value() (driver.Value, error) {
	if d == nil {
		return nil, nil
	}
	return d.IsoFormat(), nil
}

// Scan implements sql.Scanner interface for GORM
func (d *Date) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	switch v := value.(type) {
	case string:
		parsed, err := time.Parse("2006-01-02", v)
		if err != nil {
			return err
		}
		d.year = parsed.Year()
		d.month = parsed.Month()
		d.day = parsed.Day()
	case []byte:
		parsed, err := time.Parse("2006-01-02", string(v))
		if err != nil {
			return err
		}
		d.year = parsed.Year()
			d.month = parsed.Month()
			d.day = parsed.Day()
	case time.Time:
		d.year = v.Year()
		d.month = v.Month()
		d.day = v.Day()
	default:
		return fmt.Errorf("cannot scan %T into Date", value)
	}
	return nil
}