package db

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
)

var (
	clientOnce sync.Once
	clientInst *mongo.Client
	dbName     string
	initErr    error
)

func GetDatabase(mongoURI string) (*mongo.Database, error) {
	if mongoURI == "" {
		return nil, errors.New("MONGODB_URI is not configured")
	}

	clientOnce.Do(func() {
		cs, err := connstring.ParseAndValidate(mongoURI)
		if err != nil {
			initErr = err
			return
		}
		if cs.Database != "" {
			dbName = cs.Database
		} else {
			dbName = "test"
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		opts := options.Client().
			ApplyURI(mongoURI).
			SetMaxPoolSize(10).
			SetMinPoolSize(1)

		client, err := mongo.Connect(ctx, opts)
		if err != nil {
			initErr = err
			return
		}

		clientInst = client
	})

	if initErr != nil {
		return nil, initErr
	}
	if clientInst == nil {
		return nil, errors.New("MongoDB client not initialized")
	}

	return clientInst.Database(dbName), nil
}
