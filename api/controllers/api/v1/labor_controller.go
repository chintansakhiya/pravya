package v1

import (
	"io"
	"net/http"
	"strings"
	"fmt"

	"github.com/Improwised/golang-api/constants"
	"github.com/Improwised/golang-api/models"
	"github.com/Improwised/golang-api/pkg/structs"
	"github.com/Improwised/golang-api/services"
	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// LaborController handles labor profiles and KYC
type LaborController struct {
	service *services.LaborService
	logger  *zap.Logger
}

// NewLaborController returns a labor controller
func NewLaborController(db *goqu.Database, logger *zap.Logger, uploadDir string) *LaborController {
	return &LaborController{service: services.NewLaborService(db, uploadDir), logger: logger}
}

// List handles GET /labors
func (ctrl *LaborController) List(c *fiber.Ctx) error {
	fmt.Println("List labors called")
	labors, err := ctrl.service.List()
	return respond(c, ctrl.logger, http.StatusOK, labors, err)
}

// Get handles GET /labors/:id
func (ctrl *LaborController) Get(c *fiber.Ctx) error {
	labor, err := ctrl.service.Get(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, labor, err)
}

// Create handles POST /labors
func (ctrl *LaborController) Create(c *fiber.Ctx) error {
	var req structs.ReqLabor
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	labor, err := ctrl.service.Create(models.LaborInput(req))
	return respond(c, ctrl.logger, http.StatusCreated, labor, err)
}

// Update handles PUT /labors/:id
func (ctrl *LaborController) Update(c *fiber.Ctx) error {
	var req structs.ReqLabor
	if err := parseRequest(c, &req); err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	labor, err := ctrl.service.Update(c.Params(constants.ParamID), models.LaborInput(req))
	return respond(c, ctrl.logger, http.StatusOK, labor, err)
}

// Delete handles DELETE /labors/:id
func (ctrl *LaborController) Delete(c *fiber.Ctx) error {
	err := ctrl.service.Delete(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, nil, err)
}

// ListKYC handles GET /kycs
func (ctrl *LaborController) ListKYC(c *fiber.Ctx) error {
	kycs, err := ctrl.service.ListKYC()
	return respond(c, ctrl.logger, http.StatusOK, kycs, err)
}

// GetKYC handles GET /labors/:id/kyc
func (ctrl *LaborController) GetKYC(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	kyc, err := ctrl.service.GetKYC(c.Params(constants.ParamID))
	return respond(c, ctrl.logger, http.StatusOK, kyc, err)
}

// SaveKYC handles PUT /labors/:id/kyc. It takes a multipart form with
// aadhaar_name, aadhaar_number and an optional aadhaar_file.
func (ctrl *LaborController) SaveKYC(c *fiber.Ctx) error {
	content, err := readFormFile(c, "aadhaar_file")
	if err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	kyc, err := ctrl.service.SaveKYC(
		c.Params(constants.ParamID),
		strings.TrimSpace(c.FormValue("aadhaar_name")),
		c.FormValue("aadhaar_number"),
		content,
	)
	return respond(c, ctrl.logger, http.StatusOK, kyc, err)
}

// GetKYCFile handles GET /labors/:id/kyc/file
func (ctrl *LaborController) GetKYCFile(c *fiber.Ctx) error {
	content, contentType, err := ctrl.service.ReadKYCFile(c.Params(constants.ParamID))
	if err != nil {
		return respond(c, ctrl.logger, 0, nil, err)
	}
	c.Set(fiber.HeaderContentType, contentType)
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Send(content)
}

// readFormFile returns nil when the form has no such file
func readFormFile(c *fiber.Ctx, field string) ([]byte, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, services.InputError("send the KYC details as a multipart form")
	}
	headers := form.File[field]
	if len(headers) == 0 {
		return nil, nil
	}
	file, err := headers[0].Open()
	if err != nil {
		return nil, err
	}
	content, err := io.ReadAll(file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return content, err
}
