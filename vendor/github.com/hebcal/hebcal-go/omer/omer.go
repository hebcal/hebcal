// Package omer calculates the Sefirat HaOmer.
package omer

// Hebcal - A Jewish Calendar Generator
// Copyright (c) 2022 Michael J. Radwin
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
	"errors"
	"strconv"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/hebcal/gematriya"
	"github.com/hebcal/hebcal-go/event"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/locales"
	"golang.org/x/text/unicode/norm"
)

// OmerEvent represents a single day of the Counting of the Omer.
type OmerEvent struct {
	date            hdate.HDate
	OmerDay         int
	WeekNumber      int
	DaysWithinWeeks int
}

// ErrOmerDay means a day of the Omer is outside the range 1-49.
var ErrOmerDay = errors.New("omer: day out of range [1,49]")

// Day returns the day of the Omer (1-49) for a Hebrew date, or 0 if the
// date is not during the Omer. The Omer runs from 16 Nisan through 5 Sivan;
// Nisan always has 30 days and Iyyar always has 29, so the count follows from
// the month and day alone.
func Day(hd hdate.HDate) int {
	dd := hd.Day()
	switch hd.Month() {
	case hdate.Nisan:
		if dd >= 16 {
			return dd - 15 // 1-15
		}
	case hdate.Iyyar:
		return dd + 15 // 16-44
	case hdate.Sivan:
		if dd <= 5 {
			return dd + 44 // 45-49
		}
	}
	return 0
}

// NewOmerEvent constructs an OmerEvent for the given Hebrew date and day of the
// Omer. It returns ErrOmerDay if omerDay is outside the range 1-49.
func NewOmerEvent(hd hdate.HDate, omerDay int) (OmerEvent, error) {
	if omerDay < 1 || omerDay > 49 {
		return OmerEvent{}, ErrOmerDay
	}
	return newOmerEvent(hd, omerDay), nil
}

// MustNewOmerEvent is like NewOmerEvent but panics if omerDay is out of
// range. It is meant for a day computed from the calendar, which cannot be.
func MustNewOmerEvent(hd hdate.HDate, omerDay int) OmerEvent {
	ev, err := NewOmerEvent(hd, omerDay)
	if err != nil {
		panic(err)
	}
	return ev
}

func newOmerEvent(hd hdate.HDate, omerDay int) OmerEvent {
	week := ((omerDay - 1) / 7) + 1
	days := (omerDay % 7)
	if days == 0 {
		days = 7
	}
	return OmerEvent{date: hd, OmerDay: omerDay, WeekNumber: week, DaysWithinWeeks: days}
}

// Date returns the Hebrew date of the day counted.
func (ev OmerEvent) Date() hdate.HDate {
	return ev.date
}

func (ev OmerEvent) Render(locale string) string {
	locale = strings.ToLower(locale)
	dayOfTheOmer, _ := locales.LookupTranslation("day of the Omer", locale)
	switch locale {
	case "he", "he-x-nonikud":
		return gematriya.Gematriya(ev.OmerDay) + " " + dayOfTheOmer
	case "", "en", "sephardic", "ashkenazi",
		"ashkenazi_litvish", "ashkenazi_poylish", "ashkenazi_standard":
		return humanize.Ordinal(ev.OmerDay) + " " + dayOfTheOmer
	case "es":
		return strconv.Itoa(ev.OmerDay) + "º " + dayOfTheOmer
	}
	return strconv.Itoa(ev.OmerDay) + ". " + dayOfTheOmer
}

// RenderBrief returns the day of the Omer without an ordinal, e.g.
// "Omer day 22" or "עוֹמֶר יוֹם 22".
func (ev OmerEvent) RenderBrief(locale string) string {
	return translate("Omer", locale) + " " + translate("day", locale) + " " + strconv.Itoa(ev.OmerDay)
}

// translate looks up s in locale, falling back to s itself.
func translate(s, locale string) string {
	if t, ok := locales.LookupTranslation(s, locale); ok && t != "" {
		return t
	}
	return s
}

func (ev OmerEvent) Flags() event.Flags {
	return event.OmerCount
}

func (ev OmerEvent) Emoji() string {
	number := ev.OmerDay
	var r rune
	if number <= 20 {
		r = rune(9312 + number - 1)
	} else if number <= 35 {
		// between 21 and 35 inclusive
		r = rune(12881 + number - 21)
	} else {
		// between 36 and 49 inclusive
		r = rune(12977 + number - 36)
	}
	return string(r)
}

// Basename returns the untranslated description, e.g. "Omer 22".
func (ev OmerEvent) Basename() string {
	return ev.Desc()
}

// Desc returns the untranslated description, e.g. "Omer 22".
func (ev OmerEvent) Desc() string {
	return "Omer " + strconv.Itoa(ev.OmerDay)
}

func (ev OmerEvent) Categories() []string {
	return event.CategoriesFromFlags(ev.Flags())
}

// Weeks returns the number of complete weeks counted so far, 0 through 7.
func (ev OmerEvent) Weeks() int {
	if ev.DaysWithinWeeks == 7 {
		return ev.WeekNumber
	}
	return ev.WeekNumber - 1
}

// adapted from pip hdate package (GPL)
// https://github.com/py-libhdate/py-libhdate/blob/master/hdate/date.py
//
// The word tables and the other Hebrew strings live in hebrew.go.

var (
	yomEchad   = yom + " " + ones[1]
	shneiYamim = shnei + " " + yamim
)

func todayIsHe(omer int) string {
	ten := omer / 10
	one := omer % 10
	str := hayom + " "
	if omer == 11 {
		str += achad + " " + asar
	} else if omer == 12 {
		str += shneim + " " + asar
	} else if 12 < omer && omer < 20 {
		str += ones[one] + " " + asar
	} else if omer > 9 {
		str += ones[one]
		if one != 0 {
			str += " "
			if ten == 3 {
				str += vavShuruk
			} else {
				str += vavSheva
			}
		}
	}
	if omer > 2 {
		if (omer > 20) || (omer == 10) || (omer == 20) {
			str += tens[ten]
		}
		if omer < 11 {
			str += ones[one] + " " + yamim + " "
		} else {
			str += " " + yom + " "
		}
	} else if omer == 1 {
		str += yomEchad + " "
	} else { // omer == 2
		str += shneiYamim + " "
	}
	if omer > 6 {
		str = strings.TrimSpace(str) // remove trailing space before comma
		str += ", " + shehem + " "
		weeks := omer / 7
		days := omer % 7
		if weeks > 2 {
			str += ones[weeks] + " " + shavuot + " "
		} else if weeks == 1 {
			str += shavua + " " + ones[1] + " "
		} else { // weeks == 2
			str += shnei + " " + shavuot + " "
		}
		if days != 0 {
			switch days {
			case 2, 3:
				str += vavShuruk
			case 5:
				str += vavPatach
			default:
				str += vavSheva
			}
			if days > 2 {
				str += ones[days] + " " + yamim + " "
			} else if days == 1 {
				str += yomEchad + " "
			} else { // days == 2
				str += shneiYamim + " "
			}
		}
	}
	str += laOmer
	return norm.NFC.String(str)
}

func (ev OmerEvent) TodayIs(locale string) string {
	locale = strings.ToLower(locale)
	if locale == "he" || locale == "he-x-nonikud" {
		str := todayIsHe(ev.OmerDay)
		if locale == "he-x-nonikud" {
			str = locales.HebrewStripNikkud(str)
		}
		return str
	}
	totalDaysStr := "days"
	if ev.OmerDay == 1 {
		totalDaysStr = "day"
	}
	str := "Today is " + strconv.Itoa(ev.OmerDay) + " " + totalDaysStr
	if ev.WeekNumber > 1 || ev.OmerDay == 7 {
		day7 := ev.DaysWithinWeeks == 7
		numWeeks := ev.WeekNumber - 1
		if day7 {
			numWeeks = ev.WeekNumber
		}
		weeksStr := "weeks"
		if numWeeks == 1 {
			weeksStr = "week"
		}
		str += ", which are " + strconv.Itoa(numWeeks) + " " + weeksStr
		if !day7 {
			dayStr := "days"
			if ev.DaysWithinWeeks == 1 {
				dayStr = "day"
			}
			str += " and " + strconv.Itoa(ev.DaysWithinWeeks) + " " + dayStr
		}
	}
	return str + " of the Omer"
}

var sefirot = []string{
	"",
	"Lovingkindness",
	"Might",
	"Beauty",
	"Eternity",
	"Splendor",
	"Foundation",
	"Majesty",
}

var sefirotTranslit = []string{
	"",
	"Chesed",
	"Gevurah",
	"Tiferet",
	"Netzach",
	"Hod",
	"Yesod",
	"Malkhut",
}

func (ev OmerEvent) Sefira(locale string) string {
	weekStr := sefirot[ev.WeekNumber]
	dayWithinWeekStr := sefirot[ev.DaysWithinWeeks]
	weekNum2or6 := ev.WeekNumber == 2 || ev.WeekNumber == 6
	locale = strings.ToLower(locale)
	switch locale {
	case "he", "he-x-nonikud":
		str := norm.NFC.String(sefirotHe[ev.DaysWithinWeeks] + " " + sefirotHePfx[ev.WeekNumber])
		if locale == "he-x-nonikud" {
			str = locales.HebrewStripNikkud(str)
		}
		return str
	case "translit":
		week := sefirotTranslit[ev.WeekNumber]
		dayWithinWeek := sefirotTranslit[ev.DaysWithinWeeks]
		prefix := "sheb'"
		if weekNum2or6 {
			prefix = "shebi"
		}
		return dayWithinWeek + " " + prefix + week
	}
	return dayWithinWeekStr + " within " + weekStr
}
