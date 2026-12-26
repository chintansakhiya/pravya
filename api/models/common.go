package models

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/mattn/go-sqlite3"
)

// DB is what the models need from a database. Both *goqu.Database and
// *goqu.TxDatabase satisfy it, so the same model works inside a transaction.
type DB interface {
	From(cols ...interface{}) *goqu.SelectDataset
	Insert(table interface{}) *goqu.InsertDataset
	Update(table interface{}) *goqu.UpdateDataset
	Delete(table interface{}) *goqu.DeleteDataset
}

// DateLayout is how dates are stored and sent
const DateLayout = "2006-01-02"

// Date is a calendar date without a time. The SQLite driver returns DATE
// columns as time.Time, which would otherwise reach the client as a timestamp.
type Date string

// Scan implements sql.Scanner
func (d *Date) Scan(src interface{}) error {
	switch v := src.(type) {
	case time.Time:
		*d = Date(v.Format(DateLayout))
	case string:
		*d = Date(v)
	case []byte:
		*d = Date(v)
	default:
		return fmt.Errorf("cannot read %T as a date", src)
	}
	if len(*d) > len(DateLayout) {
		*d = (*d)[:len(DateLayout)]
	}
	return nil
}

// Value implements driver.Valuer
func (d Date) Value() (driver.Value, error) {
	return string(d), nil
}

// IsUniqueViolation tells whether a write broke a UNIQUE constraint
func IsUniqueViolation(err error) bool {
	var sqliteErr sqlite3.Error
	return errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
}

// nullable stores an empty string as NULL
func nullable(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// mustAffect turns "no row matched" into sql.ErrNoRows
func mustAffect(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

var now = goqu.L("CURRENT_TIMESTAMP")
