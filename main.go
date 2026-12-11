package main

import (
	gofrWrapper "github.com/stratifyr/security-service-proto/go/gofr-wrapper"
	"gofr.dev/pkg/gofr"

	"github.com/stratifyr/security-service/internal/handlers"
	"github.com/stratifyr/security-service/internal/middlewares"
	"github.com/stratifyr/security-service/internal/services"
	"github.com/stratifyr/security-service/internal/stores"
	"github.com/stratifyr/security-service/migrations"
)

//nolint:funlen // app setup requires many statements
func main() {
	app := gofr.New()

	app.Migrate(migrations.All())

	metricStore := stores.NewMetricStore()
	exchangeStore := stores.NewExchangeStore()
	securityStore := stores.NewSecurityStore()
	marketHolidayStore := stores.NewMarketHolidayStore()
	securityStatStore := stores.NewSecurityStatStore()
	securityMetricStore := stores.NewSecurityMetricStore()
	marketDataJobTypeStore := stores.NewMarketDataJobTypeStore()
	marketDataJobStore := stores.NewMarketDataJobStore()
	indexConstituentStore := stores.NewIndexConstituentStore()
	indexStatStore := stores.NewIndexStatStore()
	indexStore := stores.NewIndexStore(indexConstituentStore)

	metricService := services.NewMetricService(metricStore)
	exchangeService := services.NewExchangeService(exchangeStore)
	marketHolidayService := services.NewMarketHolidayService(exchangeService, marketHolidayStore)
	marketDayService := services.NewMarketDayService(exchangeService, marketHolidayStore)
	securityStatService := services.NewSecurityStatService(marketDayService, securityStatStore, securityStore)
	securityMetricService := services.NewSecurityMetricService(marketDayService, metricService,
		securityStatStore, securityMetricStore, securityStore)
	securityService := services.NewSecurityService(marketDayService, securityMetricService, exchangeService, securityStatStore, securityStore)
	marketDataJobTypeService := services.NewMarketDataJobTypeService(marketDataJobTypeStore)
	marketDataJobService := services.NewMarketDataJobService(marketDataJobStore)
	indexStatService := services.NewIndexStatService(marketDayService, indexStatStore, indexStore)
	indexService := services.NewIndexService(marketDayService, securityService, exchangeService, indexStatStore, indexStore)

	metricHandler := handlers.NewMetricHandler(metricService)
	marketHolidayHandler := handlers.NewMarketHolidayHandler(marketHolidayService)
	securityHandler := handlers.NewSecurityHandler(securityService)
	marketDataJobTypeHandler := handlers.NewMarketDataJobTypeHandler(marketDataJobTypeService)
	marketDataJobHandler := handlers.NewMarketDataJobHandler(marketDataJobService)
	indexHandler := handlers.NewIndexHandler(indexService)

	marketDayGRPCHandler := handlers.NewMarketDayGRPCHandler(marketDayService)
	metricGRPCHandler := handlers.NewMetricGRPCHandler(metricService)
	securityGRPCHandler := handlers.NewSecurityGRPCHandler(securityService)
	securityStatGRPCHandler := handlers.NewSecurityStatGRPCHandler(securityStatService)
	marketDataJobGRPCHandler := handlers.NewMarketDataJobGRPCHandler(marketDataJobService)
	indexStatGRPCHandler := handlers.NewIndexStatGRPCHandler(indexStatService)
	indexGRPCHandler := handlers.NewIndexGRPCHandler(indexService)
	exchangeGRPCHandler := handlers.NewExchangeGRPCHandler(exchangeService)
	securityServiceGRPCHandler := handlers.NewSecurityServiceGoFrGRPCHandler(marketDayGRPCHandler, metricGRPCHandler,
		securityGRPCHandler, securityStatGRPCHandler, indexGRPCHandler, indexStatGRPCHandler, marketDataJobGRPCHandler,
		exchangeGRPCHandler)

	gofrWrapper.RegisterSecurityServiceServerWithGofr(app, securityServiceGRPCHandler)

	app.UseMiddleware(middlewares.RBAC)

	app.GET("/securities", securityHandler.List)
	app.GET("/securities/{id}/historical-data", securityHandler.GetHistoricalData)

	app.GET("/indices", indexHandler.List)

	app.GET("/metrics", metricHandler.List)

	app.GET("/market-data-job-types", marketDataJobTypeHandler.List)

	app.GET("/market-holidays", marketHolidayHandler.List)
	app.POST("/market-holidays", marketHolidayHandler.Create)
	app.PATCH("/market-holidays/{id}", marketHolidayHandler.Patch)
	app.DELETE("/market-holidays/{id}", marketHolidayHandler.Delete)

	app.GET("/market-data-jobs", marketDataJobHandler.List)
	app.POST("/market-data-jobs", marketDataJobHandler.Create)
	app.PATCH("/market-data-jobs/{id}", marketDataJobHandler.Patch)
	app.DELETE("/market-data-jobs/{id}", marketDataJobHandler.Delete)

	app.Run()
}
