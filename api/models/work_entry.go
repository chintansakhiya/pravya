package models

import (
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// WorkEntryTable represent table name
const WorkEntryTable = "work_entries"

// Values of pay_type, work_status and payment_status
const (
	PayTypeDaily = "daily"
	PayTypePiece = "piece"

	WorkStatusPending    = "pending"
	WorkStatusInProgress = "in_progress"
	WorkStatusDone       = "done"

	PaymentStatusPaid   = "paid"
	PaymentStatusUnpaid = "unpaid"
)

// WorkEntry model. Days is set for daily pay (0.5 or 1), and the piece fields
// and Quantity are set for piece pay.
type WorkEntry struct {
	ID            string   `json:"id" db:"id"`
	LaborID       string   `json:"labor_id" db:"labor_id"`
	LaborName     string   `json:"labor_name" db:"labor_name"`
	WorkDate      Date     `json:"work_date" db:"work_date"`
	TimeIn        *string  `json:"time_in" db:"time_in"`
	TimeOut       *string  `json:"time_out" db:"time_out"`
	Stage         string   `json:"stage" db:"stage"`
	WorkStatus    string   `json:"work_status" db:"work_status"`
	PaymentStatus string   `json:"payment_status" db:"payment_status"`
	PayType       string   `json:"pay_type" db:"pay_type"`
	Days          *float64 `json:"days" db:"days"`
	PieceRateID   *string  `json:"piece_rate_id" db:"piece_rate_id"`
	PieceName     *string  `json:"piece_name" db:"piece_name"`
	QualityGrade  *string  `json:"quality_grade" db:"quality_grade"`
	RateUnit      *string  `json:"rate_unit" db:"rate_unit"`
	Quantity      *float64 `json:"quantity" db:"quantity"`
	RatePaise     int64    `json:"rate_paise" db:"rate_paise"`
	AmountPaise   int64    `json:"amount_paise" db:"amount_paise"`
	WagePayoutID  *string  `json:"wage_payout_id" db:"wage_payout_id"`
	CreatedAt     string   `json:"created_at" db:"created_at"`
	UpdatedAt     string   `json:"updated_at" db:"updated_at"`
}

func (e WorkEntry) record() goqu.Record {
	return goqu.Record{
		"labor_id":      e.LaborID,
		"work_date":     e.WorkDate,
		"time_in":       e.TimeIn,
		"time_out":      e.TimeOut,
		"stage":         e.Stage,
		"work_status":   e.WorkStatus,
		"pay_type":      e.PayType,
		"days":          e.Days,
		"piece_rate_id": e.PieceRateID,
		"piece_name":    e.PieceName,
		"quality_grade": e.QualityGrade,
		"rate_unit":     e.RateUnit,
		"quantity":      e.Quantity,
		"rate_paise":    e.RatePaise,
		"amount_paise":  e.AmountPaise,
	}
}

// WorkEntryFilter narrows a list. Empty fields are ignored.
type WorkEntryFilter struct {
	LaborID       string
	From          Date
	To            Date
	Stage         string
	WorkStatus    string
	PaymentStatus string
	WagePayoutID  string
}

// WorkEntryModel implements work entry related database operations
type WorkEntryModel struct {
	db DB
}

// NewWorkEntryModel Init model
func NewWorkEntryModel(db DB) *WorkEntryModel {
	return &WorkEntryModel{db: db}
}

func (model *WorkEntryModel) query() *goqu.SelectDataset {
	return model.db.From(WorkEntryTable).
		Join(goqu.T(LaborTable), goqu.On(goqu.I("labors.id").Eq(goqu.I("work_entries.labor_id")))).
		Select(
			goqu.T(WorkEntryTable).All(),
			goqu.I("labors.name").As("labor_name"),
			goqu.L("CASE WHEN wage_payout_id IS NULL THEN 'unpaid' ELSE 'paid' END").As("payment_status"),
		)
}

// List returns matching entries, newest first
func (model *WorkEntryModel) List(filter WorkEntryFilter) ([]WorkEntry, error) {
	entries := []WorkEntry{}
	query := model.query().Order(goqu.I("work_entries.work_date").Desc(), goqu.I("work_entries.id").Desc())

	for column, value := range map[string]string{
		"labor_id":       filter.LaborID,
		"stage":          filter.Stage,
		"work_status":    filter.WorkStatus,
		"wage_payout_id": filter.WagePayoutID,
	} {
		if value != "" {
			query = query.Where(goqu.I("work_entries." + column).Eq(value))
		}
	}
	if filter.From != "" {
		query = query.Where(goqu.I("work_entries.work_date").Gte(filter.From))
	}
	if filter.To != "" {
		query = query.Where(goqu.I("work_entries.work_date").Lte(filter.To))
	}
	switch filter.PaymentStatus {
	case PaymentStatusPaid:
		query = query.Where(goqu.I("work_entries.wage_payout_id").IsNotNull())
	case PaymentStatusUnpaid:
		query = query.Where(goqu.I("work_entries.wage_payout_id").IsNull())
	}

	err := query.ScanStructs(&entries)
	return entries, err
}

// GetByID returns one entry
func (model *WorkEntryModel) GetByID(id string) (WorkEntry, error) {
	entry := WorkEntry{}
	found, err := model.query().Where(goqu.I("work_entries.id").Eq(id)).ScanStruct(&entry)
	if err == nil && !found {
		err = sql.ErrNoRows
	}
	return entry, err
}

// DaysLogged adds up daily work of a labor on one date, leaving out one entry
func (model *WorkEntryModel) DaysLogged(laborID string, date Date, exceptID string) (float64, error) {
	var days float64
	_, err := model.db.From(WorkEntryTable).
		Select(goqu.L("COALESCE(SUM(days), 0)")).
		Where(goqu.Ex{"labor_id": laborID, "work_date": date, "pay_type": PayTypeDaily}, goqu.C("id").Neq(exceptID)).
		ScanVal(&days)
	return days, err
}

// Insert adds an entry and returns the new id
func (model *WorkEntryModel) Insert(entry WorkEntry) (string, error) {
	rec := entry.record()
	id := xid.New().String()
	rec["id"] = id
	_, err := model.db.Insert(WorkEntryTable).Rows(rec).Executor().Exec()
	return id, err
}

// Update changes an entry
func (model *WorkEntryModel) Update(id string, entry WorkEntry) error {
	rec := entry.record()
	rec["updated_at"] = now
	return mustAffect(model.db.Update(WorkEntryTable).Set(rec).Where(goqu.Ex{"id": id}).Executor().Exec())
}

// UpdateStatus changes only the work status
func (model *WorkEntryModel) UpdateStatus(id, status string) error {
	return mustAffect(model.db.Update(WorkEntryTable).
		Set(goqu.Record{"work_status": status, "updated_at": now}).
		Where(goqu.Ex{"id": id}).Executor().Exec())
}

// Delete removes an entry
func (model *WorkEntryModel) Delete(id string) error {
	return mustAffect(model.db.Delete(WorkEntryTable).Where(goqu.Ex{"id": id}).Executor().Exec())
}

// MarkPaid links finished, unpaid work up to a date to a payout
func (model *WorkEntryModel) MarkPaid(laborID string, upto Date, payoutID string) error {
	_, err := model.db.Update(WorkEntryTable).
		Set(goqu.Record{"wage_payout_id": payoutID, "updated_at": now}).
		Where(
			goqu.Ex{"labor_id": laborID, "work_status": WorkStatusDone, "wage_payout_id": nil},
			goqu.C("work_date").Lte(upto),
		).Executor().Exec()
	return err
}

// MarkUnpaid releases all work of a payout
func (model *WorkEntryModel) MarkUnpaid(payoutID string) error {
	_, err := model.db.Update(WorkEntryTable).
		Set(goqu.Record{"wage_payout_id": nil, "updated_at": now}).
		Where(goqu.Ex{"wage_payout_id": payoutID}).Executor().Exec()
	return err
}
