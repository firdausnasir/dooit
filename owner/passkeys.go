package owner

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrPasskey says that a passkey was refused. It does not say why.
var ErrPasskey = errors.New("this passkey was refused")

// Site is the address that the owner has open. A browser ties a passkey to the host it was
// made on, and signs the address into every answer, so one made here works nowhere else.
type Site struct {
	Host   string // tracker.example.com
	Origin string // https://tracker.example.com
}

// handle is the account as a device knows it. There is only one.
var handle = []byte("dooit-owner")

// patience is how long the owner has to answer the device.
const patience = 5 * time.Minute

// account is the owner in the words of the webauthn package.
type account struct {
	name string
	keys []webauthn.Credential
}

func (account) WebAuthnID() []byte                           { return handle }
func (a account) WebAuthnName() string                       { return a.name }
func (a account) WebAuthnDisplayName() string                { return a.name }
func (a account) WebAuthnCredentials() []webauthn.Credential { return a.keys }

func (s Site) party() (*webauthn.WebAuthn, error) {
	wait := webauthn.TimeoutConfig{Enforce: true, Timeout: patience, TimeoutUVD: patience}
	return webauthn.New(&webauthn.Config{
		RPID:          s.Host,
		RPDisplayName: "Dooit",
		RPOrigins:     []string{s.Origin},
		// The passkey replaces the password, so the device has to know who holds it: by a
		// face, a finger or its code. It also has to find the passkey by itself, because
		// the login page tells a guest nothing about the ones there are.
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		},
		AttestationPreference: protocol.PreferNoAttestation,
		Timeouts:              webauthn.TimeoutsConfig{Login: wait, Registration: wait},
	})
}

// Passkeys are all of them, the oldest first.
func Passkeys(ctx context.Context) ([]models.Passkey, error) {
	return model.Query[models.Passkey]().OrderBy("id").Get(ctx)
}

// AskNewPasskey starts to add a passkey. It returns the question for the browser, and what
// AddPasskey needs to check the answer. That part stays in the session.
func AskNewPasskey(ctx context.Context, site Site, user *models.User) (question json.RawMessage, asked string, err error) {
	party, err := site.party()
	if err != nil {
		return nil, "", err
	}
	owner, err := accountOf(ctx, user)
	if err != nil {
		return nil, "", err
	}
	creation, session, err := party.BeginRegistration(owner, webauthn.WithExclusions(webauthn.Credentials(owner.keys).CredentialDescriptors()))
	if err != nil {
		return nil, "", err
	}
	return pack(creation.Response, session)
}

// AddPasskey checks what the browser answered, and saves the passkey.
func AddPasskey(ctx context.Context, site Site, user *models.User, asked, answer string) error {
	party, err := site.party()
	if err != nil {
		return err
	}
	session, err := unpack(asked)
	if err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes([]byte(answer))
	if err != nil {
		return ErrPasskey
	}
	credential, err := party.CreateCredential(account{name: user.Name}, session, parsed)
	if err != nil {
		return ErrPasskey
	}
	text, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	key := models.Passkey{CredentialID: idText(credential.ID), Name: keeper(credential.Authenticator.AAGUID), Credential: string(text)}
	switch err := model.Create(ctx, &key); {
	case db.IsUniqueViolation(err):
		return ErrPasskey
	case err != nil:
		return err
	}
	return nil
}

// AskPasskey starts a login. The question is the same whether there is a passkey or not.
func AskPasskey(site Site) (question json.RawMessage, asked string, err error) {
	party, err := site.party()
	if err != nil {
		return nil, "", err
	}
	assertion, session, err := party.BeginDiscoverableLogin()
	if err != nil {
		return nil, "", err
	}
	return pack(assertion.Response, session)
}

// CheckPasskey returns the owner when the browser answered with one of their passkeys.
func CheckPasskey(ctx context.Context, site Site, asked, answer string) (*models.User, error) {
	party, err := site.party()
	if err != nil {
		return nil, err
	}
	session, err := unpack(asked)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes([]byte(answer))
	if err != nil {
		return nil, ErrPasskey
	}
	user, err := Find(ctx)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrPasskey
	}
	owner, err := accountOf(ctx, user)
	if err != nil {
		return nil, err
	}
	find := func(_, _ []byte) (webauthn.User, error) { return owner, nil }
	_, credential, err := party.ValidatePasskeyLogin(find, session, parsed)
	// A device that counts its logins and is behind the last one may be a copy.
	if err != nil || credential.Authenticator.CloneWarning {
		return nil, ErrPasskey
	}
	text, err := json.Marshal(credential)
	if err != nil {
		return nil, err
	}
	_, err = model.Query[models.Passkey]().WhereEq("credential_id", idText(credential.ID)).Update(ctx, db.Values{"credential": string(text)})
	return user, err
}

func accountOf(ctx context.Context, user *models.User) (account, error) {
	saved, err := Passkeys(ctx)
	if err != nil {
		return account{}, err
	}
	a := account{name: user.Name, keys: make([]webauthn.Credential, len(saved))}
	for i, key := range saved {
		if err := json.Unmarshal([]byte(key.Credential), &a.keys[i]); err != nil {
			return account{}, fmt.Errorf("passkey %d: %w", key.ID, err)
		}
	}
	return a, nil
}

func pack(question any, session *webauthn.SessionData) (json.RawMessage, string, error) {
	asked, err := json.Marshal(session)
	if err != nil {
		return nil, "", err
	}
	text, err := json.Marshal(question)
	return text, string(asked), err
}

// unpack reads what was asked. Without it there was no question, or it was used already.
func unpack(asked string) (session webauthn.SessionData, err error) {
	if asked == "" {
		return session, ErrPasskey
	}
	return session, json.Unmarshal([]byte(asked), &session)
}

func idText(id []byte) string { return base64.RawURLEncoding.EncodeToString(id) }

// keeper names what keeps a passkey, so that the owner can tell one from another. The ids
// are public, and a device that says nothing about itself has zeros.
func keeper(aaguid []byte) string {
	if name := keepers[hex.EncodeToString(aaguid)]; name != "" {
		return name
	}
	return "Passkey"
}

var keepers = map[string]string{
	"fbfc3007154e4ecc8c0b6e020557d7bd": "Apple Passwords",
	"ea9b8d664d011d213ce4b6b48cb575d4": "Google Password Manager",
	"adce000235bcc60a648b0b25f1f05503": "Chrome on Mac",
	"08987058cadc4b81b6e130de50dcbe96": "Windows Hello",
	"9ddd1817af5a4672a2b93e3dd95000a9": "Windows Hello",
	"6028b017b1d44c02b4b3afcdafc96bb2": "Windows Hello",
	"bada5566a7aa401fbd9645619a55120d": "1Password",
	"d548826e79b4db40a3d811116f7e8349": "Bitwarden",
}
