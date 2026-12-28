package ledger

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

const (
	categoryOther     = "Other"
	categoryLoans     = "Loans"
	categoryTransfers = "Cash and transfers"
	categoryFood      = "Food and groceries"
)

type category struct {
	name    string
	pattern *regexp.Regexp
}

// The first match wins, so narrower groups come before broader ones. Food is listed
// twice: a cafe in a hospital is food, and a pharmacy in a supermarket is health. The owner can
// move any shop to another group, which wins over this list.
var categories = func() []category {
	var out []category
	for _, c := range [][2]string{
		{categoryLoans, `(home|housing|car|personal|study|asb) (loan|financing)|\bloans?\b|mortgage|pinjaman|pembiayaan|hire purchase|\bptptn\b`},
		// "07/12" at the end is the seventh of twelve payments.
		{"Pay later and instalments", `atome|s?pay ?later|ansuran|instal?ment|\bipp\b|flexi ?pay|easi-?pay|balance transfer|\b\d{1,2} ?mths?\b|\b\d{2}/(03|06|09|10|12|18|24|30|36|48|60)$`},
		{"Giving", `zakat|sedekah|infa[qk]|\bderma\b|masjid|surau|wa[qk]af|donation|charity`},
		{categoryFood, `\bkafe|cafe|caf[eé]|coffee|kopi|kopitiam|restoran|restaurant|\bmakan|bistro|eatery|dining|\bwarung|\bgerai|\bkfc|mc ?donald|burger|pizza|domino|texas chicken|^texas\b|marry ?brown|kenny rogers|nando|wingstop|4 ?fingers|jollibee|subway|\ba ?& ?w\b|mixue|tea\b|chagee|gong ?cha|chaboys|\bcha\b|coolblog|luckin|\bzus\b|starbucks|kenangan|bask bear|juice|vitality boost|godiva|chocolate|f ?& ?b\b|\w*fnb\b|nasi|\brice\b|\broti\b|canai|laksa|kandar|mamak|baker[yi]|\bcakes?\b|confection|cnfct|lavender|beard papa|do(ugh)?nut|dunkin|krispy|big apple|sushi|ramen|ichiban|noodle|\bmee\b|dim ?sum|hot ?pot|hai ?di ?lao|steamboat|sopoong|dubuyo|korean bbq|\bbbq\b|chicken|ayam|satay|steak|grill|kitchen|dapur|damascus|shawarma|kebab|food|secret recipe|old ?town|papparich|ice cream|gelato|baskin|llao|dessert`},
		{"Health", `klinik|clinic|pharm|farmasi|hospital|ppum|\bummc\b|dental|dentist|\bgigi\b|guardian|watsons|caring|alpro|medical|healthcare|pathlab|physio|dermat|optic|optomet|focus point|owndays|eyewear|fitness|\bgym\b`},
		{categoryFood, `\w*mart(24)?\b|aeon|lotus|tesco|grocer|pasar|\bmarket\b|supermarket|hypermarket|giant|econsave|\bnsk\b|mydin|7-eleven|speedmart|kk super|\bkedai runcit|cold storage|mercato|sayur`},
		{"Bills", `\btnb\b|tenaga|(pengurusan|syarikat|bekalan) air\b|\bair (selangor|johor|kelantan|melaka)|syabas|gas Malaysia|timedotcom|\btime ?(internet|fibre)|unifi|telekom|maxis|celcom|\bdigi\b|u ?mobile|hotlink|tune ?talk|red ?one|yoodo|\bxox\b|yes 4g|astro\b|indah water|\biwk\b|insuran|assurance|takaful|prudential|\baia\b|great ?eastern|etiqa|allianz|zurich|manulife|tokio marine|\bdbkl\b|majlis (bandaraya|perbandaran)|lhdn|cukai (tanah|pintu|taksiran)`},
		{"Subscriptions", `netflix|spotify|apple\.com|itunes|icloud|google|youtube|openai|chatgpt|anthropic|claude|github|microsoft|adobe|disney|\bviu\b|iqiyi|canva|dropbox|linkedin|notion|cursor|\baws\b|cloudflare|\bvpn\b`},
		{"Transport", `petronas|petron\b|\bshell\b|\bbhp\b|caltex|petrol|parking|parkir|car ?park|letak kereta|mid valley megamall|touch ?'?n ?go|\btng\b|\brapid|\bmrt\b|\blrt\b|\bktm|klia ekspres|\bplus\b|\btoll?\b|\bgrab|indrive|airasia ride|setel|\bjpj\b|tyre|tayar|workshop|bengkel|car ?wash`},
		{"Travel", `hotel|resort|airasia|airlines?\b|Malaysia air|batik air|firefly|\bscoot\b|agoda|booking\.com|expedia|airbnb|klook|traveloka|trip\.com|homestay`},
		{"Fun", `cinema|wayang|\bgsc\b|\btgv\b|steam ?games|steampowered|playstation|nintendo|xbox|karaoke|theme park|sunway lagoon|aquaria|\bzoo\b|bowling|genting`},
		{"Education", `school|sekolah|tadika|\btaska\b|kindergarten|universit|college|kolej|tuition|udemy|coursera`},
		{"Shopping", `shopee|lazada|tiktok|zalora|taobao|\btemu\b|shein|amazon|marketplace|uniqlo|h&m|zara|cotton on|padini|brands outlet|\bbata\b|skechers|adidas|\bnike\b|ikhsan|sephora|babyshop|mothercare|anakku|poney|ikea|nitori|furniture|perabot|hardware|mr ?d\.?i\.?y|decathlon|popular book|kinokuniya|\bmph\b|toys|parkson|sogo|harvey norman|senheng|machines|courts|daiso|miniso|kaison|boutique|butik|fashion|\bmall\b|store|shop`},
		{categoryTransfers, `\batm\b|cash (advance|withdrawal)|withdrawal|duitnow|transfer|\bibg\b|jompay`},
		{"Bank fees", `\bfees?\b|interest|finance charge|late (payment )?charge|service tax|\bsst\b|annual|stamp duty|management charge|profit charge`},
	} {
		out = append(out, category{c[0], regexp.MustCompile(`(?i)` + c[1])})
	}
	return out
}()

// CategoryNames are the groups the owner can choose from.
var CategoryNames = func() []string {
	var out []string
	for _, c := range categories {
		if !slices.Contains(out, c.name) {
			out = append(out, c.name)
		}
	}
	return append(out, categoryOther)
}()

func Categorise(description string) string {
	for _, c := range categories {
		if c.pattern.MatchString(description) {
			return c.name
		}
	}
	return categoryOther
}

// mergedCategories keeps choices that were saved under a name no longer in use.
var mergedCategories = map[string]string{"Food and drinks": categoryFood, "Groceries": categoryFood}

const shopAnswer = "shop: " // starts the key of the owner's choice for a shop

var changingRe = regexp.MustCompile(`\*?\d{3,}|\b\d{1,2}/\d{1,2}\b`)

// ShopKey is the same each time a shop appears: references and instalment
// numbers change from month to month, so they are left out.
func ShopKey(description string) string {
	name := strings.Join(strings.Fields(changingRe.ReplaceAllString(description, " ")), " ")
	return shopAnswer + strings.ToUpper(cmp.Or(name, description))
}
