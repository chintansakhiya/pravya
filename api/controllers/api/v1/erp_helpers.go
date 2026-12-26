package v1

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/Improwised/golang-api/constants"
	"github.com/Improwised/golang-api/services"
	"github.com/Improwised/golang-api/utils"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"gopkg.in/go-playground/validator.v9"
)

// erpValidate names fields as the client sent them
var erpValidate = func() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.Split(f.Tag.Get("json"), ",")[0]
	})
	return v
}()

// parseRequest reads a JSON body, trims its text fields and validates it
func parseRequest(c *fiber.Ctx, req interface{}) error {
	if err := json.Unmarshal(c.Body(), req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			return services.InputError(typeErr.Field + " " + utils.VALIDATE_MESSAGE)
		}
		return services.InputError(constants.InvalidBody)
	}

	fields := reflect.ValueOf(req).Elem()
	for i := 0; i < fields.NumField(); i++ {
		if f := fields.Field(i); f.Kind() == reflect.String {
			f.SetString(strings.TrimSpace(f.String()))
		}
	}

	if err := erpValidate.Struct(req); err != nil {
		return services.InputError(utils.ValidatorErrorString(err))
	}
	return nil
}

// respond writes data, or the response that fits the error
func respond(c *fiber.Ctx, logger *zap.Logger, status int, data interface{}, err error) error {
	var inputErr services.InputError
	var ruleErr services.RuleError
	switch {
	case err == nil:
		return utils.JSONSuccess(c, status, data)
	case errors.As(err, &inputErr):
		return utils.JSONFail(c, http.StatusBadRequest, inputErr.Error())
	case errors.As(err, &ruleErr):
		return utils.JSONFail(c, http.StatusConflict, ruleErr.Error())
	case errors.Is(err, sql.ErrNoRows):
		return utils.JSONFail(c, http.StatusNotFound, constants.RecordNotExist)
	}
	logger.Error("error while handling request", zap.String("path", c.Path()), zap.Error(err))
	return utils.JSONError(c, http.StatusInternalServerError, constants.ErrProcessRequest)
}
