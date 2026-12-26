package v1

import (
	"net/http"

	"github.com/Improwised/golang-api/constants"
	"github.com/Improwised/golang-api/models"
	"github.com/Improwised/golang-api/pkg/structs"
	"github.com/Improwised/golang-api/services"
	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// WagePayoutController handles wage payouts
type WagePayoutController struct {
	service *services.WagePayoutService
	logger  *zap.Logger
}

// NewWagePayoutController returns a wage payout controller
func NewWagePayoutController(db *goqu.Database, logger *zap.Logger) *WagePayoutController {
	return &WagePayoutController{service: services.NewWagePayoutService(db), logger: logger}
}

// Preview handles GET /wage-payouts/preview?upto=
func (ctrl *WagePayoutController) Preview(c *fiber.Ctx) error {
	previews, err := ctrl.service.Preview(models.Date(c.Query("upto")))
	return respond(c, ctrl.logger, http.StatusOK, previews, err)
}

// List handles GET /wage-payouts?labor_id=
func (ctrl *WagePayoutController) List(c *fiber.Ctx) error {
	payouts, err := ctrl.service.List(c.Query("labor_id"))
	return respond(c, ctrl.logger, http.StatusOK, payouts, err)
}

// Get handles GET /wage-payouts/:id
func (ctrl *WagePayoutController) Get(c *fiber.Ctx) error {
	payout, err := ctrl.service.Get(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, payout, err)
}

// Create handles POST /wage-payouts
func (ctrl *WagePayoutController) Create(c *fiber.Ctx) error {
	var req structs.ReqWagePayout
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	payout, err := ctrl.service.Pay(req.LaborID, models.Date(req.Upto), req.AdvanceDeductedPaise)
	return respond(c, ctrl.logger, http.StatusCreated, payout, err)
}

// Undo handles DELETE /wage-payouts/:id
func (ctrl *WagePayoutController) Undo(c *fiber.Ctx) error {
	err := ctrl.service.Undo(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, nil, err)
}
