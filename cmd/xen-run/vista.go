package main

import (
	"encoding/json"
	"io"

	"github.com/qtorb/9xadn/adapter/journal/files"
	"github.com/qtorb/9xadn/projectes"
	"github.com/qtorb/9xadn/vista"
)

// vistaV2 prints the view of a day for the app, as JSON (E15). It reads the
// journal and writes nothing. With a draw, the view is blind until the last
// day of the draw by the clock, as verify (CTO62 bis, BUILDER220).
func vistaV2(stdout, stderr io.Writer, j *files.Journal, xenID string, day int, draw drawFiles, today int) int {
	t, store, _, err := j.LoadV2(xenID)
	if err != nil {
		return failV2(stderr, err)
	}
	o := vista.Options{Day: day}
	if o.Day == 0 {
		o.Day = today
	}
	if draw.draw != "" {
		d, err := readDraw(draw, xenID)
		if err != nil {
			return failV2(stderr, err)
		}
		o.Until = d.Start + projectes.DrawDays
		o.Blind = today < o.Until
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(true)
	enc.SetIndent("", "  ")
	if err := enc.Encode(vista.Build(t, store, o)); err != nil {
		return code(stderr, "refused", "")
	}
	return 0
}
