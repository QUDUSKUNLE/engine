package services

import (
	"strconv"
	"time"

	"github.com/diagnoxix/adapters/config"
	ex "github.com/diagnoxix/adapters/external"
	"github.com/diagnoxix/adapters/external/ai"
	"github.com/diagnoxix/adapters/external/paystack"
	"github.com/diagnoxix/adapters/external/webhook"
	"github.com/diagnoxix/core/jobs"
	"github.com/diagnoxix/core/ports"
	"github.com/diagnoxix/core/services/cache"
	"github.com/diagnoxix/core/services/websocket"
	"github.com/diagnoxix/core/utils"
)

type ServicesHandler struct {
	userPort         ports.UserRepository
	schedulePort     ports.ScheduleRepository
	diagnosticPort   ports.DiagnosticRepository
	recordPort       ports.RecordRepository
	availabilityPort ports.AvailabilityRepository
	paymentPort      ports.PaymentRepository
	appointmentPort  ports.AppointmentRepository
	testPricePort    ports.TestPriceRepository
	filePort         ports.FileService
	notificationPort ports.NotificationService
	notificationRepo ports.NotificationRepository
	Config           config.EnvConfiguration
	Reminder         *jobs.ReminderJob

	// Payment Gateway
	paymentService ports.PaymentProviderService

	// Webhook Service
	webhookService      ports.WebhookService
	whatsappInboundRepo ports.WhatsAppInboundRepository
	// AI Services
	aiPort *ai.AIAdaptor
	AI     *AIService
	// WebSocket Manager
	WebSocketManager *websocket.WebSocketManager
}

func ServicesAdapter(
	useRepo ports.UserRepository,
	schedulePort ports.ScheduleRepository,
	diagnosticCentreRepo ports.DiagnosticRepository,
	availabilityPort ports.AvailabilityRepository,
	record ports.RecordRepository,
	paymentPort ports.PaymentRepository,
	appointmentPort ports.AppointmentRepository,
	testPriceRepo ports.TestPriceRepository,
	notificationRepo ports.NotificationRepository,
	whatsappInboundRepo ports.WhatsAppInboundRepository,
	connection config.EnvConfiguration,
) *ServicesHandler {
	// Notification Service
	notificationService := ex.NewNotificationAdapter(&ex.EmailConfig{
		Host:      connection.EMAIL_HOST,
		Port:      func() int { p, _ := strconv.Atoi(connection.EMAIL_PORT); return p }(),
		Username:  connection.EMAIL_USERNAME,
		Password:  connection.EMAIL_APP_PASSWORD,
		From:      connection.EMAIL_FROM_ADDRESS,
		EmailType: ex.EmailType(connection.EMAIL_TYPE),
	})

	// Paystack Service
	payStackService := paystack.NewPaystackAdapter(&paystack.PaystackConfig{
		SecretKey: connection.PAYSTACK_SECRET_KEY,
		BaseURL:   connection.PAYSTACK_BASE_URL,
	})

	accessToken := connection.META_ACCESS_TOKEN
	if accessToken == "" {
		accessToken = connection.WHATSAPP_ACCESS_TOKEN
	}
	graphVersion := connection.META_GRAPH_API_VERSION
	if graphVersion == "" {
		graphVersion = "v22.0"
	}
	webhookService := webhook.NewWhatsappAdapter(&webhook.WhatsappConfig{
		APIKey:        accessToken,
		VerifyToken:   connection.META_VERIFY_TOKEN,
		AppSecret:     connection.META_APP_SECRET,
		PhoneNumberID: connection.META_PHONE_NUMBER_ID,
		GraphVersion:  graphVersion,
	})

	// AI Adapter
	aiAdaptor := ai.NewAIAdaptor(
		connection.OPEN_API_KEY,
		ai.WithOCR(ai.NewTesseractOCR()),
		ai.WithAnomalyDetector(ai.NewAnomalyDetection()),
		ai.WithReportGenerator(ai.NewAutomatedReport()),
		ai.WithDecisionSupport(ai.NewDecisionSupport()),
		ai.WithImageAnalyzer(ai.NewImageAnalysis()),
		ai.WithPackageAnalyzer(ai.NewPackageAnalysis()),
	)

	// Reminder Manager Service
	Reminder := jobs.NewReminderJob(
		appointmentPort,
		notificationService,
		useRepo,
		diagnosticCentreRepo,
	)
	return &ServicesHandler{
		userPort:         useRepo,
		schedulePort:     schedulePort,
		diagnosticPort:   diagnosticCentreRepo,
		availabilityPort: availabilityPort,
		paymentPort:      paymentPort,
		appointmentPort:  appointmentPort,
		recordPort:       record,
		testPricePort:    testPriceRepo,
		notificationPort: notificationService,
		notificationRepo: notificationRepo,
		paymentService:   payStackService,
		Config:           connection,
		aiPort:           aiAdaptor,
		AI:               initializeAIService(connection),
		WebSocketManager: websocket.NewWebSocketManager(),
		filePort:         ex.NewLocalFileService(),
		Reminder:         Reminder,
		// Webhook Service
		webhookService:      webhookService,
		whatsappInboundRepo: whatsappInboundRepo,
	}
}

// initializeAIService creates an AI service with caching if Redis is available
func initializeAIService(connection config.EnvConfiguration) *AIService {
	// Try to initialize cache if Redis URL is provided
	if connection.REDIS_URL != "" {
		cacheConfig := cache.CacheConfig{
			RedisURL:     connection.REDIS_URL,
			DefaultTTL:   1 * time.Hour,
			MaxRetries:   3,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
			PoolSize:     10,
		}

		aiCache, err := cache.NewAICache(cacheConfig)
		if err != nil {
			utils.Warn("Failed to initialize AI cache, proceeding without caching",
				utils.LogField{Key: "error", Value: err.Error()})
			return NewAIService(connection.OPEN_API_KEY)
		}

		utils.Info("AI cache initialized successfully")
		return NewAIServiceWithCache(connection.OPEN_API_KEY, aiCache)
	}

	utils.Info("No Redis URL provided, AI service running without cache")
	return NewAIService(connection.OPEN_API_KEY)
}
