package d1driver

import "database/sql/driver"

// Statement is one member of an atomic D1 batch. Arguments use database/sql values.
type Statement struct {
	SQL  string
	Args []driver.Value
}

// Result contains the write metadata returned by D1.
type Result struct{ Changes, LastInsertID int64 }
