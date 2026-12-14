package aggregate

import (
	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/mongo-go-driver/v2/mongo/options"
	"github.com/pritunl/pritunl-zero/advisory"
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/endpoint"
	"github.com/pritunl/pritunl-zero/utils"
	"github.com/pritunl/pritunl-zero/vulnerability"
)

type AdvisoryEndpointInfo struct {
	Id        bson.ObjectID `json:"id"`
	Name      string        `json:"name"`
	State     string        `json:"state"`
	Dismissed bool          `json:"dismissed"`
	Hostname  string        `json:"hostname"`
	Platform  string        `json:"platform"`
	Kernel    string        `json:"kernel"`
	Uptime    uint64        `json:"uptime"`
}

type AdvisoryCounts struct {
	Endpoints            int64 `json:"endpoints"`
	UnreachableEndpoints int64 `json:"unreachable_endpoints"`
	DismissedEndpoints   int64 `json:"dismissed_endpoints"`
	Active               int64 `json:"active"`
}

type AdvisoryDetail struct {
	Id              bson.ObjectID                  `json:"id"`
	Vulnerabilities []*vulnerability.Vulnerability `json:"vulnerabilities"`
	EndpointsInfo   []*AdvisoryEndpointInfo        `json:"endpoints_info"`
	Counts          *AdvisoryCounts                `json:"counts"`
	Exclusions      map[string]int64               `json:"exclusions"`
	Page            int64                          `json:"page"`
	PageCount       int64                          `json:"page_count"`
	Count           int64                          `json:"count"`
}

type ResourceAdvisory struct {
	advisory.Advisory
	VulnerabilityDocs []*vulnerability.Vulnerability `json:"vulnerability_docs"`
	Resource          *advisory.Resource             `json:"resource"`
}

type advisoryCountDoc struct {
	Id struct {
		Kind      string `bson:"kind"`
		State     string `bson:"state"`
		Dismissed bool   `bson:"dismissed"`
	} `bson:"_id"`
	Count int64 `bson:"count"`
}

type advisoryExclusionDoc struct {
	Id    string `bson:"_id"`
	Count int64  `bson:"count"`
}

func getAdvisoryCounts(db *database.Database, query *bson.M) (
	counts *AdvisoryCounts, err error) {

	coll := db.AdvisoryResources()
	counts = &AdvisoryCounts{}

	cursor, err := coll.Aggregate(db, []*bson.M{
		&bson.M{
			"$match": query,
		},
		&bson.M{
			"$group": &bson.M{
				"_id": &bson.M{
					"kind":      "$kind",
					"state":     "$state",
					"dismissed": "$dismissed",
				},
				"count": &bson.M{
					"$sum": 1,
				},
			},
		},
	})
	if err != nil {
		err = database.ParseError(err)
		return
	}
	defer cursor.Close(db)

	for cursor.Next(db) {
		doc := &advisoryCountDoc{}
		err = cursor.Decode(doc)
		if err != nil {
			err = database.ParseError(err)
			return
		}

		if !doc.Id.Dismissed {
			counts.Active += doc.Count
		}

		switch {
		case doc.Id.Dismissed:
			counts.DismissedEndpoints += doc.Count
		case doc.Id.State == advisory.Unreachable:
			counts.UnreachableEndpoints += doc.Count
		default:
			counts.Endpoints += doc.Count
		}
	}

	err = cursor.Err()
	if err != nil {
		err = database.ParseError(err)
		return
	}

	return
}

func getAdvisoryExclusions(db *database.Database, query *bson.M) (
	exclusions map[string]int64, err error) {

	coll := db.AdvisoryResources()
	exclusions = map[string]int64{}

	cursor, err := coll.Aggregate(db, []*bson.M{
		&bson.M{
			"$match": query,
		},
		&bson.M{
			"$match": &bson.M{
				"dismissed": &bson.M{
					"$ne": true,
				},
			},
		},
		&bson.M{
			"$unwind": "$exclusions",
		},
		&bson.M{
			"$group": &bson.M{
				"_id": "$exclusions",
				"count": &bson.M{
					"$sum": 1,
				},
			},
		},
	})
	if err != nil {
		err = database.ParseError(err)
		return
	}
	defer cursor.Close(db)

	for cursor.Next(db) {
		doc := &advisoryExclusionDoc{}
		err = cursor.Decode(doc)
		if err != nil {
			err = database.ParseError(err)
			return
		}

		exclusions[doc.Id] = doc.Count
	}

	err = cursor.Err()
	if err != nil {
		err = database.ParseError(err)
		return
	}

	return
}

func getAdvisoryEndpoints(db *database.Database,
	resources []*advisory.Resource) (
	infos []*AdvisoryEndpointInfo, err error) {

	infos = []*AdvisoryEndpointInfo{}

	endptIds := []bson.ObjectID{}
	for _, res := range resources {
		endptIds = append(endptIds, res.Resource)
	}

	if len(endptIds) == 0 {
		return
	}

	coll := db.Endpoints()

	cursor, err := coll.Find(db, &bson.M{
		"_id": &bson.M{
			"$in": endptIds,
		},
	}, options.Find().SetProjection(&bson.M{
		"name":          1,
		"data.hostname": 1,
		"data.platform": 1,
		"data.kernel":   1,
		"data.uptime":   1,
	}))
	if err != nil {
		err = database.ParseError(err)
		return
	}
	defer cursor.Close(db)

	endpts := map[bson.ObjectID]*endpoint.Endpoint{}
	for cursor.Next(db) {
		endpt := &endpoint.Endpoint{}
		err = cursor.Decode(endpt)
		if err != nil {
			err = database.ParseError(err)
			return
		}

		endpts[endpt.Id] = endpt
	}

	err = cursor.Err()
	if err != nil {
		err = database.ParseError(err)
		return
	}

	for _, res := range resources {
		endpt := endpts[res.Resource]
		if endpt == nil {
			continue
		}

		info := &AdvisoryEndpointInfo{
			Id:        endpt.Id,
			Name:      endpt.Name,
			State:     res.State,
			Dismissed: res.Dismissed,
		}

		if endpt.Data != nil {
			info.Hostname = endpt.Data.Hostname
			info.Platform = endpt.Data.Platform
			info.Kernel = endpt.Data.Kernel
			info.Uptime = endpt.Data.Uptime
		}

		infos = append(infos, info)
	}

	return
}

func GetAdvisoryDetail(db *database.Database, adv *advisory.Advisory,
	page, pageCount int64) (detail *AdvisoryDetail, err error) {

	query := &bson.M{
		"reference": adv.Reference,
		"timestamp": &bson.M{
			"$gte": adv.Updated,
		},
	}

	vulns, err := vulnerability.GetMulti(db, adv.Vulnerabilities)
	if err != nil {
		return
	}

	counts, err := getAdvisoryCounts(db, query)
	if err != nil {
		return
	}

	exclusions, err := getAdvisoryExclusions(db, query)
	if err != nil {
		return
	}

	count := counts.Active + counts.DismissedEndpoints

	if pageCount <= 0 {
		pageCount = 20
	}
	maxPage := count / pageCount
	if count > 0 && count%pageCount == 0 {
		maxPage -= 1
	}
	page = utils.Min64(utils.Max64(page, 0), maxPage)

	resources, err := advisory.GetResources(
		db,
		query,
		options.Find().
			SetSort(&bson.D{
				{"kind", -1},
				{"dismissed", 1},
				{"state", 1},
				{"resource", 1},
			}).
			SetSkip(page*pageCount).
			SetLimit(pageCount),
	)
	if err != nil {
		return
	}

	endpointsInfo, err := getAdvisoryEndpoints(db, resources)
	if err != nil {
		return
	}

	detail = &AdvisoryDetail{
		Id:              adv.Id,
		Vulnerabilities: vulns,
		EndpointsInfo:   endpointsInfo,
		Counts:          counts,
		Exclusions:      exclusions,
		Page:            page,
		PageCount:       pageCount,
		Count:           count,
	}

	return
}

func GetResourceAdvisories(db *database.Database,
	resourceId bson.ObjectID) (advisories []*ResourceAdvisory, err error) {

	advisories = []*ResourceAdvisory{}

	advs, resources, err := advisory.GetResourceAdvisories(db, resourceId)
	if err != nil {
		return
	}

	cveIds := []string{}
	for _, adv := range advs {
		cveIds = append(cveIds, adv.Vulnerabilities...)
	}

	vulns, err := vulnerability.GetMulti(db, cveIds)
	if err != nil {
		return
	}

	vulnsMap := map[string]*vulnerability.Vulnerability{}
	for _, vuln := range vulns {
		vulnsMap[vuln.Id] = vuln
	}

	for _, adv := range advs {
		vulnDocs := []*vulnerability.Vulnerability{}
		for _, cveId := range adv.Vulnerabilities {
			vuln := vulnsMap[cveId]
			if vuln != nil {
				vulnDocs = append(vulnDocs, vuln)
			}
		}

		advisories = append(advisories, &ResourceAdvisory{
			Advisory:          *adv,
			VulnerabilityDocs: vulnDocs,
			Resource:          resources[adv.Id],
		})
	}

	return
}
