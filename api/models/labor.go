package models

import (
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// LaborTable represent table name
const LaborTable = "labors"

// Labor model. All money fields, here and in the other models, are in paise.
type Labor struct {
	ID             string  `json:"id" db:"id"`
	Name           string  `json:"name" db:"name"`
	Phone          *string `json:"phone" db:"phone"`
	DailyRatePaise int64   `json:"daily_rate_paise" db:"daily_rate_paise"`
	CreatedAt      string  `json:"created_at" db:"created_at"`
	UpdatedAt      string  `json:"updated_at" db:"updated_at"`

	// UnpaidPaise is finished work that has not been paid yet
	UnpaidPaise int64 `json:"unpaid_paise" db:"unpaid_paise"`
	// AdvancePaise is advances given minus advances already cut from payouts
	AdvancePaise int64 `json:"advance_paise" db:"advance_paise"`
	// TotalPaise is unpaid minus advance; negative means the labor owes money
	TotalPaise int64 `json:"total_paise" db:"total_paise"`
}

// LaborInput holds the fields a manager can set
type LaborInput struct {
	Name           string
	Phone          string
	DailyRatePaise int64
}

func (in LaborInput) record() goqu.Record {
	return goqu.Record{
		"name":             in.Name,
		"phone":            nullable(in.Phone),
		"daily_rate_paise": in.DailyRatePaise,
	}
}

// LaborModel implements labor related database operations
type LaborModel struct {
	db DB
}

// NewLaborModel Init model
func NewLaborModel(db DB) *LaborModel {
	return &LaborModel{db: db}
}

// The only place where unpaid salary and advance balance are defined.
const (
	unpaidSQL = `(SELECT COALESCE(SUM(amount_paise), 0) FROM work_entries
		WHERE labor_id = labors.id AND work_status = 'done' AND wage_payout_id IS NULL)`
	advanceSQL = `((SELECT COALESCE(SUM(amount_paise), 0) FROM advances WHERE labor_id = labors.id)
		- (SELECT COALESCE(SUM(advance_deducted_paise), 0) FROM wage_payouts WHERE labor_id = labors.id))`
)

func (model *LaborModel) query() *goqu.SelectDataset {
	return model.db.From(LaborTable).Select(
		goqu.T(LaborTable).All(),
		goqu.L(unpaidSQL).As("unpaid_paise"),
		goqu.L(advanceSQL).As("advance_paise"),
		goqu.L(unpaidSQL+" - "+advanceSQL).As("total_paise"),
	)
}

// List returns every labor with balances
func (model *LaborModel) List() ([]Labor, error) {
	labors := []Labor{}
	err := model.query().Order(goqu.I("labors.name").Asc(), goqu.I("labors.id").Asc()).ScanStructs(&labors)
	return labors, err
}

// GetByID returns one labor with balances
func (model *LaborModel) GetByID(id string) (Labor, error) {
	labor := Labor{}
	found, err := model.query().Where(goqu.I("labors.id").Eq(id)).ScanStruct(&labor)
	if err == nil && !found {
		err = sql.ErrNoRows
	}
	return labor, err
}

// Insert adds a labor and returns the new id
func (model *LaborModel) Insert(in LaborInput) (string, error) {
	rec := in.record()
	id := xid.New().String()
	rec["id"] = id
	_, err := model.db.Insert(LaborTable).Rows(rec).Executor().Exec()
	return id, err
}

// Update changes a labor
func (model *LaborModel) Update(id string, in LaborInput) error {
	rec := in.record()
	rec["updated_at"] = now
	return mustAffect(model.db.Update(LaborTable).Set(rec).Where(goqu.Ex{"id": id}).Executor().Exec())
}

// Delete removes a labor
func (model *LaborModel) Delete(id string) error {
	return mustAffect(model.db.Delete(LaborTable).Where(goqu.Ex{"id": id}).Executor().Exec())
}

// HasHistory tells whether any work, advance or payout refers to the labor
func (model *LaborModel) HasHistory(id string) (bool, error) {
	for _, table := range []string{WorkEntryTable, AdvanceTable, WagePayoutTable} {
		n, err := model.db.From(table).Where(goqu.Ex{"labor_id": id}).Count()
		if err != nil || n > 0 {
			return n > 0, err
		}
	}
	return false, nil
}
