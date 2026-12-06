package greg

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

import "time"

// RD is a Rata Die fixed day number: R.D. 1 is Monday, January 1, 1 CE
// on the proleptic Gregorian calendar.
//
// Adding n to an RD gives the day n days later, and subtracting two gives
// the number of days between them. Every date this module supports, from
// the start of Hebrew year 1 (R.D. -1,373,427) to the end of Hebrew year
// 32767 (R.D. 10,594,613, Gregorian 1/25/29008), is far inside the int32
// range: under 0.5% of it.
type RD int32

// Weekday returns the day of the week of rd. R.D. 1 is a Monday.
func (rd RD) Weekday() time.Weekday {
	// Go's % truncates toward zero, so floor it by hand for days BCE.
	w := rd % 7
	if w < 0 {
		w += 7
	}
	return time.Weekday(w)
}

// OnOrBefore returns the R.D. of the given day of the week on or before rd.
//
// Applying OnOrBefore to rd+6 gives the dayOfWeek on or after rd, to rd+3
// the dayOfWeek nearest to rd, to rd-1 the dayOfWeek before rd, and to rd+7
// the dayOfWeek after rd.
func (rd RD) OnOrBefore(dayOfWeek time.Weekday) RD {
	// Floored by hand: a truncated remainder for an RD BCE would return a
	// day *after* rd.
	rem := (rd - RD(dayOfWeek)) % 7
	if rem < 0 {
		rem += 7
	}
	return rd - rem
}
