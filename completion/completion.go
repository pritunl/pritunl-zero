package completion

import (
	"sync"

	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/mongo-go-driver/v2/mongo/options"
	"github.com/pritunl/pritunl-zero/authority"
	"github.com/pritunl/pritunl-zero/certificate"
	"github.com/pritunl/pritunl-zero/database"
	"github.com/pritunl/pritunl-zero/node"
	"github.com/pritunl/pritunl-zero/secret"
	"github.com/pritunl/pritunl-zero/service"
)

type Completion struct {
	Nodes        []*node.Completion        `json:"nodes"`
	Authorities  []*authority.Completion   `json:"authorities"`
	Certificates []*certificate.Completion `json:"certificates"`
	Secrets      []*secret.Completion      `json:"secrets"`
	Services     []*service.Completion     `json:"services"`
}

func get(db *database.Database, coll *database.Collection,
	query bson.M, projection *bson.M, sort *bson.D, new func() interface{},
	add func(interface{})) (err error) {

	opts := options.Find().
		SetProjection(projection)
	if sort != nil {
		opts.SetSort(sort)
	}

	cursor, err := coll.Find(db, query, opts)
	if err != nil {
		err = database.ParseError(err)
		return
	}
	defer cursor.Close(db)

	for cursor.Next(db) {
		item := new()
		err = cursor.Decode(item)
		if err != nil {
			err = database.ParseError(err)
			return
		}

		add(item)
	}

	err = cursor.Err()
	if err != nil {
		err = database.ParseError(err)
		return
	}

	return
}

func GetCompletion(db *database.Database) (cmpl *Completion, err error) {
	cmpl = &Completion{}

	var wg sync.WaitGroup
	errChan := make(chan error, 5)

	wg.Add(1)
	go func() {
		defer wg.Done()

		nodes := []*node.Completion{}
		err := get(
			db,
			db.Nodes(),
			bson.M{},
			&bson.M{
				"_id":         1,
				"name":        1,
				"type":        1,
				"user_domain": 1,
			},
			&bson.D{
				{"name", 1},
			},
			func() interface{} {
				return &node.Completion{}
			},
			func(item interface{}) {
				nodes = append(
					nodes,
					item.(*node.Completion),
				)
			},
		)
		if err != nil {
			errChan <- err
			return
		}
		cmpl.Nodes = nodes
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		authrs := []*authority.Completion{}
		err := get(
			db,
			db.Authorities(),
			bson.M{},
			&bson.M{
				"_id":           1,
				"name":          1,
				"type":          1,
				"proxy_hosting": 1,
			},
			&bson.D{
				{"name", 1},
			},
			func() interface{} {
				return &authority.Completion{}
			},
			func(item interface{}) {
				authrs = append(
					authrs,
					item.(*authority.Completion),
				)
			},
		)
		if err != nil {
			errChan <- err
			return
		}
		cmpl.Authorities = authrs
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		certificates := []*certificate.Completion{}
		err := get(
			db,
			db.Certificates(),
			bson.M{},
			&bson.M{
				"_id":  1,
				"name": 1,
				"type": 1,
			},
			&bson.D{
				{"name", 1},
			},
			func() interface{} {
				return &certificate.Completion{}
			},
			func(item interface{}) {
				certificates = append(
					certificates,
					item.(*certificate.Completion),
				)
			},
		)
		if err != nil {
			errChan <- err
			return
		}
		cmpl.Certificates = certificates
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		secrets := []*secret.Completion{}
		err := get(
			db,
			db.Secrets(),
			bson.M{},
			&bson.M{
				"_id":  1,
				"name": 1,
				"type": 1,
			},
			&bson.D{
				{"name", 1},
			},
			func() interface{} {
				return &secret.Completion{}
			},
			func(item interface{}) {
				secrets = append(
					secrets,
					item.(*secret.Completion),
				)
			},
		)
		if err != nil {
			errChan <- err
			return
		}
		cmpl.Secrets = secrets
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		services := []*service.Completion{}
		err := get(
			db,
			db.Services(),
			bson.M{},
			&bson.M{
				"_id":  1,
				"name": 1,
				"type": 1,
			},
			&bson.D{
				{"name", 1},
			},
			func() interface{} {
				return &service.Completion{}
			},
			func(item interface{}) {
				services = append(
					services,
					item.(*service.Completion),
				)
			},
		)
		if err != nil {
			errChan <- err
			return
		}
		cmpl.Services = services
	}()

	wg.Wait()
	close(errChan)

	for e := range errChan {
		if e != nil {
			err = e
			return
		}
	}

	return
}
