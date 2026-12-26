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

// WorkEntryController handles daily work and stage tracking
type WorkEntryController struct {
	service *services.WorkEntryService
	logger  *zap.Logger
}

// NewWorkEntryController returns a work entry controller
func NewWorkEntryController(db *goqu.Database, logger *zap.Logger) *WorkEntryController {
	return &WorkEntryController{service: services.NewWorkEntryService(db), logger: logger}
}

// List handles GET /work-entries. It can be narrowed with labor_id, from, to,
// stage, work_status and payment_status.
func (ctrl *WorkEntryController) List(c *fiber.Ctx) error {
	entries, err := ctrl.service.List(models.WorkEntryFilter{
		LaborID:       c.Query("labor_id"),
		From:          models.Date(c.Query("from")),
		To:            models.Date(c.Query("to")),
		Stage:         c.Query("stage"),
		WorkStatus:    c.Query("work_status"),
		PaymentStatus: c.Query("payment_status"),
	})
	return respond(c, ctrl.logger, http.StatusOK, entries, err)
}

// Get handles GET /work-entries/:id
func (ctrl *WorkEntryController) Get(c *fiber.Ctx) error {
	entry, err := ctrl.service.Get(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, entry, err)
}

// Create handles POST /work-entries
func (ctrl *WorkEntryController) Create(c *fiber.Ctx) error {
	var req structs.ReqWorkEntry
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	entry, err := ctrl.service.Create(workEntryInput(req))
	return respond(c, ctrl.logger, http.StatusCreated, entry, err)
}

// Update handles PUT /work-entries/:id
func (ctrl *WorkEntryController) Update(c *fiber.Ctx) error {
	var req structs.ReqWorkEntry
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	entry, err := ctrl.service.Update(c.Params(constants.ParamID), workEntryInput(req))
	return respond(c, ctrl.logger, http.StatusOK, entry, err)
}

// UpdateStatus handles PATCH /work-entries/:id/status
func (ctrl *WorkEntryController) UpdateStatus(c *fiber.Ctx) error {
	var req structs.ReqWorkStatus
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	entry, err := ctrl.service.UpdateStatus(c.Params(constants.ParamID), req.WorkStatus)
	return respond(c, ctrl.logger, http.StatusOK, entry, err)
}

// Delete handles DELETE /work-entries/:id
func (ctrl *WorkEntryController) Delete(c *fiber.Ctx) error {
	err := ctrl.service.Delete(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, nil, err)
}

func workEntryInput(req structs.ReqWorkEntry) services.WorkEntryInput {
	return services.WorkEntryInput{
		LaborID:     req.LaborID,
		WorkDate:    models.Date(req.WorkDate),
		TimeIn:      req.TimeIn,
		TimeOut:     req.TimeOut,
		WorkStatus:  req.WorkStatus,
		PayType:     req.PayType,
		Stage:       req.Stage,
		Days:        req.Days,
		PieceRateID: req.PieceRateID,
		Quantity:    req.Quantity,
	}
}
