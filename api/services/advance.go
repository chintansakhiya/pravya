package services

import (
	"database/sql"

	"github.com/Improwised/golang-api/models"
	"github.com/doug-martin/goqu/v9"
)

const unknownLabor = InputError("labor_id does not match any labor")

// AdvanceService handles advances given to labors
type AdvanceService struct {
	db *goqu.Database
}

// NewAdvanceService returns an advance service
func NewAdvanceService(db *goqu.Database) *AdvanceService {
	return &AdvanceService{db: db}
}

// List returns advances, for one labor or for all
func (svc *AdvanceService) List(laborID string) ([]models.Advance, error) {
	return models.NewAdvanceModel(svc.db).List(laborID)
}

// Create records an advance. An empty date means today.
func (svc *AdvanceService) Create(in models.AdvanceInput) (models.Advance, error) {
	if in.GivenOn == "" {
		in.GivenOn = today()
	}
	if err := checkDate("given_on", in.GivenOn); err != nil {
		return models.Advance{}, err
	}
	if _, err := models.NewLaborModel(svc.db).GetByID(in.LaborID); err != nil {
		if err == sql.ErrNoRows {
			err = unknownLabor
		}
		return models.Advance{}, err
	}

	advances := models.NewAdvanceModel(svc.db)
	id, err := advances.Insert(in)
	if err != nil {
		return models.Advance{}, err
	}
	return advances.GetByID(id)
}

// Delete removes an advance that has not been cut from a payout yet
func (svc *AdvanceService) Delete(id string) error {
	return svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		advances := models.NewAdvanceModel(tx)
		advance, err := advances.GetByID(id)
		if err != nil {
			return err
		}
		labor, err := models.NewLaborModel(tx).GetByID(advance.LaborID)
		if err != nil {
			return err
		}
		if labor.AdvancePaise < advance.AmountPaise {
			return RuleError("this advance is already cut from a payout. Undo that payout first to delete it")
		}
		return advances.Delete(id)
	})
}
