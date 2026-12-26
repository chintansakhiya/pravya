package routes

import (
	"fmt"

	"github.com/Improwised/golang-api/config"
	"github.com/Improwised/golang-api/constants"
	controller "github.com/Improwised/golang-api/controllers/api/v1"
	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// setupERPControllers registers the labor management APIs. They have no login
// by design: this is a demo for a single manager, so keep APP_PORT on 127.0.0.1.
func setupERPControllers(v1 fiber.Router, db *goqu.Database, logger *zap.Logger, cfg config.AppConfig) {
	byID := fmt.Sprintf("/:%s", constants.ParamID)

	labor := controller.NewLaborController(db, logger, cfg.UploadDir)
	labors := v1.Group("/labors")
	labors.Get("/", labor.List)
	labors.Post("/", labor.Create)
	labors.Get(byID, labor.Get)
	labors.Put(byID, labor.Update)
	labors.Delete(byID, labor.Delete)
	labors.Get(byID+"/kyc", labor.GetKYC)
	labors.Put(byID+"/kyc", labor.SaveKYC)
	labors.Get(byID+"/kyc/file", labor.GetKYCFile)
	v1.Get("/kycs", labor.ListKYC)

	rate := controller.NewPieceRateController(db, logger)
	rates := v1.Group("/piece-rates")
	rates.Get("/", rate.List)
	rates.Post("/", rate.Create)
	rates.Get(byID, rate.Get)
	rates.Put(byID, rate.Update)
	rates.Delete(byID, rate.Delete)

	advance := controller.NewAdvanceController(db, logger)
	advances := v1.Group("/advances")
	advances.Get("/", advance.List)
	advances.Post("/", advance.Create)
	advances.Delete(byID, advance.Delete)

	entry := controller.NewWorkEntryController(db, logger)
	entries := v1.Group("/work-entries")
	entries.Get("/", entry.List)
	entries.Post("/", entry.Create)
	entries.Get(byID, entry.Get)
	entries.Put(byID, entry.Update)
	entries.Patch(byID+"/status", entry.UpdateStatus)
	entries.Delete(byID, entry.Delete)

	payout := controller.NewWagePayoutController(db, logger)
	payouts := v1.Group("/wage-payouts")
	payouts.Get("/", payout.List)
	payouts.Post("/", payout.Create)
	payouts.Get("/preview", payout.Preview) // before /:id, or "preview" is read as an id
	payouts.Get(byID, payout.Get)
	payouts.Delete(byID, payout.Undo)
}
