package pirkeiavot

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
	"github.com/hebcal/learning/internal/sefaria"
	"github.com/hebcal/locales"
)

const pirkeiAvot = "Pirkei Avot"

type pirkeiAvotEvent struct {
	date     hdate.HDate
	Chapters []int
}

// NewPirkeiAvotSummerEvent returns a calendar event for the Pirkei Avot
// chapter(s) studied on the given Shabbat.
func NewPirkeiAvotSummerEvent(hd hdate.HDate, chapters []int) event.CalEvent {
	return pirkeiAvotEvent{date: hd, Chapters: chapters}
}

func (ev pirkeiAvotEvent) Date() hdate.HDate {
	return ev.date
}

func (ev pirkeiAvotEvent) Render(locale string) string {
	book, _ := locales.LookupTranslation(pirkeiAvot, locale)
	hebrew := false
	if l := strings.ToLower(locale); l == "he" || l == "he-x-nonikud" {
		hebrew = true
	}
	parts := make([]string, len(ev.Chapters))
	for i, c := range ev.Chapters {
		if hebrew {
			parts[i] = gematriya.Gematriya(c)
		} else {
			parts[i] = strconv.Itoa(c)
		}
	}
	return book + " " + strings.Join(parts, "-")
}

func (ev pirkeiAvotEvent) Flags() event.Flags {
	return event.DailyLearning
}

func (ev pirkeiAvotEvent) Emoji() string {
	return ""
}

// Desc returns the untranslated description, the same as Basename.
func (ev pirkeiAvotEvent) Desc() string { return ev.Basename() }

func (ev pirkeiAvotEvent) Basename() string {
	parts := make([]string, len(ev.Chapters))
	for i, c := range ev.Chapters {
		parts[i] = strconv.Itoa(c)
	}
	return pirkeiAvot + " " + strings.Join(parts, "-")
}

func (ev pirkeiAvotEvent) Categories() []string {
	return []string{"pirkeiAvotSummer"}
}

// URL returns a link to sefaria.org for the chapter(s).
func (ev pirkeiAvotEvent) URL() string {
	parts := make([]string, len(ev.Chapters))
	for i, c := range ev.Chapters {
		parts[i] = strconv.Itoa(c)
	}
	return sefaria.URL(pirkeiAvot, strings.Join(parts, "-"))
}
