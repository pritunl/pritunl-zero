package database

import (
	stderrors "errors"
	"fmt"
	"strings"

	"github.com/dropbox/godropbox/errors"
	"github.com/pritunl/mongo-go-driver/v2/bson"
	"github.com/pritunl/mongo-go-driver/v2/mongo"
	"github.com/pritunl/mongo-go-driver/v2/mongo/options"
)

func FindProject(fields ...string) *options.FindOptionsBuilder {
	prcj := bson.D{}

	for _, field := range fields {
		prcj = append(prcj, bson.E{Key: field, Value: 1})
	}

	opts := options.Find()
	opts.SetProjection(prcj)

	return opts
}

func FindOneProject(fields ...string) *options.FindOneOptionsBuilder {
	prcj := bson.D{}

	for _, field := range fields {
		prcj = append(prcj, bson.E{Key: field, Value: 1})
	}

	opts := options.FindOne()
	opts.SetProjection(prcj)

	return opts
}

func GetErrorCodes(err error) (errCodes []int) {
	switch err := err.(type) {
	case mongo.CommandError:
		errCodes = []int{int(err.Code)}
		if strings.Contains(err.Name, "Conflict") {
			errCodes = append(errCodes, 85)
		}
		break
	case mongo.WriteError:
		errCodes = []int{err.Code}
		break
	case mongo.BulkWriteError:
		errCodes = []int{err.Code}
		break
	case mongo.WriteConcernError:
		errCodes = []int{err.Code}
		break
	case mongo.WriteException:
		errCodes = []int{}
		if err.WriteConcernError != nil {
			errCodes = append(errCodes, err.WriteConcernError.Code)
		}
		if err.WriteErrors != nil {
			for _, e := range err.WriteErrors {
				errCodes = append(errCodes, e.Code)
			}
		}
		break
	case mongo.BulkWriteException:
		errCodes = []int{}
		if err.WriteConcernError != nil {
			errCodes = append(errCodes, err.WriteConcernError.Code)
		}
		if err.WriteErrors != nil {
			for _, e := range err.WriteErrors {
				errCodes = append(errCodes, e.Code)
			}
		}
		break
	case mongo.WriteErrors:
		errCodes = []int{}
		for _, e := range err {
			eCodes := GetErrorCodes(e)
			errCodes = append(errCodes, eCodes...)
		}
		break
	case *mongo.WriteError:
		errCodes = []int{err.Code}
		break
	case *mongo.BulkWriteError:
		errCodes = []int{err.Code}
		break
	case *mongo.WriteConcernError:
		errCodes = []int{err.Code}
		break
	case *mongo.WriteException:
		errCodes = []int{}
		if err.WriteConcernError != nil {
			errCodes = append(errCodes, err.WriteConcernError.Code)
		}
		if err.WriteErrors != nil {
			for _, e := range err.WriteErrors {
				errCodes = append(errCodes, e.Code)
			}
		}
		break
	default:
		var cmdErr mongo.CommandError
		if stderrors.As(err, &cmdErr) {
			errCodes = GetErrorCodes(cmdErr)
		}
	}

	return
}

func ParseError(err error) (newErr error) {
	if err == mongo.ErrNoDocuments {
		newErr = &NotFoundError{
			errors.New("database: Not found"),
		}
		return
	}

	errCodes := GetErrorCodes(err)
	for _, errCode := range errCodes {
		switch errCode {
		case 66:
			newErr = &ImmutableKeyError{
				errors.New("database: Immutable key"),
			}
			return
		case 85:
			newErr = &IndexConflict{
				errors.New("database: Index conflict"),
			}
			return
		case 11000, 11001, 12582, 16460:
			newErr = &DuplicateKeyError{
				errors.New("database: Duplicate key"),
			}
			return
		case 59, 115, 303, 40415:
			newErr = &UnsupportedError{
				errors.New("database: Unsupported"),
			}
			return
		case 40573:
			newErr = &UnsupportedError{
				errors.Wrap(err, "database: Change streams unsupported"),
			}
			return
		case 260, 280, 286:
			newErr = &ResumeError{
				errors.Wrap(err, "database: Change stream resume failed"),
			}
			return
		}
	}

	if strings.Contains(err.Error(), "only supported on replica sets") {
		newErr = &UnsupportedError{
			errors.Wrap(err, "database: Change streams unsupported"),
		}
		return
	}

	newErr = &UnknownError{
		errors.Wrap(err, fmt.Sprintf(
			"database: Unknown error %v", errCodes)),
	}
	return
}

func IgnoreNotFoundError(err error) (newErr error) {
	if err != nil {
		switch err.(type) {
		case *NotFoundError:
			newErr = nil
			break
		default:
			newErr = err
		}
	}

	return
}
