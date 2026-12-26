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

// AdvanceController handles advances given to labors
type AdvanceController struct {
	service *services.AdvanceService
	logger  *zap.Logger
}

// NewAdvanceController returns an advance controller
func NewAdvanceController(db *goqu.Database, logger *zap.Logger) *AdvanceController {
	return &AdvanceController{service: services.NewAdvanceService(db), logger: logger}
}

// List handles GET /advances?labor_id=
func (ctrl *AdvanceController) List(c *fiber.Ctx) error {
	advances, err := ctrl.service.List(c.Query("labor_id"))
	return respond(c, ctrl.logger, http.StatusOK, advances, err)
}

// Create handles POST /advances
func (ctrl *AdvanceController) Create(c *fiber.Ctx) error {
	var req structs.ReqAdvance
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	advance, err := ctrl.service.Create(models.AdvanceInput{
		LaborID:     req.LaborID,
		GivenOn:     models.Date(req.GivenOn),
		AmountPaise: req.AmountPaise,
		Note:        req.Note,
	})
	return respond(c, ctrl.logger, http.StatusCreated, advance, err)
}

// Delete handles DELETE /advances/:id
func (ctrl *AdvanceController) Delete(c *fiber.Ctx) error {
	err := ctrl.service.Delete(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, nil, err)
}
