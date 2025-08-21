package datetime

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// StrfTime formats the datetime according to a format string
// Supports common Python strftime format codes
func (dt *DateTime) StrfTime(format string) string {
	result := format

	// Year
	result = replaceFormatCode(result, "%Y", fmt.Sprintf("%04d", dt.year))
	result = replaceFormatCode(result, "%y", fmt.Sprintf("%02d", dt.year%100))

	// Month
	result = replaceFormatCode(result, "%m", fmt.Sprintf("%02d", dt.month))
	result = replaceFormatCode(result, "%B", getMonthName(int(dt.month)))
	result = replaceFormatCode(result, "%b", getMonthAbbr(int(dt.month)))

	// Day
	result = replaceFormatCode(result, "%d", fmt.Sprintf("%02d", dt.day))
	result = replaceFormatCode(result, "%A", getWeekdayName(dt.Weekday()))
	result = replaceFormatCode(result, "%a", getWeekdayAbbr(dt.Weekday()))

	// Hour
	result = replaceFormatCode(result, "%H", fmt.Sprintf("%02d", dt.hour))
	result = replaceFormatCode(result, "%I", fmt.Sprintf("%02d", get12Hour(dt.hour)))
	result = replaceFormatCode(result, "%p", getAMPM(dt.hour))

	// Minute and Second
	result = replaceFormatCode(result, "%M", fmt.Sprintf("%02d", dt.minute))
	result = replaceFormatCode(result, "%S", fmt.Sprintf("%02d", dt.second))
	result = replaceFormatCode(result, "%f", fmt.Sprintf("%06d", dt.microsecond))

	// Timezone
	if dt.tzinfo != nil {
		result = replaceFormatCode(result, "%z", dt.tzinfo.FormatOffset())
		result = replaceFormatCode(result, "%Z", dt.tzinfo.Name())
	}

	return result
}

// StrpTime parses a string to create a DateTime object
// Basic implementation for common formats
func StrpTime(dateString, format string) (*DateTime, error) {
	// Convert Python format to regex pattern
	pattern := format
	pattern = strings.ReplaceAll(pattern, "%Y", `(\d{4})`)
	pattern = strings.ReplaceAll(pattern, "%m", `(\d{1,2})`)
	pattern = strings.ReplaceAll(pattern, "%d", `(\d{1,2})`)
	pattern = strings.ReplaceAll(pattern, "%H", `(\d{1,2})`)
	pattern = strings.ReplaceAll(pattern, "%M", `(\d{1,2})`)
	pattern = strings.ReplaceAll(pattern, "%S", `(\d{1,2})`)
	pattern = strings.ReplaceAll(pattern, "%f", `(\d{1,6})`)

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid format pattern: %v", err)
	}

	matches := re.FindStringSubmatch(dateString)
	if matches == nil {
		return nil, fmt.Errorf("string does not match format")
	}

	// Extract values based on format
	year, month, day := 1900, 1, 1
	hour, minute, second, microsecond := 0, 0, 0, 0

	matchIndex := 1
	formatParts := strings.Split(format, "%")

	for i, part := range formatParts {
		if i == 0 {
			continue
		}

		if len(part) == 0 {
			continue
		}

		code := string(part[0])
		if matchIndex < len(matches) {
			value, _ := strconv.Atoi(matches[matchIndex])

			switch code {
			case "Y":
				year = value
			case "m":
				month = value
			case "d":
				day = value
			case "H":
				hour = value
			case "M":
				minute = value
			case "S":
				second = value
			case "f":
				// Pad microseconds to 6 digits
				microsecondStr := matches[matchIndex]
				for len(microsecondStr) < 6 {
					microsecondStr += "0"
				}
				microsecond, _ = strconv.Atoi(microsecondStr[:6])
			}
			matchIndex++
		}
	}

	return NewDateTime(year, month, day, hour, minute, second, microsecond, nil), nil
}

// ParseISOFormat parses ISO format datetime strings
func ParseISOFormat(isoString string) (*DateTime, error) {
	// Handle different ISO format variations
	patterns := []string{
		"%Y-%m-%dT%H:%M:%S.%f",
		"%Y-%m-%dT%H:%M:%S",
		"%Y-%m-%d %H:%M:%S.%f",
		"%Y-%m-%d %H:%M:%S",
		"%Y-%m-%d",
	}

	for _, pattern := range patterns {
		if dt, err := StrpTime(isoString, pattern); err == nil {
			return dt, nil
		}
	}

	return nil, fmt.Errorf("unable to parse ISO format: %s", isoString)
}

// Helper functions

func getMonthName(month int) string {
	months := []string{
		"", "January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}
	if month >= 1 && month <= 12 {
		return months[month]
	}
	return ""
}

func getMonthAbbr(month int) string {
	months := []string{
		"", "Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	}
	if month >= 1 && month <= 12 {
		return months[month]
	}
	return ""
}

func getWeekdayName(weekday int) string {
	weekdays := []string{
		"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
	}
	if weekday >= 0 && weekday <= 6 {
		return weekdays[weekday]
	}
	return ""
}

func getWeekdayAbbr(weekday int) string {
	weekdays := []string{
		"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat",
	}
	if weekday >= 0 && weekday <= 6 {
		return weekdays[weekday]
	}
	return ""
}

func get12Hour(hour int) int {
	if hour == 0 {
		return 12
	}
	if hour > 12 {
		return hour - 12
	}
	return hour
}

func getAMPM(hour int) string {
	if hour < 12 {
		return "AM"
	}
	return "PM"
}
