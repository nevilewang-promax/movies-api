//initialize db
package database

import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

func OpenDb(dbpath string) (*sql.DB, error){
	db, err:= sql.Open("sqlite3", dbpath+"?_foreign_keys=on") //avoid invalid foreign key
	if err!= nil{
		return nil,err
	}
	
	err = db.Ping() //build connection
	if err!= nil{
		db.Close()
		return db, err
	}

	return db, err
}
