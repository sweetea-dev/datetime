package datetime_test

import (
	"testing"
	"github.com/sweetea-dev/datetime"
)

func TestNewTimeDelta(t *testing.T) {
	td := datetime.NewTimeDelta(5, 3661, 123456)

	if td.Days() != 5 {
		t.Errorf("Expected 5 days, got %d", td.Days())
	}
	// 3661 seconds = 1 hour, 1 minute, 1 second
	if td.Seconds() != 3661 {
		t.Errorf("Expected 3661 seconds, got %d", td.Seconds())
	}
	if td.Microseconds() != 123456 {
		t.Errorf("Expected 123456 microseconds, got %d", td.Microseconds())
	}
}

func TestTimeDeltaNormalization(t *testing.T) {
	// Test microsecond overflow
	td := datetime.NewTimeDelta(0, 0, 2000000) // 2 seconds worth of microseconds
	if td.Seconds() != 2 {
		t.Errorf("Expected 2 seconds after normalization, got %d", td.Seconds())
	}
	if td.Microseconds() != 0 {
		t.Errorf("Expected 0 microseconds after normalization, got %d", td.Microseconds())
	}
}

func TestTimeDeltaFromWeeks(t *testing.T) {
	td := datetime.NewTimeDeltaFromWeeks(2)
	if td.Days() != 14 {
		t.Errorf("Expected 14 days, got %d", td.Days())
	}
}

func TestTimeDeltaFromHours(t *testing.T) {
	td := datetime.NewTimeDeltaFromHours(25)
	if td.Days() != 1 {
		t.Errorf("Expected 1 day, got %d", td.Days())
	}
	if td.Seconds() != 3600 {
		t.Errorf("Expected 3600 seconds, got %d", td.Seconds())
	}
}

func TestTimeDeltaFromMinutes(t *testing.T) {
	td := datetime.NewTimeDeltaFromMinutes(90)
	if td.Seconds() != 5400 {
		t.Errorf("Expected 5400 seconds, got %d", td.Seconds())
	}
}

func TestTimeDeltaTotalSeconds(t *testing.T) {
	td := datetime.NewTimeDelta(1, 3661, 500000)
	expected := 86400.0 + 3661.0 + 0.5 // 1 day + 3661 seconds + 0.5 seconds
	if td.TotalSeconds() != expected {
		t.Errorf("Expected %f total seconds, got %f", expected, td.TotalSeconds())
	}
}

func TestTimeDeltaAdd(t *testing.T) {
	td1 := datetime.NewTimeDelta(1, 3600, 500000)
	td2 := datetime.NewTimeDelta(2, 1800, 250000)

	result := td1.Add(td2)

	if result.Days() != 3 {
		t.Errorf("Expected 3 days, got %d", result.Days())
	}
	if result.Seconds() != 5400 {
		t.Errorf("Expected 5400 seconds, got %d", result.Seconds())
	}
	if result.Microseconds() != 750000 {
		t.Errorf("Expected 750000 microseconds, got %d", result.Microseconds())
	}
}

func TestTimeDeltaSub(t *testing.T) {
	td1 := datetime.NewTimeDelta(5, 7200, 750000)
	td2 := datetime.NewTimeDelta(2, 3600, 250000)

	result := td1.Sub(td2)

	if result.Days() != 3 {
		t.Errorf("Expected 3 days, got %d", result.Days())
	}
	if result.Seconds() != 3600 {
		t.Errorf("Expected 3600 seconds, got %d", result.Seconds())
	}
	if result.Microseconds() != 500000 {
		t.Errorf("Expected 500000 microseconds, got %d", result.Microseconds())
	}
}

func TestTimeDeltaMul(t *testing.T) {
	td := datetime.NewTimeDelta(1, 3600, 500000)
	result := td.Mul(2.0)

	if result.Days() != 2 {
		t.Errorf("Expected 2 days, got %d", result.Days())
	}
	if result.Seconds() != 7201 {
		t.Errorf("Expected 7201 seconds, got %d", result.Seconds())
	}
}

func TestTimeDeltaDiv(t *testing.T) {
	td := datetime.NewTimeDelta(2, 7200, 0)
	result := td.Div(2.0)

	if result.Days() != 1 {
		t.Errorf("Expected 1 day, got %d", result.Days())
	}
	if result.Seconds() != 3600 {
		t.Errorf("Expected 3600 seconds, got %d", result.Seconds())
	}
}

func TestTimeDeltaAbs(t *testing.T) {
	td := datetime.NewTimeDelta(-2, -3600, -500000)
	result := td.Abs()

	if result.Days() != 2 {
		t.Errorf("Expected 2 days, got %d", result.Days())
	}
	if result.Seconds() != 3600 {
		t.Errorf("Expected 3600 seconds, got %d", result.Seconds())
	}
	if result.Microseconds() != 500000 {
		t.Errorf("Expected 500000 microseconds, got %d", result.Microseconds())
	}
}

func TestTimeDeltaEqual(t *testing.T) {
	td1 := datetime.NewTimeDelta(1, 3600, 500000)
	td2 := datetime.NewTimeDelta(1, 3600, 500000)
	td3 := datetime.NewTimeDelta(1, 3601, 500000)

	if !td1.Equal(td2) {
		t.Error("Expected td1 to equal td2")
	}
	if td1.Equal(td3) {
		t.Error("Expected td1 to not equal td3")
	}
}

func TestTimeDeltaLess(t *testing.T) {
	td1 := datetime.NewTimeDelta(1, 3600, 500000)
	td2 := datetime.NewTimeDelta(1, 3601, 500000)

	if !td1.Less(td2) {
		t.Error("Expected td1 to be less than td2")
	}
	if td2.Less(td1) {
		t.Error("Expected td2 to not be less than td1")
	}
}

func TestTimeDeltaString(t *testing.T) {
	td1 := datetime.NewTimeDelta(0, 3661, 0)
	expected1 := "1:01:01"
	if td1.String() != expected1 {
		t.Errorf("Expected %s, got %s", expected1, td1.String())
	}

	td2 := datetime.NewTimeDelta(2, 3661, 123456)
	expected2 := "2 days, 1:01:01.123456"
	if td2.String() != expected2 {
		t.Errorf("Expected %s, got %s", expected2, td2.String())
	}
}
