package structs

// Requests of the labor management APIs. Money is always in paise.

type ReqLabor struct {
	Name           string `json:"name" validate:"required,max=100"`
	Phone          string `json:"phone" validate:"max=15"`
	DailyRatePaise int64  `json:"daily_rate_paise" validate:"min=0,max=1000000000"`
}

type ReqPieceRate struct {
	Stage            string `json:"stage" validate:"required,max=100"`
	Name             string `json:"name" validate:"required,max=100"`
	QualityGrade     string `json:"quality_grade" validate:"max=50"`
	RateUnit         string `json:"rate_unit" validate:"required,max=20"`
	RatePayablePaise int64  `json:"rate_payable_paise" validate:"min=1,max=1000000000"`
}

type ReqAdvance struct {
	LaborID     string `json:"labor_id" validate:"required"`
	GivenOn     string `json:"given_on"`
	AmountPaise int64  `json:"amount_paise" validate:"min=1,max=100000000000"`
	Note        string `json:"note" validate:"max=255"`
}

// ReqWorkEntry takes stage and days for daily pay, and piece_rate_id and
// quantity for piece pay
type ReqWorkEntry struct {
	LaborID     string  `json:"labor_id" validate:"required"`
	WorkDate    string  `json:"work_date" validate:"required"`
	TimeIn      string  `json:"time_in"`
	TimeOut     string  `json:"time_out"`
	WorkStatus  string  `json:"work_status" validate:"omitempty,oneof=pending in_progress done"`
	PayType     string  `json:"pay_type" validate:"required,oneof=daily piece"`
	Stage       string  `json:"stage" validate:"max=100"`
	Days        float64 `json:"days"`
	PieceRateID string  `json:"piece_rate_id"`
	Quantity    float64 `json:"quantity"`
}

type ReqWorkStatus struct {
	WorkStatus string `json:"work_status" validate:"required,oneof=pending in_progress done"`
}

type ReqWagePayout struct {
	LaborID              string `json:"labor_id" validate:"required"`
	Upto                 string `json:"upto"`
	AdvanceDeductedPaise int64  `json:"advance_deducted_paise" validate:"min=0"`
}
