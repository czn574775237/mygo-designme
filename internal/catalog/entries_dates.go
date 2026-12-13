package catalog

import (
	"github.com/czn574775237/mygo-designme/datepicker"
	"github.com/czn574775237/mygo-designme/eventcalendar"
	"github.com/czn574775237/mygo-designme/meetingcard"
	segmentedcontrol "github.com/czn574775237/mygo-designme/segmented-control"
	"github.com/czn574775237/mygo-designme/tokens"
)

// The Dates group: a picker, a view switch, a week and the next meeting.
func init() {
	add := func(name, title string, demo func(t tokens.Theme)) {
		Register(Entry{Name: name, Title: title, Category: Dates, Demo: demo})
	}
	add("date-picker", "Date picker", datepicker.Demo)
	add("segmented-control", "Segmented control", segmentedcontrol.Demo)
	add("event-calendar", "Event calendar", eventcalendar.Demo)
	add("meeting-card", "Meeting card", meetingcard.Demo)
}
