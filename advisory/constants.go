package advisory

import (
	"github.com/dropbox/godropbox/container/set"
)

const (
	RedHat  = "rhel"
	FreeBsd = "freebsd"

	Low      = 1
	Medium   = 2
	High     = 3
	Critical = 4

	Affected    = "affected"
	Unreachable = "unreachable"

	Endpoint = "endpoint"

	moderate  = "moderate"
	important = "important"
	critical  = "critical"
)

var (
	ValidTypes = set.NewSet(
		RedHat,
		FreeBsd,
	)

	ValidSeverities = set.NewSet(
		moderate,
		important,
		critical,
	)
)
