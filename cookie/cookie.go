package cookie

import (
	"net/http"

	"github.com/dropbox/godropbox/container/set"
	"github.com/dropbox/godropbox/errors"
	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/errortypes"
	"github.com/pritunl/pritunl-zero/requires"
	"github.com/pritunl/pritunl-zero/session"
	"github.com/pritunl/pritunl-zero/settings"
)

var (
	Store     *sessions.CookieStore
	UserStore *sessions.CookieStore
)

type Cookie struct {
	Id         bson.ObjectID
	store      *sessions.Session
	storeCross *sessions.Session
	w          http.ResponseWriter
	r          *http.Request
}

func (c *Cookie) Get(key string) string {
	valInf := c.store.Values[key]
	if valInf == nil {
		return ""
	}
	return valInf.(string)
}

func (c *Cookie) Set(key string, val string) {
	c.store.Values[key] = val
}

func (c *Cookie) GetCross(key string) string {
	valInf := c.storeCross.Values[key]
	if valInf == nil {
		return ""
	}
	return valInf.(string)
}

func (c *Cookie) SetCross(key string, val string) {
	c.storeCross.Values[key] = val
}

func (c *Cookie) GetSession(db *database.Database, r *http.Request,
	typ string) (sess *session.Session, err error) {

	sessId := c.Get("id")
	if sessId == "" {
		err = &errortypes.NotFoundError{
			errors.New("cookie: Session not found"),
		}
		return
	}

	sig := c.Get("signature")
	if sig == "" {
		err = &errortypes.NotFoundError{
			errors.New("cookie: Session signature not found"),
		}
		return
	}

	sess, err = session.GetUpdate(db, sessId, r, typ, sig)
	if err != nil {
		switch err.(type) {
		case *database.NotFoundError:
			err = &errortypes.NotFoundError{
				errors.New("cookie: Session not found"),
			}
		default:
			err = &errortypes.UnknownError{
				errors.Wrap(err, "cookie: Unknown session error"),
			}
		}
		return
	}

	return
}

func (c *Cookie) GetSessionCross(db *database.Database, r *http.Request,
	typ string) (sess *session.Session, err error) {

	sessId := c.GetCross("id")
	if sessId == "" {
		err = &errortypes.NotFoundError{
			errors.New("cookie: Session not found"),
		}
		return
	}

	sig := c.GetCross("signature")
	if sig == "" {
		err = &errortypes.NotFoundError{
			errors.New("cookie: Session signature not found"),
		}
		return
	}

	sess, err = session.GetUpdate(db, sessId, r, typ, sig)
	if err != nil {
		switch err.(type) {
		case *database.NotFoundError:
			err = &errortypes.NotFoundError{
				errors.New("cookie: Session not found"),
			}
		default:
			err = &errortypes.UnknownError{
				errors.Wrap(err, "cookie: Unknown session error"),
			}
		}
		return
	}

	return
}

func (c *Cookie) NewSession(db *database.Database, r *http.Request,
	id bson.ObjectID, remember bool, typ string) (
	sess *session.Session, err error) {

	sess, sig, err := session.New(db, r, id, typ)
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err, "cookie: Unknown session error"),
		}
		return
	}

	c.Set("id", sess.Id)
	c.Set("signature", sig)
	if c.storeCross != nil {
		c.SetCross("id", sess.Id)
		c.SetCross("signature", sig)
	}
	maxAge := 0

	if remember {
		maxAge = settings.Auth.CookieAge
	}

	c.store.Options.MaxAge = maxAge
	if c.storeCross != nil {
		c.storeCross.Options.MaxAge = maxAge
	}

	err = c.Save()
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err, "cookie: Unknown session error"),
		}
		return
	}

	return
}

func (c *Cookie) Remove(db *database.Database, cross bool) (
	removed bool, err error) {

	sessId := ""
	if cross {
		sessId = c.GetCross("id")
	}
	if sessId == "" {
		sessId = c.Get("id")
	}
	if sessId == "" {
		return
	}

	err = session.Remove(db, sessId)
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err, "cookie: Unknown session error"),
		}
		return
	}
	removed = true

	c.Set("id", "")
	c.Set("signature", "")
	if c.storeCross != nil {
		c.SetCross("id", "")
		c.SetCross("signature", "")
	}

	err = c.Save()
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err, "cookie: Unknown session error"),
		}
		return
	}

	return
}

func (c *Cookie) Save() (err error) {
	err = c.store.Save(c.r, c.w)
	if err != nil {
		return
	}

	if c.storeCross != nil {
		err = c.storeCross.Save(c.r, c.w)
		if err != nil {
			return
		}
	}

	return
}

func init() {
	module := requires.New("cookie")
	module.After("settings")

	module.Handler = func() (err error) {
		db := database.GetDatabase()
		defer db.Close()

		cookieAuthKey := settings.System.CookieAuthKey
		cookieCryptoKey := settings.System.CookieCryptoKey
		proxyCookieAuthKey := settings.System.ProxyCookieAuthKey
		proxyCookieCryptoKey := settings.System.ProxyCookieCryptoKey
		proxyCrossCookieAuthKey := settings.System.ProxyCrossCookieAuthKey
		proxyCrossCookieCryptoKey := settings.System.ProxyCrossCookieCryptoKey
		userCookieAuthKey := settings.System.UserCookieAuthKey
		userCookieCryptoKey := settings.System.UserCookieCryptoKey

		if len(cookieAuthKey) == 0 || len(cookieCryptoKey) == 0 {
			cookieAuthKey = securecookie.GenerateRandomKey(64)
			cookieCryptoKey = securecookie.GenerateRandomKey(32)
			settings.System.CookieAuthKey = cookieAuthKey
			settings.System.CookieCryptoKey = cookieCryptoKey

			fields := set.NewSet(
				"cookie_auth_key",
				"cookie_crypto_key",
			)

			err = settings.Commit(db, settings.System, fields)
			if err != nil {
				return
			}
		}

		if len(proxyCookieAuthKey) == 0 || len(proxyCookieCryptoKey) == 0 {
			proxyCookieAuthKey = securecookie.GenerateRandomKey(64)
			proxyCookieCryptoKey = securecookie.GenerateRandomKey(32)
			settings.System.ProxyCookieAuthKey = proxyCookieAuthKey
			settings.System.ProxyCookieCryptoKey = proxyCookieCryptoKey

			fields := set.NewSet(
				"proxy_cookie_auth_key",
				"proxy_cookie_crypto_key",
			)

			err = settings.Commit(db, settings.System, fields)
			if err != nil {
				return
			}
		}

		if len(proxyCrossCookieAuthKey) == 0 ||
			len(proxyCrossCookieCryptoKey) == 0 {

			proxyCrossCookieAuthKey = securecookie.GenerateRandomKey(64)
			proxyCrossCookieCryptoKey = securecookie.GenerateRandomKey(32)
			settings.System.ProxyCrossCookieAuthKey =
				proxyCrossCookieAuthKey
			settings.System.ProxyCrossCookieCryptoKey =
				proxyCrossCookieCryptoKey

			fields := set.NewSet(
				"proxy_cross_cookie_auth_key",
				"proxy_cross_cookie_crypto_key",
			)

			err = settings.Commit(db, settings.System, fields)
			if err != nil {
				return
			}
		}

		if len(userCookieAuthKey) == 0 || len(userCookieCryptoKey) == 0 {
			userCookieAuthKey = securecookie.GenerateRandomKey(64)
			userCookieCryptoKey = securecookie.GenerateRandomKey(32)
			settings.System.UserCookieAuthKey = userCookieAuthKey
			settings.System.UserCookieCryptoKey = userCookieCryptoKey

			fields := set.NewSet(
				"user_cookie_auth_key",
				"user_cookie_crypto_key",
			)

			err = settings.Commit(db, settings.System, fields)
			if err != nil {
				return
			}
		}

		Store = sessions.NewCookieStore(
			cookieAuthKey, cookieCryptoKey)
		Store.Options.Secure = true
		Store.Options.HttpOnly = true
		Store.Options.SameSite = http.SameSiteLaxMode

		UserStore = sessions.NewCookieStore(
			userCookieAuthKey, userCookieCryptoKey)
		UserStore.Options.Secure = true
		UserStore.Options.HttpOnly = true
		UserStore.Options.SameSite = http.SameSiteLaxMode

		return
	}
}
