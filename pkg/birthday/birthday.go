package birthday

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// Event represents an upcoming birthday or anniversary event.
type Event struct {
	Name          string
	EventType     string
	BirthDate     time.Time
	NextDate      time.Time
	DateFormatted string
	Weekday       string
	Years         int
	DaysUntil     int
	Memo          string
}

var germanWeekdays = map[time.Weekday]string{
	time.Sunday:    "Sonntag",
	time.Monday:    "Montag",
	time.Tuesday:   "Dienstag",
	time.Wednesday: "Mittwoch",
	time.Thursday:  "Donnerstag",
	time.Friday:    "Freitag",
	time.Saturday:  "Samstag",
}

var germanMonths = map[time.Month]string{
	time.January:   "Januar",
	time.February:  "Februar",
	time.March:     "März",
	time.April:     "April",
	time.May:       "Mai",
	time.June:      "Juni",
	time.July:      "Juli",
	time.August:    "August",
	time.September: "September",
	time.October:   "Oktober",
	time.November:  "November",
	time.December:  "Dezember",
}

// GermanWeekday returns the German name of the weekday.
func GermanWeekday(wd time.Weekday) string {
	if name, ok := germanWeekdays[wd]; ok {
		return name
	}
	return wd.String()
}

// GermanMonth returns the German name of the month.
func GermanMonth(m time.Month) string {
	if name, ok := germanMonths[m]; ok {
		return name
	}
	return m.String()
}

// FormatGermanDateTime formats a time.Time as "02. Month YYYY, 15:04:05 Uhr".
func FormatGermanDateTime(t time.Time) string {
	monthName := GermanMonth(t.Month())
	return fmt.Sprintf("%02d. %s %d, %02d:%02d:%02d Uhr", t.Day(), monthName, t.Year(), t.Hour(), t.Minute(), t.Second())
}

// ParseCSVData reads birthday records from raw byte slice, decoding Windows-1252/ISO-8859-1 if needed.
func ParseCSVData(data []byte) ([][]string, error) {
	// Check if valid UTF-8, else decode from Windows-1252 / ISO-8859-1
	var reader io.Reader
	if utf8.Valid(data) {
		reader = bytes.NewReader(data)
	} else {
		reader = transform.NewReader(bytes.NewReader(data), charmap.Windows1252.NewDecoder())
	}

	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = -1 // Allow variable fields
	csvReader.TrimLeadingSpace = true
	csvReader.LazyQuotes = true

	return csvReader.ReadAll()
}

// LoadEventsFromFile loads raw event rows from a CSV file.
func LoadEventsFromFile(filePath string) ([][]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return ParseCSVData(data)
}

// ParseDate tries to parse a German date string such as "03.01.1916" or "03.01.16".
func ParseDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)
	layouts := []string{
		"02.01.2006",
		"2.1.2006",
		"02.01.06",
		"2.1.06",
		"2006-01-02",
		"02/01/2006",
	}

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, dateStr, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("ungültiges Datumsformat: %s", dateStr)
}

// NextEventDate calculates the next occurrence of a date relative to reference date (today).
func NextEventDate(birthDate, today time.Time) (nextDate time.Time, years int, daysUntil int) {
	// Normalize today to start of day
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	// Occurrence this year
	day := birthDate.Day()
	month := birthDate.Month()

	// Handle Feb 29 for non-leap years (use Feb 28 or Mar 1)
	candidateYear := todayStart.Year()
	nextDate = makeDate(candidateYear, month, day, today.Location())

	if nextDate.Before(todayStart) {
		candidateYear++
		nextDate = makeDate(candidateYear, month, day, today.Location())
	}

	years = candidateYear - birthDate.Year()
	// Calculate days difference
	daysUntil = int(nextDate.Sub(todayStart).Hours() / 24)

	return nextDate, years, daysUntil
}

func makeDate(year int, month time.Month, day int, loc *time.Location) time.Time {
	// In case of Feb 29 on non-leap year, time.Date normalizes Feb 29 -> Mar 1
	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}

// FilterUpcomingEvents parses CSV rows and returns events occurring within maxDays (e.g. 14 days).
func FilterUpcomingEvents(records [][]string, today time.Time, maxDays int) []Event {
	var events []Event

	if len(records) == 0 {
		return events
	}

	// Detect header
	startIndex := 0
	nameCol, eventCol, dateCol, memoCol := 0, 1, 2, 3

	// Check if first row is header
	if len(records) > 0 {
		firstRow := records[0]
		isHeader := false
		for i, col := range firstRow {
			colLower := strings.ToLower(strings.TrimSpace(col))
			if strings.Contains(colLower, "name") {
				nameCol = i
				isHeader = true
			} else if strings.Contains(colLower, "ereignis") {
				eventCol = i
				isHeader = true
			} else if strings.Contains(colLower, "datum") {
				dateCol = i
				isHeader = true
			} else if strings.Contains(colLower, "memo") {
				memoCol = i
				isHeader = true
			}
		}
		if isHeader {
			startIndex = 1
		}
	}

	for i := startIndex; i < len(records); i++ {
		row := records[i]
		if len(row) == 0 {
			continue
		}

		getName := func(col int) string {
			if col < len(row) {
				return strings.TrimSpace(row[col])
			}
			return ""
		}

		name := getName(nameCol)
		if name == "" {
			continue
		}

		eventType := getName(eventCol)
		if eventType == "" {
			eventType = "Geburtstag"
		}

		dateStr := getName(dateCol)
		if dateStr == "" {
			continue
		}

		birthDate, err := ParseDate(dateStr)
		if err != nil {
			continue
		}

		memo := getName(memoCol)

		nextDate, years, daysUntil := NextEventDate(birthDate, today)

		if daysUntil >= 0 && daysUntil <= maxDays {
			events = append(events, Event{
				Name:          name,
				EventType:     eventType,
				BirthDate:     birthDate,
				NextDate:      nextDate,
				DateFormatted: fmt.Sprintf("%02d.%02d.", nextDate.Day(), nextDate.Month()),
				Weekday:       GermanWeekday(nextDate.Weekday()),
				Years:         years,
				DaysUntil:     daysUntil,
				Memo:          memo,
			})
		}
	}

	// Sort events: primary by DaysUntil ascending, secondary by Name ascending
	sort.Slice(events, func(i, j int) bool {
		if events[i].DaysUntil != events[j].DaysUntil {
			return events[i].DaysUntil < events[j].DaysUntil
		}
		return events[i].Name < events[j].Name
	})

	return events
}
