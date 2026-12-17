package utils

import (
	"bytes"
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/dropbox/godropbox/errors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/pritunl-zero/errortypes"
	"github.com/sirupsen/logrus"
)

var (
	privateCidrs    = []*net.IPNet{}
	privateCidrsStr = []string{
		"10.0.0.0/8",
		"100.64.0.0/10",
		"127.0.0.0/8",
		"172.16.0.0/12",
		"192.0.0.0/24",
		"192.168.0.0/16",
		"198.18.0.0/15",
		"6.0.0.0/8",
		"7.0.0.0/8",
		"11.0.0.0/8",
		"21.0.0.0/8",
		"22.0.0.0/8",
		"26.0.0.0/8",
		"28.0.0.0/8",
		"29.0.0.0/8",
		"30.0.0.0/8",
		"33.0.0.0/8",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
	}
)

type NopCloser struct {
	io.Reader
}

func (NopCloser) Close() error {
	return nil
}

var httpErrCodes = map[int]string{
	400: "Bad Request",
	401: "Unauthorized",
	402: "Payment Required",
	403: "Forbidden",
	404: "Not Found",
	405: "Method Not Allowed",
	406: "Not Acceptable",
	407: "Proxy Authentication Required",
	408: "Request Timeout",
	409: "Conflict",
	410: "Gone",
	411: "Length Required",
	412: "Precondition Failed",
	413: "Payload Too Large",
	414: "URI Too Long",
	415: "Unsupported Media Type",
	416: "Range Not Satisfiable",
	417: "Expectation Failed",
	421: "Misdirected Request",
	422: "Unprocessable Entity",
	423: "Locked",
	424: "Failed Dependency",
	426: "Upgrade Required",
	428: "Precondition Required",
	429: "Too Many Requests",
	431: "Request Header Fields Too Large",
	451: "Unavailable For Legal Reasons",
	500: "Internal Server Error",
	501: "Not Implemented",
	502: "Bad Gateway",
	503: "Service Unavailable",
	504: "Gateway Timeout",
	505: "HTTP Version Not Supported",
	506: "Variant Also Negotiates",
	507: "Insufficient Storage",
	508: "Loop Detected",
	510: "Not Extended",
	511: "Network Authentication Required",
}

func CopyBody(r *http.Request) (buffer *bytes.Buffer, err error) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "handler: Request read error"),
		}
		return
	}
	_ = r.Body.Close()

	r.Body = ioutil.NopCloser(bytes.NewBuffer(body))
	buffer = bytes.NewBuffer(body)

	return
}

func StripPort(hostport string) string {
	colon := strings.IndexByte(hostport, ':')
	if colon == -1 {
		return hostport
	}

	n := strings.Count(hostport, ":")
	if n > 1 {
		if hostport[0] == '[' {
			i := strings.IndexByte(hostport, ']')
			if i != -1 {
				return hostport[1:i]
			}
		}
		return hostport
	}

	return hostport[:colon]
}

func SplitHostPort(hostport string) (host string, port int) {
	colon := strings.IndexByte(hostport, ':')
	if colon == -1 {
		return hostport, 0
	}

	n := strings.Count(hostport, ":")
	if n > 1 {
		if hostport[0] == '[' {
			i := strings.IndexByte(hostport, ']')
			if i != -1 {
				host = hostport[1:i]

				if len(hostport) > i+1 && hostport[i+1] == ':' {
					port, _ = strconv.Atoi(hostport[i+2:])
				}
				return
			}
		}
		return hostport, 0
	}

	host = hostport[:colon]
	port, _ = strconv.Atoi(hostport[colon+1:])
	return
}

func FormatHostPort(hostname string, port int) string {
	if strings.Contains(hostname, ":") {
		hostname = "[" + hostname + "]"
	}
	return fmt.Sprintf("%s:%d", hostname, port)
}

func ParseObjectId(strId string) (objId bson.ObjectID, ok bool) {
	if strId == "" {
		objId = bson.NilObjectID
		return
	}

	objectId, err := bson.ObjectIDFromHex(strId)
	if err != nil {
		objId = bson.NilObjectID
		return
	}

	objId = objectId
	ok = true
	return
}

func ObjectIdHex(strId string) (objId bson.ObjectID) {
	if strId == "" {
		objId = bson.NilObjectID
		return
	}

	objectId, err := bson.ObjectIDFromHex(strId)
	if err != nil {
		objId = bson.NilObjectID
		return
	}

	objId = objectId
	return
}

func GetStatusMessage(code int) string {
	return fmt.Sprintf("%d %s", code, http.StatusText(code))
}

func AbortWithStatus(c *gin.Context, code int) {
	r := render.String{
		Format: GetStatusMessage(code),
	}

	c.Status(code)
	r.WriteContentType(c.Writer)
	c.Writer.WriteHeaderNow()
	_ = r.Render(c.Writer)
	c.Abort()
}

func AbortWithError(c *gin.Context, code int, err error) {
	AbortWithStatus(c, code)
	_ = c.Error(err)
}

func WriteStatus(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	_, _ = fmt.Fprintln(w, GetStatusMessage(code))
}

func WriteText(w http.ResponseWriter, code int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	_, _ = fmt.Fprintln(w, text)
}

func WriteUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(401)
	_, _ = fmt.Fprintln(w, "401 "+msg)
}

func CloneHeader(src http.Header) (dst http.Header) {
	dst = make(http.Header, len(src))
	for k, vv := range src {
		vv2 := make([]string, len(vv))
		copy(vv2, vv)
		dst[k] = vv2
	}
	return dst
}

func MatchWildcardDomain(domain, host string) bool {
	if !strings.HasPrefix(domain, "*.") {
		return false
	}

	suffix := domain[1:]
	if len(host) <= len(suffix) || !strings.HasSuffix(host, suffix) {
		return false
	}

	if host[0] == '.' || strings.Contains(host, "..") {
		return false
	}

	for _, c := range host[:len(host)-len(suffix)] {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') &&
			c != '-' && c != '.' {

			return false
		}
	}

	return true
}

func GetLocation(r *http.Request, domains []string) string {
	host := ""

	if r.Host != "" {
		host = r.Host
	} else if r.URL.Host != "" {
		host = r.URL.Host
	}

	if host != "" {
		for _, domain := range domains {
			if domain == host {
				return "https://" + domain
			}
		}

		host = strings.ToLower(host)
		for _, domain := range domains {
			if MatchWildcardDomain(domain, host) {
				return "https://" + host
			}
		}
	}

	for _, domain := range domains {
		if domain != "" && !strings.Contains(domain, "*") {
			return "https://" + domain
		}
	}

	return ""
}

func ProxyUrl(srcUrl *url.URL, dstScheme, dstHost string) (
	dstUrl *url.URL, err error) {

	srcPath := srcUrl.Path

	dstUrl, err = url.Parse(srcUrl.String())
	if err != nil {
		err = &errortypes.ParseError{
			errors.New("utils: Invalid URL"),
		}
		return
	}

	dstUrl.Scheme = dstScheme
	dstUrl.Host = dstHost

	if srcPath != dstUrl.Path {
		err = &errortypes.ParseError{
			errors.New("utils: Path parse error"),
		}
		return
	}

	return
}

func ProxyUrlLimited(srcUrl *url.URL, dstScheme, dstHost string) (
	dstUrl *url.URL, err error) {

	dstUrl = &url.URL{
		Scheme: dstScheme,
		Host:   dstHost,
		Path:   srcUrl.Path,
	}

	return
}

func CopyHeaders(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

func IsPrivateRequest(r *http.Request) (private bool) {
	addr := net.ParseIP(StripPort(r.RemoteAddr))
	if addr == nil {
		return
	}

	for _, block := range privateCidrs {
		if block.Contains(addr) {
			private = true
			return
		}
	}

	return
}

func GetOrigin(r *http.Request) string {
	origin := r.Header.Get("Origin")
	if origin == "" {
		host := ""
		switch {
		case r.Host != "":
			host = r.Host
			break
		case r.URL.Host != "":
			host = r.URL.Host
			break
		}
		origin = "https://" + host
	}

	return origin
}

func CheckRequestN(resp *http.Response, msg string, codes []int) (err error) {
	for _, code := range codes {
		if resp.StatusCode == code {
			return
		}
	}

	bodyStr := ""
	bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 10*1024))
	if readErr != nil {
		bodyStr = fmt.Sprintf("[%v]", readErr)
	} else {
		bodyStr = string(bodyBytes)
	}

	logrus.WithFields(logrus.Fields{
		"body":        bodyStr,
		"status_code": resp.StatusCode,
		"message":     msg,
	}).Error(msg)

	err = &errortypes.RequestError{
		errors.Newf("request: Response status error %d", resp.StatusCode),
	}
	return
}

func CheckRequest(resp *http.Response, msg string) (err error) {
	if resp.StatusCode == 200 {
		return
	}

	bodyStr := ""
	bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 10*1024))
	if readErr != nil {
		bodyStr = fmt.Sprintf("[%v]", readErr)
	} else {
		bodyStr = string(bodyBytes)
	}

	logrus.WithFields(logrus.Fields{
		"body":        bodyStr,
		"status_code": resp.StatusCode,
		"message":     msg,
	}).Error(msg)

	err = &errortypes.RequestError{
		errors.Newf("request: Response status error %d", resp.StatusCode),
	}
	return
}

func init() {
	for _, cidr := range privateCidrsStr {
		_, block, err := net.ParseCIDR(cidr)
		if err != nil {
			panic("Invalid private cidr")
		}
		privateCidrs = append(privateCidrs, block)
	}
}
