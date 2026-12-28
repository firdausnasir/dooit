package main

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The parser is bank-agnostic. It looks for rows that start with a date and end
// with an amount, then checks the result against the balances or totals that the
// statement itself prints. A statement that cannot be checked is imported but flagged.

const (
	accountCredit = "credit"
	accountDebit  = "debit"

	moneyOut = "debit"
	moneyIn  = "credit"
)

type Row struct {
	Date        time.Time
	Description string
	Cents       int64
	Direction   string
	Last4       string // the card this row belongs to, when the statement covers several
	balance     *int64
	signKnown   bool
}

type Statement struct {
	Bank       string
	Type       string
	Last4      string
	Start, End time.Time
	Rows       []Row
	Names      map[string]string // what the statement calls each card, by its last four digits
	Verified   bool
}

var (
	balanceRowRe = regexp.MustCompile(`(?i)(opening|previous|beginning|closing|ending|statement|outstanding) (statement )?balance|balance (b/?f|c/?f|brought|carried|from last|as at)|\bbaki (awal|akhir|permulaan|penutup|terdahulu|bawa|legar)`)
	openingRe    = regexp.MustCompile(`(?i)(opening|previous|beginning) (statement )?balance|balance (b/?f|brought|from last)|last statement balance|\bbaki (awal|permulaan|terdahulu)`)
	closingRe    = regexp.MustCompile(`(?i)(closing|ending|current|new|outstanding|statement) balance|total (amount due|outstanding|balance)|balance c/?f|\bbaki (akhir|penutup|semasa)`)
	summaryRe    = regexp.MustCompile(`(?i)^\W*((sub|grand)[ -]?total|total|jumlah|minimum|page|muka|credit limit|had kredit|ledger|available|uncleared)\b`)
	totalOutRe   = regexp.MustCompile(`(?i)total (debits?|withdrawals?|purchases?|charges)\b|jumlah debit`)
	totalInRe    = regexp.MustCompile(`(?i)total (credits?|deposits?|payments?)\b|jumlah kredit`)

	statementDateRe = regexp.MustCompile(`(?i)(statement|billing|closing) date|tarikh (penyata|bil)`)
	dueDateRe       = regexp.MustCompile(`(?i)due|tamat|bayar sebelum`)
	cardNumberRe    = regexp.MustCompile(`(?i)(?:^|[^\dX*])([3-6X*][\dX*]{3}[ -]?(?:[\dX*]{4}[ -]?[\dX*]{4}[ -]?|[\dX*]{6}[ -]?[\dX*])\d{4})(?:[^\d]|$)`)
	starredNumberRe = regexp.MustCompile(`\*+(\d[\d -]{11,21}\d)\*+`) // "**4111-1111-1111-1111**": decoration, not masking
	cardEndingRe    = regexp.MustCompile(`(?i)\bcard\b.{0,30}\b(?:ending|berakhir)\D{0,15}(\d{4})\b`)
	paymentLineRe   = regexp.MustCompile(`(?i)payment received|thank you|terima kasih`)
	accountNumberRe = regexp.MustCompile(`(?i)(?:account|a/c|acc|akaun)[^\d]{0,60}(\d[\d -]{6,20}\d)`)
	longNumberRe    = regexp.MustCompile(`\b\d(?:[ -]?\d){8,}\b`)
	creditHintRe    = regexp.MustCompile(`(?i)minimum (monthly )?payment|credit limit|credit card statement|payment due date|kad kredit|bayaran minimum`)
	debitHintRe     = regexp.MustCompile(`(?i)savings|current account|account statement|akaun simpanan|withdrawal|deposit|(opening|beginning|ending|closing) balance|account transactions`)
	incomingRe      = regexp.MustCompile(`(?i)\b(deposit|salary|gaji|interest|dividend|hibah|profit paid|refund|reversal|credit|transfer fr(om)?|inward|cashback)\b`)
	wordRe          = regexp.MustCompile(`\pL.*\pL`)
	cardProductRe   = regexp.MustCompile(`(?i)\b(visa|master ?card|amex|american express|unionpay|platinum|gold|signature|infinite|world|classic|titanium)\b`)
	cardWordsRe     = regexp.MustCompile(`(?i)^(card|visa|master ?card|amex|unionpay|platinum|gold|signature|infinite|world|classic|titanium|elite|credit|\s)+$`)
)

const unknownBank = "Unknown bank"

var (
	errLayout = errors.New("the layout of this PDF is not supported yet")
	errNoRows = errors.New("no transactions found in this PDF")
)

type bank struct {
	name    string
	pattern *regexp.Regexp
}

var banks = func() []bank {
	var out []bank
	for _, b := range [][2]string{
		{"Maybank", `maybank|malayan banking`}, {"CIMB", `cimb`}, {"Public Bank", `public (islamic )?bank|\bpbe?bank`},
		{"RHB", `\brhb\b`}, {"Hong Leong", `hong leong|\bhlb\b`}, {"AmBank", `ambank`},
		{"UOB", `\buob\b|united overseas`}, {"OCBC", `\bocbc\b`}, {"HSBC", `\bhsbc\b`},
		{"Standard Chartered", `standard chartered`}, {"Alliance Bank", `alliance (islamic )?bank`}, {"Affin", `affin`},
		{"Bank Islam", `bank islam\b`}, {"Bank Rakyat", `bank rakyat`}, {"BSN", `\bbsn\b|bank simpanan nasional`},
		{"Bank Muamalat", `muamalat`}, {"MBSB", `\bmbsb\b`}, {"Agrobank", `agrobank`}, {"AEON", `aeon (credit|bank)`},
		{"GXBank", `gx ?bank`}, {"Boost Bank", `boost bank`}, {"Ryt Bank", `ryt bank`}, {"Citibank", `citibank`},
		{"Touch 'n Go", `touch ['’]?n go`},
	} {
		out = append(out, bank{b[0], regexp.MustCompile(`(?i)` + b[1])})
	}
	return out
}()

// parseStatement reads pdftotext output. forcedType overrides card/account
// detection; leave it empty to detect.
func parseStatement(text, forcedType string) (*Statement, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	st := &Statement{Type: forcedType}
	if st.Type == "" {
		st.Type = detectType(text)
	}
	st.Bank, st.Last4 = identify(lines, st.Type)
	st.Start, st.End = findPeriod(lines)
	if st.End.IsZero() {
		return nil, errLayout
	}
	if st.Start.IsZero() {
		st.Start = cycleStart(st.End)
	}

	if st.Type == accountCredit {
		st.Rows = creditRows(lines, st.End)
		st.Names = cardNames(lines)
		st.Verified = creditAddsUp(lines, st.Rows)
	} else {
		st.Rows = debitRows(lines, st.End)
		st.Verified = resolveDebits(lines, st.Rows)
	}
	if len(st.Rows) == 0 {
		if st.Bank == unknownBank || st.Last4 == "" {
			return nil, errLayout
		}
		return st, errNoRows // an unused card, or a layout that is not understood
	}
	st.Verified = st.Verified || totalsMatch(lines, st.Rows)
	return st, nil
}

func detectType(text string) string {
	distinct := func(re *regexp.Regexp) int {
		seen := map[string]bool{}
		for _, m := range re.FindAllString(text, -1) {
			seen[strings.ToLower(m)] = true
		}
		return len(seen)
	}
	hints := distinct(creditHintRe)
	if hints >= 2 || hints == 1 && distinct(debitHintRe) == 0 {
		return accountCredit
	}
	return accountDebit
}

// identify looks only at lines that are not transactions, because those can
// name other banks and other people's accounts.
func identify(lines []string, accountType string) (bankName, last4 string) {
	var header []string
	for _, line := range lines {
		if dates, _ := leadingDates(line); len(dates) == 0 {
			header = append(header, line)
		}
	}
	text := strings.Join(header, "\n")
	bankName, best := unknownBank, 0
	for _, b := range banks {
		if n := len(b.pattern.FindAllStringIndex(text, -1)); n > best {
			bankName, best = b.name, n
		}
	}
	if accountType == accountCredit {
		for _, line := range header {
			if last4 = cardLast4(line); last4 != "" {
				break
			}
		}
	} else if m := accountNumberRe.FindStringSubmatch(text); m != nil {
		last4 = lastFour(m[1])
	}
	return bankName, last4
}

// cardLast4 returns the last four digits of a card number printed on the line.
func cardLast4(line string) string {
	last4, _ := findCard(line)
	return last4
}

// findCard also returns where the number starts.
func findCard(line string) (last4 string, start int) {
	if m := cardEndingRe.FindStringSubmatchIndex(line); m != nil {
		return line[m[2]:m[3]], m[0]
	}
	line = starredNumberRe.ReplaceAllStringFunc(line, func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == '*' {
				return ' '
			}
			return r
		}, s)
	})
	for _, m := range cardNumberRe.FindAllStringSubmatchIndex(line, -1) {
		if number := line[m[2]:m[3]]; strings.ContainsAny(number, "xX*") || luhn(number) {
			return lastFour(number), m[2]
		}
	}
	return "", 0
}

// cardNames reads the product name printed before a card number, such as
// "PLATINUM VISA". A narrow column can wrap it: "PREFERRED" over "MASTERCARD".
func cardNames(lines []string) map[string]string {
	names := map[string]string{}
	for i, line := range lines {
		last4, start := findCard(line)
		if last4 == "" || names[last4] != "" || isTransaction(line) {
			continue
		}
		name := strings.Join(strings.Fields(strings.TrimRight(line[:start], " *-")), " ")
		if name == "" || strings.ContainsAny(name, "0123456789:") {
			continue
		}
		if i+1 < len(lines) {
			if below := strings.TrimSpace(lines[i+1]); cardWordsRe.MatchString(below) {
				name += " " + strings.Join(strings.Fields(below), " ")
			}
		}
		if !cardProductRe.MatchString(name) || len(name) > 40 {
			continue
		}
		words := strings.Fields(strings.ToLower(name))
		if n := len(words); words[n-1] == "card" {
			words = words[:n-1]
		}
		for j, w := range words {
			first, size := utf8.DecodeRuneInString(w)
			words[j] = string(unicode.ToUpper(first)) + w[size:]
		}
		names[last4] = strings.Join(words, " ")
	}
	return names
}

// luhn is the checksum on every card number. It rejects barcodes and references.
func luhn(number string) bool {
	total, double := 0, false
	for i := len(number) - 1; i >= 0; i-- {
		if number[i] < '0' || number[i] > '9' {
			continue
		}
		d := int(number[i] - '0')
		if double {
			d = d*2/10 + d*2%10
		}
		total, double = total+d, !double
	}
	return total%10 == 0
}

func lastFour(number string) string {
	digits := strings.NewReplacer(" ", "", "-", "").Replace(number)
	return digits[len(digits)-4:]
}

func fullDates(line string) []dateMatch {
	return slices.DeleteFunc(findDates(line), func(d dateMatch) bool { return d.year == 0 })
}

// findPeriod returns a zero start when the statement prints only its closing date.
func findPeriod(lines []string) (start, end time.Time) {
	// "01 Dec 2026 - 31 Dec 2026"
	for _, line := range lines {
		dates := fullDates(line)
		for i := 1; i < len(dates); i++ {
			between := strings.ToLower(strings.TrimSpace(line[dates[i-1].end:dates[i].start]))
			if !slices.Contains([]string{"-", "–", "to", "hingga", "until", "till"}, between) {
				continue
			}
			from, to := dates[i-1].time(), dates[i].time()
			if days := to.Sub(from).Hours() / 24; days >= 20 && days <= 100 {
				return from, to
			}
		}
	}
	// "Statement Date" with the value beside it, or below it in the same column.
	for i, line := range lines {
		label := statementDateRe.FindStringIndex(line)
		if label == nil {
			continue
		}
		for _, d := range fullDates(line) {
			if d.start >= label[1] {
				return time.Time{}, d.time()
			}
		}
		for _, below := range lines[i+1 : min(i+6, len(lines))] {
			dates := fullDates(below)
			if len(dates) == 0 {
				continue
			}
			distance := func(d dateMatch) int64 { return abs(int64(d.start - label[0])) }
			nearest := slices.MinFunc(dates, func(a, b dateMatch) int { return int(distance(a) - distance(b)) })
			return time.Time{}, nearest.time()
		}
	}
	// Otherwise use the latest full date that is not a due date or in the future.
	tomorrow := time.Now().AddDate(0, 0, 1)
	for _, line := range lines {
		if dueDateRe.MatchString(line) {
			continue
		}
		for _, d := range fullDates(line) {
			if d.time().After(end) && d.time().Before(tomorrow) {
				end = d.time()
			}
		}
	}
	return time.Time{}, end
}

// cycleStart infers the first day of the one-month cycle that closes on end.
func cycleStart(end time.Time) time.Time {
	first := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, time.UTC)
	if end.Day() == daysIn(end.Year(), end.Month()) {
		return first
	}
	previous := first.AddDate(0, -1, 0)
	return previous.AddDate(0, 0, min(end.Day(), daysIn(previous.Year(), previous.Month())))
}

// rowDate prefers the purchase date over the posting date. Banks print them in
// either order, but a purchase is never later than its posting.
func rowDate(dates []dateMatch, end time.Time) time.Time {
	date := dates[0].resolve(end)
	if len(dates) == 2 {
		if other := dates[1].resolve(end); other.Before(date) {
			return other
		}
	}
	return date
}

// tooLate rejects rows such as a payment due date in the summary box.
func tooLate(date, end time.Time) bool { return date.After(end.AddDate(0, 0, 7)) }

// cleanDescription also masks account, card and phone numbers.
func cleanDescription(s string) string {
	return longNumberRe.ReplaceAllStringFunc(strings.Join(strings.Fields(s), " "), func(n string) string {
		return "*" + lastFour(n)
	})
}

// wrapping tracks the row whose description may continue on the next lines.
type wrapping struct {
	open   bool
	lines  int
	column int
}

func (w *wrapping) begin() { w.open, w.lines = true, 0 }

func (w *wrapping) startsAt(line string, rest int) {
	w.column = column(line, len(line)-len(strings.TrimLeft(line[rest:], " ")))
}

// extend adds a wrapped description line, which sits under the description
// column and carries no amount. Anything else closes the row.
func (w *wrapping) extend(rows []Row, line string) {
	if !w.open {
		return
	}
	text := strings.TrimSpace(line)
	indent := column(line, len(line)-len(strings.TrimLeft(line, " ")))
	if text == "" || w.lines >= 3 || len(text) > 60 || abs(int64(indent-w.column)) > 4 ||
		len(findAmounts(line)) > 0 || balanceRowRe.MatchString(text) || summaryRe.MatchString(text) || paymentLineRe.MatchString(text) || cardLast4(text) != "" {
		w.open = false
		return
	}
	row := &rows[len(rows)-1]
	row.Description = cleanDescription(row.Description + " " + text)
	w.lines++
}

func creditRows(lines []string, end time.Time) []Row {
	var rows []Row
	var wrap wrapping
	card := ""       // the card whose section we are in
	pageHeader := "" // first card line of page one, which banks repeat on every page
	firstPage, seenOnPage := true, false
	for _, raw := range lines {
		line := strings.ReplaceAll(raw, "\f", "")
		if line != raw {
			wrap.open, firstPage, seenOnPage = false, false, false
		}
		dates, rest := leadingDates(line)
		amounts := trailingAmounts(line)
		if len(dates) == 0 {
			if number := cardLast4(line); number != "" {
				same := strings.Join(strings.Fields(line), " ")
				if firstPage && pageHeader == "" {
					pageHeader = same
				}
				if firstPage || seenOnPage || same != pageHeader {
					card = number
				}
				seenOnPage = true
			}
			wrap.extend(rows, line)
			continue
		}
		wrap.open = false
		if len(amounts) == 0 || amounts[len(amounts)-1].start < rest {
			continue
		}
		// The last amount is in ringgit. An earlier one is the foreign currency amount.
		last := amounts[len(amounts)-1]
		description, date := cleanDescription(line[rest:last.start]), rowDate(dates, end)
		if last.cents == 0 || !wordRe.MatchString(description) || balanceRowRe.MatchString(description) || tooLate(date, end) {
			continue
		}
		direction := moneyOut
		if last.mark != "" && !last.debitMark {
			direction = moneyIn // "CR", "-" and brackets all reduce what you owe
		}
		rows = append(rows, Row{Date: date, Description: description, Cents: last.cents, Direction: direction, Last4: card, signKnown: true})
		wrap.startsAt(line, rest)
		wrap.begin()
	}
	return rows
}

func debitRows(lines []string, end time.Time) []Row {
	var rows []Row
	var wrap wrapping
	var header *columns
	var date time.Time
	pending := "" // description of a dated line whose amount is on a later line

	for _, raw := range lines {
		line := strings.ReplaceAll(raw, "\f", "")
		if line != raw {
			wrap.open, pending = false, ""
		}
		if found, ok := findColumns(line); ok {
			header, wrap.open, pending = &found, false, ""
			continue
		}
		dates, rest := leadingDates(line)
		amounts := trailingAmounts(line)
		if len(dates) > 0 {
			date, pending = rowDate(dates, end), ""
			wrap.startsAt(line, rest)
		}
		if len(amounts) == 0 {
			text := strings.TrimSpace(line[rest:])
			switch {
			case len(dates) > 0:
				wrap.open = false
				if wordRe.MatchString(text) && len(findDates(text)) == 0 {
					pending = text
				}
			case pending != "":
				pending += " " + text
			default:
				wrap.extend(rows, line)
			}
			continue
		}
		followsRow := wrap.open
		wrap.open = false
		if date.IsZero() || amounts[0].start < rest || tooLate(date, end) {
			continue
		}
		text := strings.TrimSpace(line[rest:amounts[0].start])
		if balanceRowRe.MatchString(text) || len(dates) == 0 && summaryRe.MatchString(text) {
			pending = ""
			if len(dates) == 0 && closingRe.MatchString(text) {
				date = time.Time{} // nothing after the closing balance belongs to this day
			}
			continue
		}
		// Some banks print the date only on the first row of the day.
		if len(dates) == 0 && pending == "" && !followsRow && header == nil {
			continue
		}
		row := Row{Date: date, Description: cleanDescription(pending + " " + text)}
		pending = ""
		if !wordRe.MatchString(row.Description) || !fillAmounts(&row, line, amounts, header) {
			continue
		}
		rows = append(rows, row)
		wrap.begin()
	}
	return rows
}

// fillAmounts splits a row's amounts into money moved and running balance.
func fillAmounts(row *Row, line string, amounts []amount, header *columns) bool {
	move := func(a amount, direction string) {
		if a.cents != 0 {
			row.Cents, row.Direction, row.signKnown = a.cents, direction, direction != ""
		}
	}
	balance := func(a amount) {
		cents := a.cents
		if a.mark == "-" {
			cents = -cents
		}
		row.balance = &cents
	}

	if header != nil {
		for _, a := range amounts {
			switch header.nearest(column(line, a.end)) {
			case header.balance:
				balance(a)
			case header.in:
				move(a, moneyIn)
			default:
				move(a, moneyOut)
			}
		}
		return row.Cents != 0
	}

	last := len(amounts) - 1
	if last >= 1 {
		balance(amounts[last])
	}
	switch {
	case last >= 2: // a debit column and a credit column, one of them 0.00
		move(amounts[last-2], moneyOut)
		move(amounts[last-1], moneyIn)
	case amounts[0].mark == "+":
		move(amounts[0], moneyIn)
	case amounts[0].mark == "-":
		move(amounts[0], moneyOut)
	default:
		move(amounts[0], "")
	}
	return row.Cents != 0
}

// resolveDebits settles the direction of every row using the running balance. It
// reports whether the whole chain, from opening to closing balance, adds up.
func resolveDebits(lines []string, rows []Row) bool {
	if newestFirst(rows) {
		slices.Reverse(rows)
	}
	var running *int64
	if opening := labelled(lines, openingRe, accountDebit); len(opening) > 0 {
		running = &opening[0]
	}
	checks, broken := 0, 0
	for i := range rows {
		row := &rows[i]
		if running != nil && row.balance != nil && abs(*row.balance-*running) == row.Cents {
			row.Direction, row.signKnown = moneyIn, true
			if *row.balance < *running {
				row.Direction = moneyOut
			}
		}
		if !row.signKnown {
			row.Direction = moneyOut
			if incomingRe.MatchString(row.Description) {
				row.Direction = moneyIn
			}
		}
		if running == nil {
			running = row.balance
			continue
		}
		next := *running + signed(*row)
		if row.balance != nil {
			checks++
			if next != *row.balance {
				broken++
			}
			next = *row.balance
		}
		running = &next
	}
	if closing := labelled(lines, closingRe, accountDebit); len(closing) > 0 && running != nil {
		checks++
		if !slices.Contains(closing, *running) {
			broken++
		}
	}
	return checks > 0 && broken == 0
}

func newestFirst(rows []Row) bool {
	forward, backward := 0, 0
	for i := 1; i < len(rows); i++ {
		older, newer := rows[i-1], rows[i]
		if older.balance == nil || newer.balance == nil {
			continue
		}
		step := abs(*newer.balance - *older.balance)
		if step == newer.Cents {
			forward++
		}
		if step == older.Cents {
			backward++
		}
	}
	return backward > forward
}

// signed is the effect of a row on a bank account balance.
func signed(r Row) int64 {
	if r.Direction == moneyOut {
		return -r.Cents
	}
	return r.Cents
}

const headingLines = 4 // how far below its heading a table can start, blank lines aside

// labelled collects the amounts printed beside a label, or on the next lines
// when the label is a table heading. Amounts owed are positive on a card.
func labelled(lines []string, label *regexp.Regexp, accountType string) []int64 {
	var out []int64
	for i, line := range lines {
		at := label.FindStringIndex(line)
		if at == nil || isTransaction(line) {
			continue
		}
		found := slices.DeleteFunc(findAmounts(line), func(a amount) bool { return a.start < at[1] })
		if len(findAmounts(line)) == 0 {
			for j, seen := i+1, 0; len(found) == 0 && seen < headingLines && j < len(lines) && !isTransaction(lines[j]); j++ {
				if strings.TrimSpace(lines[j]) != "" {
					found = findAmounts(lines[j])
					seen++
				}
			}
		}
		for _, a := range found {
			cents := a.cents
			if accountType == accountCredit && a.mark != "" || accountType == accountDebit && a.mark == "-" {
				cents = -cents
			}
			out = append(out, cents)
		}
	}
	return out
}

// isTransaction keeps shops such as "NEW BALANCE" from being read as labels.
func isTransaction(line string) bool {
	dates, rest := leadingDates(line)
	return len(dates) > 0 && wordRe.MatchString(line[rest:]) && !balanceRowRe.MatchString(line)
}

// creditAddsUp checks previous balance + purchases - payments = new balance.
// A statement covering several cards prints one pair per card, so sums count too.
func creditAddsUp(lines []string, rows []Row) bool {
	var net int64
	for _, r := range rows {
		net -= signed(r)
	}
	opening, closing := labelled(lines, openingRe, accountCredit), labelled(lines, closingRe, accountCredit)
	if len(opening) == 0 || len(closing) == 0 || net == 0 {
		return false
	}
	closing = append(closing, sum(closing))
	return slices.ContainsFunc(append(opening, sum(opening)), func(o int64) bool {
		return slices.Contains(closing, o+net)
	})
}

func sum(values []int64) int64 {
	var total int64
	for _, v := range values {
		total += v
	}
	return total
}

// totalsMatch compares against a printed "Total debit" and, if present, "Total credit".
func totalsMatch(lines []string, rows []Row) bool {
	var out, in int64
	for _, r := range rows {
		if r.Direction == moneyOut {
			out += r.Cents
		} else {
			in += r.Cents
		}
	}
	matches := func(printed []int64, want int64) bool {
		return slices.ContainsFunc(printed, func(v int64) bool { return abs(v) == want })
	}
	printedIn := labelled(lines, totalInRe, accountDebit)
	return matches(labelled(lines, totalOutRe, accountDebit), out) && (len(printedIn) == 0 || matches(printedIn, in))
}

// maskText hides account and card numbers but keeps the layout, so that a
// statement the parser got wrong can be investigated later.
func maskText(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		end := len(line)
		if amounts := trailingAmounts(line); len(amounts) > 0 {
			end = amounts[0].start
		}
		_, start := leadingDates(line)
		if start > end {
			continue
		}
		lines[i] = line[:start] + longNumberRe.ReplaceAllStringFunc(line[start:end], func(n string) string {
			if len(fullDates(n)) > 0 {
				return n
			}
			masked := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return 'X'
				}
				return r
			}, n[:len(n)-4])
			return masked + n[len(n)-4:]
		}) + line[end:]
	}
	return strings.Join(lines, "\n")
}
