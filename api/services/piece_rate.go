package services

import (
	"github.com/Improwised/golang-api/models"
	"github.com/doug-martin/goqu/v9"
)

const duplicateRate = RuleError("a rate for this stage, name, quality grade and unit already exists")

// PieceRateService handles the piece rate master
type PieceRateService struct {
	rates *models.PieceRateModel
}

// NewPieceRateService returns a piece rate service
func NewPieceRateService(db *goqu.Database) *PieceRateService {
	return &PieceRateService{rates: models.NewPieceRateModel(db)}
}

// List returns all rates
func (svc *PieceRateService) List() ([]models.PieceRate, error) {
	return svc.rates.List()
}

// Get returns one rate
func (svc *PieceRateService) Get(id string) (models.PieceRate, error) {
	return svc.rates.GetByID(id)
}

// Create adds a rate
func (svc *PieceRateService) Create(in models.PieceRateInput) (models.PieceRate, error) {
	id, err := svc.rates.Insert(in)
	if models.IsUniqueViolation(err) {
		return models.PieceRate{}, duplicateRate
	}
	if err != nil {
		return models.PieceRate{}, err
	}
	return svc.rates.GetByID(id)
}

// Update changes a rate
func (svc *PieceRateService) Update(id string, in models.PieceRateInput) (models.PieceRate, error) {
	err := svc.rates.Update(id, in)
	if models.IsUniqueViolation(err) {
		return models.PieceRate{}, duplicateRate
	}
	if err != nil {
		return models.PieceRate{}, err
	}
	return svc.rates.GetByID(id)
}

// Delete removes a rate
func (svc *PieceRateService) Delete(id string) error {
	return svc.rates.Delete(id)
}
