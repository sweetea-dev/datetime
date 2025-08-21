package datetime_test

import (
	"testing"

	"github.com/sweetea-dev/datetime"
)

func TestNewDateTime(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)

	if dt.Year() != 2023 {
		t.Errorf("Expected year 2023, got %d", dt.Year())
	}
	if dt.Month() != 12 {
		t.Errorf("Expected month 12, got %d", dt.Month())
	}
	if dt.Day() != 25 {
		t.Errorf("Expected day 25, got %d", dt.Day())
	}
	if dt.Hour() != 15 {
		t.Errorf("Expected hour 15, got %d", dt.Hour())
	}
	if dt.Minute() != 30 {
		t.Errorf("Expected minute 30, got %d", dt.Minute())
	}
	if dt.Second() != 45 {
		t.Errorf("Expected second 45, got %d", dt.Second())
	}
	if dt.Microsecond() != 123456 {
		t.Errorf("Expected microsecond 123456, got %d", dt.Microsecond())
	}
}

func TestDateTimeString(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	expected := "2023-12-25 15:30:45.123456"
	if dt.String() != expected {
		t.Errorf("Expected %s, got %s", expected, dt.String())
	}
}

func TestDateTimeWithTimezone(t *testing.T) {
	tz := datetime.UTC()
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, tz)
	expected := "2023-12-25 15:30:45.000000UTC"
	if dt.String() != expected {
		t.Errorf("Expected %s, got %s", expected, dt.String())
	}
}

func TestDateTimeIsoFormat(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	expected := "2023-12-25T15:30:45.123456"
	if dt.IsoFormat() != expected {
		t.Errorf("Expected %s, got %s", expected, dt.IsoFormat())
	}

	// Test with timezone
	utc := datetime.UTC()
	dt2 := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, utc)
	expected2 := "2023-12-25T15:30:45+0000"
	if dt2.IsoFormat() != expected2 {
		t.Errorf("Expected %s, got %s", expected2, dt2.IsoFormat())
	}
}

func TestDateTimeAdd(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, nil)
	td := datetime.NewTimeDelta(1, 3600, 0) // 1 day and 1 hour

	result := dt.Add(td)

	if result.Day() != 26 {
		t.Errorf("Expected day 26, got %d", result.Day())
	}
	if result.Hour() != 16 {
		t.Errorf("Expected hour 16, got %d", result.Hour())
	}
}

func TestDateTimeSub(t *testing.T) {
	dt1 := datetime.NewDateTime(2023, 12, 26, 15, 30, 45, 0, nil)
	dt2 := datetime.NewDateTime(2023, 12, 25, 14, 30, 45, 0, nil)

	td := dt1.Sub(dt2)

	if td.Days() != 1 {
		t.Errorf("Expected 1 day, got %d", td.Days())
	}
	if td.Seconds() != 3600 {
		t.Errorf("Expected 3600 seconds, got %d", td.Seconds())
	}
}

func TestDateTimeEqual(t *testing.T) {
	dt1 := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	dt2 := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	dt3 := datetime.NewDateTime(2023, 12, 25, 15, 30, 46, 123456, nil)

	if !dt1.Equal(dt2) {
		t.Error("Expected dt1 to equal dt2")
	}
	if dt1.Equal(dt3) {
		t.Error("Expected dt1 to not equal dt3")
	}
}

func TestDateTimeBefore(t *testing.T) {
	dt1 := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, nil)
	dt2 := datetime.NewDateTime(2023, 12, 25, 15, 30, 46, 0, nil)

	if !dt1.Before(dt2) {
		t.Error("Expected dt1 to be before dt2")
	}
	if dt2.Before(dt1) {
		t.Error("Expected dt2 to not be before dt1")
	}
}

func TestDateTimeReplace(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	newYear := 2024
	newHour := 16

	newDt := dt.Replace(&newYear, nil, nil, &newHour, nil, nil, nil, nil)

	if newDt.Year() != 2024 {
		t.Errorf("Expected year 2024, got %d", newDt.Year())
	}
	if newDt.Hour() != 16 {
		t.Errorf("Expected hour 16, got %d", newDt.Hour())
	}
	if newDt.Month() != 12 {
		t.Errorf("Expected month to remain 12, got %d", newDt.Month())
	}
}

func TestNow(t *testing.T) {
	dt := datetime.Now()
	if dt == nil {
		t.Error("Now() returned nil")
	}
	if dt.Year() < 2023 {
		t.Errorf("Expected year >= 2023, got %d", dt.Year())
	}
}

func TestUtcNow(t *testing.T) {
	dt := datetime.UtcNow()
	if dt == nil {
		t.Error("UtcNow() returned nil")
	}
	if dt.TzInfo() == nil {
		t.Error("Expected timezone info for UTC")
	}
	if dt.TzInfo().Name() != "UTC" {
		t.Errorf("Expected UTC timezone, got %s", dt.TzInfo().Name())
	}
}

func TestDateTimeTimestamp(t *testing.T) {
	// Test with Unix epoch (1970-01-01 00:00:00 UTC)
	epoch := datetime.NewDateTime(1970, 1, 1, 0, 0, 0, 0, nil)
	if epoch.Timestamp() != 0 {
		t.Errorf("Expected timestamp 0 for epoch, got %d", epoch.Timestamp())
	}

	// Test with a known timestamp (2023-12-25 15:30:45 UTC = 1703518245)
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, nil)
	expected := int64(1703518245)
	if dt.Timestamp() != expected {
		t.Errorf("Expected timestamp %d, got %d", expected, dt.Timestamp())
	}

	// Test with microseconds (should be ignored in timestamp calculation)
	dtWithMicros := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	if dtWithMicros.Timestamp() != expected {
		t.Errorf("Expected timestamp %d (microseconds should be ignored), got %d", expected, dtWithMicros.Timestamp())
	}
}
