// Package view holds what the pages get, one struct for each interface in
// resources/js/types.ts, with the same names. Amounts and dates are finished text here,
// so that the interface never works one out.
package view

import (
	"app/bills"
	"app/pools"
)

// Change is a request that the interface sends as it is.
type Change struct {
	Method string         `json:"method"`
	URL    string         `json:"url"`
	Data   map[string]any `json:"data,omitempty"`
}

// Toast is a message. Strong and Text are one sentence, so Text starts with a space.
type Toast struct {
	Strong string  `json:"strong"`
	Text   string  `json:"text"`
	Small  string  `json:"small"`
	Undo   *Change `json:"undo"`
}

// Mood is the light on the stage.
type Mood string

const (
	Calm Mood = "calm"
	More Mood = "more" // something is overdue
	Less Mood = "less" // nothing is left
)

type CycleNow struct {
	Day   int    `json:"day"`
	Span  string `json:"span"`
	Until string `json:"until"`
}

type Hero struct {
	Kind   string    `json:"kind"`
	Count  int       `json:"count"`
	Digits int       `json:"digits"` // of the longest count this cycle can show
	Mood   Mood      `json:"mood"`
	Words  [2]string `json:"words"`
	Lead   string    `json:"lead"`
	Line   string    `json:"line"`
}

type Left struct {
	Sum  *string `json:"sum"` // nil when no amount is known
	Vary string  `json:"vary"`
}

type TickDate struct {
	Bill   int64  `json:"bill"`
	Due    string `json:"due"`
	Label  string `json:"label"`
	Amount string `json:"amount"`
}

type Tick struct {
	Kind  string     `json:"kind"`
	Early bool       `json:"early"`
	Last  string     `json:"last"`
	Dates []TickDate `json:"dates"`
}

type BillRow struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Subscription bool    `json:"subscription"`
	Repeats      string  `json:"repeats"`
	Amount       *string `json:"amount"` // nil varies
	When         string  `json:"when"`
	Date         string  `json:"date"`
	Day          string  `json:"day"`
	Also         string  `json:"also"`
	AlsoDay      string  `json:"alsoDay"`
	Overdue      bool    `json:"overdue"`
	Tick         *Tick   `json:"tick"`
	Undo         *Change `json:"undo"`
	NotPaid      *Change `json:"notPaid"`
}

type CatchUp struct {
	Bills    int            `json:"bills"`
	Payments int            `json:"payments"`
	Groups   []CatchUpGroup `json:"groups"`
}

type CatchUpGroup struct {
	Bill  int64      `json:"bill"`
	Name  string     `json:"name"`
	Last  string     `json:"last"`
	Dates []TickDate `json:"dates"`
}

type BillsList struct {
	Hero    Hero      `json:"hero"`
	Left    Left      `json:"left"`
	Cycle   CycleNow  `json:"cycle"`
	Overdue []BillRow `json:"overdue"`
	CatchUp *CatchUp  `json:"catchUp"`
	Next    []BillRow `json:"next"`
	Later   []BillRow `json:"later"`
	Auto    AutoBills `json:"auto"`
	Paid    []BillRow `json:"paid"`
	Ended   []BillRow `json:"ended"`
}

type AutoBills struct {
	Assumed []BillRow `json:"assumed"`
	Coming  []BillRow `json:"coming"`
	First   string    `json:"first"`
}

type Payment struct {
	Due        string       `json:"due"`
	Label      string       `json:"label"`
	Text       string       `json:"text"`
	Amount     *string      `json:"amount"`
	PaidOn     string       `json:"paidOn"`
	CorrectURL string       `json:"correctUrl"`
	Undo       *PaymentUndo `json:"undo"`
	NotPaid    *Change      `json:"notPaid"`
}

type PaymentUndo struct {
	Change   Change `json:"change"`
	Payments int    `json:"payments"` // of this bill, that go with it
}

type BillPage struct {
	Row      BillRow   `json:"row"`
	Stage    BillStage `json:"stage"`
	Payments []Payment `json:"payments"`
	HowPaid  string    `json:"howPaid"`
	Ends     string    `json:"ends"`
	Ended    bool      `json:"ended"`
	Note     *Note     `json:"note"`
}

type BillStage struct {
	Mood        Mood    `json:"mood"`
	Top         string  `json:"top"`
	Big         string  `json:"big"`
	Line        string  `json:"line"`
	Tick        *Tick   `json:"tick"`
	NotPaid     *Change `json:"notPaid"`
	UndoNotPaid *Change `json:"undoNotPaid"`
}

type Note struct {
	Text string  `json:"text"`
	Link *string `json:"link"`
}

type BillForm struct {
	ID      *int64       `json:"id"` // nil for a new bill
	Fields  bills.Fields `json:"fields"`
	DueWas  string       `json:"dueWas"`
	DueMin  string       `json:"dueMin"`
	DueMax  string       `json:"dueMax"`
	Today   string       `json:"today"`
	Repeats []Option     `json:"repeats"`
	Saved   string       `json:"saved"`
	Deletes string       `json:"deletes"`
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type BillHint struct {
	Flag     string `json:"flag"`
	Text     string `json:"text"`
	Replaces string `json:"replaces"`
}

type PoolRow struct {
	ID      int64       `json:"id"`
	Name    string      `json:"name"`
	State   pools.State `json:"state"`
	Seen    string      `json:"seen"`
	Asks    *string     `json:"asks"`
	By      string      `json:"by"`
	PartIn  string      `json:"partIn"`
	Says    string      `json:"says"`
	Balance string      `json:"balance"`
	Goal    *string     `json:"goal"`
	Fill    *int64      `json:"fill"`
	Updated string      `json:"updated"`
	Closed  string      `json:"closed"`
}

type PoolsList struct {
	Cycle  CycleNow  `json:"cycle"`
	Total  *string   `json:"total"`
	Ask    []PoolRow `json:"ask"`
	Others []PoolRow `json:"others"`
	Closed []PoolRow `json:"closed"`
}

type PoolEntry struct {
	ID     int64        `json:"id"`
	Kind   string       `json:"kind"`
	Text   string       `json:"text"`
	Day    string       `json:"day"`
	Change *EntryChange `json:"change"`
	Remove *Change      `json:"remove"`
}

type EntryChange struct {
	URL    string `json:"url"`
	Amount string `json:"amount"`
}

type PoolCycle struct {
	Span    string      `json:"span"`
	Balance string      `json:"balance"`
	Text    string      `json:"text"`
	Entries []PoolEntry `json:"entries"`
}

type PoolPage struct {
	Row       PoolRow     `json:"row"`
	Stage     PoolStage   `json:"stage"`
	SkipLabel string      `json:"skipLabel"`
	UndoSkip  *Change     `json:"undoSkip"`
	Cycles    []PoolCycle `json:"cycles"`
	Deletes   string      `json:"deletes"`
}

type PoolStage struct {
	Mood  Mood    `json:"mood"`
	Flag  string  `json:"flag"`
	Top   string  `json:"top"`
	Money *string `json:"money"`
	Word  string  `json:"word"`
	Line  string  `json:"line"`
}

type PoolFields struct {
	Name    string `json:"name"`
	Balance string `json:"balance"` // only for a new pool
	Goal    string `json:"goal"`
	By      string `json:"by"`
}

type PoolForm struct {
	ID      *int64     `json:"id"`
	Fields  PoolFields `json:"fields"`
	Today   string     `json:"today"`
	Deletes string     `json:"deletes"`
}

type PoolHint struct {
	Amount string `json:"amount"`
	Text   string `json:"text"`
}

type HomePage struct {
	Hero    Hero      `json:"hero"`
	Left    Left      `json:"left"`
	Cycle   CycleNow  `json:"cycle"`
	Overdue []BillRow `json:"overdue"`
	CatchUp *CatchUp  `json:"catchUp"`
	Next    []BillRow `json:"next"`
	More    int       `json:"more"`
	Savings Savings   `json:"savings"`
	Auto    *AutoSum  `json:"auto"` // nil without a bill that pays by itself
}

type Savings struct {
	Kind  string    `json:"kind"`
	Total *string   `json:"total"`
	Pools int       `json:"pools"`
	Rows  []PoolRow `json:"rows"`
	More  int       `json:"more"` // active pools that are not in Rows
}

type AutoSum struct {
	Assumed int `json:"assumed"`
	All     int `json:"all"`
}

type SettingsPage struct {
	Cycle CycleNow   `json:"cycle"`
	Days  []StartDay `json:"days"`
}

// Passkey is one of the ways to log in without the password.
type Passkey struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`  // Apple Passwords
	Added string `json:"added"` // 28 Dec
}

type StartDay struct {
	Day  int    `json:"day"`
	Span string `json:"span"`
}
