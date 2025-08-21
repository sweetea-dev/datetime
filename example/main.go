package main

import (
	"encoding/json"
	"fmt"
	stdtime "time"

	"github.com/sweetea-dev/datetime"
)

func main() {
	fmt.Println("=== Go DateTime Library Examples ===")
	fmt.Println()

	// 1. Creating DateTime objects
	fmt.Println("1. Creating DateTime objects:")
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	fmt.Printf("Custom DateTime: %s\n", dt.String())

	now := datetime.Now()
	fmt.Printf("Current time: %s\n", now.String())

	utcNow := datetime.UtcNow()
	fmt.Printf("Current UTC time: %s\n", utcNow.String())
	fmt.Println()

	// 2. Working with Date objects
	fmt.Println("2. Working with Date objects:")
	date := datetime.NewDate(2023, 12, 25)
	fmt.Printf("Christmas 2023: %s\n", date.String())

	today := datetime.Today()
	fmt.Printf("Today: %s\n", today.String())
	fmt.Printf("Weekday: %d (0=Sunday, 6=Saturday)\n", today.Weekday())
	fmt.Printf("ISO Weekday: %d (1=Monday, 7=Sunday)\n", today.IsoWeekday())
	fmt.Println()

	// 3. Working with Time objects
	fmt.Println("3. Working with Time objects:")
	time := datetime.NewTime(15, 30, 45, 123456, nil)
	fmt.Printf("Time: %s\n", time.String())
	fmt.Printf("ISO Format: %s\n", time.IsoFormat())
	fmt.Println()

	// 4. Working with TimeDelta
	fmt.Println("4. Working with TimeDelta:")
	td1 := datetime.NewTimeDelta(5, 3661, 123456)
	fmt.Printf("TimeDelta: %s\n", td1.String())
	fmt.Printf("Total seconds: %.6f\n", td1.TotalSeconds())

	tdWeeks := datetime.NewTimeDeltaFromWeeks(2)
	fmt.Printf("2 weeks: %s\n", tdWeeks.String())

	tdHours := datetime.NewTimeDeltaFromHours(25)
	fmt.Printf("25 hours: %s\n", tdHours.String())
	fmt.Println()

	// 5. DateTime arithmetic
	fmt.Println("5. DateTime arithmetic:")
	dt1 := datetime.NewDateTime(2023, 12, 25, 12, 0, 0, 0, nil)
	dt2 := datetime.NewDateTime(2023, 12, 26, 15, 30, 0, 0, nil)

	diff := dt2.Sub(dt1)
	fmt.Printf("Difference between %s and %s: %s\n", dt2.String(), dt1.String(), diff.String())

	future := dt1.Add(datetime.NewTimeDelta(7, 0, 0))
	fmt.Printf("One week after %s: %s\n", dt1.String(), future.String())
	fmt.Println()

	// 6. Formatting
	fmt.Println("6. Formatting:")
	dt3 := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	fmt.Printf("ISO Format: %s\n", dt3.IsoFormat())
	fmt.Printf("Custom format: %s\n", dt3.StrfTime("%Y-%m-%d %H:%M:%S"))
	fmt.Printf("Readable format: %s\n", dt3.StrfTime("%B %d, %Y at %I:%M %p"))
	fmt.Println()

	// 7. Parsing
	fmt.Println("7. Parsing:")
	parsed, err := datetime.StrpTime("2023-12-25 15:30:45", "%Y-%m-%d %H:%M:%S")
	if err != nil {
		fmt.Printf("Parse error: %v\n", err)
	} else {
		fmt.Printf("Parsed datetime: %s\n", parsed.String())
	}

	isoparsed, err := datetime.ParseISOFormat("2023-12-25T15:30:45.123456")
	if err != nil {
		fmt.Printf("ISO parse error: %v\n", err)
	} else {
		fmt.Printf("Parsed ISO datetime: %s\n", isoparsed.String())
	}
	fmt.Println()

	// 8. Timezones
	fmt.Println("8. Timezones:")
	utc := datetime.UTC()
	fmt.Printf("UTC timezone: %s\n", utc.String())

	est := datetime.NewFixedOffset("EST", -5, 0)
	fmt.Printf("EST timezone offset: %s\n", est.FormatOffset())

	dtWithTz := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, est)
	fmt.Printf("DateTime with timezone: %s\n", dtWithTz.String())
	fmt.Printf("ISO format with timezone: %s\n", dtWithTz.IsoFormat())
	fmt.Println()

	// 9. Comparisons
	fmt.Println("9. Comparisons:")
	dt4 := datetime.NewDateTime(2023, 12, 25, 12, 0, 0, 0, nil)
	dt5 := datetime.NewDateTime(2023, 12, 25, 15, 0, 0, 0, nil)

	fmt.Printf("%s == %s: %t\n", dt4.String(), dt5.String(), dt4.Equal(dt5))
	fmt.Printf("%s < %s: %t\n", dt4.String(), dt5.String(), dt4.Before(dt5))
	fmt.Printf("%s > %s: %t\n", dt4.String(), dt5.String(), dt4.After(dt5))
	fmt.Println()

	// 10. Replace functionality
	fmt.Println("10. Replace functionality:")
	original := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	newYear := 2024
	newHour := 20

	replaced := original.Replace(&newYear, nil, nil, &newHour, nil, nil, nil, nil)
	fmt.Printf("Original: %s\n", original.String())
	fmt.Printf("Replaced: %s\n", replaced.String())
	fmt.Println()

	// 11. Timestamp and FromTimestamp
	fmt.Println("11. Timestamp and FromTimestamp:")
	// Get current timestamp
	currentDt := datetime.Now()
	timestamp := currentDt.Timestamp()
	fmt.Printf("Current DateTime: %s\n", currentDt.String())
	fmt.Printf("Unix Timestamp: %d\n", timestamp)

	// Create DateTime from timestamp (naive)
	dtFromTimestamp := datetime.FromTimestamp(timestamp, nil)
	fmt.Printf("From timestamp (naive): %s\n", dtFromTimestamp.String())

	// Create DateTime from timestamp with timezone
	utcTz := datetime.UTC()
	dtFromTimestampUTC := datetime.FromTimestamp(timestamp, utcTz)
	fmt.Printf("From timestamp (UTC): %s\n", dtFromTimestampUTC.String())

	// Create DateTime from timestamp with EST timezone
	estTz := datetime.NewFixedOffset("EST", -5, 0)
	dtFromTimestampEST := datetime.FromTimestamp(timestamp, estTz)
	fmt.Printf("From timestamp (EST): %s\n", dtFromTimestampEST.String())

	// Demonstrate round-trip conversion
	stdTime := stdtime.Date(2023, 12, 25, 15, 30, 45, 0, stdtime.UTC)
	originalTimestamp := stdTime.Unix()
	roundTripDt := datetime.FromTimestamp(originalTimestamp, datetime.UTC())
	roundTripTimestamp := roundTripDt.Timestamp()
	fmt.Printf("\nRound-trip test (with UTC timezone):\n")
	fmt.Printf("Original timestamp: %d\n", originalTimestamp)
	fmt.Printf("DateTime from timestamp: %s\n", roundTripDt.String())
	fmt.Printf("Back to timestamp: %d\n", roundTripTimestamp)
	fmt.Printf("Timestamps match: %t\n", originalTimestamp == roundTripTimestamp)
	fmt.Println()

	fmt.Println("=== End of Examples ===")

	// JSON Serialization Demo
	fmt.Println("\n--- JSON Serialization Demo ---")
	demoJSONSerialization()

	// GORM Database Demo
	fmt.Println("\n--- GORM Database Demo ---")
	demoGORMUsage()
}

func demoJSONSerialization() {
	// Create a DateTime object
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	fmt.Printf("Original DateTime: %s\n", dt.String())

	// Serialize to JSON
	jsonData, err := json.Marshal(dt)
	if err != nil {
		fmt.Printf("JSON Marshal error: %v\n", err)
		return
	}
	fmt.Printf("JSON: %s\n", string(jsonData))

	// Deserialize from JSON
	var newDt datetime.DateTime
	err = json.Unmarshal(jsonData, &newDt)
	if err != nil {
		fmt.Printf("JSON Unmarshal error: %v\n", err)
		return
	}
	fmt.Printf("Deserialized DateTime: %s\n", newDt.String())

	// Test with Date object
	date := datetime.NewDate(2023, 12, 25)
	dateJSON, _ := json.Marshal(date)
	fmt.Printf("Date JSON: %s\n", string(dateJSON))

	// Test with Time object
	time := datetime.NewTime(15, 30, 45, 123456, nil)
	timeJSON, _ := json.Marshal(time)
	fmt.Printf("Time JSON: %s\n", string(timeJSON))

	// Test with TimeDelta object
	td := datetime.NewTimeDelta(5, 3661, 123456)
	tdJSON, _ := json.Marshal(td)
	fmt.Printf("TimeDelta JSON: %s\n", string(tdJSON))

	// Test with complex structure
	type Event struct {
		Name      string              `json:"name"`
		StartTime *datetime.DateTime  `json:"start_time"`
		EndTime   *datetime.DateTime  `json:"end_time"`
		Duration  *datetime.TimeDelta `json:"duration"`
	}

	event := Event{
		Name:      "Christmas Party",
		StartTime: dt,
		EndTime:   datetime.NewDateTime(2023, 12, 25, 18, 30, 0, 0, nil),
		Duration:  datetime.NewTimeDelta(0, 10800, 0), // 3 hours
	}

	eventJSON, _ := json.Marshal(event)
	fmt.Printf("Event JSON: %s\n", string(eventJSON))
}

func demoGORMUsage() {
	// This demonstrates how datetime types can be used with GORM
	// Note: This is a conceptual example - actual GORM usage would require
	// importing GORM and setting up a database connection

	fmt.Println("GORM Usage Example (Conceptual):")
	fmt.Println("")
	fmt.Println("type User struct {")
	fmt.Println("    ID        uint                `gorm:\"primaryKey\"`")
	fmt.Println("    Name      string              `gorm:\"size:100\"`")
	fmt.Println("    Birthday  *datetime.Date      `gorm:\"type:date\"`")
	fmt.Println("    CreatedAt *datetime.DateTime  `gorm:\"type:datetime\"`")
	fmt.Println("    UpdatedAt *datetime.DateTime  `gorm:\"type:datetime\"`")
	fmt.Println("}")
	fmt.Println("")
	fmt.Println("// Creating a user with datetime fields")
	fmt.Println("user := User{")
	fmt.Println("    Name:      \"John Doe\",")
	fmt.Println("    Birthday:  datetime.NewDate(1990, 5, 15),")
	fmt.Println("    CreatedAt: datetime.Now(),")
	fmt.Println("    UpdatedAt: datetime.Now(),")
	fmt.Println("}")
	fmt.Println("")
	fmt.Println("// GORM operations:")
	fmt.Println("// db.Create(&user)")
	fmt.Println("// db.First(&user, 1)")
	fmt.Println("// db.Save(&user)")
	fmt.Println("")

	// Demonstrate Value() and Scan() methods
	dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
	value, _ := dt.Value()
	fmt.Printf("DateTime.Value() result: %v\n", value)

	var newDt datetime.DateTime
	newDt.Scan(value)
	fmt.Printf("After Scan(): %s\n", newDt.String())

	td := datetime.NewTimeDelta(5, 3661, 123456)
	tdValue, _ := td.Value()
	fmt.Printf("TimeDelta.Value() result: %v seconds\n", tdValue)

	var newTd datetime.TimeDelta
	newTd.Scan(tdValue)
	fmt.Printf("After Scan(): %s\n", newTd.String())
}
