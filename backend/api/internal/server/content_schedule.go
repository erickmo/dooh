package server

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"promodisplay/internal/store"
)

// The schedule of a content in the API and the forms: show_days is "all" or a list such as "mon,tue,fri";
// show_from and show_until are clock times "HH:MM" in the client's zone. show_until may be "24:00" (end of the day).

var dayNames = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

var clockPattern = regexp.MustCompile(`^(\d{2}):(\d{2})$`)

// daysFrom reads a day list into a mask. "" and "all" mean every day. A list must name at least one known day.
func daysFrom(text string) (uint8, bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" || text == "all" {
		return store.AllDays, true
	}
	var mask uint8
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		i := -1
		for k, name := range dayNames {
			if part == name {
				i = k
			}
		}
		if i < 0 {
			return 0, false
		}
		mask |= 1 << i
	}
	return mask, mask != 0
}

// daysText writes a mask as the API reads it: "all", or the names of the days in order.
func daysText(mask uint8) string {
	if mask&store.AllDays == store.AllDays {
		return "all"
	}
	var names []string
	for k, name := range dayNames {
		if mask&(1<<k) != 0 {
			names = append(names, name)
		}
	}
	return strings.Join(names, ",")
}

// clockMinutes reads "HH:MM" as minutes after midnight. "24:00" is allowed only when endOfDay is set.
func clockMinutes(text string, endOfDay bool) (int, bool) {
	if endOfDay && text == "24:00" {
		return store.DayMinutes, true
	}
	m := clockPattern.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	// the pattern admits only two digits each, so the conversion cannot fail
	h, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	if h > 23 || min > 59 {
		return 0, false
	}
	return h*60 + min, true
}

// clockText writes minutes after midnight as "HH:MM"; the end of the day is "24:00".
func clockText(minutes int) string {
	if minutes >= store.DayMinutes {
		return "24:00"
	}
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}
