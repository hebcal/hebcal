package hdate

// This file is a Go port of two parts of Ben Joffe's fast Hebrew date
// algorithm: year_to_rd (elapsedDays) and the year estimate of
// rd_to_year_len_doy (estimateYear). Unlike the rest of this package it is
// distributed under the MIT license of the code it ports:
//
// Article:   https://www.benjoffe.com/fast-hebrew-date
// Reference: https://github.com/benjoffe/fast-world-calendars/blob/main/hebrew/algorithms/benjoffe.hpp
//
// MIT License
//
// Copyright (c) 2026 - Ben Joffe <https://www.benjoffe.com/>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import "github.com/hebcal/hebcal-go/greg"

// The calendar repeats exactly every cycleYears years: they hold 47*181440
// lunar months, whose molads advance by a whole number of weeks with no
// chalakim left over, and the leap years follow the 19-year cycle. A cycle
// is cycleDays days long.
const (
	cycleYears = 689472
	cycleDays  = 251827457
)

const (
	partsPerDay   = 24 * 1080     // chalakim per day
	monthFracPart = 12*1080 + 793 // chalakim per lunar month beyond 29 days
	// Whole weeks, in days, of the excess chalakim of 2^16 months.
	chalakimRem = (monthFracPart << 16) / (partsPerDay * 7) * 7 // 34769

	// Shift the arithmetic to a year that starts on a Monday at a molad of
	// zero chalakim, 47*9 molad cycles before year -8031, so that every
	// intermediate is positive and no constant is needed in the chalakim.
	shiftCycles = 47 * 9
	shiftMonths = 1887378 + 181440*19*shiftCycles // 1,460,120,658
	shiftDays   = 2933804 + 5358031*shiftCycles   // 2,269,380,917
)

// fastMod7 is d % 7 for d in [0, 178956972].
func fastMod7(d uint32) uint32 {
	const m = (1<<32)/7 + 1
	return (d * m) >> 29
}

// fastDiv19 is x / 19 for x in about the lower 88% of the uint32 range.
func fastDiv19(x uint32) uint32 {
	const m = (1<<35)/19 + 1
	return uint32(uint64(x) * m >> 35)
}

// b2u is 1 for true and 0 for false.
func b2u(b bool) uint32 {
	var x uint32
	if b {
		x = 1
	}
	return x
}

// elapsedDays returns the number of days from Epoch to 1 Tishrei of the
// Hebrew year, which must be in [0, cycleYears+1]. Year 0, before the
// calendar's epoch, is negative: fromRD can ask for it.
//
// It is branch-free 32-bit arithmetic that relies on uint32 wrapping,
// which Go defines. Ported from year_to_rd; the postponement checks use &
// rather than &&, which Go would compile to a mispredicted branch.
func elapsedDays(year int) greg.RD {
	// Metonic cycle: 235 months in 19 years.
	m := uint32(year)*235 + shiftMonths
	mon := fastDiv19(m)
	mR := m - 19*mon

	// Chalakim of the molad.
	mhi := mon >> 16
	d := mon*monthFracPart - mhi*(chalakimRem*partsPerDay)
	dD := d / partsPerDay
	dR := d % partsPerDay

	// Weekday cycle, Monday..Sunday as 0..6.
	weekday := fastMod7(mon + dD)

	// The postponements that depend on the molad's time, which can fall
	// only on a Monday or Tuesday; compute both.
	monBump := b2u(mR < 7) & b2u(dR >= 23269)
	tueBump := (b2u(mR < 12) & b2u(dR >= 16404)) * 2

	// From Wednesday onwards the weekday alone decides.
	wkdBump := 1 - weekday%2
	molBump := monBump
	if weekday != 0 {
		molBump = tueBump
	}
	bump := molBump
	if weekday > 1 {
		bump = wkdBump
	}

	day := mon*29 + mhi*chalakimRem + dD
	return greg.RD(day - shiftDays + bump)
}

const (
	// A fixed-point multiplier, 2^40 / the mean year length, rounded up:
	// 235 months of 29 days and monthFracPart chalakim per 19 years.
	dayToYear = (19*partsPerDay)<<40/(235*(29*partsPerDay+monthFracPart)) + 1
	// Adds about a year, as day 0 is in year 1, and centers the estimate
	// in its working offsets (333..362 days); 1373428 is -Epoch.
	estimateShift = ((347 + 1373428) * dayToYear) >> 32 // 962873
)

// estimateYear returns the Hebrew year that rataDie falls in, or the year
// before it, which it returns only for one of the first 59 days of a
// year. rataDie must be in [Epoch+1, maxRD], for which the result is in
// [0, MaxYear].
//
// Ported from the year estimate in rd_to_year_len_doy.
func estimateYear(rataDie greg.RD) int {
	offset := int32(int64(rataDie) * dayToYear >> 32)
	return int((offset + estimateShift) >> 8)
}
