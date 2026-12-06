// Hebcal's tanakhyomi package calculates Tanakh Yomi, a schedule for
// completing the Tanakh annually according to the ancient Masoretic
// division into sedarim. The cycle begins on 23 Tishrei (the day after
// Shmini Atzeret in Israel) and skips Shabbat and the major festivals.
package tanakhyomi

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
	"sync"
	"time"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
)

const (
	joshua   = "Joshua"
	jeremiah = "Jeremiah"
	ruth     = "Ruth"
	shir     = "Song of Songs"
)

// TanakhYomiStart is the R.D. number of the start of the Tanakh Yomi
// cycle, Tuesday 26 October 1948 (23 Tishrei 5709).
var TanakhYomiStart = greg.MustToRD(1948, time.October, 26)

type book struct {
	name  string
	blatt int
}

var books = []book{
	{joshua, 14},
	{"Judges", 14},
	{"Samuel", 34},
	{"Kings", 35},
	{"Isaiah", 26},
	{jeremiah, 31},
	{"Ezekiel", 29},
	{"Minor Prophets", 21},
	{"Psalms", 19},
	{"Proverbs", 8},
	{"Job", 8},
	{shir, 1},
	{ruth, 1},
	{"Lamentations", 1},
	{"Ecclesiastes", 4},
	{"Esther", 5},
	{"Daniel", 7},
	{"Ezra and Nehemiah", 10},
	{"Chronicles", 25},
	{"Chronicles", 25},
}

// Reading is one day's Tanakh Yomi reading: a single Masoretic seder
// (verse range) within one of the books of Tanakh.
type Reading struct {
	Name   string // Book name, e.g. "Isaiah", "Minor Prophets", "Chronicles"
	Blatt  string // Seder number, usually numeric but may be e.g. "4.1"
	Verses string // Masoretic verse range, e.g. "55:13-58:13" or "Zephaniah 3:20"
}

// String returns the untranslated description, e.g. "Isaiah Seder 23".
func (r Reading) String() string {
	return r.Name + " Seder " + r.Blatt
}

func makeReading(name, blatt string) Reading {
	return Reading{Name: name, Blatt: blatt, Verses: masoreticVerses(name, blatt)}
}

func masoreticVerses(name, blatt string) string {
	if n, err := strconv.Atoi(blatt); err == nil {
		arr := masoreticRegular[name]
		if n >= 1 && n <= len(arr) {
			return arr[n-1]
		}
		return ""
	}
	return masoreticSplit[name][blatt]
}

// New calculates the Tanakh Yomi reading for the given date.
//
// The second return value is false when there is no reading: before the
// cycle began (26 October 1948), on Shabbat, and on the major festivals
// the schedule skips (Pesach I/VII, Shavuot, Rosh Hashana, Yom Kippur,
// Sukkot I, Shmini Atzeret, Purim, Yom HaAtzma'ut, Tish'a B'Av).
func New(hd hdate.HDate) (Reading, bool) {
	cday := hd.Abs()
	if cday < TanakhYomiStart {
		return Reading{}, false
	}
	if skipDay(hd) {
		return Reading{}, false
	}
	hyear := hd.Year()
	rh := hdate.MustToRD(hyear, hdate.Tishrei, 1)
	startAbs := rh + 22 // 23 Tishrei
	if hyear >= hdate.MaxYear && cday >= startAbs {
		// This cycle ends on 22 Tishrei of the next year, past the last
		// Hebrew year hebcal-go supports, so its length is unknown.
		return Reading{}, false
	}
	if cday < startAbs {
		// Tail of the previous year's cycle (Chronicles), read 1-22 Tishrei.
		rhDow := rh % 7
		blatt := 12
		if rhDow == 4 {
			blatt = 11
		} else if rhDow == 6 {
			blatt = 10
		}
		blatt += countReadingDays(rh+2, cday)
		return makeReading("Chronicles", strconv.Itoa(blatt)), true
	}

	total := countReadingDays(startAbs, cday)
	rt := makeReadingTable(hyear)
	for _, el := range rt.table {
		if total < el.blatt {
			blatt := total + 1
			name := el.name
			if (rt.longShir && name == shir) || (rt.longRuth && name == ruth) {
				return makeReading(name, "1."+strconv.Itoa(blatt)), true
			}
			if rt.longJoshua && name == joshua && blatt >= 4 {
				switch blatt {
				case 4:
					return makeReading(name, "4.1"), true
				case 5:
					return makeReading(name, "4.2"), true
				default:
					return makeReading(name, strconv.Itoa(blatt-1)), true
				}
			}
			if rt.longJeremiah && name == jeremiah && blatt >= 9 {
				switch blatt {
				case 9:
					return makeReading(name, "9.1"), true
				case 10:
					return makeReading(name, "9.2"), true
				default:
					return makeReading(name, strconv.Itoa(blatt-1)), true
				}
			}
			return makeReading(name, strconv.Itoa(blatt)), true
		}
		total -= el.blatt
	}
	panic("internal error: tanakh yomi reading not found")
}

type readingTable struct {
	table        []book
	longRuth     bool
	longShir     bool
	longJeremiah bool
	longJoshua   bool
}

// makeReadingTable returns the reading table for the given Hebrew year,
// building it on first use and caching it thereafter.
func makeReadingTable(year int) readingTable {
	readingTableCacheMu.Lock()
	defer readingTableCacheMu.Unlock()
	if rt, ok := readingTableCache[year]; ok {
		return rt
	}
	rt := buildReadingTable(year)
	if len(readingTableCache) >= maxCachedYears {
		readingTableCache = map[int]readingTable{}
	}
	readingTableCache[year] = rt
	return rt
}

var (
	readingTableCacheMu sync.Mutex
	readingTableCache   = map[int]readingTable{}
)

// buildReadingTable adjusts the seder counts for the given Hebrew year so
// that the cycle exactly fills the available reading days, splitting
// chapters at the end of the book list when there are extra days.
func buildReadingTable(year int) readingTable {
	numDays := calculateNumDaysToRead(year)
	count := numDays
	if hdate.IsLeapYear(year) {
		count = numDays - 25
	}
	extra := count - 293
	table := append([]book(nil), books...)
	rt := readingTable{table: table}
	switch extra {
	case 0:
		// no adjustments
	case 4:
		table[0] = book{joshua, 15} // Joshua 4 splits across two days
		rt.longJoshua = true
		fallthrough
	case 3:
		table[5] = book{jeremiah, 32} // Jeremiah 9 splits across two days
		rt.longJeremiah = true
		fallthrough
	case 2:
		table[11] = book{shir, 2} // Shir HaShirim gets 2 days
		rt.longShir = true
		fallthrough
	case 1:
		table[12] = book{ruth, 2} // Ruth gets 2 days
		rt.longRuth = true
	default:
		panic("tanakh yomi: unexpected extra count for year " + strconv.Itoa(year))
	}
	return rt
}

// calculateNumDaysToRead counts the reading days (excluding Shabbat and
// skipped festivals) from 23 Tishrei of year to 22 Tishrei of year+1.
func calculateNumDaysToRead(year int) int {
	startAbs := hdate.MustToRD(year, hdate.Tishrei, 23)
	endAbs := hdate.MustToRD(year, hdate.Elul, 29) + 22 // 22 Tishrei of year+1
	return countReadingDays(startAbs, endAbs+1)
}

// yearReadingDays holds the prefix sums of reading days for one Hebrew year.
type yearReadingDays struct {
	rh     greg.RD // R.D. day number of 1 Tishrei
	length greg.RD // length of the Hebrew year in days
	prefix []int32 // prefix[i] is the number of reading days in [rh, rh+i)
}

// Counting reading days one at a time costs hundreds of skipDay calls per
// query. Instead, resolve a whole Hebrew year at once and cache the prefix
// sums, so that repeated queries -- overwhelmingly for dates in the same
// year or two -- reduce to slice subtraction.
var (
	yearCacheMu sync.Mutex
	yearCache   = map[int]*yearReadingDays{}
)

// maxCachedYears keeps the caches bounded when callers sweep across many years.
const maxCachedYears = 64

func getYearReadingDays(year int) *yearReadingDays {
	yearCacheMu.Lock()
	defer yearCacheMu.Unlock()
	if info, ok := yearCache[year]; ok {
		return info
	}
	rh := hdate.MustToRD(year, hdate.Tishrei, 1)
	length := greg.RD(hdate.DaysInYear(year))
	prefix := make([]int32, length+1)
	count := int32(0)
	for i := greg.RD(0); i < length; i++ {
		prefix[i] = count
		if !skipDayAbs(rh + i) {
			count++
		}
	}
	prefix[length] = count
	info := &yearReadingDays{rh: rh, length: length, prefix: prefix}
	if len(yearCache) >= maxCachedYears {
		yearCache = map[int]*yearReadingDays{}
	}
	yearCache[year] = info
	return info
}

// countReadingDays returns the number of reading days (days that are not
// skipped) in the half-open range [startAbs, endAbs).
func countReadingDays(startAbs, endAbs greg.RD) int {
	count := 0
	for abs := startAbs; abs < endAbs; {
		info := getYearReadingDays(hdate.MustFromRD(abs).Year())
		stop := info.rh + info.length
		if endAbs < stop {
			stop = endAbs
		}
		count += int(info.prefix[stop-info.rh] - info.prefix[abs-info.rh])
		abs = stop
	}
	return count
}

func skipDayAbs(abs greg.RD) bool {
	return skipDay(hdate.MustFromRD(abs))
}

// skipDay reports whether Tanakh Yomi is not studied on the given date.
// It decides from the Hebrew month and day alone: Shabbat, the days that
// are Chag in Israel (Rosh Hashana, Yom Kippur, Sukkot I, Shmini Atzeret,
// Pesach I/VII, Shavuot), Purim, Tish'a B'Av (and its postponed Sunday)
// and Yom HaAtzma'ut.
func skipDay(hd hdate.HDate) bool {
	dow := hd.Weekday()
	if dow == time.Saturday {
		return true
	}
	dd := hd.Day()
	switch hd.Month() {
	case hdate.Tishrei:
		// Rosh Hashana, Yom Kippur, Sukkot I, Shmini Atzeret (Israel)
		return dd == 1 || dd == 2 || dd == 10 || dd == 15 || dd == 22
	case hdate.Nisan:
		// Pesach I and VII (Israel)
		return dd == 15 || dd == 21
	case hdate.Iyyar:
		return dd == yomHaAtzmautDay(hd.Year())
	case hdate.Sivan:
		// Shavuot (Israel)
		return dd == 6
	case hdate.Av:
		// Tish'a B'Av, or observed on 10 Av when 9 Av is Shabbat
		return dd == 9 || (dd == 10 && dow == time.Sunday)
	case hdate.Adar1:
		return dd == 14 && !hdate.IsLeapYear(hd.Year())
	case hdate.Adar2:
		return dd == 14
	default:
		return false
	}
}

// yomHaAtzmautDay returns the day of Iyyar on which Yom HaAtzma'ut is
// observed: 5 Iyyar, moved earlier to Thursday when it would fall on
// Friday or Shabbat, and (from 5764) moved from Monday to Tuesday so Yom
// HaZikaron does not begin on Motzei Shabbat.
func yomHaAtzmautDay(year int) int {
	pdow := hdate.MustToRD(year, hdate.Nisan, 15) % 7
	switch {
	case pdow == 0:
		return 3
	case pdow == 6:
		return 4
	case year >= 5764 && pdow == 2:
		return 6
	}
	return 5
}
