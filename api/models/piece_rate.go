package models

import (
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// PieceRateTable represent table name
const PieceRateTable = "piece_rates"

// PieceRate model
type PieceRate struct {
	ID               string `json:"id" db:"id"`
	Stage            string `json:"stage" db:"stage"`
	Name             string `json:"name" db:"name"`
	QualityGrade     string `json:"quality_grade" db:"quality_grade"`
	RateUnit         string `json:"rate_unit" db:"rate_unit"`
	RatePayablePaise int64  `json:"rate_payable_paise" db:"rate_payable_paise"`
	CreatedAt        string `json:"created_at" db:"created_at"`
	UpdatedAt        string `json:"updated_at" db:"updated_at"`
}

// PieceRateInput holds the fields a manager can set
type PieceRateInput struct {
	Stage            string
	Name             string
	QualityGrade     string
	RateUnit         string
	RatePayablePaise int64
}

func (in PieceRateInput) record() goqu.Record {
	return goqu.Record{
		"stage":              in.Stage,
		"name":               in.Name,
		"quality_grade":      in.QualityGrade,
		"rate_unit":          in.RateUnit,
		"rate_payable_paise": in.RatePayablePaise,
	}
}

// PieceRateModel implements piece rate related database operations
type PieceRateModel struct {
	db DB
}

// NewPieceRateModel Init model
func NewPieceRateModel(db DB) *PieceRateModel {
	return &PieceRateModel{db: db}
}

// List returns all piece rates
func (model *PieceRateModel) List() ([]PieceRate, error) {
	rates := []PieceRate{}
	err := model.db.From(PieceRateTable).
		Order(goqu.C("stage").Asc(), goqu.C("name").Asc(), goqu.C("quality_grade").Asc(), goqu.C("rate_unit").Asc()).
		ScanStructs(&rates)
	return rates, err
}

// GetByID returns one piece rate
func (model *PieceRateModel) GetByID(id string) (PieceRate, error) {
	rate := PieceRate{}
	found, err := model.db.From(PieceRateTable).Where(goqu.Ex{"id": id}).ScanStruct(&rate)
	if err == nil && !found {
		err = sql.ErrNoRows
	}
	return rate, err
}

// Insert adds a piece rate and returns the new id
func (model *PieceRateModel) Insert(in PieceRateInput) (string, error) {
	rec := in.record()
	id := xid.New().String()
	rec["id"] = id
	_, err := model.db.Insert(PieceRateTable).Rows(rec).Executor().Exec()
	return id, err
}

// Update changes a piece rate. Work already logged keeps its old rate.
func (model *PieceRateModel) Update(id string, in PieceRateInput) error {
	rec := in.record()
	rec["updated_at"] = now
	return mustAffect(model.db.Update(PieceRateTable).Set(rec).Where(goqu.Ex{"id": id}).Executor().Exec())
}

// Delete removes a piece rate. Work already logged keeps its copied details.
func (model *PieceRateModel) Delete(id string) error {
	return mustAffect(model.db.Delete(PieceRateTable).Where(goqu.Ex{"id": id}).Executor().Exec())
}
