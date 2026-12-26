package v1

import (
	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type MetricsController struct{}

func InitMetricsController() *MetricsController {
	return &MetricsController{}
}

// Prometheus metrics endpoint
// swagger:route GET /metrics Metrics ReqMetrics
//
//	Prometheus metrics endpoint
//
//	Prometheus metrics endpoint
//
// Produces:
// - text/plain
//
// Responses:
func (*MetricsController) Metrics(ctx *fiber.Ctx) error {
	return adaptor.HTTPHandler(promhttp.Handler())(ctx)
}
