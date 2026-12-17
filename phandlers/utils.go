package phandlers

import (
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pritunl/pritunl-zero/service"
	"github.com/pritunl/pritunl-zero/settings"
	"github.com/pritunl/pritunl-zero/utils"
)

func getRedirectPath(c *gin.Context, srvc *service.Service,
	redirectUrl string) string {

	host := ""
	if c.Request.Host != "" {
		host = c.Request.Host
	} else if c.Request.URL.Host != "" {
		host = c.Request.URL.Host
	}

	redirectHost := ""
	if host != "" {
		for _, domain := range srvc.Domains {
			if domain.Domain == host {
				redirectHost = domain.Domain
			}
		}

		if redirectHost == "" {
			host = strings.ToLower(host)
			for _, domain := range srvc.Domains {
				if utils.MatchWildcardDomain(domain.Domain, host) {
					redirectHost = host
				}
			}
		}
	}

	if redirectHost != "" && redirectUrl != "" {
		parsed, e := url.Parse(redirectUrl)
		if e == nil {
			parsed.Scheme = "https"
			parsed.Host = redirectHost
			parsed.User = nil
			parsed.Opaque = ""
			if !settings.Router.RedirectQuery {
				parsed.RawQuery = ""
				parsed.Fragment = ""
			}
			return parsed.String()
		}
	}

	return "/"
}

type redirectData struct {
	Redirect string `json:"redirect"`
}

func redirectQuery(c *gin.Context, srvc *service.Service, query string) {
	redirect := ""

	vals, err := url.ParseQuery(query)
	if err == nil {
		redirect = getRedirectPath(c, srvc, vals.Get("redirect_url"))
	}

	if redirect != "" {
		c.Redirect(302, redirect)
	} else {
		c.Redirect(302, "/")
	}
}

func redirectJson(c *gin.Context, redirect string) {
	if redirect == "" {
		redirect = "/"
	}

	data := redirectData{
		Redirect: redirect,
	}

	c.JSON(202, data)
}
