package proxy

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/pritunl/pritunl-zero/errortypes"
	"github.com/pritunl/pritunl-zero/node"
	"github.com/pritunl/pritunl-zero/utils"
	"github.com/sirupsen/logrus"
)

func WriteError(w http.ResponseWriter, r *http.Request, code int, err error) {
	var msg string
	if r != nil && r.Body != nil {
		defer r.Body.Close()

		body, readErr := io.ReadAll(io.LimitReader(r.Body, 4096))
		if readErr == nil && len(body) > 0 {
			msg = string(body)
		}
	}

	if msg == "" {
		if reqErr, ok := err.(*errortypes.RequestError); ok {
			msg = fmt.Sprintf("%d: %s", code, reqErr.GetMessage())
		} else {
			msg = utils.GetStatusMessage(code)
		}
	}

	http.Error(w, msg, code)
}

func WriteErrorLog(w http.ResponseWriter, r *http.Request, code int,
	err error) {

	WriteError(w, r, code, err)

	logrus.WithFields(logrus.Fields{
		"client": node.Self.GetRemoteAddr(r),
		"error":  err,
	}).Error("proxy: Serve error")
}

func stripCookieHeaders(r *http.Request) {
	r.Header.Del("Pritunl-Zero-Token")
	r.Header.Del("Pritunl-Zero-Signature")
	r.Header.Del("Pritunl-Zero-Timestamp")
	r.Header.Del("Pritunl-Zero-Nonce")

	cookies := []string{}
	for _, line := range r.Header.Values("Cookie") {
		for _, cookie := range strings.Split(line, ";") {
			cookie = strings.TrimSpace(cookie)
			if cookie == "" {
				continue
			}

			name, _, _ := strings.Cut(cookie, "=")
			name = strings.TrimSpace(name)
			if name == "pritunl-zero" || name == "pritunl-zero-x" {
				continue
			}

			cookies = append(cookies, cookie)
		}
	}

	if len(cookies) > 0 {
		r.Header.Set("Cookie", strings.Join(cookies, "; "))
	} else {
		r.Header.Del("Cookie")
	}
}
