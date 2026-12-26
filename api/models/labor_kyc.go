package models

import (
	"database/sql"

	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// LaborKYCTable represent table name
const LaborKYCTable = "labor_kycs"

// LaborKYC model
type LaborKYC struct {
	ID              string  `json:"id" db:"id"`
	LaborID         string  `json:"labor_id" db:"labor_id"`
	AadhaarName     string  `json:"aadhaar_name" db:"aadhaar_name"`
	AadhaarNumber   string  `json:"aadhaar_number" db:"aadhaar_number"`
	AadhaarFilePath *string `json:"-" db:"aadhaar_file_path"`
	HasFile         bool    `json:"has_file" db:"has_file"`
	CreatedAt       string  `json:"created_at" db:"created_at"`
	UpdatedAt       string  `json:"updated_at" db:"updated_at"`
}

// LaborKYCStatus is one row of the KYC list. It never holds the full number.
type LaborKYCStatus struct {
	LaborID      string  `json:"labor_id" db:"labor_id"`
	LaborName    string  `json:"labor_name" db:"labor_name"`
	AadhaarName  *string `json:"aadhaar_name" db:"aadhaar_name"`
	AadhaarLast4 *string `json:"aadhaar_last4" db:"aadhaar_last4"`
	HasFile      bool    `json:"has_file" db:"has_file"`
}

// LaborKYCModel implements KYC related database operations
type LaborKYCModel struct {
	db DB
}

// NewLaborKYCModel Init model
func NewLaborKYCModel(db DB) *LaborKYCModel {
	return &LaborKYCModel{db: db}
}

var hasFile = goqu.L("(aadhaar_file_path IS NOT NULL)").As("has_file")

// List returns every labor with its KYC state, including labors without KYC
func (model *LaborKYCModel) List() ([]LaborKYCStatus, error) {
	rows := []LaborKYCStatus{}
	err := model.db.From(LaborTable).
		LeftJoin(goqu.T(LaborKYCTable), goqu.On(goqu.I("labor_kycs.labor_id").Eq(goqu.I("labors.id")))).
		Select(
			goqu.I("labors.id").As("labor_id"),
			goqu.I("labors.name").As("labor_name"),
			goqu.I("labor_kycs.aadhaar_name"),
			goqu.L("SUBSTR(aadhaar_number, 9, 4)").As("aadhaar_last4"),
			hasFile,
		).
		Order(goqu.I("labors.name").Asc(), goqu.I("labors.id").Asc()).
		ScanStructs(&rows)
	return rows, err
}

// GetByLaborID returns the KYC of one labor
func (model *LaborKYCModel) GetByLaborID(laborID string) (LaborKYC, error) {
	kyc := LaborKYC{}
	found, err := model.db.From(LaborKYCTable).
		Select(goqu.T(LaborKYCTable).All(), hasFile).
		Where(goqu.Ex{"labor_id": laborID}).
		ScanStruct(&kyc)
	if err == nil && !found {
		err = sql.ErrNoRows
	}
	return kyc, err
}

// Insert adds the KYC of a labor
func (model *LaborKYCModel) Insert(laborID, name, number, file string) error {
	_, err := model.db.Insert(LaborKYCTable).Rows(goqu.Record{
		"id":                xid.New().String(),
		"labor_id":          laborID,
		"aadhaar_name":      name,
		"aadhaar_number":    number,
		"aadhaar_file_path": nullable(file),
	}).Executor().Exec()
	return err
}

// Update changes the KYC of a labor
func (model *LaborKYCModel) Update(laborID, name, number, file string) error {
	return mustAffect(model.db.Update(LaborKYCTable).Set(goqu.Record{
		"aadhaar_name":      name,
		"aadhaar_number":    number,
		"aadhaar_file_path": nullable(file),
		"updated_at":        now,
	}).Where(goqu.Ex{"labor_id": laborID}).Executor().Exec())
}

// Delete removes the KYC of a labor, if there is one
func (model *LaborKYCModel) Delete(laborID string) error {
	_, err := model.db.Delete(LaborKYCTable).Where(goqu.Ex{"labor_id": laborID}).Executor().Exec()
	return err
}
