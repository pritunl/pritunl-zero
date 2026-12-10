package database

import (
	"time"

	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/sirupsen/logrus"
)

var metricsCollections = []string{
	"endpoints_system",
	"endpoints_load",
	"endpoints_disk",
	"endpoints_diskio",
	"endpoints_network",
	"endpoints_kmsg",
	"endpoints_check",
	"endpoints_check_log",
}

var metricsExpire = map[string]time.Duration{
	"endpoints_kmsg":      4320 * time.Hour,
	"endpoints_check":     4320 * time.Hour,
	"endpoints_check_log": 4320 * time.Hour,
}

var metricsMeta = map[string]string{
	"endpoints_check":     "c",
	"endpoints_check_log": "c",
}

var (
	timeSeriesEnabled = map[string]bool{}
)

func IsTimeSeries(name string) bool {
	return timeSeriesEnabled[name]
}

func createTimeSeries(db *Database, name string) (created bool, err error) {
	expire := 2160 * time.Hour
	if nameExpire, ok := metricsExpire[name]; ok {
		expire = nameExpire
	}

	meta := "e"
	if nameMeta, ok := metricsMeta[name]; ok {
		meta = nameMeta
	}

	err = db.database.RunCommand(
		db,
		bson.D{
			{"create", name},
			{"timeseries", bson.D{
				{"timeField", "t"},
				{"metaField", meta},
				{"granularity", "minutes"},
			}},
			{"expireAfterSeconds", int64(expire / time.Second)},
		},
	).Err()
	if err != nil {
		err = ParseError(err)
		switch err.(type) {
		case *UnsupportedError:
			err = nil
			return
		default:
			return
		}
	}

	created = true
	return
}

func addTimeSeriesCollections(db *Database,
	collTypes map[string]string) (err error) {

	for _, name := range metricsCollections {
		collType, exists := collTypes[name]

		if exists {
			if collType == "timeseries" {
				timeSeriesEnabled[name] = true
			}
			continue
		}

		created, e := createTimeSeries(db, name)
		if e != nil {
			err = e
			return
		}

		if created {
			timeSeriesEnabled[name] = true

			logrus.WithFields(logrus.Fields{
				"collection": name,
			}).Info("database: Created time series collection")
		}
	}

	return
}
