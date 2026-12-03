package server

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net"

	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/config"
	"github.com/paroquia/agenda-paroquial/internal/database"
	"github.com/paroquia/agenda-paroquial/internal/handlers"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
	"github.com/paroquia/agenda-paroquial/internal/services"
	"github.com/paroquia/agenda-paroquial/internal/uploads"
)

func New(cfg *config.Config, migrate bool) (http.Handler, error) {
	// 1. Initialize Database
	db, err := database.Connect(cfg.DatabaseURL, migrate)
	if err != nil {
		var pgErr *pgconn.PgError
		var netErr *net.OpError
		var certErr x509.UnknownAuthorityError
		switch {
		case errors.As(err, &pgErr):
			return nil, fmt.Errorf("conexão com PostgreSQL recusada (SQLSTATE %s)", pgErr.Code)
		case errors.As(err, &certErr):
			return nil, errors.New("certificado do PostgreSQL sem autoridade reconhecida")
		case errors.As(err, &netErr):
			return nil, errors.New("conexão de rede com PostgreSQL indisponível")
		default:
			return nil, errors.New("conexão com PostgreSQL indisponível")
		}
	}
	if migrate {
		if err := db.RunMigrations("./migrations"); err != nil {
			_ = db.Close()
			return nil, errors.New("falha ao executar migrações")
		}
	}

	// 2. Initialize Repositories
	var dbConn = db.DB
	parishRepo := repository.NewParishRepository(dbConn)
	spaceRepo := repository.NewSpaceRepository(dbConn)
	peopleRepo := repository.NewPeopleRepository(dbConn)
	pastoralRepo := repository.NewPastoralRepository(dbConn)
	eventTypeRepo := repository.NewEventTypeRepository(dbConn)
	eventRepo := repository.NewEventRepository(dbConn)
	approvalRepo := repository.NewApprovalRepository(dbConn)
	reservationRepo := repository.NewReservationRepository(dbConn)
	waitlistRepo := repository.NewWaitlistRepository(dbConn)
	userRepo := repository.NewUserRepository(dbConn)
	auditRepo := repository.NewAuditRepository(dbConn)
	settingsRepo := repository.NewSettingsRepository(dbConn)
	socialRepo := repository.NewSocialRepository(dbConn)
	imageRepo := repository.NewImageRepository(dbConn)

	// 3. Initialize Services
	auditLogger := audit.NewLogger(dbConn)
	var tokenService *auth.TokenService
	var supabaseAuth *auth.SupabaseAuth
	if os.Getenv("SUPABASE_URL") != "" {
		supabaseAuth, err = auth.NewSupabaseAuth(os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_PUBLISHABLE_KEY"))
		if err != nil {
			_ = db.Close()
			return nil, errors.New("configuração de autenticação inválida")
		}
	} else if cfg.Environment == "development" && os.Getenv("ENABLE_DEV_LOGIN") == "true" {
		tokenService = auth.NewTokenService(cfg.JWTSecret)
	} else {
		_ = db.Close()
		return nil, errors.New("configure Supabase Auth antes de iniciar o serviço")
	}
	calendarService := services.NewCalendarService()
	socialService := services.NewSocialService(socialRepo, eventRepo)
	uploadService := uploads.NewUploadService(cfg.UploadDir, os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_PUBLISHABLE_KEY"))

	// 4. Initialize Handlers
	authHandler := handlers.NewAuthHandler(userRepo, tokenService, auditLogger, supabaseAuth)
	parishHandler := handlers.NewParishHandler(parishRepo, auditLogger)
	spaceHandler := handlers.NewSpaceHandler(spaceRepo, auditLogger)
	peopleHandler := handlers.NewPeopleHandler(peopleRepo, auditLogger)
	pastoralHandler := handlers.NewPastoralHandler(pastoralRepo, auditLogger)
	eventTypeHandler := handlers.NewEventTypeHandler(eventTypeRepo, auditLogger)
	eventHandler := handlers.NewEventHandler(eventRepo, calendarService, auditLogger)
	approvalHandler := handlers.NewApprovalHandler(approvalRepo, auditLogger)
	reservationHandler := handlers.NewReservationHandler(reservationRepo, auditLogger)
	waitlistHandler := handlers.NewWaitlistHandler(waitlistRepo, auditLogger)
	userHandler := handlers.NewUserHandler(userRepo, auditLogger)
	auditHandler := handlers.NewAuditHandler(auditRepo)
	settingsHandler := handlers.NewSettingsHandler(settingsRepo, auditLogger)
	socialHandler := handlers.NewSocialHandler(socialRepo, socialService, auditLogger)
	imageHandler := handlers.NewImageHandler(imageRepo, uploadService, auditLogger)
	dashboardHandler := handlers.NewDashboardHandler(dbConn)

	// 5. Setup Gin Engine
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger())
	_ = r.SetTrustedProxies(nil)
	r.Use(middleware.CORSMiddleware(cfg.AppURL))
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, (4<<20)+(64<<10))
		c.Next()
	})

	// Static files for uploaded images
	// Public disk serving disabled until persistent storage and visibility checks are implemented.

	// Health Check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":      "ok",
			"app":         "agenda-paroquial",
			"time":        "America/Sao_Paulo",
			"environment": cfg.Environment,
		})
	})

	api := r.Group("/api/v1")
	{
		// Authentication Routes
		authGroup := api.Group("/auth")
		{
			// Login de desenvolvimento nunca é registrado em produção.
			if tokenService != nil && supabaseAuth == nil {
				authGroup.POST("/dev-login", authHandler.DevLogin)
			}
			authGroup.POST("/login", authHandler.LoginPassword)
			authGroup.POST("/recuperar-senha", authHandler.RequestPasswordRecovery)
			authGroup.POST("/definir-senha", authHandler.SetPassword)
			authGroup.POST("/logout", middleware.RequireAuth(tokenService, supabaseAuth, userRepo), authHandler.Logout)
			authGroup.GET("/me", middleware.RequireAuth(tokenService, supabaseAuth, userRepo), authHandler.GetMe)
		}

		// Public Routes (Accessible without login - Section 13)
		public := api.Group("/public")
		{
			public.GET("/parish", parishHandler.GetParish)
			public.GET("/communities", parishHandler.ListCommunities)
			public.GET("/communities/:id", parishHandler.GetCommunity)
			public.GET("/pastorals", pastoralHandler.ListPastorals)
			public.GET("/pastorals/:id", pastoralHandler.GetPastoral)
			public.GET("/event-types", eventTypeHandler.ListEventTypes)
			public.GET("/events", eventHandler.ListPublicEvents)
			public.GET("/events/:id", eventHandler.GetEventByID)
			public.GET("/events/:id/google-calendar", eventHandler.GetGoogleCalendarURL)
			public.GET("/events/:id/ics", eventHandler.DownloadICS)
			public.GET("/spaces", spaceHandler.ListSpaces)
			// Public gallery disabled until per-entity visibility is implemented.
		}

		// Authenticated Routes (Requires Bearer token)
		authed := api.Group("")
		authed.Use(middleware.RequireAuth(tokenService, supabaseAuth, userRepo))
		{
			// Dashboard Metrics
			authed.GET("/dashboard/metrics", middleware.RequireAdmin(), dashboardHandler.GetMetrics)

			// Events (Coordinators, Substitutes, Admins)
			eventsGroup := authed.Group("/events")
			eventsGroup.Use(middleware.RequireAdmin())
			{
				eventsGroup.GET("", eventHandler.ListAdminEvents)
				eventsGroup.POST("", eventHandler.CreateEvent)
				eventsGroup.PUT("/:id", eventHandler.UpdateEvent)
				eventsGroup.POST("/:id/duplicate", eventHandler.DuplicateForNextYear)
			}

			// Approvals (Admin Only - Section 8)
			approvalsGroup := authed.Group("/approvals")
			approvalsGroup.Use(middleware.RequireAdmin())
			{
				approvalsGroup.GET("/pending", approvalHandler.ListPendingApprovals)
				approvalsGroup.POST("/:id/review", approvalHandler.ProcessApproval)
				approvalsGroup.GET("/:id/history", approvalHandler.GetApprovalHistory)
			}

			// Spaces & Reservations (Section 10, 11)
			reservationsGroup := authed.Group("/reservations")
			reservationsGroup.Use(middleware.RequireAdmin())
			{
				reservationsGroup.GET("", reservationHandler.ListReservations)
				reservationsGroup.POST("", reservationHandler.CreateReservation)
				reservationsGroup.DELETE("/:id", reservationHandler.CancelReservation)
			}

			// Space Waitlist (Section 12)
			waitlistGroup := authed.Group("/waitlist")
			waitlistGroup.Use(middleware.RequireAdmin())
			{
				waitlistGroup.GET("", waitlistHandler.ListWaitlist)
				waitlistGroup.POST("", waitlistHandler.AddToWaitlist)
				waitlistGroup.POST("/:id/confirm", waitlistHandler.ConfirmWaitlistSlot)
			}

			// People Registry (Cadastro Único - Section 4)
			peopleGroup := authed.Group("/people")
			peopleGroup.Use(middleware.RequireAdmin())
			{
				peopleGroup.GET("/search", peopleHandler.SearchPeople)
				peopleGroup.GET("/:id", peopleHandler.GetPerson)
				peopleGroup.POST("", peopleHandler.CreatePerson)
				peopleGroup.PUT("/:id", peopleHandler.UpdatePerson)
				peopleGroup.GET("/:id/history", peopleHandler.GetPastoralHistory)
			}

			// Pastorals (Section 5)
			pastoralsGroup := authed.Group("/pastorals")
			pastoralsGroup.Use(middleware.RequireRole(models.RoleCoordinator, models.RoleSubstitute))
			{
				pastoralsGroup.GET("/reports", middleware.RequireAdmin(), pastoralHandler.GetReports)
				pastoralsGroup.GET("/:id/members", pastoralHandler.ListMembers)
				pastoralsGroup.POST("/:id/members", pastoralHandler.AddMember)
				pastoralsGroup.DELETE("/:id/members/:person_id", pastoralHandler.RemoveMember)
				pastoralsGroup.POST("", middleware.RequireAdmin(), pastoralHandler.CreatePastoral)
				pastoralsGroup.PUT("/:id", middleware.RequireAdmin(), pastoralHandler.UpdatePastoral)
			}

			// Spaces Management (Section 10)
			spacesGroup := authed.Group("/spaces")
			spacesGroup.Use(middleware.RequireAdmin())
			{
				spacesGroup.POST("", spaceHandler.CreateSpace)
				spacesGroup.PUT("/:id", spaceHandler.UpdateSpace)
			}

			// Parish & Communities Admin (Section 2)
			adminParish := authed.Group("/parish")
			adminParish.Use(middleware.RequireAdmin())
			{
				adminParish.PUT("", parishHandler.UpdateParish)
				adminParish.POST("/communities", parishHandler.CreateCommunity)
				adminParish.PUT("/communities/:id", parishHandler.UpdateCommunity)
			}

			// Event Types Configuration (Admin only - Section 6)
			typesGroup := authed.Group("/event-types")
			typesGroup.Use(middleware.RequireAdmin())
			{
				typesGroup.PUT("/:id", eventTypeHandler.UpdateEventType)
			}

			// User Roles Management (Admin only - Section 3)
			usersGroup := authed.Group("/users")
			usersGroup.Use(middleware.RequireAdmin())
			{
				usersGroup.GET("", userHandler.ListUsers)
				usersGroup.PUT("/:id/role", userHandler.UpdateUserRole)
			}

			// Immutable Centralized Audit Log Viewer (Admin only - Section 17)
			auditGroup := authed.Group("/audit-logs")
			auditGroup.Use(middleware.RequireAdmin())
			{
				auditGroup.GET("", auditHandler.ListAuditLogs)
			}

			// System Settings (Admin only - Section 19)
			settingsGroup := authed.Group("/settings")
			settingsGroup.Use(middleware.RequireAdmin())
			{
				settingsGroup.GET("", settingsHandler.GetAllSettings)
				settingsGroup.PUT("/:key", settingsHandler.UpdateSetting)
			}

			// Social Media Integration (Section 15)
			socialGroup := authed.Group("/social")
			socialGroup.Use(middleware.RequireAdmin())
			{
				socialGroup.GET("/accounts", socialHandler.ListAccounts)
				socialGroup.POST("/accounts", socialHandler.CreateAccount)
				socialGroup.POST("/publish", socialHandler.PublishEvent)
				socialGroup.GET("/publications/:event_id", socialHandler.ListPublications)
			}

			// Gallery and Image Management (Section 16)
			imagesGroup := authed.Group("/images")
			imagesGroup.Use(middleware.RequireAdmin())
			{
				imagesGroup.GET("", imageHandler.ListImages)
				imagesGroup.GET("/:id/file", imageHandler.GetImageFile)
				imagesGroup.POST("/upload", imageHandler.UploadImage)
				imagesGroup.PUT("/:id/main", imageHandler.SetMainImage)
				imagesGroup.DELETE("/:id", imageHandler.DeleteImage)
			}
		}
	}

	return r, nil
}
