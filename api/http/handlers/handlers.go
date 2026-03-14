package handlers

import (
	"context"
	"fmt"
	"time"
	"github.com/gorilla/mux"
	"github.com/govnet-pdpo/pdpo-core-api/api/http/middleware"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/accounts"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/adequacy_assessment"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"
	applicationqueue "github.com/govnet-pdpo/pdpo-core-api/internal/app/application_queue"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"
	audit "github.com/govnet-pdpo/pdpo-core-api/internal/app/audits"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/billing"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/breach"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/certification"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/complaints"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/compliance"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/configurations"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/dashboard"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/deregistration"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/dpia"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/information_centers"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/investigations"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/media"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/news"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/payments"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/registration"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/registry"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/remedial_action"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/tracking"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/user"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpEncoders"
	"go.uber.org/zap"
)

type Handler struct {
	AttachmentsService        attachments.AttachmentServiceImpl
	BillingService            billing.BillingServiceImpl
	RegistrationService       registration.RegistrationServiceImpl
	ConfigurationsService     configurations.ServiceImp
	ComplianceService         compliance.ComplianceServiceImpl
	PaymentsService           payments.PaymentServiceImpl
	RegistryService           registry.RegistryServiceImpl
	InformationCenterService  information_centers.ServiceImp
	UserService               user.UserServiceImpl
	NewsService               news.ServiceImp
	AccountService            accounts.AccountServiceImpl
	TrackingService           tracking.TrackingServiceImpl
	ApplicationQueueService   applicationqueue.ApplicationQueueServiceImpl
	ComplaintService          complaints.ComplaintsServiceImpl
	BreachService             breach.BreachServiceImpl
	RemedialActionPlanService remedial_action.RemedialActionPlanServiceImpl
	ApplicationService        application.ApplicationServiceImpl
	DeRegistrationService     deregistration.DeRegistrationServiceImpl
	CertificationService      certification.CertificationServiceImpl
	DpiaService               dpia.DpiaServiceImpl
	DashboardService          dashboard.DashboardServiceImp
	AdequacyAssessmentService adequacy_assessment.AdequacyAssessmentServiceImpl
	AuditService              audit.AuditServiceImpl
	InvestigationService      investigations.InvestigationServiceImpl
	MediaService              media.ServiceImp
}

func NewHandler(ctx context.Context, db *sql.SqlDB, logger *zap.Logger, config *config.Config, router *mux.Router, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) {
	docfy := external.NewDocfyService(config.App.Docfy.BaseUrl)
	notify := external.NewNotificationClient(config.App.Notify.BaseUrl)
	applicationService := application.NewApplicationServiceImpl(db, config)
	addressService := addresses.NewAddressServiceImpl(config)
	attachmentService := attachments.NewAttachmentServiceImpl(db, config)
	uraOldService := external.NewURAOldClient(config, logger)

	riverClient, err := applicationqueue.InitRiver(ctx, config, db, docfy, notify, addressService)
	if err != nil {
		fmt.Println(err)
		fmt.Println("River queue unavailable; async jobs will be skipped")
		logger.Debug("River queue unavailable; async jobs will be skipped", zap.Error(err))
	}
	handler := &Handler{
		AttachmentsService:        attachmentService,
		ApplicationService:        applicationService,
		BillingService:            billing.NewBillingServiceImpl(db, config),
		RegistryService:           registry.NewRegistryServiceImpl(db, config, logger, applicationService),
		ComplianceService:         compliance.NewComplianceServiceImpl(db, config, applicationService, docfy, notify),
		RegistrationService:       registration.NewRegistrationServiceImpl(db, config, applicationService, addressService, attachmentService, docfy),
		ConfigurationsService:     configurations.NewConfigurationsServiceImpl(db, config),
		PaymentsService:           payments.NewPaymentServiceImpl(db, config, uraOldService, logger),
		UserService:               user.NewUserServiceImpl(db, config),
		InformationCenterService:  information_centers.NewInformationCentersServiceImpl(db, config),
		NewsService:               news.NewNewsServiceImpl(db, config),
		AccountService:            accounts.NewAccountServiceImpl(db, config),
		TrackingService:           tracking.NewTrackingServiceImpl(db, config, logger),
		ApplicationQueueService:   applicationqueue.NewApplicationQueueServiceServiceImpl(db, config, docfy, notify, addressService, riverClient),
		ComplaintService:          complaints.NewComplaintsServiceImpl(db, config, addressService, applicationService, docfy, notify, attachmentService),
		BreachService:             breach.NewBreachServiceImpl(db, config, docfy, notify, applicationService, attachmentService),
		RemedialActionPlanService: remedial_action.NewRemedialActionPlanServiceImpl(db, config, applicationService, docfy, notify),
		DeRegistrationService:     deregistration.NewDeRegistrationServiceImpl(db, config, applicationService, docfy, notify),
		CertificationService:      certification.NewCertificationServiceImpl(db, config, applicationService, docfy, notify),
		DpiaService:               dpia.NewDpiaServiceImpl(db, config, applicationService, attachmentService),
		DashboardService:          dashboard.NewDashboardServiceImpl(db, config),
		AuditService:              audit.NewAuditServiceImpl(db, config, applicationService, docfy, notify),
		AdequacyAssessmentService: adequacy_assessment.NewAdequacyAssessmentServiceImpl(db, config, applicationService, attachmentService),
		InvestigationService:      investigations.NewInvestigationServiceImpl(db, config),
		MediaService:              media.NewMediaServiceImpl(db, config),
	}
	handler._initRoutines(ctx, db, logger, config, handler.PaymentsService)
	handler._initRoutes(router, _transport, authorize)
}

func (h *Handler) _initRoutes(router *mux.Router, _transport httpEncoders.Transporter, authorize middleware.WithAuthorization) {
	// init routes
	application.InitializeRoutes(router, h.ApplicationService, _transport, authorize)
	attachments.InitializeRoutes(router, h.AttachmentsService, _transport, authorize)
	compliance.InitializeRoutes(router, h.ComplianceService, _transport, authorize)
	dashboard.InitializeRoutes(router, h.DashboardService, _transport, authorize)
	registration.InitializeRoutes(router, h.RegistrationService, _transport, authorize)
	configurations.InitializeRoutes(router, h.ConfigurationsService, _transport, authorize)
	payments.InitializeRoutes(router, h.PaymentsService, _transport, authorize)
	registry.InitializeRoutes(router, h.RegistryService, _transport, authorize)
	user.InitializeRoutes(router, h.UserService, _transport, authorize)
	information_centers.InitializeRoutes(router, h.InformationCenterService, _transport, authorize)
	news.InitializeRoutes(router, h.NewsService, _transport, authorize)
	accounts.InitializeRoutes(router, h.AccountService, _transport, authorize)
	tracking.InitializeRoutes(router, h.TrackingService, _transport, authorize)
	applicationqueue.InitializeRoutes(router, h.ApplicationQueueService, _transport, authorize)
	complaints.InitializeRoutes(router, h.ComplaintService, _transport, authorize)
	breach.InitializeRoutes(router, h.BreachService, _transport, authorize)
	remedial_action.InitializeRoutes(router, h.RemedialActionPlanService, _transport, authorize)
	deregistration.InitializeRoutes(router, h.DeRegistrationService, _transport, authorize)
	certification.InitializeRoutes(router, h.CertificationService, _transport, authorize)
	dpia.InitializeRoutes(router, h.DpiaService, _transport, authorize)
	adequacy_assessment.InitializeRoutes(router, h.AdequacyAssessmentService, _transport, authorize)
	audit.InitializeRoutes(router, h.AuditService, _transport, authorize)
	investigations.InitializeRoutes(router, h.InvestigationService, _transport, authorize)
	media.InitializeRoutes(router, h.MediaService, _transport, authorize)
	billing.InitializeRoutes(router, h.BillingService, _transport, authorize)
}

func (h *Handler) _initRoutines(ctx context.Context, db *sql.SqlDB, logger *zap.Logger, config *config.Config, paymentService payments.PaymentServiceImpl) {
	paymentsRoutine := payments.NewPaymentRoutine(db, config, logger, paymentService)
	go paymentsRoutine.StartRoutines()

	interval := time.Duration(12) * time.Hour 
	batchSize := 100
	go paymentService.StartBankPaymentCron(ctx, batchSize, interval)

}
