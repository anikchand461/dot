package stats

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Recaps: a summary of one month, or a whole year, made into a picture
// once the month (or year) is over.

// PenStat is one pen's stroke count in a recap period.
type PenStat struct {
	Name    string
	Strokes int64
}

// Recap is what a month or a year looked like.
type Recap struct {
	Key        string // "2026-11" for a month, "2026" for a year
	Year       bool
	Title      string // "November 2026", "2026"
	From, To   time.Time
	Total      int64 // seconds of writing
	BestDay    time.Time
	Best       int64 // seconds, on BestDay
	ActiveDays int
	Days       int // days in the period
	Streak     int // the longest run of days inside it
	Strokes    int64
	Highlights int64
	Shapes     int64
	Texts      int64
	Fills      int64
	Lassos     int64
	Pages      int64
	PDFs       int64
	Exports    int64
	Pen        string // the pen used most ("" if none)
	PenStrokes int64
	PensUsed   int
	TopPens    []PenStat // up to 3 most-used pens/highlighter
	Persona    string // unique title based on tool usage & rhythm
	Comment    string // personalized summary comment
	Badges     []Badge // earned in the period
	Months     [12]int64
	Daily      map[string]int64 // seconds per day ("2026-11-05")
	Level      int              // as of the end of the period (or now)
}

// MonthRecap sums up one month.
func MonthRecap(d Data, year int, month time.Month, loc *time.Location) Recap {
	from := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	to := from.AddDate(0, 1, -1)
	r := recap(d, from, to, []string{from.Format("2006-01")})
	r.Key, r.Title = from.Format("2006-01"), from.Format("January 2006")
	return r
}

// YearRecap sums up one year.
func YearRecap(d Data, year int, loc *time.Location) Recap {
	from := time.Date(year, 1, 1, 0, 0, 0, 0, loc)
	to := time.Date(year, 12, 31, 0, 0, 0, 0, loc)
	var months []string
	for m := 1; m <= 12; m++ {
		months = append(months, fmt.Sprintf("%04d-%02d", year, m))
	}
	r := recap(d, from, to, months)
	r.Key, r.Title, r.Year = fmt.Sprint(year), fmt.Sprint(year), true
	return r
}

func recap(d Data, from, to time.Time, months []string) Recap {
	r := Recap{From: from, To: to, Days: int(to.Sub(from).Hours()/24+0.5) + 1, Daily: map[string]int64{}}
	f, t := from.Format("2006-01-02"), to.Format("2006-01-02")
	var active []string
	for k, v := range d.Days {
		if k < f || k > t {
			continue
		}
		r.Total += v
		r.Daily[k] = v
		if v > r.Best {
			r.Best = v
			r.BestDay, _ = time.ParseInLocation("2006-01-02", k, from.Location())
		}
		if v >= ActiveDay {
			active = append(active, k)
		}
		if m, err := time.Parse("2006-01-02", k); err == nil && from.Year() == to.Year() {
			r.Months[m.Month()-1] += v
		}
	}
	r.ActiveDays = len(active)
	sort.Strings(active)
	run := 0
	var prev string
	for _, k := range active {
		if t, err := time.Parse("2006-01-02", prev); err == nil && t.AddDate(0, 0, 1).Format("2006-01-02") == k {
			run++
		} else {
			run = 1
		}
		prev = k
		r.Streak = max(r.Streak, run)
	}
	pens := map[string]int64{}
	for _, m := range months {
		r.Strokes += d.Counts["m."+m+".stroke"]
		r.Highlights += d.Counts["m."+m+".highlight"]
		r.Shapes += d.Counts["m."+m+".shape"]
		r.Texts += d.Counts["m."+m+".text"]
		r.Fills += d.Counts["m."+m+".fill"]
		r.Lassos += d.Counts["m."+m+".lasso"]
		r.Pages += d.Counts["m."+m+".page.add"]
		r.PDFs += d.Counts["m."+m+".pdf.open"]
		r.Exports += d.Counts["m."+m+".export"]
		for _, p := range PenNames {
			pens[p] += d.Counts["m."+m+".pen."+p]
		}
		pens["Highlighter"] += d.Counts["m."+m+".highlight"]
	}
	for _, p := range PenNames {
		if pens[p] > 0 {
			r.PensUsed++
		}
	}
	var ranked []PenStat
	for _, p := range append(append([]string{}, PenNames...), "Highlighter") {
		if pens[p] > 0 {
			ranked = append(ranked, PenStat{Name: p, Strokes: pens[p]})
		}
		if pens[p] > r.PenStrokes {
			r.Pen, r.PenStrokes = p, pens[p]
		}
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Strokes != ranked[j].Strokes {
			return ranked[i].Strokes > ranked[j].Strokes
		}
		return ranked[i].Name < ranked[j].Name
	})
	if len(ranked) > 3 {
		ranked = ranked[:3]
	}
	r.TopPens = ranked
	r.Persona, r.Comment = recapComment(r)
	for _, b := range Badges {
		if when, ok := d.Badges[b.ID]; ok && when >= f && when <= t {
			r.Badges = append(r.Badges, b)
		}
	}
	r.Level, _, _, _ = Level(d, to.AddDate(0, 0, 1))
	return r
}

func recapComment(r Recap) (string, string) {
	switch {
	case r.Total == 0:
		return "Fresh Canvas", "A blank page waiting for its first spark — pick a pen and start your story."
	case r.Shapes >= 40 && r.Shapes*4 >= max(1, r.Strokes):
		return "The Architect", fmt.Sprintf("Every line had a purpose — %s shapes and %s fills turned ideas into crisp structure.", Commas(r.Shapes), Commas(r.Fills))
	case r.Texts >= 30 && r.Texts*5 >= max(1, r.Strokes):
		return "The Wordsmith", fmt.Sprintf("Where crisp typing meets expressive ink — %s text blocks woven with %s strokes.", Commas(r.Texts), Commas(r.Strokes))
	case r.Highlights >= 50 && (r.PDFs >= 3 || r.Highlights*3 >= max(1, r.Strokes)):
		return "The Neon Scholar", fmt.Sprintf("Curiosity in full colour — %s highlights across %s PDFs turned reading into insight.", Commas(r.Highlights), Commas(r.PDFs))
	case r.Streak >= 14 || r.ActiveDays >= 20:
		return "Relentless Rhythm", fmt.Sprintf("Unstoppable momentum — %d active days and a %d-day streak turned ink into a daily ritual.", r.ActiveDays, r.Streak)
	case r.Pen == "Brush" || r.Pen == "Calligraphy" || r.Pen == "Rainbow" || r.Pen == "Glitter":
		return "Expressive Flow", fmt.Sprintf("Bold, fluid, and unmistakably yours — %s led your canvas with %s strokes.", r.Pen, Commas(r.PenStrokes))
	case r.PensUsed >= 4:
		return "Tool Explorer", fmt.Sprintf("Fearless on the page — you danced across %d different pens and %s fresh pages.", r.PensUsed, Commas(r.Pages))
	default:
		return "Steady Hand", fmt.Sprintf("Quiet focus, real momentum — %s strokes across %d active %s.", Commas(r.Strokes), r.ActiveDays, map[bool]string{true: "day", false: "days"}[r.ActiveDays == 1])
	}
}

// When recaps are made: a month's recap appears starting on the 25th of
// that month and stays available through the 2nd of the next month.
// The year in review appears on 1–10 January.
const (
	monthRecapStartDay = 25 // 25th of the month
	monthRecapEndDay   = 2  // 2nd of the next month
	yearRecapDays      = 10 // 1–10 January
)

// DueRecaps lists the recaps to make now, oldest first:
// - on the 1st–2nd: last month's recap (if it had writing and isn't made yet)
// - on the 25th–end of month: this month's recap (if it had writing and isn't made yet)
// - on 25–31 December or 1–10 January: that year's recap (if it had writing and isn't made yet)
func DueRecaps(d Data, now time.Time) []string {
	var due []string
	if now.Day() <= monthRecapEndDay {
		last := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
		if key := last.Format("2006-01"); d.Counts["recap."+key] == 0 && hasWriting(d, key) {
			due = append(due, key)
		}
	}
	if now.Day() >= monthRecapStartDay {
		if key := now.Format("2006-01"); d.Counts["recap."+key] == 0 && hasWriting(d, key) {
			due = append(due, key)
		}
	}
	if now.Month() == time.December && now.Day() >= monthRecapStartDay {
		if y := fmt.Sprint(now.Year()); d.Counts["recap."+y] == 0 && hasWriting(d, y) {
			due = append(due, y)
		}
	}
	if now.Month() == time.January && now.Day() <= yearRecapDays {
		if y := fmt.Sprint(now.Year() - 1); d.Counts["recap."+y] == 0 && hasWriting(d, y) {
			due = append(due, y)
		}
	}
	return due
}

func hasWriting(d Data, prefix string) bool {
	for k, v := range d.Days {
		if strings.HasPrefix(k, prefix) && v >= ActiveDay {
			return true
		}
	}
	return false
}

// RecapMade records that the recap for key was made, so it isn't again.
func RecapMade(key string) {
	rec.Lock()
	defer rec.Unlock()
	if rec.opened {
		rec.d.Counts["recap."+key] = 1
		rec.dirty = true
	}
}

// RecapExpired reports whether a recap is outside its active viewing window:
// - monthly ("2006-01"): active from the 25th of that month through the 2nd of the next month
// - yearly ("2006"): active 25 December of that year through 10 January of the following year
func RecapExpired(d Data, key string, now time.Time) bool {
	var y, m int
	if n, _ := fmt.Sscanf(key, "%d-%d", &y, &m); n == 2 {
		loc := now.Location()
		start := time.Date(y, time.Month(m), monthRecapStartDay, 0, 0, 0, 0, loc)
		end := time.Date(y, time.Month(m), 1, 0, 0, 0, 0, loc).AddDate(0, 1, monthRecapEndDay) // exclusive: 3rd of next month 00:00
		return now.Before(start) || !now.Before(end)
	}
	if n, _ := fmt.Sscanf(key, "%d", &y); n == 1 {
		loc := now.Location()
		start := time.Date(y, time.December, monthRecapStartDay, 0, 0, 0, 0, loc)
		end := time.Date(y+1, time.January, yearRecapDays+1, 0, 0, 0, 0, loc)
		return now.Before(start) || !now.Before(end)
	}
	return false
}

// VisibleRecaps lists made recaps that have not expired yet, newest first.
func VisibleRecaps(d Data, now time.Time) []string {
	var out []string
	for _, k := range MadeRecaps(d) {
		if !RecapExpired(d, k, now) {
			out = append(out, k)
		}
	}
	return out
}

// RecapFor builds the recap for a key ("2026-11" or "2026").
func RecapFor(d Data, key string, loc *time.Location) Recap {
	var y, m int
	if n, _ := fmt.Sscanf(key, "%d-%d", &y, &m); n == 2 {
		return MonthRecap(d, y, time.Month(m), loc)
	}
	fmt.Sscanf(key, "%d", &y)
	return YearRecap(d, y, loc)
}

// MadeRecaps lists the recaps made so far, newest first ("2026-12",
// "2026", "2026-11", …: a year comes before the January after it).
func MadeRecaps(d Data) []string {
	var keys []string
	for k, v := range d.Counts {
		if v > 0 && strings.HasPrefix(k, "recap.") {
			k = strings.TrimPrefix(k, "recap.")
			if len(k) == 4 {
				k += "-99" // a year sorts after its December
			}
			keys = append(keys, k)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	for i, k := range keys {
		keys[i] = strings.TrimSuffix(k, "-99")
	}
	return keys
}
