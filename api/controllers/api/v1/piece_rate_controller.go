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

// PieceRateController handles the piece rate master
type PieceRateController struct {
	service *services.PieceRateService
	logger  *zap.Logger
}

// NewPieceRateController returns a piece rate controller
func NewPieceRateController(db *goqu.Database, logger *zap.Logger) *PieceRateController {
	return &PieceRateController{service: services.NewPieceRateService(db), logger: logger}
}

// List handles GET /piece-rates
func (ctrl *PieceRateController) List(c *fiber.Ctx) error {
	rates, err := ctrl.service.List()
	return respond(c, ctrl.logger, http.StatusOK, rates, err)
}

// Get handles GET /piece-rates/:id
func (ctrl *PieceRateController) Get(c *fiber.Ctx) error {
	rate, err := ctrl.service.Get(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, rate, err)
}

// Create handles POST /piece-rates
func (ctrl *PieceRateController) Create(c *fiber.Ctx) error {
	var req structs.ReqPieceRate
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	rate, err := ctrl.service.Create(models.PieceRateInput(req))
	return respond(c, ctrl.logger, http.StatusCreated, rate, err)
}

// Update handles PUT /piece-rates/:id
func (ctrl *PieceRateController) Update(c *fiber.Ctx) error {
	var req structs.ReqPieceRate
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	rate, err := ctrl.service.Update(c.Params(constants.ParamID), models.PieceRateInput(req))
	return respond(c, ctrl.logger, http.StatusOK, rate, err)
}

// Delete handles DELETE /piece-rates/:id
func (ctrl *PieceRateController) Delete(c *fiber.Ctx) error {
	err := ctrl.service.Delete(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, nil, err)
}
