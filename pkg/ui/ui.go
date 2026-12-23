package ui

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/je4/birthdaycheck/pkg/birthday"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Config holds configuration for the BirthCheck UI.
type Config struct {
	AppTitle string
	CSVPath  string
	MaxDays  int
	Now      time.Time
}

// DefaultConfig returns default settings.
func DefaultConfig() Config {
	return Config{
		AppTitle: "BirthCheck 3.6",
		CSVPath:  "data/geburtstag.csv",
		MaxDays:  14,
		Now:      time.Now(),
	}
}

// BuildWindow sets up and returns the main window for the application.
func BuildWindow(app fyne.App, cfg Config) fyne.Window {
	win := app.NewWindow(cfg.AppTitle)
	win.Resize(fyne.NewSize(580, 260))
	win.CenterOnScreen()

	// Load records
	records, err := birthday.LoadEventsFromFile(cfg.CSVPath)
	if err != nil {
		// Try fallback relative to executable or alternative paths
		altPaths := []string{
			"geburtstag.csv",
			filepath.Join("data", "geburtstag.csv"),
			filepath.Join("..", "data", "geburtstag.csv"),
		}
		for _, alt := range altPaths {
			if r, e := birthday.LoadEventsFromFile(alt); e == nil {
				records = r
				err = nil
				break
			}
		}
	}

	var events []birthday.Event
	statusText := ""

	if err != nil {
		statusText = fmt.Sprintf("Fehler beim Laden der CSV: %v", err)
	} else {
		events = birthday.FilterUpcomingEvents(records, cfg.Now, cfg.MaxDays)
		if len(events) == 1 {
			statusText = "1 Ereignis gefunden"
		} else {
			statusText = fmt.Sprintf("%d Ereignisse gefunden", len(events))
		}
	}

	// Status bar widgets
	statusLabel := widget.NewLabel(statusText)
	timeLabel := widget.NewLabel(birthday.FormatGermanDateTime(cfg.Now))

	// Live clock updater
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for t := range ticker.C {
			text := birthday.FormatGermanDateTime(t)
			fyne.Do(func() {
				timeLabel.SetText(text)
			})
		}
	}()

	statusBar := container.NewVBox(
		widget.NewSeparator(),
		container.NewBorder(nil, nil, statusLabel, timeLabel),
	)

	// Columns configuration: Name, Ereignis, Datum, Tag, Jahre, Tage
	// Table widget for display
	colTitles := []string{"Name", "Ereignis", "Datum", "Tag", "Jahre", "Tage"}
	colWidths := []float32{160, 110, 65, 85, 50, 45}

	table := widget.NewTable(
		func() (int, int) {
			return len(events), len(colTitles)
		},
		func() fyne.CanvasObject {
			lbl := widget.NewLabel("")
			lbl.Truncation = fyne.TextTruncateEllipsis
			return lbl
		},
		func(id widget.TableCellID, o fyne.CanvasObject) {
			lbl := o.(*widget.Label)
			if id.Row < 0 || id.Row >= len(events) {
				lbl.SetText("")
				return
			}
			ev := events[id.Row]
			switch id.Col {
			case 0:
				lbl.SetText(ev.Name)
				lbl.Alignment = fyne.TextAlignLeading
			case 1:
				lbl.SetText(ev.EventType)
				lbl.Alignment = fyne.TextAlignLeading
			case 2:
				lbl.SetText(ev.DateFormatted)
				lbl.Alignment = fyne.TextAlignLeading
			case 3:
				lbl.SetText(ev.Weekday)
				lbl.Alignment = fyne.TextAlignLeading
			case 4:
				lbl.SetText(fmt.Sprintf("%d", ev.Years))
				lbl.Alignment = fyne.TextAlignTrailing
			case 5:
				lbl.SetText(fmt.Sprintf("%d", ev.DaysUntil))
				lbl.Alignment = fyne.TextAlignTrailing
			default:
				lbl.SetText("")
			}
		},
	)

	for i, w := range colWidths {
		table.SetColumnWidth(i, w)
	}

	// Create header container matching column widths
	headerObjects := make([]fyne.CanvasObject, len(colTitles))
	for i, title := range colTitles {
		lbl := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		if i == 4 || i == 5 {
			lbl.Alignment = fyne.TextAlignTrailing
		}
		// Wrap in sized container or spacer
		headerObjects[i] = container.NewHBox(lbl, layout.NewSpacer())
	}

	headerRow := container.NewGridWithColumns(
		len(colTitles),
		headerObjects...,
	)

	// Alternatively, a custom column container for exact header alignment
	headerContainer := container.NewBorder(
		nil,
		widget.NewSeparator(),
		nil,
		nil,
		container.NewHBox(
			container.NewGridWrap(fyne.NewSize(colWidths[0], 25), widget.NewLabelWithStyle("Name", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
			container.NewGridWrap(fyne.NewSize(colWidths[1], 25), widget.NewLabelWithStyle("Ereignis", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
			container.NewGridWrap(fyne.NewSize(colWidths[2], 25), widget.NewLabelWithStyle("Datum", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
			container.NewGridWrap(fyne.NewSize(colWidths[3], 25), widget.NewLabelWithStyle("Tag", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
			container.NewGridWrap(fyne.NewSize(colWidths[4], 25), widget.NewLabelWithStyle("Jahre", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
			container.NewGridWrap(fyne.NewSize(colWidths[5], 25), widget.NewLabelWithStyle("Tage", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})),
		),
	)
	_ = headerRow

	// OK Button in the center bottom
	okButton := widget.NewButtonWithIcon("OK", theme.ConfirmIcon(), func() {
		app.Quit()
	})
	// Simple OK button matching screenshot
	simpleOkButton := widget.NewButton("OK", func() {
		app.Quit()
	})
	_ = okButton

	buttonContainer := container.NewCenter(
		container.NewGridWrap(fyne.NewSize(70, 32), simpleOkButton),
	)

	// Middle area with table and OK button
	contentArea := container.NewBorder(
		headerContainer,
		buttonContainer,
		nil,
		nil,
		table,
	)

	mainLayout := container.NewBorder(
		nil,
		statusBar,
		nil,
		nil,
		container.NewPadded(contentArea),
	)

	win.SetContent(mainLayout)
	return win
}
