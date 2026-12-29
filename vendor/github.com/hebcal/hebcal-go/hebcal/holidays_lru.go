package hebcal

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
	"container/list"
	"sync"
)

// holidayYearLRU is a fixed-capacity cache of holidayYear values that drops
// the least recently used one when full. It is safe for concurrent use.
type holidayYearLRU struct {
	mu       sync.Mutex // a plain Mutex: get reorders the list too
	capacity int
	order    *list.List // of *holidayYearEntry, most recently used first
	entries  map[holidaysYearKey]*list.Element
}

type holidayYearEntry struct {
	key   holidaysYearKey
	value *holidayYear
}

func newHolidayYearLRU(capacity int) *holidayYearLRU {
	return &holidayYearLRU{
		capacity: capacity,
		order:    list.New(),
		entries:  make(map[holidaysYearKey]*list.Element),
	}
}

// get returns the value cached for key, or nil, and marks it as just used.
func (c *holidayYearLRU) get(key holidaysYearKey) *holidayYear {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return nil
	}
	c.order.MoveToFront(el)
	return el.Value.(*holidayYearEntry).value
}

// add caches value for key and returns the value to use. When another
// goroutine computed and added the same key first, that is the one already
// cached, so that every caller shares it.
func (c *holidayYearLRU) add(key holidaysYearKey, value *holidayYear) *holidayYear {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		c.order.MoveToFront(el)
		return el.Value.(*holidayYearEntry).value
	}
	c.entries[key] = c.order.PushFront(&holidayYearEntry{key, value})
	if c.order.Len() > c.capacity {
		oldest := c.order.Remove(c.order.Back()).(*holidayYearEntry)
		delete(c.entries, oldest.key)
	}
	return value
}
