package ledger

import (
	"testing"

	"app/statement"
)

func TestCategorise(t *testing.T) {
	for shop, want := range map[string]string{
		"DOMINO'S CONTOH":             "Food and groceries",
		"KEDAI CONTOH CONFECTIONERY":  "Food and groceries",
		"OWNDAYS CONTOH":              "Health",
		"CONTOH FRESH MARKET KL MY":   "Food and groceries",
		"SHOPEE MARKETPLACE":          "Shopping",
		"ZURICH1234567890":            "Bills",
		"PLAZA CONTOH CARPARK":        "Transport",
		"CONTOH TAX SERVICES":         "Other",
		"AIRASIA RIDE":                "Transport",
		"AIRASIA BERHAD":              "Travel",
		"IKEA CONTOH 07/12":           "Pay later and instalments",
		"24MTH-CONTOH SDN BHD 02/24":  "Pay later and instalments",
		"TGV CINEMAS":                 "Fun",
		"TADIKA CONTOH":               "Education",
		"DERMATOLOGY CONTOH":          "Health",
		"TABUNG MASJID CONTOH":        "Giving",
		"KAFE CONTOH-HOSPITAL 2":      "Food and groceries",
		"SPAYLATER CONTOH":            "Pay later and instalments",
		"HOME LOAN INSTALMENT":        "Loans",
		"HOME LOAN PAYMENT":           "Loans",
		"DUITNOW TRANSFER ALI CONTOH": "Cash and transfers",
	} {
		if got := Categorise(shop); got != want {
			t.Errorf("%q: got %s, want %s", shop, got, want)
		}
	}
}

func TestShopKey(t *testing.T) {
	for _, same := range [][2]string{
		{"Contoh Insurance1234567890 KL MY", "CONTOH INSURANCE9876543210 KL MY"},
		{"CONTOH SOFA 07/12", "CONTOH SOFA 08/12"},
		{"CONTOH MART *4321 KL", "CONTOH MART *9999 KL"},
	} {
		if a, b := ShopKey(same[0]), ShopKey(same[1]); a != b {
			t.Errorf("%q and %q", a, b)
		}
	}
	if ShopKey("1234567") == ShopKey("7654321") {
		t.Error("two shops with only a number share a key")
	}
}

// A choice saved before two groups were merged still holds.
func TestMergedCategory(t *testing.T) {
	txns := []Txn{{Description: "CONTOH SDN BHD", AccountType: statement.Credit, Direction: statement.MoneyOut, Cents: 100}}
	classify(txns, map[string]string{ShopKey("CONTOH SDN BHD"): "Food and drinks"})
	if txns[0].Category != categoryFood || !txns[0].Chosen {
		t.Errorf("got %+v", txns[0])
	}
}
