package dafweekly

// Hebcal - A Jewish Calendar Generator
// Copyright (c) 2026 Michael J. Radwin
//
// This program is free software; you can redistribute it and/or
// modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation; either version 2
// of the License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

import (
	"strconv"
	"strings"

	"github.com/hebcal/gematriya"
	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/learning/dafyomi"
	"github.com/hebcal/locales"
)

type dafWeeklyEvent struct {
	date hdate.HDate
	Daf  dafyomi.Daf
}

// NewDafWeeklyEvent returns a calendar event for the Daf-a-Week page on
// the given date.
func NewDafWeeklyEvent(hd hdate.HDate, daf dafyomi.Daf) event.CalEvent {
	return dafWeeklyEvent{date: hd, Daf: daf}
}

func (ev dafWeeklyEvent) Date() hdate.HDate {
	return ev.date
}

func (ev dafWeeklyEvent) Render(locale string) string {
	name, _ := locales.LookupTranslation(ev.Daf.Name, locale)
	if l := strings.ToLower(locale); l == "he" || l == "he-x-nonikud" {
		return name + " דף " + gematriya.Gematriya(ev.Daf.Blatt)
	}
	return name + " " + strconv.Itoa(ev.Daf.Blatt)
}

func (ev dafWeeklyEvent) Flags() event.Flags {
	return event.DailyLearning
}

func (ev dafWeeklyEvent) Emoji() string {
	return ""
}

// Desc returns the untranslated description, the same as Basename.
func (ev dafWeeklyEvent) Desc() string { return ev.Basename() }

func (ev dafWeeklyEvent) Basename() string {
	return ev.Daf.String()
}

func (ev dafWeeklyEvent) Categories() []string {
	return []string{"dafWeekly"}
}

// URL returns a link to sefaria.org (or dafyomi.org) for the daf.
func (ev dafWeeklyEvent) URL() string {
	return dafyomi.URL(ev.Daf)
}
