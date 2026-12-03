package cookie

import (
	"net/http"
	"strings"

	"github.com/dropbox/godropbox/errors"
	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
	"github.com/pritunl/pritunl-zero/errortypes"
	"github.com/pritunl/pritunl-zero/service"
	"github.com/pritunl/pritunl-zero/settings"
	"github.com/pritunl/pritunl-zero/utils"
)

func GetAdmin(w http.ResponseWriter, r *http.Request) (
	cook *Cookie, err error) {

	store, err := Store.New(r, "pritunl-zero-console")
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err.(securecookie.MultiError)[0],
				"cookie: Unknown cookie error"),
		}
		return
	}

	cook = &Cookie{
		store: store,
		w:     w,
		r:     r,
	}

	return
}

func NewAdmin(w http.ResponseWriter, r *http.Request) (cook *Cookie) {
	store, _ := Store.New(r, "pritunl-zero-console")

	cook = &Cookie{
		store: store,
		w:     w,
		r:     r,
	}

	return
}

func CleanAdmin(w http.ResponseWriter, r *http.Request) {
	cook := &http.Cookie{
		Name:     "pritunl-zero-console",
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cook)

	return
}

func getCookieDomain(host string) string {
	host = utils.StripPort(host)

	if host == "" {
		return ""
	}

	hostSpl := strings.Split(host, ".")
	hostParts := 0
	if len(hostSpl[len(hostSpl)-1]) == 2 {
		hostParts = 3
	} else {
		hostParts = 2
	}

	if len(hostSpl) == hostParts {
		return "." + host
	} else if len(hostSpl) < hostParts {
		return "."
	}

	return "." + strings.Join(hostSpl[1:], ".")
}

func getCookieTopDomain(host string) string {
	host = utils.StripPort(host)

	if host == "" {
		return ""
	}

	hostSpl := strings.Split(host, ".")
	hostParts := 0
	if len(hostSpl[len(hostSpl)-1]) == 2 {
		hostParts = 3
	} else {
		hostParts = 2
	}

	if len(hostSpl) == hostParts {
		return "." + host
	} else if len(hostSpl) < hostParts {
		return "."
	}

	if settings.Router.RootDomainCookie {
		return "." + strings.Join(hostSpl[len(hostSpl)-hostParts:], ".")
	} else {
		return "." + strings.Join(hostSpl[1:], ".")
	}
}

func getCookieNextDomain(host string) string {
	host = utils.StripPort(host)

	if host == "" {
		return ""
	}

	if host[0] == '.' {
		host = host[1:]
	}

	minLen := 0
	hostSpl := strings.Split(host, ".")
	if len(hostSpl[len(hostSpl)-1]) == 2 {
		minLen = 3
	} else {
		minLen = 2
	}

	if strings.Count(host, ".") >= minLen {
		host = "." + strings.SplitN(host, ".", 2)[1]
		return host
	}

	return ""
}

func newProxyStore(srvc *service.Service,
	r *http.Request, cross bool) *sessions.CookieStore {

	var cookieStore *sessions.CookieStore
	if cross {
		cookieStore = sessions.NewCookieStore(
			settings.System.ProxyCrossCookieAuthKey,
			settings.System.ProxyCrossCookieCryptoKey,
		)
		cookieStore.Options.SameSite = http.SameSiteNoneMode
	} else {
		cookieStore = sessions.NewCookieStore(
			settings.System.ProxyCookieAuthKey,
			settings.System.ProxyCookieCryptoKey,
		)
		cookieStore.Options.SameSite = http.SameSiteLaxMode
	}
	cookieStore.Options.Secure = true
	cookieStore.Options.HttpOnly = true

	if srvc.ShareSession {
		cookieStore.Options.Domain = getCookieTopDomain(r.Host)
	}

	return cookieStore
}

func GetProxy(srvc *service.Service, w http.ResponseWriter, r *http.Request) (
	cook *Cookie, err error) {

	cookStore := newProxyStore(srvc, r, false)

	store, err := cookStore.New(r, "pritunl-zero")
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err.(securecookie.MultiError)[0],
				"cookie: Unknown cookie error"),
		}
		return
	}

	cookCrossStore := newProxyStore(srvc, r, true)
	storeCross, _ := cookCrossStore.New(r, "pritunl-zero-x")

	cook = &Cookie{
		store:      store,
		storeCross: storeCross,
		w:          w,
		r:          r,
	}

	return
}

func NewProxy(srvc *service.Service, w http.ResponseWriter, r *http.Request) (
	cook *Cookie) {

	cookStore := newProxyStore(srvc, r, false)
	store, _ := cookStore.New(r, "pritunl-zero")

	cookCrossStore := newProxyStore(srvc, r, true)
	storeCross, _ := cookCrossStore.New(r, "pritunl-zero-x")

	cook = &Cookie{
		store:      store,
		storeCross: storeCross,
		w:          w,
		r:          r,
	}

	return
}

func CleanProxy(w http.ResponseWriter, r *http.Request, lax, cross bool) {
	var cook *http.Cookie

	if lax {
		cook = &http.Cookie{
			Name:     "pritunl-zero",
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			MaxAge:   -1,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, cook)
	}

	if cross {
		cook = &http.Cookie{
			Name:     "pritunl-zero-x",
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			MaxAge:   -1,
			SameSite: http.SameSiteNoneMode,
		}
		http.SetCookie(w, cook)
	}

	domain := getCookieDomain(r.Host)
	if domain != "" {
		if lax {
			cook = &http.Cookie{
				Name:     "pritunl-zero",
				Path:     "/",
				Secure:   true,
				HttpOnly: true,
				MaxAge:   -1,
				Domain:   domain,
				SameSite: http.SameSiteLaxMode,
			}
			http.SetCookie(w, cook)
		}

		if cross {
			cook = &http.Cookie{
				Name:     "pritunl-zero-x",
				Path:     "/",
				Secure:   true,
				HttpOnly: true,
				MaxAge:   -1,
				Domain:   domain,
				SameSite: http.SameSiteNoneMode,
			}
			http.SetCookie(w, cook)
		}

		for i := 0; i < 10; i++ {
			domain = getCookieNextDomain(domain)
			if domain == "" {
				break
			}

			if lax {
				cook = &http.Cookie{
					Name:     "pritunl-zero",
					Path:     "/",
					Secure:   true,
					HttpOnly: true,
					MaxAge:   -1,
					Domain:   domain,
					SameSite: http.SameSiteLaxMode,
				}
				http.SetCookie(w, cook)
			}

			if cross {
				cook = &http.Cookie{
					Name:     "pritunl-zero-x",
					Path:     "/",
					Secure:   true,
					HttpOnly: true,
					MaxAge:   -1,
					Domain:   domain,
					SameSite: http.SameSiteNoneMode,
				}
				http.SetCookie(w, cook)
			}
		}
	}

	return
}

func GetUser(w http.ResponseWriter, r *http.Request) (
	cook *Cookie, err error) {

	store, err := UserStore.New(r, "pritunl-zero-user")
	if err != nil {
		err = &errortypes.UnknownError{
			errors.Wrap(err.(securecookie.MultiError)[0],
				"cookie: Unknown cookie error"),
		}
		return
	}

	cook = &Cookie{
		store: store,
		w:     w,
		r:     r,
	}

	return
}

func NewUser(w http.ResponseWriter, r *http.Request) (cook *Cookie) {
	store, _ := UserStore.New(r, "pritunl-zero-user")

	cook = &Cookie{
		store: store,
		w:     w,
		r:     r,
	}

	return
}

func CleanUser(w http.ResponseWriter, r *http.Request) {
	cook := &http.Cookie{
		Name:     "pritunl-zero-user",
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cook)

	return
}
