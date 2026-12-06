package authorizer

import (
	"net/http"

	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/pritunl-zero/cookie"
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/service"
	"github.com/pritunl/pritunl-zero/session"
	"github.com/pritunl/pritunl-zero/signature"
	"github.com/pritunl/pritunl-zero/user"
)

type Authorizer struct {
	typ         string
	cross       bool
	crossBlock  bool
	crossOrigin string
	cook        *cookie.Cookie
	sess        *session.Session
	sig         *signature.Signature
	srvc        *service.Service
	usr         *user.User
}

func (a *Authorizer) CrossOrigin() string {
	if a.cross && a.sess != nil {
		return a.crossOrigin
	}
	return ""
}

func (a *Authorizer) IsCrossBlock() bool {
	return a.crossBlock
}

func (a *Authorizer) IsApi() bool {
	return a.sig != nil
}

func (a *Authorizer) IsValid() bool {
	return a.sess != nil || a.sig != nil
}

func (a *Authorizer) AddSignature(db *database.Database,
	sig *signature.Signature) (err error) {

	err = sig.Validate(db)
	if err != nil {
		return
	}

	a.sig = sig

	return
}

func (a *Authorizer) AddCookie(cook *cookie.Cookie,
	sess *session.Session) (err error) {

	a.cook = cook
	a.sess = sess

	return
}

func (a *Authorizer) Clear(db *database.Database, w http.ResponseWriter,
	r *http.Request) (err error) {

	a.sess = nil
	a.sig = nil

	removed := false
	if a.cook != nil {
		removed, err = a.cook.Remove(db, a.cross)
		if err != nil {
			return
		}
	}

	switch a.typ {
	case Admin:
		cookie.CleanAdmin(w, r)
		break
	case Proxy:
		_, e := r.Cookie("pritunl-zero")
		laxSent := e == nil

		cookie.CleanProxy(w, r, laxSent || removed, a.cross || removed)
		break
	case User:
		cookie.CleanUser(w, r)
		break
	}

	return
}

func (a *Authorizer) Remove(db *database.Database) error {
	if a.sess == nil {
		return nil
	}

	return a.sess.Remove(db)
}

func (a *Authorizer) GetUser(db *database.Database) (
	usr *user.User, err error) {

	if a.sess != nil {
		if a.usr != nil {
			usr = a.usr
			return
		}

		if db != nil {
			usr, err = a.sess.GetUser(db)
			if err != nil {
				switch err.(type) {
				case *database.NotFoundError:
					usr = nil
					err = nil
					break
				default:
					return
				}
			}
		}

		if usr == nil {
			a.sess = nil
		} else {
			a.usr = usr
		}
	} else if a.sig != nil {
		if a.usr != nil {
			usr = a.usr
			return
		}

		if db != nil {
			usr, err = a.sig.GetUser(db)
			if err != nil {
				switch err.(type) {
				case *database.NotFoundError:
					usr = nil
					err = nil
					break
				default:
					return
				}
			}
		}

		if usr == nil {
			a.sig = nil
		} else {
			a.usr = usr
		}
	}

	return
}

func (a *Authorizer) ServiceId() bson.ObjectID {
	if a.srvc != nil {
		return a.srvc.Id
	}
	return bson.NilObjectID
}

func (a *Authorizer) GetSession() *session.Session {
	return a.sess
}

func (a *Authorizer) SessionId() string {
	if a.sess != nil {
		return a.sess.Id
	}

	return ""
}
