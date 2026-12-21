package sessions

import (
	"encoding/base64"
	"net/http"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

// The data key is split between the two sides: the session holds it locked, and the browser holds
// what unlocks it. Neither the database nor a copied cookie is enough by itself.
const (
	sessionEntry = "vault"
	keyCookie    = "vault_key"
)

func sessionContext(userRef uuid.UUID) string {
	return "session:" + userRef.String()
}

// keepDataKey locks the data key into the session, and returns the cookie that unlocks it.
func keepDataKey(r *web.Request, userRef uuid.UUID, dataKey []byte) (*http.Cookie, error) {
	key := vault.NewKey()
	locked, err := vault.Seal(key, dataKey, sessionContext(userRef))
	if err != nil {
		return nil, err
	}
	r.Session().Put(sessionEntry, base64.StdEncoding.EncodeToString(locked))
	return cookie.Session(keyCookie, base64.StdEncoding.EncodeToString(key)), nil
}

// DataKey returns the logged-in user's data key. Anything missing or mismatched is vault.ErrOpen,
// which means logging in again.
func DataKey(r *web.Request) ([]byte, error) {
	user := models.CurrentUser(r)
	sent, err := r.Cookie(keyCookie)
	if user == nil || err != nil {
		return nil, vault.ErrOpen
	}
	stored, _ := r.Session().Value[string](sessionEntry)
	locked, err := base64.StdEncoding.DecodeString(stored)
	if err != nil {
		return nil, vault.ErrOpen
	}
	key, err := base64.StdEncoding.DecodeString(sent.Value)
	if err != nil {
		return nil, vault.ErrOpen
	}
	return vault.Open(key, locked, sessionContext(user.Ref))
}

// DataKeyOrLogout is DataKey for a page. When it cannot be had, only logging in again brings it
// back, so the person is logged out and the response to send is returned.
func DataKeyOrLogout(r *web.Request) ([]byte, *web.Response) {
	dataKey, err := DataKey(r)
	if err == nil {
		return dataKey, nil
	}
	if err := auth.Logout(r); err != nil {
		return nil, web.Fail(err)
	}
	return nil, web.RedirectRoute("login")
}
