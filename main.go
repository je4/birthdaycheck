package main

import (
	"flag"
	"time"

	"github.com/je4/birthdaycheck/pkg/ui"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
)

func main() {
	csvPath := flag.String("csv", "data/geburtstag.csv", "Pfad zur CSV-Datei mit Geburtstagen")
	maxDays := flag.Int("days", 14, "Anzahl der Tage im Voraus (Standard: 14)")
	flag.Parse()

	a := app.NewWithID("com.birthcheck.app")
	a.Settings().SetTheme(theme.LightTheme())

	cfg := ui.Config{
		AppTitle: "BirthCheck 3.6",
		CSVPath:  *csvPath,
		MaxDays:  *maxDays,
		Now:      time.Now(),
	}

	win := ui.BuildWindow(a, cfg)
	win.ShowAndRun()
}
