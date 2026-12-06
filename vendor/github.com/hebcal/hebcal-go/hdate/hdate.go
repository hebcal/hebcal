// Package hdate converts between Hebrew and Gregorian dates.
//
// It also includes functions for calculating personal anniversaries
// (Yahrzeit, Birthday) according to the Hebrew calendar.
//
// Day numbers are R.D. (Rata Die) numbers of type [greg.RD]. The supported
// range is Hebrew years [MinYear] (1) to [MaxYear] (32767, the largest year
// an int16 holds, which ends on Gregorian 1/25/29008). The functions that
// build an HDate or an R.D. from a caller's year return an error matching
// [ErrOutOfRange] for a year outside it, and the Must variants panic.
//
// See also https://en.wikipedia.org/wiki/Rata_Die
package hdate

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
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/hebcal/hebcal-go/greg"
)

// An HMonth specifies a Hebrew month of the year (Nisan = 1, Tishrei = 7, ...).
type HMonth int

const (
	// Nissan / ניסן
	Nisan HMonth = 1 + iota
	// Iyyar / אייר
	Iyyar
	// Sivan / סיון
	Sivan
	// Tammuz (sometimes Tamuz) / תמוז
	Tamuz
	// Av / אב
	Av
	// Elul / אלול
	Elul
	// Tishrei / תִשְׁרֵי
	Tishrei
	// Cheshvan / חשון
	Cheshvan
	// Kislev / כסלו
	Kislev
	// Tevet / טבת
	Tevet
	// Sh'vat / שבט
	Shvat
	// Adar or Adar Rishon / אדר
	Adar1
	// Adar Sheini (only on leap years) / אדר ב׳
	Adar2
)

var longMonthNames = []string{
	"",
	"Nisan",
	"Iyyar",
	"Sivan",
	"Tammuz",
	"Av",
	"Elul",
	"Tishrei",
	"Cheshvan",
	"Kislev",
	"Tevet",
	"Sh'vat",
	"Adar I",
	"Adar II",
}

var heAdar = [2]string{"אַדָר", "אדר"}

// heMonthNames is indexed by HMonth; element 0 is unused. The two strings are
// the nikud and no-nikud ("he-x-NoNikud") spellings.
var heMonthNames = [Adar2 + 1][2]string{
	Adar1:    {"אַדָר א׳", "אדר א׳"},
	Adar2:    {"אַדָר ב׳", "אדר ב׳"},
	Av:       {"אָב", "אב"},
	Cheshvan: {"חֶשְׁוָן", "חשון"},
	Elul:     {"אֱלוּל", "אלול"},
	Iyyar:    {"אִיָיר", "אייר"},
	Kislev:   {"כִּסְלֵו", "כסלו"},
	Nisan:    {"נִיסָן", "ניסן"},
	Shvat:    {"שְׁבָט", "שבט"},
	Sivan:    {"סִיוָן", "סיון"},
	Tamuz:    {"תַּמּוּז", "תמוז"},
	Tevet:    {"טֵבֵת", "טבת"},
	Tishrei:  {"תִשְׁרֵי", "תשרי"},
}

// String returns the English name of the month ("Nisan", "Iyyar", ...).
func (m HMonth) String() string {
	if Nisan <= m && m <= Adar2 {
		return longMonthNames[m]
	}
	return "%!HMonth(" + strconv.Itoa(int(m)) + ")"
}

// HDate represents a Hebrew date.
//
// To keep things simple, HDate represents just a day, month, and year.
//
// Although Hebrew dates begin at sunset, HDate does not attempt
// to represent any concept of the time of day. For halachic times,
// see the Zmanim interface.
//
// An HDate is 8 bytes. The zero HDate is not a valid date (its year is 0);
// build one with New, FromRD or FromGregorian.
type HDate struct {
	abs   greg.RD // R.D. absolute date
	year  int16   // Hebrew year, [MinYear, MaxYear]
	month uint8   // Hebrew month (1-13)
	day   uint8   // Hebrew day of month (1-30)
}

// Epoch is the Hebrew Calendar epoch using R.D. Rata Die numbers: the day
// before 1 Tishrei of Hebrew year 1.
const Epoch greg.RD = -1373428

// The supported range of Hebrew years. MaxYear is the largest year an
// HDate's int16 year holds. It contains Gregorian 12/31/29007 (greg.MaxYear)
// and ends on Gregorian 1/25/29008, maxRD.
const (
	MinYear = 1
	MaxYear = math.MaxInt16
)

// Errors returned for a date this package cannot represent. They are the
// same values as greg.ErrOutOfRange and greg.ErrInvalidDate, so a caller
// can test with either package's names. Compare with errors.Is.
var (
	// ErrOutOfRange: a Hebrew year outside [MinYear, MaxYear], an R.D.
	// outside the days of those years, or a Gregorian year outside
	// [greg.MinYear, greg.MaxYear].
	ErrOutOfRange = greg.ErrOutOfRange
	// ErrInvalidDate: a Hebrew month or day that does not exist, or a
	// Gregorian date that never occurred.
	ErrInvalidDate = greg.ErrInvalidDate
)

// dateError is an error about one date that also matches the kind of
// mistake it is, ErrOutOfRange or ErrInvalidDate, with errors.Is.
type dateError struct {
	msg  string
	kind error
}

func (e *dateError) Error() string { return e.msg }
func (e *dateError) Unwrap() error { return e.kind }

func yearError(year int) error {
	return &dateError{fmt.Sprintf("invalid Hebrew year %d (supported: %d to %d)", year, MinYear, MaxYear), ErrOutOfRange}
}

func rdError(rataDie greg.RD) error {
	return &dateError{fmt.Sprintf("invalid R.D. date %d (supported: %d to %d)", rataDie, Epoch+1, maxRD), ErrOutOfRange}
}

// maxRD is the last day of Hebrew year MaxYear, Gregorian 1/25/29008.
// TestMaxRD checks it.
const maxRD greg.RD = 10594613

// Avg year length in the cycle (19 solar years with 235 lunar months)
const avgHebrewYearDays float64 = 365.24682220597794

// IsLeapYear returns true if Hebrew year is a leap year.
func IsLeapYear(year int) bool {
	return (1+year*7)%19 < 7
}

// MonthsInYear returns the number of months in this Hebrew year
// (either 12 or 13 depending on leap year).
func MonthsInYear(year int) int {
	if IsLeapYear(year) {
		return 13
	}
	return 12
}

// DaysInYear computes the number of days in the Hebrew year.
//
// The year can be 353, 354, 355, 383, 384 or 385 days long.
func DaysInYear(year int) int {
	if year < MinYear || year > MaxYear {
		// Outside the range of newYear's RD; the int64 arithmetic of
		// elapsedDays0 still has the answer.
		return int(elapsedDays0(year+1) - elapsedDays0(year))
	}
	return int(newYear(year+1) - newYear(year))
}

// LongCheshvan returns true if Cheshvan is long (30 days) in Hebrew year.
func LongCheshvan(year int) bool {
	return DaysInYear(year)%10 == 5
}

// ShortKislev returns true if Kislev is short (29 days) in Hebrew year.
func ShortKislev(year int) bool {
	return DaysInYear(year)%10 == 3
}

// DaysInMonth returns the number of days in Hebrew month in a given year (29 or 30).
func DaysInMonth(month HMonth, year int) int {
	return daysInMonth(yearType(DaysInYear(year)), month)
}

// yearInfo returns the R.D. of 1 Tishrei of a Hebrew year together with
// its year type, sharing the lookup of the year's start and end between
// them. The conversion routines need both, and computing them separately
// would consult newYear three times instead of twice.
//
// year must be in [MinYear, MaxYear].
func yearInfo(year int) (rh greg.RD, t int) {
	rh = newYear(year)
	return rh, yearType(int(newYear(year+1) - rh))
}

// edCache memoizes newYear for the practical Hebrew year range.
// Each slot is written at most once with a deterministic value; atomic
// access keeps it race-free at the same cost as a plain load on x86/arm.
// A zero slot has not been computed yet: R.D. 0 falls in Hebrew year 3761,
// outside the cache. Years outside [edCacheMin, edCacheMax] fall through to
// recompute.
const (
	edCacheMin = 5000
	edCacheMax = 6999
)

var edCache [edCacheMax - edCacheMin + 1]greg.RD

// newYear returns the R.D. of 1 Tishrei of the Hebrew year, which must be
// in [MinYear, MaxYear+1].
func newYear(year int) greg.RD {
	if year >= edCacheMin && year <= edCacheMax {
		// greg.RD's underlying type is int32, so the pointer converts.
		slot := (*int32)(&edCache[year-edCacheMin])
		if n := atomic.LoadInt32(slot); n != 0 {
			return greg.RD(n)
		}
		v := Epoch + greg.RD(elapsedDays0(year))
		atomic.StoreInt32(slot, int32(v))
		return v
	}
	return Epoch + greg.RD(elapsedDays0(year))
}

// elapsedDays0 returns the number of days from the sunday prior to the start
// of the Hebrew calendar to the mean conjunction of Tishrei in Hebrew year.
//
// It works in int64 for DaysInYear, which accepts any year. For the years
// newYear accepts, the largest intermediate (29*mElapsed) is about 4.9M.
func elapsedDays0(year int) int64 {
	prevYear := int64(year) - 1
	mElapsed := 235*(prevYear/19) + // Months in complete 19 year lunar (Metonic) cycles so far
		12*(prevYear%19) + // Regular months in this cycle
		(((prevYear%19)*7 + 1) / 19) // Leap months this cycle

	pElapsed := 204 + 793*(mElapsed%1080)

	hElapsed := 5 +
		12*mElapsed +
		793*(mElapsed/1080) +
		(pElapsed / 1080)

	parts := (pElapsed % 1080) + 1080*(hElapsed%24)

	day := 1 + 29*mElapsed + (hElapsed / 24)

	altDay := day

	if (parts >= 19440) ||
		(((day % 7) == 2) && (parts >= 9924) && !IsLeapYear(year)) ||
		(((day % 7) == 1) && (parts >= 16789) && IsLeapYear(int(prevYear))) {
		altDay = day + 1
	}

	if altDay%7 == 0 || altDay%7 == 3 || altDay%7 == 5 {
		return altDay + 1
	}
	return altDay
}

// ToRD converts Hebrew date to R.D. (Rata Die) fixed days.
// R.D. 1 is the imaginary date Monday, January 1, 1 on the Gregorian Calendar.
//
// Note also that R.D. = Julian Date − 1,721,424.5
//
// The month and day are not checked: day 0 is the day before the 1st, and
// day 31 the day after the 30th. ToRD returns an error matching
// ErrOutOfRange if the year is outside [MinYear, MaxYear] or the result is
// outside the days of those years.
//
// https://en.wikipedia.org/wiki/Rata_Die
func ToRD(year int, month HMonth, day int) (greg.RD, error) {
	if year < MinYear || year > MaxYear {
		return 0, yearError(year)
	}
	if month < Nisan-30 || month > Adar2+30 || day < -400 || day > 400 {
		// Far enough out that no such date is in range, and monthOffset
		// would loop for a long time over an absurd month.
		return 0, &dateError{fmt.Sprintf("Hebrew month %d, day %d is outside any supported date", month, day), ErrOutOfRange}
	}
	rh, t := yearInfo(year)
	rd := rh + monthOffset(t, month) + greg.RD(day) - 1
	if rd <= Epoch || rd > maxRD {
		return 0, rdError(rd)
	}
	return rd, nil
}

// MustToRD is like ToRD but panics if the date is out of range. It is for
// years known to be good, such as one taken from an HDate.
func MustToRD(year int, month HMonth, day int) greg.RD {
	rd, err := ToRD(year, month, day)
	if err != nil {
		panic(err)
	}
	return rd
}

// New creates a new HDate from year, Hebrew month, and day of month.
//
// Adar II in a common year means Adar, and month 14 means Nisan. New returns
// an error matching ErrOutOfRange if the year is outside [MinYear, MaxYear],
// and one matching ErrInvalidDate if the month is not in [Nisan, Adar2] or
// the day is not in the month.
func New(year int, month HMonth, day int) (HDate, error) {
	if year < MinYear || year > MaxYear {
		return HDate{}, yearError(year)
	}
	if month == Adar2 && !IsLeapYear(year) {
		month = Adar1
	}
	if month == Adar2+1 {
		month = Nisan
	}
	if month < Nisan || month > Adar2 {
		return HDate{}, &dateError{"invalid Hebrew Month " + month.String(), ErrInvalidDate}
	}
	rh, t := yearInfo(year)
	if day < 1 || day > daysInMonth(t, month) {
		return HDate{}, &dateError{fmt.Sprintf("invalid Hebrew day %d", day), ErrInvalidDate}
	}
	abs := rh + monthOffset(t, month) + greg.RD(day) - 1
	return HDate{abs: abs, year: int16(year), month: uint8(month), day: uint8(day)}, nil
}

// MustNew is like New but panics if the date is invalid or out of range.
// It is for dates known to be good, such as constants.
func MustNew(year int, month HMonth, day int) HDate {
	hd, err := New(year, month, day)
	if err != nil {
		panic(err)
	}
	return hd
}

// FromRD converts absolute Rata Die days to Hebrew date.
//
// It returns an error matching ErrOutOfRange if rataDie is on or before
// Epoch or after the last day of Hebrew year MaxYear (Gregorian 1/25/29008).
func FromRD(rataDie greg.RD) (HDate, error) {
	if rataDie <= Epoch || rataDie > maxRD {
		return HDate{}, rdError(rataDie)
	}
	return fromRD(rataDie), nil
}

// MustFromRD is like FromRD but panics if rataDie is out of range. It is
// for R.D. numbers known to be good, such as one computed from an HDate.
func MustFromRD(rataDie greg.RD) HDate {
	hd, err := FromRD(rataDie)
	if err != nil {
		panic(err)
	}
	return hd
}

// fromRD is FromRD for an rataDie already checked to be in range.
func fromRD(rataDie greg.RD) HDate {
	// Estimate the year from the mean year length, then correct. The estimate
	// is off by at most a year or so, and rataDie > Epoch guarantees that year
	// 1 always starts on or before rataDie, so the search cannot run away.
	year := int(float64(rataDie-Epoch) / avgHebrewYearDays)
	if year > MaxYear {
		year = MaxYear
	}
	if year < 1 {
		year = 1
	}
	for year > 1 && newYear(year) > rataDie {
		year--
	}
	for newYear(year+1) <= rataDie {
		year++
	}
	rh, t := yearInfo(year)
	dayOfYear := int(rataDie - rh) // 0-based
	month := monthByDayOfYear[t][dayOfYear]
	day := dayOfYear - int(monthOffsetTab[t][month]) + 1
	return HDate{abs: rataDie, year: int16(year), month: uint8(month), day: uint8(day)}
}

// FromGregorian creates an HDate from Gregorian year, month and day, on
// the Julian calendar before 9/14/1752 as greg.ToRD does.
//
// It returns greg.ToRD's error for a year outside [greg.MinYear,
// greg.MaxYear] or a date that never occurred, and one matching
// ErrOutOfRange for a date before 1 Tishrei of Hebrew year 1.
func FromGregorian(year int, month time.Month, day int) (HDate, error) {
	rataDie, err := greg.ToRD(year, month, day)
	if err != nil {
		return HDate{}, err
	}
	return FromRD(rataDie)
}

// MustFromGregorian is like FromGregorian but panics if the date is out of
// range or invalid. It is for dates known to be good, such as constants.
func MustFromGregorian(year int, month time.Month, day int) HDate {
	hd, err := FromGregorian(year, month, day)
	if err != nil {
		panic(err)
	}
	return hd
}

// FromProlepticGregorian creates an HDate from Gregorian year, month and day,
// using the Proleptic Gregorian calendar. Its errors are those of
// greg.ProlepticToRD and FromRD.
func FromProlepticGregorian(year int, month time.Month, day int) (HDate, error) {
	rataDie, err := greg.ProlepticToRD(year, month, day)
	if err != nil {
		return HDate{}, err
	}
	return FromRD(rataDie)
}

// FromTime creates an HDate from a Time object, as FromGregorian does.
// Hours, minutes and seconds are ignored.
func FromTime(t time.Time) (HDate, error) {
	return FromGregorian(t.Date())
}

// Abs converts Hebrew date to R.D. (Rata Die) fixed days.
//
// R.D. 1 is the imaginary date Monday, January 1, 1 on the Gregorian Calendar.
func (hd HDate) Abs() greg.RD {
	return hd.abs
}

// Day returns the day of month (1-30) of hd.
func (hd HDate) Day() int {
	return int(hd.day)
}

// Month returns the Hebrew month of hd.
func (hd HDate) Month() HMonth {
	return HMonth(hd.month)
}

// Year returns the Hebrew year of hd.
func (hd HDate) Year() int {
	return int(hd.year)
}

// DaysInMonth returns the number of days in this date's month (29 or 30).
func (hd HDate) DaysInMonth() int {
	return DaysInMonth(hd.Month(), hd.Year())
}

// Greg converts this Hebrew Date to Gregorian year, month and day.
func (hd HDate) Greg() (int, time.Month, int) {
	return greg.FromRD(hd.Abs())
}

// ProlepticGreg converts this Hebrew Date to Proleptic Gregorian year, month and day.
func (hd HDate) ProlepticGreg() (int, time.Month, int) {
	return greg.ProlepticFromRD(hd.Abs())
}

// Gregorian converts this Hebrew Date to a Gregorian time object.
//
// Hours, minutes and seconds are set to 0, and timezone is set to UTC.
func (hd HDate) Gregorian() time.Time {
	year, month, day := hd.Greg()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// Weekday returns the day of the week specified by hd.
func (hd HDate) Weekday() time.Weekday {
	return hd.abs.Weekday()
}

// Prev returns the previous Hebrew date.
//
// It panics if hd is 1 Tishrei of Hebrew year 1, the first day there is.
func (hd HDate) Prev() HDate {
	return MustFromRD(hd.abs - 1)
}

// Next returns the next Hebrew date.
//
// It panics if hd is the last day of Hebrew year MaxYear.
func (hd HDate) Next() HDate {
	return MustFromRD(hd.abs + 1)
}

// IsLeapYear returns true if this HDate occurs during a Hebrew leap year.
func (hd HDate) IsLeapYear() bool {
	return IsLeapYear(hd.Year())
}

// MonthName returns a string representation of the month name.
//
// If locale is "he", returns Hebrew (e.g. "תִשְׁרֵי", "שְׁבָט", "אַדָר ב׳")
//
// Otherwise returns an English transliteration
// (e.g. "Tishrei", "Sh'vat", "Adar II").
func (hd HDate) MonthName(locale string) string {
	month := hd.Month()
	isAdar := month == Adar1 && !hd.IsLeapYear()
	// EqualFold avoids the allocation that strings.ToLower makes on every call.
	idx := -1
	switch {
	case strings.EqualFold(locale, "he"):
		idx = 0
	case strings.EqualFold(locale, "he-x-nonikud"):
		idx = 1
	}
	if idx >= 0 && Nisan <= month && month <= Adar2 {
		if isAdar {
			return heAdar[idx]
		}
		return heMonthNames[month][idx]
	}
	if isAdar {
		return "Adar"
	}
	return month.String()
}

// String returns a string representation of the Hebrew date
// in English transliteration (e.g. "15 Cheshvan 5769").
func (hd HDate) String() string {
	// Formatted into a stack buffer so only the result string is allocated.
	var buf [32]byte
	b := strconv.AppendInt(buf[:0], int64(hd.Day()), 10)
	b = append(b, ' ')
	b = append(b, hd.MonthName("en")...)
	b = append(b, ' ')
	b = strconv.AppendInt(b, int64(hd.Year()), 10)
	return string(b)
}

// ErrMonthName is returned by MonthFromName when the string cannot be parsed
// as a Hebrew month name. Test for it with errors.Is.
var ErrMonthName = errors.New("unable to parse month name")

// adarRegex matches the suffix that disambiguates "Adar I" / "Adar Rishon"
// from "Adar II" / "Adar Sheini" in MonthFromName.
var adarRegex = regexp.MustCompile("(?i)(1|[^i]i|a|א)(׳?)$")

// MonthFromName parses a Hebrew month string name to determine the month number.
//
// With the exception of Adar 1/Adar 2, Hebrew months are unique to their second letter.
//
//	N         Nisan  (November?)
//	I         Iyyar
//	E        Elul
//	C        Cheshvan
//	K        Kislev
//	Si Sh     Sivan, Shvat
//	Ta Ti Te Tamuz, Tishrei, Tevet
//	Av Ad    Av, Adar
//
//	אב אד אי אל   אב אדר אייר אלול
//	ח            חשון
//	ט            טבת
//	כ            כסלו
//	נ            ניסן
//	ס            סיון
//	ש            שבט
//	תמ תש        תמוז תשרי
//
//	Adar1, Adar 1, Adar I, אדר א׳
//	Adar2, Adar 2, Adar II, אדר ב׳
func MonthFromName(monthName string) (HMonth, error) {
	// Only the first two runes are ever examined, so decode just those rather
	// than allocating a lowercased copy and a []rune of the whole string.
	r0, size := utf8.DecodeRuneInString(monthName)
	if size == 0 {
		return 0, ErrMonthName
	}
	var r1 rune
	if size < len(monthName) {
		r1, _ = utf8.DecodeRuneInString(monthName[size:])
	}
	r0, r1 = toLowerASCII(r0), toLowerASCII(r1)
	switch r0 {
	case 'n', 'נ':
		if r1 == 'o' {
			break // this catches "november"
		}
		return Nisan, nil
	case 'i':
		return Iyyar, nil
	case 'e':
		return Elul, nil
	case 'c', 'ח':
		return Cheshvan, nil
	case 'k', 'כ':
		return Kislev, nil
	case 's':
		switch r1 {
		case 'i':
			return Sivan, nil
		case 'h':
			return Shvat, nil
		}
	case 't':
		switch r1 {
		case 'a':
			return Tamuz, nil
		case 'i':
			return Tishrei, nil
		case 'e':
			return Tevet, nil
		}
	case 'a':
		switch r1 {
		case 'v':
			return Av, nil
		case 'd':
			if adarRegex.MatchString(monthName) {
				return Adar1, nil
			}
			return Adar2, nil // else assume sheini
		}
	case 'ס':
		return Sivan, nil
	case 'ט':
		return Tevet, nil
	case 'ש':
		return Shvat, nil
	case 'א':
		switch r1 {
		case 'ב':
			return Av, nil
		case 'ד':
			if adarRegex.MatchString(monthName) {
				return Adar1, nil
			}
			return Adar2, nil // else assume sheini
		case 'י':
			return Iyyar, nil
		case 'ל':
			return Elul, nil
		}
	case 'ת':
		switch r1 {
		case 'מ':
			return Tamuz, nil
		case 'ש':
			return Tishrei, nil
		}
	}
	return 0, ErrMonthName
}

// toLowerASCII lowercases a rune if it is an ASCII letter. Hebrew is caseless,
// so this covers every alphabet MonthFromName accepts.
func toLowerASCII(r rune) rune {
	if 'A' <= r && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

// onOrBefore returns the HDate of the given day of the week on or before
// rataDie. The methods below that call it panic if the day they want is
// before the first or after the last supported day.
func onOrBefore(dayOfWeek time.Weekday, rataDie greg.RD) HDate {
	return MustFromRD(rataDie.OnOrBefore(dayOfWeek))
}

// Before returns an HDate representing the dayOfWeek before
// the Hebrew date specified by hd.
func (hd HDate) Before(dayOfWeek time.Weekday) HDate {
	return onOrBefore(dayOfWeek, hd.Abs()-1)
}

// OnOrBefore returns an HDate corresponding to the dayOfWeek on or before
// the Hebrew date specified by hd.
func (hd HDate) OnOrBefore(dayOfWeek time.Weekday) HDate {
	return onOrBefore(dayOfWeek, hd.Abs())
}

// Nearest returns an HDate representing the nearest dayOfWeek to
// the Hebrew date specified by hd.
func (hd HDate) Nearest(dayOfWeek time.Weekday) HDate {
	return onOrBefore(dayOfWeek, hd.Abs()+3)
}

// OnOrAfter returns an HDate corresponding to the dayOfWeek on or after
// the Hebrew date specified by hd.
func (hd HDate) OnOrAfter(dayOfWeek time.Weekday) HDate {
	return onOrBefore(dayOfWeek, hd.Abs()+6)
}

// After returns an HDate corresponding to the dayOfWeek after
// the Hebrew date specified by hd.
func (hd HDate) After(dayOfWeek time.Weekday) HDate {
	return onOrBefore(dayOfWeek, hd.Abs()+7)
}

type hdJSON struct {
	Year  int    `json:"hy"` // Hebrew year
	Month string `json:"hm"` // Hebrew month ("Kislev", "Adar I", ...)
	Day   int    `json:"hd"` // Hebrew day of month (1-30)
}

// MarshalJSON implements the json.Marshaler interface.
func (hd HDate) MarshalJSON() ([]byte, error) {
	tmp := hdJSON{
		Year:  hd.Year(),
		Month: hd.MonthName("en"),
		Day:   hd.Day(),
	}
	return json.Marshal(tmp)
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (hd *HDate) UnmarshalJSON(b []byte) error {
	var tmp hdJSON
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}
	month, err := MonthFromName(tmp.Month)
	if err != nil {
		return err
	}
	parsed, err := New(tmp.Year, month, tmp.Day)
	if err != nil {
		return err
	}
	*hd = parsed
	return nil
}
