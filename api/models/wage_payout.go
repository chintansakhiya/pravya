package models

import (
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// WagePayoutTable represent table name
const WagePayoutTable = "wage_payouts"

// WagePayout model
type WagePayout struct {
	ID                   string  `json:"id" db:"id"`
	LaborID              string  `json:"labor_id" db:"labor_id"`
	LaborName            string  `json:"labor_name" db:"labor_name"`
	PeriodFrom           Date    `json:"period_from" db:"period_from"`
	PeriodTo             Date    `json:"period_to" db:"period_to"`
	TotalDays            float64 `json:"total_days" db:"total_days"`
	DailyPayPaise        int64   `json:"daily_pay_paise" db:"daily_pay_paise"`
	PiecePayPaise        int64   `json:"piece_pay_paise" db:"piece_pay_paise"`
	GrossPaise           int64   `json:"gross_paise" db:"gross_paise"`
	AdvanceDeductedPaise int64   `json:"advance_deducted_paise" db:"advance_deducted_paise"`
	NetPaise             int64   `json:"net_paise" db:"net_paise"`
	PaidOn               Date    `json:"paid_on" db:"paid_on"`
	CreatedAt            string  `json:"created_at" db:"created_at"`
	UpdatedAt            string  `json:"updated_at" db:"updated_at"`
}

// WagePayoutModel implements wage payout related database operations
type WagePayoutModel struct {
	db DB
}

// NewWagePayoutModel Init model
func NewWagePayoutModel(db DB) *WagePayoutModel {
	return &WagePayoutModel{db: db}
}

func (model *WagePayoutModel) query() *goqu.SelectDataset {
	return model.db.From(WagePayoutTable).
		Join(goqu.T(LaborTable), goqu.On(goqu.I("labors.id").Eq(goqu.I("wage_payouts.labor_id")))).
		Select(goqu.T(WagePayoutTable).All(), goqu.I("labors.name").As("labor_name"))
}

// List returns payouts, newest first. An empty laborID means all labors.
func (model *WagePayoutModel) List(laborID string) ([]WagePayout, error) {
	payouts := []WagePayout{}
	query := model.query().Order(goqu.I("wage_payouts.paid_on").Desc(), goqu.I("wage_payouts.id").Desc())
	if laborID != "" {
		query = query.Where(goqu.I("wage_payouts.labor_id").Eq(laborID))
	}
	err := query.ScanStructs(&payouts)
	return payouts, err
}

// GetByID returns one payout
func (model *WagePayoutModel) GetByID(id string) (WagePayout, error) {
	payout := WagePayout{}
	found, err := model.query().Where(goqu.I("wage_payouts.id").Eq(id)).ScanStruct(&payout)
	if err == nil && !found {
		err = sql.ErrNoRows
	}
	return payout, err
}

// Insert adds a payout and returns the new id
func (model *WagePayoutModel) Insert(p WagePayout) (string, error) {
	id := xid.New().String()
	_, err := model.db.Insert(WagePayoutTable).Rows(goqu.Record{
		"id":                     id,
		"labor_id":               p.LaborID,
		"period_from":            p.PeriodFrom,
		"period_to":              p.PeriodTo,
		"total_days":             p.TotalDays,
		"daily_pay_paise":        p.DailyPayPaise,
		"piece_pay_paise":        p.PiecePayPaise,
		"gross_paise":            p.GrossPaise,
		"advance_deducted_paise": p.AdvanceDeductedPaise,
		"net_paise":              p.NetPaise,
		"paid_on":                p.PaidOn,
	}).Executor().Exec()
	return id, err
}

// Delete removes a payout
func (model *WagePayoutModel) Delete(id string) error {
	return mustAffect(model.db.Delete(WagePayoutTable).Where(goqu.Ex{"id": id}).Executor().Exec())
}
