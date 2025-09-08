package app

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/infradigitaledukasi/ms_maja/config"
	"github.com/infradigitaledukasi/ms_maja/controllers"
	"github.com/infradigitaledukasi/ms_maja/helpers"
	"github.com/infradigitaledukasi/ms_maja/middlewares"
	"github.com/infradigitaledukasi/ms_maja/migrations"
	"github.com/infradigitaledukasi/ms_maja/repositories"
	"github.com/infradigitaledukasi/ms_maja/services"
	"github.com/infradigitaledukasi/ms_maja/utils"
	"gorm.io/gorm"
)

type App struct {
	Router *gin.Engine
}

type ControllerContainer struct {
	MainController        *controllers.Controller
	AuthController        *controllers.AuthController
	InvoiceController     *controllers.InvoiceController
	PaymentController     *controllers.PaymentController
	PaymentTypeController *controllers.PaymentTypeController
}

func StartServer() {
	app, err := InitializeApp()
	if err != nil {
		log.Fatal(err)
	}
	app.Router.Run(":" + os.Getenv("APP_PORT"))
}

func InitializeApp() (*App, error) {
	// Initialize core components
	db := config.InitDB()
	utils.StartWorkers(db)
	config.InitRedis()
	helpers.OauthSetup()
	migrations.Migrate(db)

	// Initialize router
	router := initializeRouter()

	// Initialize controllers
	controllers, err := initializeControllers(db)
	if err != nil {
		return nil, err
	}

	// Setup routes
	setupRoutes(router, controllers)

	return &App{Router: router}, nil
}

func initializeRouter() *gin.Engine {
	router := gin.Default()
	configureMiddleware(router)
	router.Static("/uploads", "./uploads")
	return router
}

func configureMiddleware(router *gin.Engine) {
	corsConfig := middlewares.GetCorsConfig()
	router.Use(cors.New(corsConfig))
	router.Use(middlewares.RateLimitMiddleware)
}

func initializeControllers(db *gorm.DB) (*ControllerContainer, error) {
	return &ControllerContainer{
		MainController:        controllers.NewController(),
		AuthController:        initializeAuthController(db),
		InvoiceController:     initializeInvoiceController(db),
		PaymentController:     initializePaymentController(db),
		PaymentTypeController: initializePaymentTypeController(db),
	}, nil
}

func setupRoutes(router *gin.Engine, controllers *ControllerContainer) {
	router.GET("/", controllers.MainController.Homepage)
	controllers.AuthController.SetupRoutes(router)

	router.POST("/api/payment/notification", controllers.PaymentController.InvoicePayment)

	authRouter := router.Group("/api")
	authRouter.Use(middlewares.ValidateStaticToken(helpers.Srv))

	apiRouter := router.Group("/api")
	apiRouter.Use(middlewares.ValidateCredentials(helpers.Srv))

	controllers.PaymentTypeController.SetupRoutes(apiRouter)
	controllers.InvoiceController.SetupRoutes(apiRouter)
}

func initializeInvoiceController(db *gorm.DB) *controllers.InvoiceController {
	invoiceRepo := repositories.NewInvoiceRepository(db)
	invoiceService := services.NewInvoiceService(invoiceRepo)

	paymentTypeRepo := repositories.NewPaymentTypeRepository(db)
	paymentTypeService := services.NewPaymentTypeService(paymentTypeRepo)

	return controllers.NewInvoiceController(invoiceService, paymentTypeService)
}

func initializeAuthController(db *gorm.DB) *controllers.AuthController {
	authRepo := repositories.NewAuthRepository(db)
	authService := services.NewAuthService(authRepo)
	return controllers.NewAuthController(authService)
}

func initializePaymentController(db *gorm.DB) *controllers.PaymentController {
	invoiceRepo := repositories.NewInvoiceRepository(db)
	invoiceService := services.NewInvoiceService(invoiceRepo)
	paymentService := services.NewPaymentService()

	paymentTypeRepo := repositories.NewPaymentTypeRepository(db)
	paymentTypeService := services.NewPaymentTypeService(paymentTypeRepo)

	return controllers.NewPaymentController(paymentService, paymentTypeService, invoiceService)
}

func initializePaymentTypeController(db *gorm.DB) *controllers.PaymentTypeController {
	paymentTypeRepo := repositories.NewPaymentTypeRepository(db)
	paymentTypeService := services.NewPaymentTypeService(paymentTypeRepo)
	return controllers.NewPaymentTypeController(paymentTypeService)
}
