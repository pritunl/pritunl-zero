package endpoints

import (
	"context"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"

	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/mongo-go-driver/v2/mongo/options"
	"github.com/pritunl/pritunl-zero/alert"
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/settings"
)

const (
	kmsgMessageLimit = 8192
	kmsgInsertLimit  = 10000
)

var (
	kmsgWindows = []time.Duration{
		24 * time.Hour,
		168 * time.Hour,
		0,
	}
)

type Kmsg struct {
	Id        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Endpoint  bson.ObjectID `bson:"e" json:"e"`
	Timestamp time.Time     `bson:"t" json:"t"`

	Boot     int64  `bson:"b" json:"b"`
	Priortiy int    `bson:"p" json:"p"`
	Sequence int64  `bson:"s" json:"s"`
	Message  string `bson:"m" json:"m"`
}

type kmsgKey struct {
	Boot     int64
	Sequence int64
}

func (d *Kmsg) generateId() bson.ObjectID {
	var b [12]byte

	hash := fnv.New64a()
	hash.Write(d.Endpoint[:])
	binary.Write(hash, binary.BigEndian, d.Sequence)
	sum := hash.Sum(nil)

	binary.BigEndian.PutUint32(b[0:4], uint32(d.Boot))
	copy(b[4:12], sum[:])

	return b
}

func (d *Kmsg) GetCollection(db *database.Database) *database.Collection {
	return db.EndpointsKmsg()
}

func (d *Kmsg) Format(id bson.ObjectID) time.Time {
	d.Endpoint = id
	d.Id = d.generateId()
	if len(d.Message) > kmsgMessageLimit {
		d.Message = d.Message[:kmsgMessageLimit]
	}
	return d.Timestamp
}

func (d *Kmsg) StaticData() bson.M {
	return nil
}

func (d *Kmsg) CheckAlerts(resources []*alert.Alert) (alerts []*Alert) {
	alerts = []*Alert{}

	for _, resource := range resources {
		switch resource.Resource {
		case alert.KmsgKeyword:
			if strings.Contains(strings.ToLower(d.Message),
				strings.ToLower(resource.ValueStr)) {

				alerts = []*Alert{
					NewAlert(resource, fmt.Sprintf(
						"Kmsg keyword match (%s): %s",
						resource.ValueStr,
						strings.Split(d.Message, "\n")[0],
					)),
				}
			}
			break
		}
	}

	return
}

func (d *Kmsg) Handle(db *database.Database) (handled bool, checkAlerts bool,
	err error) {

	if !d.GetCollection(db).IsTimeSeries() {
		return
	}

	docs, err := InsertKmsgs(db, d.Endpoint, []*Kmsg{d})
	if err != nil {
		return
	}

	handled = true
	checkAlerts = len(docs) > 0

	return
}

func (d *Kmsg) FormattedLog() string {
	return fmt.Sprintf(
		"[%s] %s",
		d.Timestamp.Format("Mon Jan _2 15:04:05 2006"),
		d.Message,
	)
}

func InsertKmsgs(db *database.Database, endpoint bson.ObjectID,
	entries []*Kmsg) (docs []*Kmsg, err error) {

	coll := db.EndpointsKmsg()
	docs = []*Kmsg{}

	if len(entries) > kmsgInsertLimit {
		entries = entries[:kmsgInsertLimit]
	}

	timeSeries := coll.IsTimeSeries()
	keys := map[kmsgKey]bool{}
	boots := []int64{}
	bootsSet := map[int64]bool{}
	pending := []*Kmsg{}
	var minSeq, maxSeq int64
	var minTime, maxTime time.Time

	for _, doc := range entries {
		if doc == nil || doc.Timestamp.Unix() <= 0 ||
			doc.Timestamp.Year() > 2037 {

			continue
		}

		key := kmsgKey{
			Boot:     doc.Boot,
			Sequence: doc.Sequence,
		}
		if keys[key] {
			continue
		}
		keys[key] = true

		doc.Format(endpoint)
		if timeSeries {
			doc.Id = bson.NilObjectID
		}

		if !bootsSet[doc.Boot] {
			bootsSet[doc.Boot] = true
			boots = append(boots, doc.Boot)
		}

		if len(pending) == 0 {
			minSeq = doc.Sequence
			maxSeq = doc.Sequence
			minTime = doc.Timestamp
			maxTime = doc.Timestamp
		} else {
			if doc.Sequence < minSeq {
				minSeq = doc.Sequence
			}
			if doc.Sequence > maxSeq {
				maxSeq = doc.Sequence
			}
			if doc.Timestamp.Before(minTime) {
				minTime = doc.Timestamp
			}
			if doc.Timestamp.After(maxTime) {
				maxTime = doc.Timestamp
			}
		}

		pending = append(pending, doc)
	}

	if len(pending) == 0 {
		return
	}

	cursor, err := coll.Find(
		db,
		&bson.M{
			"e": endpoint,
			"t": &bson.M{
				"$gte": minTime,
				"$lte": maxTime,
			},
			"b": &bson.M{
				"$in": boots,
			},
			"s": &bson.M{
				"$gte": minSeq,
				"$lte": maxSeq,
			},
		},
		options.Find().
			SetProjection(&bson.M{
				"_id": 0,
				"b":   1,
				"s":   1,
			}),
	)
	if err != nil {
		err = database.ParseError(err)
		return
	}
	defer cursor.Close(db)

	exists := map[kmsgKey]bool{}
	for cursor.Next(db) {
		doc := &Kmsg{}
		err = cursor.Decode(doc)
		if err != nil {
			err = database.ParseError(err)
			return
		}

		exists[kmsgKey{
			Boot:     doc.Boot,
			Sequence: doc.Sequence,
		}] = true
	}

	err = cursor.Err()
	if err != nil {
		err = database.ParseError(err)
		return
	}

	for _, doc := range pending {
		if exists[kmsgKey{
			Boot:     doc.Boot,
			Sequence: doc.Sequence,
		}] {
			continue
		}

		docs = append(docs, doc)
	}

	if len(docs) == 0 {
		return
	}

	_, err = coll.InsertMany(db, docs,
		options.InsertMany().SetOrdered(false))
	if err != nil {
		err = database.ParseError(err)
		if _, ok := err.(*database.DuplicateKeyError); ok {
			err = nil
		} else {
			return
		}
	}

	return
}

func findKmsgs(c context.Context, db *database.Database, query *bson.M,
	sortKeys *bson.D, limit int64) (docs []*Kmsg, err error) {

	coll := db.EndpointsKmsg()
	docs = []*Kmsg{}

	cursor, err := coll.Find(
		c,
		query,
		options.Find().
			SetLimit(limit).
			SetSort(sortKeys),
	)
	if err != nil {
		err = database.ParseError(err)
		return
	}
	defer cursor.Close(c)

	for cursor.Next(c) {
		doc := &Kmsg{}
		err = cursor.Decode(doc)
		if err != nil {
			err = database.ParseError(err)
			return
		}

		docs = append(docs, doc)
	}

	err = cursor.Err()
	if err != nil {
		err = database.ParseError(err)
		return
	}

	return
}

func GetKmsgLog(c context.Context, db *database.Database,
	endpoint bson.ObjectID) (logData LogData, err error) {

	logData = []string{}

	limit := int64(settings.Endpoint.KmsgDisplayLimit)

	var docs []*Kmsg
	if db.EndpointsKmsg().IsTimeSeries() {
		for _, window := range kmsgWindows {
			query := &bson.M{
				"e": endpoint,
			}
			if window != 0 {
				(*query)["t"] = &bson.M{
					"$gte": time.Now().Add(-window),
				}
			}

			docs, err = findKmsgs(c, db, query, &bson.D{
				{"t", -1},
			}, limit)
			if err != nil {
				return
			}

			if limit > 0 && int64(len(docs)) >= limit {
				break
			}
		}

		sort.SliceStable(docs, func(i, j int) bool {
			if docs[i].Boot != docs[j].Boot {
				return docs[i].Boot > docs[j].Boot
			}
			return docs[i].Sequence > docs[j].Sequence
		})

		uniqDocs := []*Kmsg{}
		for i, doc := range docs {
			if i != 0 && doc.Boot == docs[i-1].Boot &&
				doc.Sequence == docs[i-1].Sequence {

				continue
			}

			uniqDocs = append(uniqDocs, doc)
		}
		docs = uniqDocs
	} else {
		docs, err = findKmsgs(c, db, &bson.M{
			"e": endpoint,
		}, &bson.D{
			{"b", -1},
			{"s", -1},
		}, limit)
		if err != nil {
			return
		}
	}

	for i := len(docs) - 1; i >= 0; i-- {
		logData = append(logData, docs[i].FormattedLog())
	}

	return
}
