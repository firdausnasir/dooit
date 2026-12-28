package statement

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/money"
)

// This file finds dates, amounts and column headings in one line of statement text.

const monthNames = `JAN(?:UARY|UARI)?|FEB(?:RUARY|RUARI)?|MAR(?:CH)?|MAC|APR(?:IL)?|MAY|MEI|JUNE?|JULY?|JULAI|AUG(?:UST)?|OGOS?|SEPT?(?:EMBER)?|OCT(?:OBER)?|OKT(?:OBER)?|NOV(?:EMBER)?|DEC(?:EMBER)?|DIS(?:EMBER)?`

var (
	dateRe = regexp.MustCompile(`(?i)\b(?:(\d{4})-(\d{2})-(\d{2})|(\d{1,2})[/-](\d{1,2})(?:[/-](\d{4}|\d{2}))?|(\d{1,2})[ -]?(` + monthNames + `)(?:[ ,-]{0,2}(20\d{2})|[-'](\d{2}))?)\b`)

	// "14 DEC 26" needs a clear gap after it, so that "14 DEC 24 HOUR GYM" and
	// "14 DEC 15 DEC" are not read as years.
	spacedYearRe = regexp.MustCompile(`^ (\d{2})(?:\s{2,}|$)`)

	amountRe = regexp.MustCompile(`(?i)(?:\b(?:RM|MYR) ?)?([-+(]?) ?(\d{1,3}(?:,\d{3})+\.\d{2}|\d*\.\d{2})( {0,12}(?:CR|DR)\b|[-+)])?`)

	outHeaderRe     = regexp.MustCompile(`(?i)withdrawals?|debits?|pengeluaran|money out|paid out|keluar`)
	inHeaderRe      = regexp.MustCompile(`(?i)deposits?|credits?|kredit|simpanan|money in|paid in|masuk`)
	balanceHeaderRe = regexp.MustCompile(`(?i)balance|baki`)
)

type dateMatch struct {
	day, month, year int // year is 0 when the statement leaves it out
	start, end       int
}

func (d dateMatch) time() time.Time {
	return time.Date(d.year, time.Month(d.month), d.day, 0, 0, 0, 0, time.UTC)
}

// resolve fills in a missing year: the latest year that does not put the row
// after the statement closed. This handles January statements with December rows.
func (d dateMatch) resolve(end time.Time) time.Time {
	if d.year == 0 {
		d.year = end.Year()
		if d.time().After(end.AddDate(0, 0, 7)) {
			d.year--
		}
	}
	return d.time()
}

func findDates(line string) []dateMatch {
	var out []dateMatch
	for _, m := range dateRe.FindAllStringSubmatchIndex(line, -1) {
		group := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return line[m[2*i]:m[2*i+1]]
		}
		d := dateMatch{start: m[0], end: m[1]}
		switch {
		case group(1) != "":
			d.year, d.month, d.day = atoi(group(1)), atoi(group(2)), atoi(group(3))
		case group(4) != "":
			d.day, d.month, d.year = atoi(group(4)), atoi(group(5)), atoi(group(6))
		default:
			d.day, d.month, d.year = atoi(group(7)), monthNumber(group(8)), atoi(group(9)+group(10))
			if d.year == 0 {
				if y := spacedYearRe.FindStringSubmatch(line[d.end:]); y != nil {
					d.year, d.end = atoi(y[1]), d.end+3
				}
			}
		}
		if d.year > 0 && d.year < 100 {
			d.year += 2000
		}
		if d.year != 0 && (d.year < 2000 || d.year > 2099) {
			continue
		}
		year := d.year
		if year == 0 {
			year = 2024 // a leap year, so 29 Feb stays valid until the year is known
		}
		if d.month < 1 || d.month > 12 || d.day < 1 || d.day > daysIn(year, time.Month(d.month)) {
			continue
		}
		out = append(out, d)
	}
	return out
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// atoi reads digits already matched by a regular expression.
func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

// monthNumber accepts English and Malay month names.
func monthNumber(name string) int {
	switch strings.ToUpper(name)[:3] {
	case "JAN":
		return 1
	case "FEB":
		return 2
	case "MAR", "MAC":
		return 3
	case "APR":
		return 4
	case "MAY", "MEI":
		return 5
	case "JUN":
		return 6
	case "JUL":
		return 7
	case "AUG", "OGO":
		return 8
	case "SEP":
		return 9
	case "OCT", "OKT":
		return 10
	case "NOV":
		return 11
	default:
		return 12
	}
}

// leadingDates returns the one or two dates that open a row, and where the rest starts.
func leadingDates(line string) ([]dateMatch, int) {
	pos := 0
	var out []dateMatch
	for _, d := range findDates(line) {
		if len(out) == 2 || strings.TrimSpace(line[pos:d.start]) != "" {
			break
		}
		// A second date is written like the first. "14/12 7-11 MART" has only one.
		if len(out) == 1 && dateShape(line[d.start:d.end]) != dateShape(line[out[0].start:out[0].end]) {
			break
		}
		out, pos = append(out, d), d.end
	}
	return out, pos
}

func dateShape(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9':
			return -1
		case r == '/' || r == '-' || r == ' ' || r == '\'':
			return r
		default:
			return 'A'
		}
	}, s)
}

type amount struct {
	cents      int64
	mark       string // "+" (also CR), "-" (also DR and brackets) or ""
	debitMark  bool   // printed with DR
	start, end int
}

func findAmounts(line string) []amount {
	var out []amount
	for _, m := range amountRe.FindAllStringSubmatchIndex(line, -1) {
		if m[4] > 0 && strings.ContainsAny(line[m[4]-1:m[4]], "0123456789.,/") {
			continue
		}
		if m[1] < len(line) && strings.ContainsAny(line[m[1]:m[1]+1], "0123456789%/.,") {
			continue
		}
		digits := line[m[4]:m[5]]
		if digits[0] == '.' {
			digits = "0" + digits
		}
		cents, err := money.Parse(digits)
		if err != nil {
			continue
		}
		prefix, suffix := line[m[2]:m[3]], ""
		if m[6] >= 0 {
			suffix = strings.ToUpper(strings.TrimSpace(line[m[6]:m[7]]))
		}
		a := amount{cents: cents, debitMark: suffix == "DR", start: m[0], end: m[1]}
		switch {
		case suffix == "CR" || suffix == "+" || prefix == "+":
			a.mark = "+"
		case suffix != "" || prefix != "":
			a.mark = "-"
		}
		out = append(out, a)
	}
	return out
}

// trailingAmounts keeps only the amounts that close the line with nothing between them.
func trailingAmounts(line string) []amount {
	all := findAmounts(line)
	limit, first := len(line), len(all)
	for i := len(all) - 1; i >= 0; i-- {
		if strings.TrimSpace(line[all[i].end:limit]) != "" {
			break
		}
		first, limit = i, all[i].start
	}
	return all[first:]
}

type columns struct{ out, in, balance int }

// findColumns recognises a "Withdrawal   Deposit   Balance" heading. Amounts are
// right-aligned under these words, so it records right edges.
func findColumns(line string) (columns, bool) {
	out, in, balance := outHeaderRe.FindStringIndex(line), inHeaderRe.FindStringIndex(line), balanceHeaderRe.FindStringIndex(line)
	if out == nil || in == nil || balance == nil || len(findAmounts(line)) > 0 {
		return columns{}, false
	}
	left, right := out, in
	if in[0] < out[0] {
		left, right = in, out
	}
	if left[1] > right[0] || !strings.Contains(line[left[1]:right[0]], "  ") || balance[0] < right[1] {
		return columns{}, false
	}
	return columns{column(line, out[1]), column(line, in[1]), column(line, balance[1])}, true
}

func column(line string, byteOffset int) int { return utf8.RuneCountInString(line[:byteOffset]) }

func (c columns) nearest(edge int) int {
	best := c.out
	for _, candidate := range []int{c.in, c.balance} {
		if money.Abs(int64(edge-candidate)) < money.Abs(int64(edge-best)) {
			best = candidate
		}
	}
	return best
}
