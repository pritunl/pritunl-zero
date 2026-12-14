package mhandlers

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/dropbox/godropbox/errors"
	"github.com/gin-gonic/gin"
	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/pritunl-zero/advisory"
	"github.com/pritunl/pritunl-zero/aggregate"
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/demo"
	"github.com/pritunl/pritunl-zero/errortypes"
	"github.com/pritunl/pritunl-zero/event"
	"github.com/pritunl/pritunl-zero/utils"
)

type advisoriesData struct {
	Advisories []*advisory.Advisory `json:"advisories"`
	Count      int64                `json:"count"`
}

func advisoryGet(c *gin.Context) {
	db := c.MustGet("db").(*database.Database)

	advisoryId, ok := utils.ParseObjectId(c.Param("advisory_id"))
	if !ok {
		utils.AbortWithStatus(c, 400)
		return
	}

	adv, err := advisory.Get(db, advisoryId)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	c.JSON(200, adv)
}

func advisoryDetailGet(c *gin.Context) {
	advisoryId, ok := utils.ParseObjectId(c.Param("advisory_id"))
	if !ok {
		utils.AbortWithStatus(c, 400)
		return
	}

	db := c.MustGet("db").(*database.Database)

	page, _ := strconv.ParseInt(c.Query("page"), 10, 0)
	pageCount, _ := strconv.ParseInt(c.Query("page_count"), 10, 0)

	adv, err := advisory.Get(db, advisoryId)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	detail, err := aggregate.GetAdvisoryDetail(db, adv, page, pageCount)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	c.JSON(200, detail)
}

func advisoriesGet(c *gin.Context) {
	db := c.MustGet("db").(*database.Database)

	page, _ := strconv.ParseInt(c.Query("page"), 10, 0)
	pageCount, _ := strconv.ParseInt(c.Query("page_count"), 10, 0)

	query := bson.M{}

	advisoryId, ok := utils.ParseObjectId(c.Query("id"))
	if ok {
		query["_id"] = advisoryId
	}

	reference := strings.TrimSpace(c.Query("reference"))
	if reference != "" {
		query["reference"] = &bson.M{
			"$regex":   regexp.QuoteMeta(reference),
			"$options": "i",
		}
	}

	cve := strings.TrimSpace(c.Query("cve"))
	if cve != "" {
		query["vulnerabilities"] = &bson.M{
			"$regex":   regexp.QuoteMeta(cve),
			"$options": "i",
		}
	}

	advisoryType := strings.TrimSpace(c.Query("type"))
	if advisoryType != "" {
		query["type"] = advisoryType
	}

	severity := strings.TrimSpace(c.Query("severity"))
	if severity != "" {
		query["severity"] = severity
	}

	if c.Query("dismissed") != "true" {
		query["dismissed"] = false
	}

	advisories, count, err := advisory.GetAllPaged(
		db, &query, page, pageCount)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	dta := &advisoriesData{
		Advisories: advisories,
		Count:      count,
	}

	c.JSON(200, dta)
}

type advisoryData struct {
	Restore    bool            `json:"restore"`
	Dismiss    bool            `json:"dismiss"`
	Restores   []bson.ObjectID `json:"restores"`
	Dismissals []bson.ObjectID `json:"dismissals"`
}

type advisoryMultiData struct {
	Ids     []bson.ObjectID `json:"ids"`
	Restore bool            `json:"restore"`
	Dismiss bool            `json:"dismiss"`
}

func advisoryPut(c *gin.Context) {
	if demo.Blocked(c) {
		return
	}

	db := c.MustGet("db").(*database.Database)
	dta := &advisoryData{}

	advisoryId, ok := utils.ParseObjectId(c.Param("advisory_id"))
	if !ok {
		utils.AbortWithStatus(c, 400)
		return
	}

	err := c.Bind(dta)
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "handler: Bind error"),
		}
		utils.AbortWithError(c, 500, err)
		return
	}

	err = advisory.UpdateDismiss(db, advisoryId,
		dta.Dismiss, dta.Restore, dta.Dismissals, dta.Restores)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	event.PublishDispatch(db, "advisory.change")

	c.JSON(200, nil)
}

func advisoriesPut(c *gin.Context) {
	if demo.Blocked(c) {
		return
	}

	db := c.MustGet("db").(*database.Database)
	dta := &advisoryMultiData{}

	err := c.Bind(dta)
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "handler: Bind error"),
		}
		utils.AbortWithError(c, 500, err)
		return
	}

	err = advisory.UpdateMulti(db, dta.Ids, dta.Dismiss, dta.Restore)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	event.PublishDispatch(db, "advisory.change")

	c.JSON(200, nil)
}

var cveIdRe = regexp.MustCompile(`^CVE-\d{4}-\d{4,}$`)

func advisoryVulnerabilityPut(c *gin.Context) {
	if demo.Blocked(c) {
		return
	}

	db := c.MustGet("db").(*database.Database)

	advisoryId, ok := utils.ParseObjectId(c.Param("advisory_id"))
	if !ok {
		utils.AbortWithStatus(c, 400)
		return
	}

	cveId := strings.ToUpper(strings.TrimSpace(c.Param("vulnerability_id")))
	if !cveIdRe.MatchString(cveId) {
		utils.AbortWithStatus(c, 400)
		return
	}

	err := advisory.RefreshVulnerability(db, advisoryId, cveId)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	event.PublishDispatch(db, "advisory.change")

	c.JSON(200, nil)
}

func advisoryDelete(c *gin.Context) {
	if demo.Blocked(c) {
		return
	}

	db := c.MustGet("db").(*database.Database)

	advisoryId, ok := utils.ParseObjectId(c.Param("advisory_id"))
	if !ok {
		utils.AbortWithStatus(c, 400)
		return
	}

	err := advisory.Remove(db, advisoryId)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	event.PublishDispatch(db, "advisory.change")

	c.JSON(200, nil)
}

func advisoriesDelete(c *gin.Context) {
	if demo.Blocked(c) {
		return
	}

	db := c.MustGet("db").(*database.Database)
	dta := []bson.ObjectID{}

	err := c.Bind(&dta)
	if err != nil {
		err = &errortypes.ParseError{
			errors.Wrap(err, "handler: Bind error"),
		}
		utils.AbortWithError(c, 500, err)
		return
	}

	err = advisory.RemoveMulti(db, dta)
	if err != nil {
		utils.AbortWithError(c, 500, err)
		return
	}

	event.PublishDispatch(db, "advisory.change")

	c.JSON(200, nil)
}
