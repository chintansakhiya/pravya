package services

import (
	"database/sql"
	"sort"

	"github.com/Improwised/golang-api/models"
	"github.com/doug-martin/goqu/v9"
)

// PayoutPreview is what a labor would be paid for finished, unpaid work
type PayoutPreview struct {
	LaborID        string      `json:"labor_id"`
	LaborName      string      `json:"labor_name"`
	PeriodFrom     models.Date `json:"period_from"`
	PeriodTo       models.Date `json:"period_to"`
	TotalDays      float64     `json:"total_days"`
	DailyRatePaise int64       `json:"daily_rate_paise"`
	DailyPayPaise  int64       `json:"daily_pay_paise"`
	PiecePayPaise  int64       `json:"piece_pay_paise"`
	GrossPaise     int64       `json:"gross_paise"`
	AdvancePaise   int64       `json:"advance_paise"`
	// MaxAdvanceDeductionPaise is the most that can be cut from this payout
	MaxAdvanceDeductionPaise int64 `json:"max_advance_deduction_paise"`
	EntryCount               int   `json:"entry_count"`
}

func (p *PayoutPreview) add(e models.WorkEntry) {
	if p.EntryCount == 0 || e.WorkDate < p.PeriodFrom {
		p.PeriodFrom = e.WorkDate
	}
	if e.WorkDate > p.PeriodTo {
		p.PeriodTo = e.WorkDate
	}
	p.EntryCount++
	if e.PayType == models.PayTypeDaily {
		p.TotalDays += *e.Days // halves add up exactly
		p.DailyPayPaise += e.AmountPaise
	} else {
		p.PiecePayPaise += e.AmountPaise
	}
	p.GrossPaise += e.AmountPaise
}

func (p *PayoutPreview) setLabor(labor models.Labor) {
	p.LaborID, p.LaborName = labor.ID, labor.Name
	p.DailyRatePaise = labor.DailyRatePaise
	p.AdvancePaise = labor.AdvancePaise
	p.MaxAdvanceDeductionPaise = min(labor.AdvancePaise, p.GrossPaise)
}

// WagePayoutDetail is a payout with the work it paid for
type WagePayoutDetail struct {
	models.WagePayout
	Entries []models.WorkEntry `json:"entries"`
}

// WagePayoutService handles wage payouts
type WagePayoutService struct {
	db *goqu.Database
}

// NewWagePayoutService returns a wage payout service
func NewWagePayoutService(db *goqu.Database) *WagePayoutService {
	return &WagePayoutService{db: db}
}

func payable(laborID string, upto models.Date) models.WorkEntryFilter {
	return models.WorkEntryFilter{
		LaborID:       laborID,
		To:            upto,
		WorkStatus:    models.WorkStatusDone,
		PaymentStatus: models.PaymentStatusUnpaid,
	}
}

// Preview returns one row for each labor with finished, unpaid work up to a
// date. An empty date means today.
func (svc *WagePayoutService) Preview(upto models.Date) ([]PayoutPreview, error) {
	upto, err := payoutDate(upto)
	if err != nil {
		return nil, err
	}

	previews := []PayoutPreview{}
	err = svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		entries, err := models.NewWorkEntryModel(tx).List(payable("", upto))
		if err != nil {
			return err
		}
		byLabor := map[string]*PayoutPreview{}
		for _, entry := range entries {
			if byLabor[entry.LaborID] == nil {
				byLabor[entry.LaborID] = &PayoutPreview{}
			}
			byLabor[entry.LaborID].add(entry)
		}

		labors, err := models.NewLaborModel(tx).List()
		if err != nil {
			return err
		}
		for _, labor := range labors {
			if p := byLabor[labor.ID]; p != nil {
				p.setLabor(labor)
				previews = append(previews, *p)
			}
		}
		return nil
	})
	return previews, err
}

// List returns payouts, for one labor or for all
func (svc *WagePayoutService) List(laborID string) ([]models.WagePayout, error) {
	return models.NewWagePayoutModel(svc.db).List(laborID)
}

// Get returns a payout with its work, oldest first
func (svc *WagePayoutService) Get(id string) (WagePayoutDetail, error) {
	payout, err := models.NewWagePayoutModel(svc.db).GetByID(id)
	if err != nil {
		return WagePayoutDetail{}, err
	}
	entries, err := models.NewWorkEntryModel(svc.db).List(models.WorkEntryFilter{WagePayoutID: id})
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].WorkDate < entries[j].WorkDate })
	return WagePayoutDetail{WagePayout: payout, Entries: entries}, err
}

// Pay settles all finished, unpaid work of a labor up to a date, cutting part
// of the advance. An empty date means today.
func (svc *WagePayoutService) Pay(laborID string, upto models.Date, deductPaise int64) (WagePayoutDetail, error) {
	upto, err := payoutDate(upto)
	if err != nil {
		return WagePayoutDetail{}, err
	}

	var id string
	err = svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		labor, err := models.NewLaborModel(tx).GetByID(laborID)
		if err == sql.ErrNoRows {
			return unknownLabor
		}
		if err != nil {
			return err
		}

		entryModel := models.NewWorkEntryModel(tx)
		entries, err := entryModel.List(payable(laborID, upto))
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return RuleError("this labor has no finished, unpaid work up to that date")
		}
		var due PayoutPreview
		for _, entry := range entries {
			due.add(entry)
		}
		due.setLabor(labor)

		if deductPaise > due.AdvancePaise {
			return RuleError("the advance cut is more than the labor's advance balance")
		}
		if deductPaise > due.GrossPaise {
			return RuleError("the advance cut is more than the gross pay")
		}

		id, err = models.NewWagePayoutModel(tx).Insert(models.WagePayout{
			LaborID:              laborID,
			PeriodFrom:           due.PeriodFrom,
			PeriodTo:             due.PeriodTo,
			TotalDays:            due.TotalDays,
			DailyPayPaise:        due.DailyPayPaise,
			PiecePayPaise:        due.PiecePayPaise,
			GrossPaise:           due.GrossPaise,
			AdvanceDeductedPaise: deductPaise,
			NetPaise:             due.GrossPaise - deductPaise,
			PaidOn:               today(),
		})
		if err != nil {
			return err
		}
		return entryModel.MarkPaid(laborID, upto, id)
	})
	if err != nil {
		return WagePayoutDetail{}, err
	}
	return svc.Get(id)
}

// Undo deletes a payout. Its work becomes unpaid again, and any advance it cut
// goes back to the balance.
func (svc *WagePayoutService) Undo(id string) error {
	return svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		if err := models.NewWorkEntryModel(tx).MarkUnpaid(id); err != nil {
			return err
		}
		return models.NewWagePayoutModel(tx).Delete(id)
	})
}

func payoutDate(upto models.Date) (models.Date, error) {
	if upto == "" {
		return today(), nil
	}
	_, err := parseDate("upto", upto)
	return upto, err
}
