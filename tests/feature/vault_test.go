package feature_test

import (
	"bytes"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"app/models"
	"app/tests"
	"app/vault"
)

func TestPasswordsAreSealed(t *testing.T) {
	client := tests.New(t)
	ctx, v := client.Context(), tests.Services(client).Vault
	for _, bank := range []string{"", "CIMB", "CIMB"} { // the second gives the first its bank
		if err := v.Save(ctx, bank, "opensesame"); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := v.List(ctx)
	if err != nil || len(saved) != 1 || saved[0].Text != "opensesame" || saved[0].Bank != "CIMB" {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	if row := client.Find[models.Password](saved[0].ID); len(row.Sealed) == 0 || bytes.Contains(row.Sealed, []byte("opensesame")) {
		t.Error("the password is readable in the database")
	}

	// Without its key nothing is lost silently, and no new key replaces it.
	lost := vault.Vault{Path: filepath.Join(t.TempDir(), "other")}
	if saved, err := lost.List(ctx); !errors.Is(err, vault.ErrKeyMissing) || len(saved) != 1 {
		t.Errorf("missing key: %v", err)
	}
	if err := lost.Save(ctx, "CIMB", "another"); !errors.Is(err, vault.ErrKeyMissing) {
		t.Errorf("save with a missing key: %v", err)
	}
	if err := lost.Clear(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lost.Save(ctx, "CIMB", "another"); err != nil {
		t.Errorf("save after clearing: %v", err)
	}
}

func TestPasswordScreens(t *testing.T) {
	client := at(t, "2027-01-20")
	const url = "/settings/passwords"
	refused(t, client, http.MethodPost, url, fields{"bank": "CIMB", "password": ""}, "Type the password")
	saved(t, client, http.MethodPost, url, fields{"bank": "CIMB", "password": "one"})
	saved(t, client, http.MethodPost, url, fields{"bank": "", "password": "two"})
	page := client.Get(url).AssertOK().AssertInertia("Settings/Passwords").AssertPropCount("passwords", 2).
		AssertProp("passwords.0.text", "Saved 20 Jan 2027").AssertProp("passwords.1.bank", "Any bank")
	if strings.Contains(page.Body, "two") {
		t.Error("a password reached the browser")
	}
	saved(t, client, http.MethodDelete, url+"/1", nil)
	client.Get(url).AssertPropCount("passwords", 1)

	// With the key lost the screen says so, and clearing starts over.
	v := tests.Services(client).Vault
	v.Path = filepath.Join(t.TempDir(), "other")
	client.Get(url).AssertOK().AssertProp("keyMissing", true).AssertPropCount("passwords", 1)
	client.Get("/settings").AssertOK().AssertProp("keyMissing", true)
	refused(t, client, http.MethodPost, url, fields{"bank": "CIMB", "password": "three"}, "Saved passwords cannot be read. See Settings")
	saved(t, client, http.MethodDelete, url, nil)
	client.Get(url).AssertProp("keyMissing", false).AssertPropCount("passwords", 0)
}
