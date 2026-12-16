package greg

// Hebcal - A Jewish Calendar Generator
// Copyright (c) 2022 Michael J. Radwin
// Derived from original C version, Copyright (C) 1994-2004 Danny Sadinoff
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
	"time"
)

// prolepticIsLeapYear returns true if the Gregorian year is a leap year
// using the Proleptic Gregorian calendar.
//
// This relies on mod's floor semantics rather than Go's truncating %: for a
// year such as -100, mod(year, 400) is 300 (not a leap year), whereas % would
// yield -100 and wrongly report a leap year.
func prolepticIsLeapYear(year int) bool {
	gyear := int64(year)
	if mod(gyear, 4) == 0 {
		n := mod(gyear, 400)
		if n != 100 && n != 200 && n != 300 {
			return true
		}
	}
	return false
}

// prolepticDaysIn is DaysIn on the Proleptic Gregorian calendar.
func prolepticDaysIn(m time.Month, year int) int {
	if m == time.February && prolepticIsLeapYear(year) {
		return 29
	}
	return monthLen[m]
}

// prolepticMonthOffset is the Proleptic Gregorian counterpart of monthOffset.
func prolepticMonthOffset(year int, month time.Month) int64 {
	if month <= time.February {
		return 0
	}
	if prolepticIsLeapYear(year) {
		return -1
	}
	return -2
}

// ProlepticToRD converts a Gregorian date to absolute R.D. (Rata Die) days
// using the Proleptic Gregorian calendar.
//
// It uses astronomical year numbering, in which year 0 is 1 BCE. It returns
// an error matching ErrOutOfRange if the year is outside [MinYear, MaxYear],
// and one matching ErrInvalidDate if the month is not in 1-12 or the day is
// not in its month. A day past the end of its month is an error, not a day
// of the next month.
func ProlepticToRD(year int, month time.Month, day int) (RD, error) {
	if err := checkYear(year); err != nil {
		return 0, err
	}
	if err := checkMonthDay(year, month, day, prolepticDaysIn); err != nil {
		return 0, err
	}
	// Every date in [MinYear, MaxYear] gives an R.D. well inside an RD.
	return RD(prolepticToRD(year, month, day)), nil
}

// prolepticToRD is the arithmetic of ProlepticToRD, for a year already
// checked or one computed from an RD.
func prolepticToRD(year int, month time.Month, day int) int64 {
	py := int64(year - 1)
	return 365*py +
		quotient(py, 4) -
		quotient(py, 100) +
		quotient(py, 400) +
		quotient(367*int64(month)-362, 12) +
		prolepticMonthOffset(year, month) +
		int64(day)
}

// prolepticYearFromFixed finds the Proleptic Gregorian year in which a given
// R.D. occurs.
func prolepticYearFromFixed(rataDie int64) int {
	l0 := rataDie - 1
	n400, d1 := divmod(l0, 146097)
	n100, d2 := divmod(d1, 36524)
	n4, d3 := divmod(d2, 1461)
	n1 := quotient(d3, 365)
	year := int(400*n400 + 100*n100 + 4*n4 + n1)
	if n100 == 4 || n1 == 4 {
		return year
	}
	return year + 1
}

/*
ProlepticFromRD converts from R.D. (Rata Die) number to a Gregorian date
using the Proleptic Gregorian calendar. It is defined for every RD,
including those whose year is outside [MinYear, MaxYear].

See the footnote on page 384 of “Calendrical Calculations, Part II:
Three Historical Calendars” by E. M. Reingold,  N. Dershowitz, and S. M.
Clamen, Software--Practice and Experience, Volume 23, Number 4
(April, 1993), pages 383-404 for an explanation.
*/
func ProlepticFromRD(rd RD) (int, time.Month, int) {
	// int64, so that no RD can wrap in the arithmetic below.
	rataDie := int64(rd)
	year := prolepticYearFromFixed(rataDie)

	jan1 := prolepticToRD(year, time.January, 1)

	var correction int64
	switch {
	case rataDie < prolepticToRD(year, time.March, 1):
		correction = 0
	case prolepticIsLeapYear(year):
		correction = 1
	default:
		correction = 2
	}

	priorDays := rataDie - jan1
	month := quotient(12*(priorDays+correction)+373, 367) // trick to find month
	day := rataDie - prolepticToRD(year, time.Month(month), 1) + 1
	return year, time.Month(month), int(day)
}
