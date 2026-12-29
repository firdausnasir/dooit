package feature_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/fxamacker/cbor/v2"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/view"
)

// device does what a phone and its browser do: it keeps a private key, and signs with it.
type device struct {
	t      testing.TB
	origin string // what the browser has open
	signer *ecdsa.PrivateKey
	id     []byte
	user   string
	count  uint32
	flags  byte // the owner was there, and showed a face or a finger
}

const (
	present  = 0x01
	verified = 0x04
	attested = 0x40
	apple    = "fbfc3007154e4ecc8c0b6e020557d7bd"
)

func newDevice(t testing.TB) *device {
	t.Helper()
	signer, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	rand.Read(id)
	return &device{t: t, signer: signer, id: id, flags: present | verified}
}

// question is the part of both questions that the device looks at.
type question struct {
	Challenge string `json:"challenge"`
	RPID      string `json:"rpId"`
	RP        struct {
		ID string `json:"id"`
	} `json:"rp"`
	User struct {
		ID string `json:"id"`
	} `json:"user"`
	Exclude []struct {
		ID string `json:"id"`
	} `json:"excludeCredentials"`
	Allow            []any  `json:"allowCredentials"`
	UserVerification string `json:"userVerification"`
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (d *device) client(kind, challenge string) []byte {
	text, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": d.origin, "crossOrigin": false})
	if err != nil {
		d.t.Fatal(err)
	}
	return text
}

func (d *device) data(host string, flags byte) []byte {
	d.count++
	sum := sha256.Sum256([]byte(host))
	return binary.BigEndian.AppendUint32(append(sum[:], flags), d.count)
}

func (d *device) answer(response map[string]any) fields {
	text, err := json.Marshal(map[string]any{"id": b64(d.id), "rawId": b64(d.id), "type": "public-key", "clientExtensionResults": map[string]any{}, "response": response})
	if err != nil {
		d.t.Fatal(err)
	}
	return fields{"credential": string(text)}
}

// create answers the question for a new passkey.
func (d *device) create(q question) fields {
	d.t.Helper()
	d.user = q.User.ID
	point, err := d.signer.PublicKey.Bytes()
	if err != nil {
		d.t.Fatal(err)
	}
	public, err := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	if err != nil {
		d.t.Fatal(err)
	}
	keeper, err := hex.DecodeString(apple)
	if err != nil {
		d.t.Fatal(err)
	}
	data := append(d.data(q.RP.ID, d.flags|attested), keeper...)
	data = binary.BigEndian.AppendUint16(data, uint16(len(d.id)))
	data = append(append(data, d.id...), public...)
	object, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": data})
	if err != nil {
		d.t.Fatal(err)
	}
	return d.answer(map[string]any{"clientDataJSON": b64(d.client("webauthn.create", q.Challenge)), "attestationObject": b64(object)})
}

// get answers the question of the login.
func (d *device) get(q question) fields {
	d.t.Helper()
	client, data := d.client("webauthn.get", q.Challenge), d.data(q.RPID, d.flags)
	hash := sha256.Sum256(client)
	sum := sha256.Sum256(append(data[:len(data):len(data)], hash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, d.signer, sum[:])
	if err != nil {
		d.t.Fatal(err)
	}
	return d.answer(map[string]any{"clientDataJSON": b64(client), "authenticatorData": b64(data), "signature": b64(signature), "userHandle": d.user})
}

// ask is how the page gets a question. It is not a page, so its answer is JSON.
func ask(client *laraveltest.Client, path string, body fields) *webtest.Response {
	return send(client.WithHeader("Accept", "application/json"), "/settings", http.MethodPost, path, body)
}

func askNew(client *laraveltest.Client) question {
	return ask(client, "/settings/passkeys/question", fields{"password": secret}).AssertOK().JSON[question]()
}

func askLogin(client *laraveltest.Client) question {
	return ask(client, "/login/passkey/question", fields{}).AssertOK().JSON[question]()
}

func enter(client *laraveltest.Client, body fields) *webtest.Response {
	return send(client, "/login", http.MethodPost, "/login/passkey", body)
}

// onHTTPS is the app behind its proxy, with the owner logged in.
func onHTTPS(t testing.TB) *laraveltest.Client {
	t.Helper()
	client := withOwner(t).WithHeader("X-Forwarded-Proto", "https")
	logIn(client, secret, false).AssertAuthenticated()
	return client
}

func fresh(client *laraveltest.Client) *laraveltest.Client {
	return client.NewBrowser().WithHeader("X-Forwarded-Proto", "https")
}

func addPasskey(t testing.TB, client *laraveltest.Client) *device {
	t.Helper()
	q := askNew(client)
	d := newDevice(t)
	d.origin = "https://" + q.RP.ID
	same(t, saved(t, client, http.MethodPost, "/settings/passkeys", d.create(q)), "Passkey added.")
	return d
}

const noPasskey = "This passkey does not open Dooit. Use the password."

func TestPasskey(t *testing.T) {
	client := onHTTPS(t)
	client.Get("/settings").AssertPropCount("passkeys", 0)
	stamp := func() string { return client.Get("/api/offline").AssertOK().JSON[map[string]any]()["stamp"].(string) }
	before := stamp()

	d := addPasskey(t, client)
	if keys := client.Get("/settings").AssertOK().Prop[[]view.Passkey]("passkeys"); len(keys) != 1 || keys[0].Name != "Apple Passwords" || keys[0].Added == "" {
		t.Errorf("passkeys = %+v", keys)
	}
	if stamp() == before {
		t.Error("the settings that are kept on the device do not get the passkey")
	}
	// The browser refuses a device that has one already.
	if q := askNew(client); len(q.Exclude) != 1 || q.Exclude[0].ID != b64(d.id) {
		t.Errorf("excluded = %+v", q.Exclude)
	}

	// It opens the app twice, and on the page that was asked for.
	for range 2 {
		phone := fresh(client).WithoutRedirects()
		phone.WithHeader("Sec-Fetch-Mode", "navigate").Get("/bills").AssertRedirect("/login")
		enter(phone, d.get(askLogin(phone))).AssertRedirect("/bills").AssertAuthenticated().AssertCookiePresent("remember_web")
	}

	// Without it the device is a stranger.
	path := "/settings/passkeys/" + strconv.FormatInt(newest(t, client, "passkeys"), 10)
	saved(t, client, http.MethodDelete, path, nil)
	client.AssertDatabaseEmpty("passkeys")
	phone := fresh(client)
	enter(phone, d.get(askLogin(phone))).AssertProp("errors.credential", noPasskey).AssertGuest()
	refused(t, client, http.MethodDelete, path, nil, "problem")
}

func TestPasskeyLoginIsRefused(t *testing.T) {
	client := onHTTPS(t)
	d := addPasskey(t, client)
	stranger := newDevice(t)
	stranger.origin, stranger.user = d.origin, d.user

	for name, answer := range map[string]func(q question) fields{
		"nothing":        func(question) fields { return fields{"credential": ""} },
		"another device": stranger.get,
		"a stolen id": func(q question) fields {
			s := *stranger
			s.id = d.id
			return s.get(q)
		},
		"another question": func(q question) fields {
			q.Challenge = b64([]byte("a question from somewhere else.."))
			return d.get(q)
		},
		"another website": func(q question) fields {
			o := *d
			o.origin = "https://dooit.example.net"
			return o.get(q)
		},
		"plain http": func(q question) fields {
			o := *d
			o.origin = strings.Replace(d.origin, "https", "http", 1)
			return o.get(q)
		},
		"another host": func(q question) fields {
			q.RPID = "dooit.example.net"
			return d.get(q)
		},
		"no face, no finger": func(q question) fields {
			o := *d
			o.flags = present
			return o.get(q)
		},
	} {
		phone := fresh(client)
		res := enter(phone, answer(askLogin(phone))).AssertOK().AssertInertia("Auth/Login").AssertGuest()
		if text := res.Prop[string]("errors.credential"); text != noPasskey {
			t.Errorf("%s: %q", name, text)
		}
	}

	// An answer is good for one login, on the browser that was asked.
	phone, other := fresh(client), fresh(client)
	body := d.get(askLogin(phone))
	enter(other, body).AssertProp("errors.credential", noPasskey).AssertGuest()
	enter(phone, body).AssertAuthenticated()
	send(phone, "/", http.MethodPost, "/logout", nil).AssertGuest()
	enter(phone, body).AssertProp("errors.credential", noPasskey).AssertGuest()

	// A device that is behind its own count may be a copy.
	phone, d.count = fresh(client), 0
	enter(phone, d.get(askLogin(phone))).AssertProp("errors.credential", noPasskey).AssertGuest()
}

func TestAddingAPasskeyIsRefused(t *testing.T) {
	client := onHTTPS(t)
	d := newDevice(t)

	// Not without the password, and not with an answer to nothing.
	for _, guess := range []string{"", "a guess"} {
		ask(client, "/settings/passkeys/question", fields{"password": guess}).AssertStatus(http.StatusUnprocessableEntity)
	}
	refused(t, client, http.MethodPost, "/settings/passkeys", d.create(question{Challenge: b64([]byte("made up"))}), "problem")

	q := askNew(client)
	d.origin = "https://dooit.example.net"
	refused(t, client, http.MethodPost, "/settings/passkeys", d.create(q), "problem")
	d.origin = "https://" + q.RP.ID
	refused(t, client, http.MethodPost, "/settings/passkeys", d.create(q), "problem") // that question is used up
	client.AssertDatabaseEmpty("passkeys")

	// The same slowing down as for a new password, and the same count.
	for range 2 {
		ask(client, "/settings/passkeys/question", fields{"password": "a guess"})
	}
	if res := ask(client, "/settings/passkeys/question", fields{"password": secret}).AssertStatus(http.StatusUnprocessableEntity); !strings.Contains(res.Body, "Too many tries.") {
		t.Errorf("the sixth try says %s", res.Body)
	}
}

// The login page and its question are the same with a passkey and without one.
func TestPasskeysTellAGuestNothing(t *testing.T) {
	client := onHTTPS(t)
	asked := func() string {
		q := askLogin(fresh(client))
		if q.UserVerification != "required" || len(q.Allow) != 0 {
			t.Errorf("the question is %+v", q)
		}
		q.Challenge = ""
		text, err := json.Marshal(q)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	before := asked()
	addPasskey(t, client)
	if after := asked(); after != before {
		t.Errorf("a guest is asked %s, and before %s", after, before)
	}
	guest := fresh(client).WithoutRedirects()
	ask(guest, "/settings/passkeys/question", fields{"password": secret}).AssertUnauthorized()
	guest.Get("/login").AssertPropMissing("passkeys")
}

func TestResetRemovesPasskeys(t *testing.T) {
	client := onHTTPS(t)
	addPasskey(t, client)
	const next = "typed in a terminal"
	client.Command("password:reset", laraveltest.Answer("New password", next), laraveltest.Answer("The same password again", next)).
		AssertSuccessful().AssertErrorOutputContains("every passkey is removed")
	client.AssertDatabaseEmpty("passkeys")
}
