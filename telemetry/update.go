package telemetry

import (
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/errortypes"
	"github.com/pritunl/pritunl-zero/settings"
	"github.com/pritunl/pritunl-zero/utils"
)

type Update struct {
	Id              string   `bson:"id" json:"id"`
	Type            string   `bson:"type" json:"type"`
	Vulnerabilities []string `bson:"vulnerabilities" json:"vulnerabilities"`
	Severity        string   `bson:"severity" json:"severity"`
	Description     string   `bson:"description" json:"description"`
	Packages        []string `bson:"packages" json:"packages"`
	Score           int      `bson:"-" json:"score"`
}

func (u *Update) Validate(db *database.Database) (
	errData *errortypes.ErrorData, err error) {

	u.Id = utils.FilterId(u.Id)

	if u.Type != RedHat && u.Type != FreeBsd {
		errData = &errortypes.ErrorData{
			Error:   "invalid_type",
			Message: "Invalid update type",
		}
		return
	}

	if len(u.Vulnerabilities) > settings.Telemetry.UpdateCveLimit {
		u.Vulnerabilities = u.Vulnerabilities[:settings.Telemetry.UpdateCveLimit]
	}

	for i, cve := range u.Vulnerabilities {
		u.Vulnerabilities[i] = utils.FilterId(cve)
	}

	u.Severity = utils.FilterStr(u.Severity, 64)

	u.Description = utils.FilterStrExt(
		u.Description,
		settings.Telemetry.DescriptionLimit,
	)

	for i, pkg := range u.Packages {
		u.Packages[i] = utils.FilterStr(pkg, 128)
	}

	return
}
