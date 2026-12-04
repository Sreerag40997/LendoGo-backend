package app

import (
	"context"
	"os"

	"github.com/gofiber/fiber/v2"

	"lendogo-backend/database"
	"lendogo-backend/internal/consumers"
	
	"lendogo-backend/internal/controllers/admin_controller" 
	"lendogo-backend/internal/controllers/auth_controller"
	"lendogo-backend/internal/controllers/career_controller" 
	"lendogo-backend/internal/controllers/chat_controller"
	"lendogo-backend/internal/controllers/config_controller"
	consultation_controller "lendogo-backend/internal/controllers/consultation_controller"
	"lendogo-backend/internal/controllers/loan_controller"
	"lendogo-backend/internal/controllers/notification_controller"
	"lendogo-backend/internal/controllers/payment_controller"
	"lendogo-backend/internal/controllers/user_profile_controller"
	"lendogo-backend/internal/controllers/wallet_controller"
	"lendogo-backend/internal/controllers/feedback_controller" 
	
	"lendogo-backend/internal/jobs"
	"lendogo-backend/internal/repositories"
	"lendogo-backend/internal/routes"
	"lendogo-backend/internal/services"
	"lendogo-backend/utils"
	"lendogo-backend/internal/websockets"
)

func SetupApp(app *fiber.App) {
	// Start the Admin Broadcast Hub
	go websockets.StartHub()

	// 1. Setup Infrastructure
	kafkaProducer := setupKafka()

	// 2. Wire Dependencies
	repos := setupRepositories()
	businessServices := setupServices(repos, kafkaProducer)

	// 3. Boot Background Workers
	startConsumers(businessServices)

	// Boot the Time Machine (Cronjobs)
	startCronJobs(businessServices)

	// 4. Mount Routes 
	setupRoutes(app, businessServices, repos, kafkaProducer)
}

// ==========================================
// 🛠️ HELPER FUNCTIONS
// ==========================================

func setupKafka() *utils.KafkaProducer {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}
	return utils.NewKafkaProducer(broker)
}

type Repositories struct {
	User         repositories.UserRepository
	Consultation repositories.ConsultationRepository
	Loan         repositories.LoanRepository
	Wallet       repositories.WalletRepository
	Chat         repositories.ChatRepository
	Profile      repositories.UserProfileRepository
	Payment      repositories.PaymentRepository 
	Admin        repositories.AdminRepository
	Career       repositories.CareerRepository 
	Config       repositories.ConfigRepository 
	Notification repositories.NotificationRepository
	Feedback     repositories.FeedbackRepository 
}

func setupRepositories() Repositories {
	return Repositories{
		User:         repositories.NewUserRepository(database.DB),
		Consultation: repositories.NewConsultationRepository(database.DB),
		Loan:         repositories.NewLoanRepository(database.DB),
		Wallet:       repositories.NewWalletRepository(database.DB),
		Chat:         repositories.NewChatRepository(database.DB),
		Profile:      repositories.NewUserProfileRepository(database.DB),
		Payment:      repositories.NewPaymentRepository(database.DB),
		Admin:        repositories.NewAdminRepository(database.DB), 
		Career:       repositories.NewCareerRepository(database.DB),
		Config:       repositories.NewConfigRepository(database.DB), 
		Notification: repositories.NewNotificationRepository(database.DB),
		Feedback:     repositories.NewFeedbackRepository(database.DB), 
	}
}

type Services struct {
	Auth         services.AuthService
	Consultation services.ConsultationService
	Loan         services.LoanService
	Wallet       services.WalletService
	Profile      services.UserProfileService
	ChatHub      *services.ChatHub
	Payment      services.PaymentService
	Admin        services.AdminService 
	Career       services.CareerService
	Config       services.ConfigService 
	Notification services.NotificationService
	Feedback     services.FeedbackService 
}

func setupServices(r Repositories, producer *utils.KafkaProducer) Services {
	hub := services.NewChatHub(r.Chat)
	go hub.Run()

	return Services{
		Auth:         services.NewAuthService(r.User),
		Consultation: services.NewConsultationService(r.Consultation),
		Loan:         services.NewLoanService(r.Loan, services.NewNotificationService(r.Notification)),
		Wallet:       services.NewWalletService(r.Wallet, producer),
		Profile:      services.NewUserProfileService(r.Profile),
		ChatHub:      hub,
		Payment:      services.NewPaymentService(), 
		Admin:        services.NewAdminService(r.Admin), 
		Career:       services.NewCareerService(r.Career),
		Config:       services.NewConfigService(r.Config), 
		Notification: services.NewNotificationService(r.Notification),
		Feedback:     services.NewFeedbackService(r.Feedback), 
	}
}

func startConsumers(s Services) {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}

	// 👇 FIX: Added s.Notification to the PaymentConsumer!
	paymentConsumer := consumers.NewPaymentConsumer(broker, "telemetry.payments", "payment-processor-group", s.Loan, s.Notification)
	go paymentConsumer.Start(context.Background())

	loanConsumer := consumers.NewLoanConsumer(broker, "telemetry.loans", "loan-processor-group", s.Loan, s.Notification)
	go loanConsumer.Start(context.Background())
}

func startCronJobs(s Services) {
	emiJob := jobs.NewEMICheckerJob(s.Loan)
	emiJob.Start()
}

func setupRoutes(app *fiber.App, s Services, r Repositories, producer *utils.KafkaProducer) {
	api := app.Group("/api")

	// ==========================================
	// Initialize Controllers
	// ==========================================
	authController := auth_controller.NewAuthController(s.Auth)
	consultationController := consultation_controller.NewConsultationController(s.Consultation)
	loanController := loan_controller.NewLoanController(s.Loan)
	walletController := wallet_controller.NewWalletController(s.Wallet)
	chatController := chat_controller.NewChatController(s.ChatHub)
	profileController := user_profile_controller.NewUserProfileController(s.Profile)
	paymentController := payment_controller.NewPaymentController(s.Payment, r.Payment, producer)
	adminController := admin_controller.NewAdminController(s.Admin, producer)
	careerController := career_controller.NewCareerController(s.Career)
	configController := config_controller.NewConfigController(s.Config) 
	notificationController := notification_controller.NewNotificationController(s.Notification)
	feedbackController := feedback_controller.NewFeedbackController(s.Feedback) 

	// ==========================================
	// Setup Standard Routes
	// ==========================================
	routes.SetupWalletRoutes(api, walletController)
	routes.SetupPaymentRoutes(api, paymentController)
	routes.SetupAdminRoutes(api, adminController)
	routes.SetupConfigRoutes(api, configController) 
	routes.SetupNotificationRoutes(api, notificationController)

	// ==========================================
	// Setup Feature-Toggled Routes
	// ==========================================
	routes.SetupAuthRoutes(api, authController, s.Config)
	routes.SetupConsultationRoutes(api, consultationController, s.Config)
	routes.SetupChatRoutes(api, chatController, s.Config)
	routes.SetupUserProfileRoutes(api, profileController, s.Config)
	routes.SetupLoanRoutes(api, loanController, s.Config) 
	routes.SetupCareerRoutes(api, careerController, s.Config) 
	routes.SetupFeedbackRoutes(api, feedbackController, s.Config) 
}