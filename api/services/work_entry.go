package services

import (
	"database/sql"
	"math"
	"time"

	"github.com/Improwised/golang-api/models"
	"github.com/doug-martin/goqu/v9"
)

const paidWork = RuleError("this work is already paid. Undo its payout first to change it")

// WorkEntryInput holds the fields a manager can set. The rate and amount are
// always worked out here, never taken from the request.
type WorkEntryInput struct {
	LaborID     string
	WorkDate    models.Date
	TimeIn      string
	TimeOut     string
	WorkStatus  string
	PayType     string
	Stage       string  // daily pay only; piece pay takes it from the rate
	Days        float64 // daily pay only
	PieceRateID string  // piece pay only
	Quantity    float64 // piece pay only
}

// WorkEntryService handles daily work and stage tracking
type WorkEntryService struct {
	db *goqu.Database
}

// NewWorkEntryService returns a work entry service
func NewWorkEntryService(db *goqu.Database) *WorkEntryService {
	return &WorkEntryService{db: db}
}

// List returns matching entries
func (svc *WorkEntryService) List(filter models.WorkEntryFilter) ([]models.WorkEntry, error) {
	for name, date := range map[string]models.Date{"from": filter.From, "to": filter.To} {
		if date == "" {
			continue
		}
		if _, err := parseDate(name, date); err != nil {
			return nil, err
		}
	}
	return models.NewWorkEntryModel(svc.db).List(filter)
}

// Get returns one entry
func (svc *WorkEntryService) Get(id string) (models.WorkEntry, error) {
	return models.NewWorkEntryModel(svc.db).GetByID(id)
}

// Create logs work
func (svc *WorkEntryService) Create(in WorkEntryInput) (models.WorkEntry, error) {
	return svc.save("", in)
}

// Update changes unpaid work
func (svc *WorkEntryService) Update(id string, in WorkEntryInput) (models.WorkEntry, error) {
	return svc.save(id, in)
}

// UpdateStatus moves unpaid work to another status
func (svc *WorkEntryService) UpdateStatus(id, status string) (models.WorkEntry, error) {
	err := svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		entries := models.NewWorkEntryModel(tx)
		if _, err := getUnpaid(entries, id); err != nil {
			return err
		}
		return entries.UpdateStatus(id, status)
	})
	if err != nil {
		return models.WorkEntry{}, err
	}
	return svc.Get(id)
}

// Delete removes unpaid work
func (svc *WorkEntryService) Delete(id string) error {
	return svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		entries := models.NewWorkEntryModel(tx)
		if _, err := getUnpaid(entries, id); err != nil {
			return err
		}
		return entries.Delete(id)
	})
}

func getUnpaid(entries *models.WorkEntryModel, id string) (models.WorkEntry, error) {
	entry, err := entries.GetByID(id)
	if err == nil && entry.WagePayoutID != nil {
		err = paidWork
	}
	return entry, err
}

// save inserts when id is empty and updates otherwise
func (svc *WorkEntryService) save(id string, in WorkEntryInput) (models.WorkEntry, error) {
	entry := models.WorkEntry{
		LaborID:    in.LaborID,
		WorkDate:   in.WorkDate,
		WorkStatus: in.WorkStatus,
		PayType:    in.PayType,
	}
	if entry.WorkStatus == "" {
		entry.WorkStatus = models.WorkStatusPending
	}
	err := checkDate("work_date", in.WorkDate)
	if err != nil {
		return entry, err
	}
	if entry.TimeIn, err = parseTime("time_in", in.TimeIn); err != nil {
		return entry, err
	}
	if entry.TimeOut, err = parseTime("time_out", in.TimeOut); err != nil {
		return entry, err
	}

	err = svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		entries := models.NewWorkEntryModel(tx)

		var old models.WorkEntry
		if id != "" {
			var err error
			if old, err = getUnpaid(entries, id); err != nil {
				return err
			}
		}

		labor, err := models.NewLaborModel(tx).GetByID(in.LaborID)
		if err == sql.ErrNoRows {
			return unknownLabor
		}
		if err != nil {
			return err
		}

		if in.PayType == models.PayTypeDaily {
			err = fillDaily(entries, &entry, old, labor, in)
		} else {
			err = fillPiece(models.NewPieceRateModel(tx), &entry, old, in)
		}
		if err != nil {
			return err
		}

		if id == "" {
			id, err = entries.Insert(entry)
			return err
		}
		return entries.Update(id, entry)
	})
	if err != nil {
		return entry, err
	}
	return svc.Get(id)
}

func fillDaily(entries *models.WorkEntryModel, entry *models.WorkEntry, old models.WorkEntry, labor models.Labor, in WorkEntryInput) error {
	if in.Stage == "" {
		return InputError("stage is required for daily work")
	}
	if in.Days != 0.5 && in.Days != 1 {
		return InputError("days must be 0.5 for a half day or 1 for a full day")
	}

	logged, err := entries.DaysLogged(in.LaborID, in.WorkDate, old.ID)
	if err != nil {
		return err
	}
	if logged+in.Days > 1 {
		if logged == 0.5 {
			return RuleError("this labor already has a half day on this date, so only another half day fits")
		}
		return RuleError("this labor already has a full day on this date")
	}

	entry.RatePaise = labor.DailyRatePaise
	if old.PayType == models.PayTypeDaily && old.LaborID == labor.ID {
		// Editing old work keeps the rate it was logged with
		entry.RatePaise = old.RatePaise
	}
	if entry.RatePaise == 0 {
		return RuleError("this labor has no daily rate. Set it in the labor profile first")
	}

	entry.Stage = in.Stage
	entry.Days = &in.Days
	entry.AmountPaise = dailyAmount(entry.RatePaise, in.Days)
	return nil
}

func fillPiece(rates *models.PieceRateModel, entry *models.WorkEntry, old models.WorkEntry, in WorkEntryInput) error {
	quantity := math.Round(in.Quantity*1000) / 1000
	if quantity <= 0 || quantity > 1_000_000 {
		return InputError("quantity must be more than 0 and at most 1000000")
	}
	entry.Quantity = &quantity

	oldRateID := ""
	if old.PieceRateID != nil {
		oldRateID = *old.PieceRateID
	}
	if old.PayType == models.PayTypePiece && in.PieceRateID == oldRateID {
		// Editing old work keeps the rate it was logged with, even if that rate
		// has since changed or been deleted
		entry.PieceRateID, entry.PieceName = old.PieceRateID, old.PieceName
		entry.QualityGrade, entry.RateUnit = old.QualityGrade, old.RateUnit
		entry.Stage, entry.RatePaise = old.Stage, old.RatePaise
	} else {
		rate, err := rates.GetByID(in.PieceRateID)
		if err == sql.ErrNoRows {
			return InputError("piece_rate_id does not match any piece rate")
		}
		if err != nil {
			return err
		}
		entry.PieceRateID, entry.PieceName = &rate.ID, &rate.Name
		entry.QualityGrade, entry.RateUnit = &rate.QualityGrade, &rate.RateUnit
		entry.Stage, entry.RatePaise = rate.Stage, rate.RatePayablePaise
	}

	entry.AmountPaise = pieceAmount(entry.RatePaise, quantity)
	return nil
}

// dailyAmount rounds a half paise up
func dailyAmount(ratePaise int64, days float64) int64 {
	halfDays := int64(math.Round(days * 2))
	return (ratePaise*halfDays + 1) / 2
}

// pieceAmount works in thousandths of a unit to stay in whole numbers, and
// rounds a half paise up
func pieceAmount(ratePaise int64, quantity float64) int64 {
	thousandths := int64(math.Round(quantity * 1000))
	return (ratePaise*thousandths + 500) / 1000
}

func today() models.Date {
	return models.Date(time.Now().Format(models.DateLayout))
}

func parseDate(field string, date models.Date) (time.Time, error) {
	t, err := time.Parse(models.DateLayout, string(date))
	if err != nil {
		return t, InputError(field + " must be a date like 2026-12-31")
	}
	return t, nil
}

// checkDate accepts valid dates up to today
func checkDate(field string, date models.Date) error {
	if _, err := parseDate(field, date); err != nil {
		return err
	}
	if date > today() {
		return InputError(field + " can't be in the future")
	}
	return nil
}

func parseTime(field, value string) (*string, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse("15:04", value)
	if err != nil {
		return nil, InputError(field + " must be a time like 09:30")
	}
	formatted := t.Format("15:04")
	return &formatted, nil
}
