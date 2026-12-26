package models

import (
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// AdvanceTable represent table name
const AdvanceTable = "advances"

// Advance model
type Advance struct {
	ID          string  `json:"id" db:"id"`
	LaborID     string  `json:"labor_id" db:"labor_id"`
	LaborName   string  `json:"labor_name" db:"labor_name"`
	GivenOn     Date    `json:"given_on" db:"given_on"`
	AmountPaise int64   `json:"amount_paise" db:"amount_paise"`
	Note        *string `json:"note" db:"note"`
	CreatedAt   string  `json:"created_at" db:"created_at"`
	UpdatedAt   string  `json:"updated_at" db:"updated_at"`
}

// AdvanceInput holds the fields a manager can set
type AdvanceInput struct {
	LaborID     string
	GivenOn     Date
	AmountPaise int64
	Note        string
}

// AdvanceModel implements advance related database operations
type AdvanceModel struct {
	db DB
}

// NewAdvanceModel Init model
func NewAdvanceModel(db DB) *AdvanceModel {
	return &AdvanceModel{db: db}
}

func (model *AdvanceModel) query() *goqu.SelectDataset {
	return model.db.From(AdvanceTable).
		Join(goqu.T(LaborTable), goqu.On(goqu.I("labors.id").Eq(goqu.I("advances.labor_id")))).
		Select(goqu.T(AdvanceTable).All(), goqu.I("labors.name").As("labor_name"))
}

// List returns advances, newest first. An empty laborID means all labors.
func (model *AdvanceModel) List(laborID string) ([]Advance, error) {
	advances := []Advance{}
	query := model.query().Order(goqu.I("advances.given_on").Desc(), goqu.I("advances.id").Desc())
	if laborID != "" {
		query = query.Where(goqu.I("advances.labor_id").Eq(laborID))
	}
	err := query.ScanStructs(&advances)
	return advances, err
}

// GetByID returns one advance
func (model *AdvanceModel) GetByID(id string) (Advance, error) {
	advance := Advance{}
	found, err := model.query().Where(goqu.I("advances.id").Eq(id)).ScanStruct(&advance)
	if err == nil && !found {
		err = sql.ErrNoRows
	}
	return advance, err
}

// Insert adds an advance and returns the new id
func (model *AdvanceModel) Insert(in AdvanceInput) (string, error) {
	id := xid.New().String()
	_, err := model.db.Insert(AdvanceTable).Rows(goqu.Record{
		"id":           id,
		"labor_id":     in.LaborID,
		"given_on":     in.GivenOn,
		"amount_paise": in.AmountPaise,
		"note":         nullable(in.Note),
	}).Executor().Exec()
	return id, err
}

// Delete removes an advance
func (model *AdvanceModel) Delete(id string) error {
	return mustAffect(model.db.Delete(AdvanceTable).Where(goqu.Ex{"id": id}).Executor().Exec())
}
