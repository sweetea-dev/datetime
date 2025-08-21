package datetime_test

import (
	"encoding/json"
	"testing"
	"github.com/sweetea-dev/datetime"
)

// TestDateTimeJSON tests JSON marshaling and unmarshaling for DateTime
func TestDateTimeJSONMarshal(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)

	// Test marshaling
	data, err := json.Marshal(dt)
	if err != nil {
		t.Fatalf("Failed to marshal DateTime: %v", err)
	}

	// Test unmarshaling
	var dt2 datetime.DateTime
	err = json.Unmarshal(data, &dt2)
	if err != nil {
		t.Fatalf("Failed to unmarshal DateTime: %v", err)
	}

	if !dt.Equal(&dt2) {
		t.Errorf("DateTime mismatch after JSON round-trip: %v != %v", dt, dt2)
	}
}

// TestDateJSON tests JSON marshaling and unmarshaling for Date
func TestDateJSON(t *testing.T) {
	date := datetime.NewDate(2023, 12, 25)

	// Test marshaling
	data, err := json.Marshal(date)
	if err != nil {
		t.Fatalf("Failed to marshal Date: %v", err)
	}

	// Test unmarshaling
	var date2 datetime.Date
	err = json.Unmarshal(data, &date2)
	if err != nil {
		t.Fatalf("Failed to unmarshal Date: %v", err)
	}

	if !date.Equal(&date2) {
		t.Errorf("Date mismatch after JSON round-trip: %v != %v", date, date2)
	}
}

// TestTimeJSON tests JSON marshaling and unmarshaling for Time
func TestTimeJSON(t *testing.T) {
	time := datetime.NewTime(15, 30, 45, 123456, nil)

	// Test marshaling
	data, err := json.Marshal(time)
	if err != nil {
		t.Fatalf("Failed to marshal Time: %v", err)
	}

	// Test unmarshaling
	var time2 datetime.Time
	err = json.Unmarshal(data, &time2)
	if err != nil {
		t.Fatalf("Failed to unmarshal Time: %v", err)
	}

	if !time.Equal(&time2) {
		t.Errorf("Time mismatch after JSON round-trip: %v != %v", time, time2)
	}
}

// TestTimeDeltaJSON tests JSON marshaling and unmarshaling for TimeDelta
func TestTimeDeltaJSONMarshal(t *testing.T) {
	td := datetime.NewTimeDelta(5, 3661, 123456) // 5 days, 1 hour 1 minute 1 second, 123456 microseconds

	// Test marshaling
	data, err := json.Marshal(td)
	if err != nil {
		t.Fatalf("Failed to marshal TimeDelta: %v", err)
	}

	// Test unmarshaling
	var td2 datetime.TimeDelta
	err = json.Unmarshal(data, &td2)
	if err != nil {
		t.Fatalf("Failed to unmarshal TimeDelta: %v", err)
	}

	if !td.Equal(&td2) {
		t.Errorf("TimeDelta mismatch after JSON round-trip: %v != %v", td, td2)
	}
}

// TestTimeZoneJSON tests JSON marshaling and unmarshaling for TimeZone
func TestTimeZoneJSON(t *testing.T) {
	tz := datetime.NewFixedOffset("EST", -5, 0) // EST timezone

	// Test marshaling
	data, err := json.Marshal(tz)
	if err != nil {
		t.Fatalf("Failed to marshal TimeZone: %v", err)
	}

	// Test unmarshaling
	var tz2 datetime.TimeZone
	err = json.Unmarshal(data, &tz2)
	if err != nil {
		t.Fatalf("Failed to unmarshal TimeZone: %v", err)
	}

	if tz.Name() != tz2.Name() || tz.UtcOffset() != tz2.UtcOffset() {
		t.Errorf("TimeZone mismatch after JSON round-trip: %v != %v", tz, tz2)
	}
}

// TestDateTimeValue tests GORM Value interface for DateTime
func TestDateTimeGORMValue(t *testing.T) {
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)

	value, err := dt.Value()
	if err != nil {
		t.Fatalf("Failed to get DateTime value: %v", err)
	}

	expected := dt.IsoFormat()
	if value != expected {
		t.Errorf("DateTime value mismatch: got %v, expected %v", value, expected)
	}
}

// TestDateTimeScan tests GORM Scan interface for DateTime
func TestDateTimeScan(t *testing.T) {
	original := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	isoString := original.IsoFormat()

	var dt datetime.DateTime
	err := dt.Scan(isoString)
	if err != nil {
		t.Fatalf("Failed to scan DateTime: %v", err)
	}

	if !original.Equal(&dt) {
		t.Errorf("DateTime scan mismatch: got %v, expected %v", dt, original)
	}
}

// TestTimeDeltaValue tests GORM Value interface for TimeDelta
func TestTimeDeltaValue(t *testing.T) {
	td := datetime.NewTimeDelta(5, 3661, 123456)

	value, err := td.Value()
	if err != nil {
		t.Fatalf("Failed to get TimeDelta value: %v", err)
	}

	expected := td.TotalSeconds()
	if value != expected {
		t.Errorf("TimeDelta value mismatch: got %v, expected %v", value, expected)
	}
}

// TestTimeDeltaScan tests GORM Scan interface for TimeDelta
func TestTimeDeltaScan(t *testing.T) {
	original := datetime.NewTimeDelta(5, 3661, 0) // Note: microseconds will be lost in total seconds conversion
	totalSeconds := original.TotalSeconds()

	var td datetime.TimeDelta
	err := td.Scan(float64(totalSeconds))
	if err != nil {
		t.Fatalf("Failed to scan TimeDelta: %v", err)
	}

	// Check if the total seconds match (microseconds precision may be lost)
	if td.TotalSeconds() != totalSeconds {
		t.Errorf("TimeDelta scan mismatch: got %v total seconds, expected %v", td.TotalSeconds(), totalSeconds)
	}
}

// TestComplexJSONStructure tests JSON with nested datetime objects
func TestComplexJSONStructure(t *testing.T) {
	type Event struct {
		Name      string                `json:"name"`
		StartTime *datetime.DateTime  `json:"start_time"`
		EndTime   *datetime.DateTime  `json:"end_time"`
		Duration  *datetime.TimeDelta `json:"duration"`
	}

	startTime := datetime.NewDateTime(2023, 12, 25, 15, 30, 0, 0, nil)
	endTime := datetime.NewDateTime(2023, 12, 25, 17, 30, 0, 0, nil)
	duration := datetime.NewTimeDelta(0, 7200, 0) // 2 hours

	event := Event{
		Name:      "Christmas Party",
		StartTime: startTime,
		EndTime:   endTime,
		Duration:  duration,
	}

	// Test marshaling
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("Failed to marshal Event: %v", err)
	}

	// Test unmarshaling
	var event2 Event
	err = json.Unmarshal(data, &event2)
	if err != nil {
		t.Fatalf("Failed to unmarshal Event: %v", err)
	}

	if event.Name != event2.Name {
		t.Errorf("Event name mismatch: %v != %v", event.Name, event2.Name)
	}
	if !event.StartTime.Equal(event2.StartTime) {
		t.Errorf("Event start time mismatch: %v != %v", event.StartTime, event2.StartTime)
	}
	if !event.EndTime.Equal(event2.EndTime) {
		t.Errorf("Event end time mismatch: %v != %v", event.EndTime, event2.EndTime)
	}
	if !event.Duration.Equal(event2.Duration) {
		t.Errorf("Event duration mismatch: %v != %v", event.Duration, event2.Duration)
	}
}
