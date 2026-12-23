package birthday

import (
	"testing"
	"time"
)

func TestNextEventDate(t *testing.T) {
	loc := time.Local
	// Reference date: 23.12.2026
	today := time.Date(2026, time.December, 23, 10, 0, 0, 0, loc)

	// Kurt Enge born 03.01.1916 -> next is 03.01.2027 (11 days, 111 years)
	birthDate := time.Date(1916, time.January, 3, 0, 0, 0, 0, loc)
	nextDate, years, daysUntil := NextEventDate(birthDate, today)

	if daysUntil != 11 {
		t.Errorf("expected 11 days, got %d", daysUntil)
	}
	if years != 111 {
		t.Errorf("expected 111 years, got %d", years)
	}
	if nextDate.Year() != 2027 || nextDate.Month() != time.January || nextDate.Day() != 3 {
		t.Errorf("unexpected nextDate: %v", nextDate)
	}

	// Birthday today: 23.12.1990 -> next is 23.12.2026 (0 days, 36 years)
	birthToday := time.Date(1990, time.December, 23, 0, 0, 0, 0, loc)
	nextDateToday, yearsToday, daysToday := NextEventDate(birthToday, today)
	if daysToday != 0 {
		t.Errorf("expected 0 days, got %d", daysToday)
	}
	if yearsToday != 36 {
		t.Errorf("expected 36 years, got %d", yearsToday)
	}
	if nextDateToday.Year() != 2026 {
		t.Errorf("expected 2026, got %d", nextDateToday.Year())
	}

	// Birthday yesterday: 22.12.1990 -> next is 22.12.2027 (364 days, 37 years)
	birthYesterday := time.Date(1990, time.December, 22, 0, 0, 0, 0, loc)
	_, yearsYesterday, daysYesterday := NextEventDate(birthYesterday, today)
	if daysYesterday != 364 {
		t.Errorf("expected 364 days, got %d", daysYesterday)
	}
	if yearsYesterday != 37 {
		t.Errorf("expected 37 years, got %d", yearsYesterday)
	}
}

func TestGermanFormatting(t *testing.T) {
	wd := GermanWeekday(time.Sunday)
	if wd != "Sonntag" {
		t.Errorf("expected Sonntag, got %s", wd)
	}

	m := GermanMonth(time.December)
	if m != "Dezember" {
		t.Errorf("expected Dezember, got %s", m)
	}

	sampleTime := time.Date(2026, time.December, 23, 9, 52, 55, 0, time.Local)
	formatted := FormatGermanDateTime(sampleTime)
	expected := "23. Dezember 2026, 09:52:55 Uhr"
	if formatted != expected {
		t.Errorf("expected %q, got %q", expected, formatted)
	}
}

func TestFilterUpcomingEventsWithRealCSV(t *testing.T) {
	records, err := LoadEventsFromFile("../../data/geburtstag.csv")
	if err != nil {
		// try with ./data/geburtstag.csv
		records, err = LoadEventsFromFile("../../data/geburtstag.csv")
		if err != nil {
			records, err = LoadEventsFromFile("data/geburtstag.csv")
		}
	}
	if err != nil {
		t.Fatalf("failed to load csv: %v", err)
	}

	// Reference date: 2026-12-23 (same as screenshot)
	today := time.Date(2026, time.December, 23, 9, 52, 55, 0, time.Local)
	events := FilterUpcomingEvents(records, today, 14)

	if len(events) != 2 {
		t.Fatalf("expected 2 events as in screenshot, got %d", len(events))
	}

	// First event: Enge Kurt
	if events[0].Name != "Enge Kurt" {
		t.Errorf("expected Enge Kurt, got %s", events[0].Name)
	}
	if events[0].EventType != "Geburtstag" {
		t.Errorf("expected Geburtstag, got %s", events[0].EventType)
	}
	if events[0].DateFormatted != "03.01." {
		t.Errorf("expected 03.01., got %s", events[0].DateFormatted)
	}
	if events[0].Weekday != "Sonntag" {
		t.Errorf("expected Sonntag, got %s", events[0].Weekday)
	}
	if events[0].Years != 111 {
		t.Errorf("expected 111, got %d", events[0].Years)
	}
	if events[0].DaysUntil != 11 {
		t.Errorf("expected 11, got %d", events[0].DaysUntil)
	}

	// Second event: Homayoun Chaneh
	if events[1].Name != "Homayoun Chaneh" {
		t.Errorf("expected Homayoun Chaneh, got %s", events[1].Name)
	}
	if events[1].Years != 85 {
		t.Errorf("expected 85, got %d", events[1].Years)
	}
	if events[1].DaysUntil != 11 {
		t.Errorf("expected 11, got %d", events[1].DaysUntil)
	}
}
