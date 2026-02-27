package db

import "7solution/internal/database/collection"

type CoreDB struct {
	User collection.UserCollection
}

var coreDB CoreDB

func InitCoreDB(e CoreDB) {
	coreDB = e
}

func GetCoreDB() CoreDB {
	return coreDB
}
