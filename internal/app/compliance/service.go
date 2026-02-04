package compliance

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"

	"github.com/jackc/pgtype"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/pkg/errors"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
)

type ComplianceServiceImpl interface {
	SaveCompliance(ctx context.Context, request ComplianceInitRequest) (string, pkgError.Error)
	SavePdpoRegistrationDetails(ctx context.Context, request CompliancePdpoRegistration) (string, pkgError.Error)
	SaveLeadershipAndOversight(ctx context.Context, request ComplianceLeadershipAndOversightRequest) (string, pkgError.Error)
	SavePolicies(ctx context.Context, request ComplianceNoticesPolicyProcedureRequest) (string, pkgError.Error)
	SaveTrainingAwareness(ctx context.Context, request ComplianceTrainingAwarenessRequest) (string, pkgError.Error)
	SaveComplaints(ctx context.Context, request ComplianceComplaintRequest) (string, pkgError.Error)
	SaveBreaches(ctx context.Context, request ComplianceBreachRequest) (string, pkgError.Error)
	SaveImpactAssessment(ctx context.Context, request ComplianceImpactAssessmentRequest) (string, pkgError.Error)
	SaveAudit(ctx context.Context, request ComplianceAuditRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request ComplianceAttachmentsRequest) (string, pkgError.Error)
	SaveDeclaration(ctx context.Context, request DeclarationRequest) (string, pkgError.Error)
	SubmitCompliance(ctx context.Context, request SubmitComplianceRequest) (string, pkgError.Error)

	GetCompliance(ctx context.Context, request httpRequests.PagedRequest) (ComplianceResponse, pkgError.Error)
	GetPdpoRegistrationDetails(ctx context.Context, request httpRequests.PagedRequest) (CompliancePdpoRegistration, pkgError.Error)
	GetLeadershipAndOversight(ctx context.Context, request httpRequests.PagedRequest) (ComplianceLeadershipAndOversightResponse, pkgError.Error)
	GetPolicies(ctx context.Context, request httpRequests.PagedRequest) (ComplianceNoticesPolicyProcedureResponse, pkgError.Error)
	GetTrainingAwareness(ctx context.Context, request httpRequests.PagedRequest) (ComplianceTrainingAwarenessResponse, pkgError.Error)
	GetComplaints(ctx context.Context, request httpRequests.PagedRequest) (ComplianceComplaintResponse, pkgError.Error)
	GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (ComplianceBreachResponse, pkgError.Error)
	GetImpactAssessment(ctx context.Context, request httpRequests.PagedRequest) (ComplianceImpactAssessmentResponse, pkgError.Error)
	GetAudit(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAuditResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAttachmentsResponse, pkgError.Error)
	GetDeclaration(ctx context.Context, request httpRequests.PagedRequest) (DeclarationResponse, pkgError.Error)

	GetCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
}

func NewComplianceServiceImpl(db *internalSql.SqlDB, config *config.Config, applicationService application.ApplicationServiceImpl, docfyService external.DocfyService, notificationClient external.NotificationClient) ComplianceServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
		applicationService: applicationService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
	applicationService application.ApplicationServiceImpl
}

func (s service) GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return "", pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	audit, err := s.GetAudit(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	auditDetails := make([]map[string]string, 0)
	for _, cty := range audit.AuditDetails {
		auditDetails = append(auditDetails, map[string]string{
			"Category":          cty.CategoryName,
			"Type":              string(cty.CategoryType),
			"Count":             strconv.FormatInt(cty.NumberOfAudits, 10),
			"ImplementationPct": fmt.Sprintf("%s%%", strconv.FormatInt(cty.ImplementationPercentage, 10)),
		})
	}

	breaches, err := s.GetBreaches(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	breachDetails := make([]map[string]string, 0)
	for _, brc := range breaches.BreachDetails {
		breachDetails = append(breachDetails, map[string]string{
			"ResolvedCount": strconv.FormatInt(brc.ResolvedCount, 10),
			"PendingCount":  strconv.FormatInt(brc.PendingCount, 10),
			"Count":         strconv.FormatInt(brc.NumberOfBreaches, 10),
			"Type":          brc.BreachTypeName,
			"Year":          strconv.FormatInt(brc.BreachYear, 10),
		})
	}

	complaints, err := s.GetComplaints(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Could not find compliant"), request)
	}

	compliantDetails := make([]map[string]string, 0)
	for _, cp := range complaints.ComplaintDetails {
		compliantDetails = append(compliantDetails, map[string]string{
			"Count":         strconv.FormatInt(cp.TotalComplaints, 10),
			"PendingCount":  strconv.FormatInt(cp.PendingCount, 10),
			"ResolvedCount": strconv.FormatInt(cp.ResolvedCount, 10),
			"Nature":        cp.NatureOfComplaint,
		})
	}

	impactAssessment, err := s.GetImpactAssessment(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Could not find impact assessment"), request)
	}

	assessmentDetails := make([]map[string]string, 0)
	for _, ia := range impactAssessment.AssessmentDetails {
		assessmentDetails = append(assessmentDetails, map[string]string{
			"ConclusionDate": ia.AssessmentConclusionDate,
			"DataActivity":   ia.DataActivity,
		})
	}

	declaration, err := s.GetDeclaration(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("No declaration"), request)
	}

	policies, err := s.GetPolicies(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("No policies"), request)
	}

	policyDetails := make([]map[string]string, 0)
	for _, pcy := range policies.Policies {
		policyDetails = append(policyDetails, map[string]string{
			"ReviewDate":         pcy.ReviewDate,
			"PolicyTitle":        pcy.PolicyTitle,
			"ApprovalDate":       pcy.ApprovalDate,
			"PolicyFilename":     pcy.PolicyFileName,
			"TrainingsConducted": strconv.FormatInt(pcy.TrainingsConducted, 10),
		})
	}

	leadership, err := s.GetLeadershipAndOversight(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("No leadership"), request)
	}
	teamMembers := make([]map[string]string, 0)
	for _, tm := range leadership.TeamMembers {
		teamMembers = append(teamMembers, map[string]string{
			"Name":     tm.Name,
			"Position": tm.Position,
		})
	}

	awareness, err := s.GetTrainingAwareness(ctx, request)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("No training awareness"), request)
	}

	thirdParty := make([]map[string]string, 0)
	for _, tpy := range awareness.ThirdPartyTrainingsConducted {
		thirdParty = append(thirdParty, map[string]string{
			"ThirdPartyName":    tpy.ThirdPartyName,
			"TotalToTrain":      strconv.FormatInt(tpy.TotalToTrain, 10),
			"CompletedTraining": strconv.FormatInt(tpy.CompletedTraining, 10),
		})
	}

	staffTrainings := make([]map[string]string, 0)
	for _, str := range awareness.StaffTrainingsConducted {

		staffTrainings = append(staffTrainings, map[string]string{
			"Department":             str.Department,
			"TotalStaffToTrain":      strconv.FormatInt(str.TotalStaffToTrain, 10),
			"StaffCompletedTraining": strconv.FormatInt(str.StaffCompletedTraining, 10),
		})
	}

	dpoTrainings := make([]map[string]string, 0)
	for _, dpo := range awareness.TrainingsAttended {
		dpoTrainings = append(dpoTrainings, map[string]string{
			"ConductedBy":   dpo.ConductedBy,
			"TrainingDate":  dpo.TrainingDate,
			"TrainingTitle": dpo.TrainingTitle,
		})
	}

	registry, err := s.db.GetRegistryEntityById(ctx, compliance.RegistryID)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Registry for tracking number not found"), request)
	}

	categories, err := utils.JSONBToStringSlice(registry.Category)
	if err != nil {
		return "", pkgError.ValidationError[any](err, nil)
	}

	body := map[string]interface{}{
		"Overview":    compliance.Overview,
		"ReportYear":  compliance.ReportYear,
		"ReportMonth": compliance.ReportMonth,
		"Conclusion":  utils.SQLNullStringToString(compliance.ConclusionText),
		"Audits": map[string]interface{}{
			"List":                auditDetails,
			"ConductedAudits":     audit.ConductedAudits,
			"ImplementedMeasures": audit.ImplementedMeasures,
			"KeyFindingsSummary":  audit.KeyFindingsSummary,
		},
		"Breaches": map[string]interface{}{
			"SufferedBreaches":              breaches.SufferedBreaches,
			"List":                          breachDetails,
			"PreventiveMeasuresImplemented": breaches.PreventiveMeasuresImplemented,
			"FrequentCauseDescription":      breaches.FrequentCauseDescription,
		},
		"Complaints": map[string]interface{}{
			"ReceivedCompliant":          complaints.ReceivedComplaints,
			"List":                       compliantDetails,
			"PreventiveMeasures":         complaints.PreventiveMeasures,
			"CommonCompliantDescription": complaints.CommonComplaintDescription,
		},

		"Assessment": map[string]interface{}{
			"List":                       assessmentDetails,
			"ConductedAssessments":       impactAssessment.ConductedAssessments,
			"ImplementedMeasures":        impactAssessment.ImplementedMeasures,
			"KeyFindingsRecommendations": impactAssessment.KeyFindingsRecommendations,
		},
		"Declaration": map[string]string{
			"DeclarantName":         declaration.DeclarantName,
			"PersonSubmittingName":  declaration.PersonSubmittingName,
			"PersonSubmittingTitle": declaration.PersonSubmittingTitle,
			"DateSubmitted":         declaration.DateSubmitted,
		},
		"Leadership": map[string]interface{}{
			"ReportingLine":                    leadership.ReportingLine,
			"HasPerformanceAppraisal":          leadership.HasPerformanceAppraisal,
			"HasSeniorManagementAccess":        leadership.HasSeniorManagementAccess,
			"HasJobDescription":                leadership.HasJobDescription,
			"AllocatedResources":               leadership.AllocatedResources,
			"SeniorManagementMeetingFrequency": leadership.SeniorManagementMeetingFrequency,
			"TeamMembers":                      teamMembers,
		},
		"Policies": map[string]interface{}{
			"PoliciesAvailableToStaff":  policies.PoliciesAvailableToStaff,
			"PolicyCommunicationMethod": policies.PolicyCommunicationMethod,
			"List":                      policyDetails,
		},
		"Registration": map[string]interface{}{
			"Changes": []string{
				"The organisation has a new physical address located at Lugogo Bypass, Kampala Uganda.",
				"The organisation’s nature of business was expanded to include cross-border data processing for remittance services.",
			},
			"HasChanges": true,
			"RenewalStatus": map[string]interface{}{
				"OrganizationName":   registry,
				"Date":               registry.CreatedAt.Format(time.DateTime),
				"RegistrationNumber": registry.RegistrationNumber,
				"DateOfRenewal":      registry.CreatedAt.Format(time.DateTime),
				"Categories":         categories,
			},
		},
		"Awareness": map[string]interface{}{
			"DPOTrainings":        dpoTrainings,
			"PrivacyDayReport":    awareness.PrivacyDayReport,
			"StaffTrainings":      staffTrainings,
			"ThirdPartyTrainings": thirdParty,
		},
	}
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "ANNUAL_COMPLIANCE_REPORT", request.TrackingNumber, body)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return fileName, nil
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (ComplianceResponse, error) {

	item, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if item.ApplicationStatus != utils.ApplicationStatusDraft && item.ApplicationStatus != utils.ApplicationStatusQueried {
		return ComplianceResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update '%s' while the application status is: '%s'", trackingNumber, item.ApplicationStatus)), nil)
	}

	return ComplianceResponse{
		ID:             item.ID,
		Name:           item.Name,
		Email:          item.Email,
		ReportMonth:    item.ReportMonth,
		ReportYear:     item.ReportYear,
		Overview:       item.Overview,
		Filename:       utils.SQLNullStringToString(item.Filename),
		ConclusionText: utils.SQLNullStringToString(item.ConclusionText),
		Phone:          item.Phone,
		CreatedAt:      item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:      item.ApplicationUpdatedAt.Format(time.DateOnly),
		Status:         item.ApplicationStatus,
		TrackingNumber: item.TrackingNumber,
		ApplicationId:  item.ApplicationID,
	}, nil
}

func (s service) SaveCompliance(ctx context.Context, request ComplianceInitRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	var app db.Application
	if request.TrackingNumber == "" {
		app, err = s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeCOMPLIANCE, "CM")
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
	} else {
		app, err = s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}

	}

	registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	_, err = s.db.UpsertCompliance(ctx, db.UpsertComplianceParams{
		ApplicationID: app.ID,
		RegistryID:    registry.ID,
		ReportMonth:   request.ReportMonth,
		ReportYear:    request.ReportYear,
		Overview:      request.Overview,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return app.TrackingNumber, nil
}

func (s service) SavePdpoRegistrationDetails(ctx context.Context, request CompliancePdpoRegistration) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	changes, err := json.Marshal(request.ChangesMade)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = s.db.UpsertCompliancePdpoRegistration(ctx, db.UpsertCompliancePdpoRegistrationParams{
		ComplianceID: compliance.ID,
		StartDate:    utils.StringToTime(request.StartDate),
		ExpiryDate:   utils.StringToTime(request.ExpiryDate),
		ChangesMade:  utils.ByteArrayToJsonB(changes),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveLeadershipAndOversight(ctx context.Context, request ComplianceLeadershipAndOversightRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	complianceResponse, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert main oversight record
	oversight, txErr := qtx.UpsertComplianceLeadershipAndOversight(ctx, db.UpsertComplianceLeadershipAndOversightParams{
		ComplianceID:                     complianceResponse.ID,
		ReportingLine:                    request.ReportingLine,
		HasSeniorManagementAccess:        request.HasSeniorManagementAccess,
		HasJobDescription:                request.HasJobDescription,
		JobDescriptionFilename:           utils.StringToNullString(request.JobDescriptionFilename),
		HasPerformanceAppraisal:          request.HasPerformanceAppraisal,
		PerformanceAppraisalFilename:     utils.StringToNullString(request.PerformanceAppraisalFilename),
		SeniorManagementMeetingFrequency: db.SeniorManagementMeetingFrequencyType(request.SeniorManagementMeetingFrequency),
		AllocatedResources:               utils.StringToNullString(request.AllocatedResources),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	// Delete existing team members only if we have new ones or want to clear
	if len(request.TeamMembers) > 0 {
		txErr = qtx.DeleteComplianceLeadershipTeamMembers(ctx, oversight.ID)
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}

		// Insert new team members
		for _, member := range request.TeamMembers {
			// Validate team member data
			if strings.TrimSpace(member.Name) == "" || strings.TrimSpace(member.Position) == "" {
				txErr = errors.New("team member name and position cannot be empty")
				return "", pkgError.ValidationError[any](txErr, request)
			}

			_, txErr = qtx.AddComplianceLeadershipTeamMember(ctx, db.AddComplianceLeadershipTeamMemberParams{
				ComplianceLaoID: oversight.ID,
				Name:            strings.TrimSpace(member.Name),
				Position:        strings.TrimSpace(member.Position),
			})
			if txErr != nil {
				return "", pkgError.SQLError[any](txErr, request)
			}
		}
	} else {
		// Optional: Delete all team members if the list is empty
		// If you want to keep existing members when list is empty, remove this
		txErr = qtx.DeleteComplianceLeadershipTeamMembers(ctx, oversight.ID)
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	// Clear txErr to prevent rollback in defer
	txErr = nil
	return request.TrackingNumber, nil
}

func (s service) SavePolicies(ctx context.Context, request ComplianceNoticesPolicyProcedureRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert main compliancePolicy record
	compliancePolicy, txErr := qtx.UpsertCompliancePolicy(ctx, db.UpsertCompliancePolicyParams{
		ComplianceID:              compliance.ID,
		PoliciesAvailableToStaff:  request.PoliciesAvailableToStaff,
		PolicyCommunicationMethod: utils.StringToNullString(request.PolicyCommunicationMethod),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	// Delete existing team members only if we have new ones or want to clear
	if len(request.Policies) > 0 {
		txErr = qtx.DeleteCompliancePolicyDetails(ctx, compliancePolicy.ID)
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}

		// Insert new team members
		for _, policy := range request.Policies {
			// Validate team policy data
			if strings.TrimSpace(policy.PolicyTitle) == "" {
				txErr = errors.New("Policy title cannot be empty")
				return "", pkgError.ValidationError[any](txErr, request)
			}

			_, txErr = qtx.AddCompliancePolicyDetail(ctx, db.AddCompliancePolicyDetailParams{
				CompliancePolicyID: compliancePolicy.ID,
				PolicyTitle:        policy.PolicyTitle,
				IsSelected:         policy.IsSelected,
				TrainingsConducted: policy.TrainingsConducted,
				ApprovalDate:       utils.StringToTime(policy.ApprovalDate),
				ReviewDate:         utils.StringToTime(policy.ReviewDate),
				Filename:           utils.StringToNullString(policy.PolicyFileName),
				Attachments:        utils.StringSliceToJsonB(policy.Attachments),
			})
			if txErr != nil {
				return "", pkgError.SQLError[any](txErr, request)
			}
		}
	} else {
		// Optional: Delete all team members if the list is empty
		// If you want to keep existing members when list is empty, remove this
		txErr = qtx.DeleteCompliancePolicyDetails(ctx, compliancePolicy.ID)
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	// Clear txErr to prevent rollback in defer
	txErr = nil
	return request.TrackingNumber, nil
}

func (s service) SaveTrainingAwareness(ctx context.Context, request ComplianceTrainingAwarenessRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert main trainingAwareness record
	trainingAwareness, txErr := qtx.UpsertTrainingAwareness(ctx, db.UpsertTrainingAwarenessParams{
		ComplianceID:             compliance.ID,
		PrivacyDayReport:         request.PrivacyDayReport,
		PrivacyDayReportFilename: request.PrivacyDayReportFilename,
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	txErr = qtx.DeleteDPOTrainingsAttendedByTrainingAwarenessID(ctx, trainingAwareness.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	for position, trainingAttended := range request.TrainingsAttended {
		// Validate team trainingAttended data
		if strings.TrimSpace(trainingAttended.TrainingTitle) == "" {
			txErr = errors.Errorf("Training title at position %d cannot be empty", position)
			return "", pkgError.ValidationError[any](txErr, request)
		}

		_, txErr = qtx.AddDPOTrainingAttended(ctx, db.AddDPOTrainingAttendedParams{
			TrainingAwarenessID: trainingAwareness.ID,
			TrainingTitle:       trainingAttended.TrainingTitle,
			TrainingDate:        utils.StringToTime(trainingAttended.TrainingDate),
			ConductedBy:         trainingAttended.ConductedBy,
			EvidencePath:        utils.StringToNullString(trainingAttended.EvidencePath),
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	txErr = qtx.DeleteStaffTrainingsConductedByTrainingAwarenessID(ctx, trainingAwareness.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}
	for position, trainingConducted := range request.StaffTrainingsConducted {
		// Validate team trainingAttended data
		if strings.TrimSpace(trainingConducted.Department) == "" {
			txErr = errors.Errorf("Department at position %d cannot be empty", position)
			return "", pkgError.ValidationError[any](txErr, request)
		}

		if trainingConducted.StaffCompletedTraining > trainingConducted.TotalStaffToTrain {
			txErr = errors.Errorf("Total staff completed training at position %d cannot be greater than total staff to train", position)
			return "", pkgError.ValidationError[any](txErr, request)
		}

		_, txErr = qtx.AddStaffTrainingConducted(ctx, db.AddStaffTrainingConductedParams{
			TrainingAwarenessID:    trainingAwareness.ID,
			Department:             trainingConducted.Department,
			TotalStaffToTrain:      trainingConducted.TotalStaffToTrain,
			StaffCompletedTraining: trainingConducted.StaffCompletedTraining,
			EvidencePath:           utils.StringToNullString(trainingConducted.EvidencePath),
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}
	txErr = qtx.DeleteThirdPartyTrainingsConductedByTrainingAwarenessID(ctx, trainingAwareness.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}
	for position, trainingConducted := range request.ThirdPartyTrainingsConducted {
		// Validate team trainingAttended data
		if strings.TrimSpace(trainingConducted.ThirdPartyName) == "" {
			txErr = errors.Errorf("Party name at position %d cannot be empty", position)
			return "", pkgError.ValidationError[any](txErr, request)
		}

		_, txErr = qtx.AddThirdPartyTraining(ctx, db.AddThirdPartyTrainingParams{
			TrainingAwarenessID: trainingAwareness.ID,
			ThirdPartyName:      trainingConducted.ThirdPartyName,
			TotalToTrain:        trainingConducted.TotalToTrain,
			CompletedTraining:   trainingConducted.CompletedTraining,
			EvidencePath:        utils.StringToNullString(trainingConducted.EvidencePath),
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}
	return request.TrackingNumber, nil
}

func (s service) SaveComplaints(ctx context.Context, request ComplianceComplaintRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert main trainingAwareness record
	complaint, txErr := qtx.UpsertComplianceComplaint(ctx, db.UpsertComplianceComplaintParams{
		ComplianceID:               compliance.ID,
		ReceivedComplaints:         request.ReceivedComplaints,
		CommonComplaintDescription: utils.StringToNullString(request.CommonComplaintDescription),
		PreventiveMeasures:         utils.StringToNullString(request.PreventiveMeasures),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	txErr = qtx.DeleteAllComplaintDetails(ctx, complaint.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	for position, complaintDetail := range request.ComplaintDetails {
		// Validate team trainingAttended data
		if strings.TrimSpace(complaintDetail.NatureOfComplaint) == "" {
			txErr = errors.Errorf("Nature of complaint at position %d cannot be empty", position)
			return "", pkgError.ValidationError[any](txErr, request)
		}
		if complaintDetail.TotalComplaints != (complaintDetail.ResolvedCount + complaintDetail.PendingCount) {
			txErr = errors.Errorf("Total complaints at position %d is not equal to resolved plus pending complaints", position)
			return "", pkgError.ValidationError[any](txErr, request)
		}

		_, txErr = qtx.AddComplaintDetail(ctx, db.AddComplaintDetailParams{
			ComplaintsID:      complaint.ID,
			NatureOfComplaint: complaintDetail.NatureOfComplaint,
			TotalComplaints:   complaintDetail.TotalComplaints,
			ResolvedCount:     complaintDetail.ResolvedCount,
			PendingCount:      complaintDetail.PendingCount,
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	return request.TrackingNumber, nil
}

func (s service) SaveBreaches(ctx context.Context, request ComplianceBreachRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert compliance breach
	breach, txErr := qtx.UpsertComplianceBreach(ctx, db.UpsertComplianceBreachParams{
		ComplianceID:                  compliance.ID,
		SufferedBreaches:              request.SufferedBreaches,
		FrequentCauseDescription:      utils.StringToNullString(request.FrequentCauseDescription),
		PreventiveMeasuresImplemented: utils.StringToNullString(request.PreventiveMeasuresImplemented),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	txErr = qtx.DeleteAllBreachDetails(ctx, breach.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	for position, breachDetail := range request.BreachDetails {
		// Validate team trainingAttended data
		breachTypeId := utils.StringToUUID(breachDetail.BreachTypeId)
		breachType, txErr := qtx.GetBreachTypeById(ctx, breachTypeId)
		if txErr != nil {
			return "", pkgError.ValidationError[any](errors.Errorf("Breach Type at position %d does not exist", position), request)
		}
		if breachDetail.NumberOfBreaches != (breachDetail.ResolvedCount + breachDetail.PendingCount) {
			return "", pkgError.ValidationError[any](errors.Errorf("Breach detail at position %d  has breaches is not equal to pending plus resolved", position), request)
		}
		_, txErr = qtx.AddBreachDetail(ctx, db.AddBreachDetailParams{
			BreachesID:       breach.ID,
			BreachTypeID:     utils.NullUUID(breachType.ID),
			BreachTypeOther:  utils.StringToNullString(breachDetail.BreachTypeOther),
			NumberOfBreaches: breachDetail.NumberOfBreaches,
			BreachYear:       breachDetail.BreachYear,
			ResolvedCount:    breachDetail.ResolvedCount,
			PendingCount:     breachDetail.PendingCount,
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	return request.TrackingNumber, nil
}

func (s service) SaveImpactAssessment(ctx context.Context, request ComplianceImpactAssessmentRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert main trainingAwareness record
	assessment, txErr := qtx.UpsertImpactAssessment(ctx, db.UpsertImpactAssessmentParams{
		ComplianceID:               compliance.ID,
		ConductedAssessments:       request.ConductedAssessments,
		KeyFindingsRecommendations: utils.StringToNullString(request.KeyFindingsRecommendations),
		ImplementedMeasures:        utils.StringToNullString(request.ImplementedMeasures),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	txErr = qtx.DeleteAllImpactAssessmentDetails(ctx, assessment.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	for _, assessmentDetail := range request.AssessmentDetails {
		// Validate team trainingAttended data
		_, txErr = qtx.AddImpactAssessmentDetail(ctx, db.AddImpactAssessmentDetailParams{
			AssessmentID:             assessment.ID,
			DataActivity:             assessmentDetail.DataActivity,
			AssessmentConclusionDate: utils.StringToTime(assessmentDetail.AssessmentConclusionDate),
			AssessmentDocumentPath:   assessmentDetail.AssessmentDocumentPath,
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	return request.TrackingNumber, nil
}

func (s service) SaveAudit(ctx context.Context, request ComplianceAuditRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
	}

	// Use a separate variable for transaction operations
	var txErr error
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if txErr != nil {
			fmt.Println("Rolling back transaction due to error:", txErr)
			_ = tx.Rollback(ctx)
		} else {
			// No error, commit
			if commitErr := tx.Commit(ctx); commitErr != nil {
				fmt.Println("Failed to commit transaction:", commitErr)
				_ = tx.Rollback(ctx)
			}
		}
	}()

	qtx := s.db.WithTx(tx)

	// Upsert main trainingAwareness record
	audit, txErr := qtx.UpsertComplianceAudit(ctx, db.UpsertComplianceAuditParams{
		ComplianceID:        compliance.ID,
		ConductedAudits:     request.ConductedAudits,
		KeyFindingsSummary:  utils.StringToNullString(request.KeyFindingsSummary),
		ImplementedMeasures: utils.StringToNullString(request.ImplementedMeasures),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	txErr = qtx.DeleteAllAuditCategories(ctx, audit.ID)
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	for _, auditDetail := range request.AuditDetails {
		// Validate team trainingAttended data
		_, txErr = qtx.AddAuditCategory(ctx, db.AddAuditCategoryParams{
			AuditsID:                 audit.ID,
			CategoryType:             auditDetail.CategoryType,
			CategoryName:             auditDetail.CategoryName,
			NumberOfAudits:           auditDetail.NumberOfAudits,
			ImplementationPercentage: auditDetail.ImplementationPercentage,
			AuditDocumentPath:        utils.StringToNullString(auditDetail.AuditDocumentPath),
		})
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	return request.TrackingNumber, nil
}

func (s service) SaveDeclaration(ctx context.Context, request DeclarationRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	err = s.db.UpdateComplianceConclusion(ctx, db.UpdateComplianceConclusionParams{
		ID:             compliance.ID,
		ConclusionText: utils.StringToNullString(request.ConclusionText),
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	_, err = s.db.UpsertComplianceDeclaration(ctx, db.UpsertComplianceDeclarationParams{
		ComplianceID:          compliance.ID,
		DeclarantName:         request.DeclarantName,
		PersonSubmittingTitle: request.PersonSubmittingTitle,
		PersonSubmittingName:  request.PersonSubmittingName,
		DateSubmitted:         utils.StringToTime(request.DateSubmitted),
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveAttachments(ctx context.Context, request ComplianceAttachmentsRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			fmt.Println("Rolling back transaction:", err)
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	for _, att := range request.Attachments {
		_, err = qtx.CreateAttachment(ctx, db.CreateAttachmentParams{
			ApplicationID: compliance.ApplicationId,
			Key:           att.Key,
			Section:       utils.StringToNullString(att.Section),
			FileName:      att.FileName,
		})
	}
	if err != nil {
		return "", nil
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}

func (s service) GetCompliance(ctx context.Context, request httpRequests.PagedRequest) (ComplianceResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return ComplianceResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	item, err := s.db.GetComplianceByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	return ComplianceResponse{
		ID:             item.ID,
		Name:           item.Name,
		Email:          item.Email,
		ReportMonth:    item.ReportMonth,
		ReportYear:     item.ReportYear,
		Overview:       item.Overview,
		ConclusionText: utils.SQLNullStringToString(item.ConclusionText),
		Phone:          item.Phone,
		CreatedAt:      item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:      item.ApplicationUpdatedAt.Format(time.DateOnly),
		Status:         item.ApplicationStatus,
		Filename:       utils.SQLNullStringToString(item.Filename),
		TrackingNumber: item.TrackingNumber,
		ApplicationId:  item.ApplicationID,
	}, nil
}

func (s service) GetPdpoRegistrationDetails(ctx context.Context, request httpRequests.PagedRequest) (CompliancePdpoRegistration, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return CompliancePdpoRegistration{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CompliancePdpoRegistration{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return CompliancePdpoRegistration{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	pr, err := s.db.GetCompliancePdpoRegistrationByComplianceID(ctx, compliance.ID)
	if err != nil {
		return CompliancePdpoRegistration{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	var data map[string]any
	if err := json.Unmarshal(pr.ChangesMade.Bytes, &data); err != nil {
		return CompliancePdpoRegistration{}, pkgError.ValidationError[any](err, "Failed to convert data")
	}
	return CompliancePdpoRegistration{
		StartDate:   pr.StartDate.Format(time.DateOnly),
		ExpiryDate:  pr.ExpiryDate.Format(time.DateOnly),
		ChangesMade: data,
	}, nil
}

func (s service) GetLeadershipAndOversight(ctx context.Context, request httpRequests.PagedRequest) (ComplianceLeadershipAndOversightResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceLeadershipAndOversightResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceLeadershipAndOversightResponse{}, nil
		}
		return ComplianceLeadershipAndOversightResponse{}, pkgError.SQLError[any](errors.New("Failed to get compliance by tracking number "+err.Error()), request)
	}
	lao, err := s.db.GetComplianceLeadershipAndOversightByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceLeadershipAndOversightResponse{}, pkgError.SQLError[any](errors.New("Failed to get leadership and oversight "+err.Error()), request)
	}
	members, err := s.db.GetComplianceLeadershipTeamMembersByLeadershipID(ctx, lao.ID)
	if err != nil {
		return ComplianceLeadershipAndOversightResponse{}, pkgError.SQLError[any](errors.New("Failed to get team members "+err.Error()), request)
	}

	teamMembers := make([]ComplianceDpoTeamMemberResponse, 0)
	for _, member := range members {
		teamMembers = append(teamMembers, ComplianceDpoTeamMemberResponse{
			ID:       member.ID,
			Name:     member.Name,
			Position: member.Position,
		})
	}

	return ComplianceLeadershipAndOversightResponse{
		ReportingLine:                    lao.ReportingLine,
		HasSeniorManagementAccess:        lao.HasSeniorManagementAccess,
		HasPerformanceAppraisal:          lao.HasPerformanceAppraisal,
		PerformanceAppraisalFilename:     utils.SQLNullStringToString(lao.PerformanceAppraisalFilename),
		HasJobDescription:                lao.HasJobDescription,
		JobDescriptionFilename:           utils.SQLNullStringToString(lao.JobDescriptionFilename),
		SeniorManagementMeetingFrequency: string(lao.SeniorManagementMeetingFrequency),
		AllocatedResources:               utils.SQLNullStringToString(lao.AllocatedResources),
		TeamMembers:                      teamMembers,
	}, nil
}

func (s service) GetPolicies(ctx context.Context, request httpRequests.PagedRequest) (ComplianceNoticesPolicyProcedureResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceNoticesPolicyProcedureResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceNoticesPolicyProcedureResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceNoticesPolicyProcedureResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	policy, err := s.db.GetCompliancePolicyByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceNoticesPolicyProcedureResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	details, err := s.db.GetCompliancePolicyDetailsByPolicyID(ctx, policy.ID)
	if err != nil {
		return ComplianceNoticesPolicyProcedureResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	policies := make([]CompliancePolicy, 0)
	for _, policyDetail := range details {
		attachments, err := utils.JSONBToStringSlice(policyDetail.Attachments)
		if err != nil {
			return ComplianceNoticesPolicyProcedureResponse{}, pkgError.ValidationError[any](err, nil)
		}
		policies = append(policies, CompliancePolicy{
			PolicyTitle:        policyDetail.PolicyTitle,
			IsSelected:         policyDetail.IsSelected,
			ApprovalDate:       policyDetail.ApprovalDate.Format(time.DateOnly),
			ReviewDate:         policyDetail.ReviewDate.Format(time.DateOnly),
			TrainingsConducted: policyDetail.TrainingsConducted,
			PolicyFileName:     utils.SQLNullStringToString(policyDetail.Filename),
			Attachments:        attachments,
		})
	}

	return ComplianceNoticesPolicyProcedureResponse{
		PoliciesAvailableToStaff:  policy.PoliciesAvailableToStaff,
		PolicyCommunicationMethod: utils.SQLNullStringToString(policy.PolicyCommunicationMethod),
		Policies:                  policies,
	}, nil
}

func (s service) GetTrainingAwareness(ctx context.Context, request httpRequests.PagedRequest) (ComplianceTrainingAwarenessResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceTrainingAwarenessResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceTrainingAwarenessResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceTrainingAwarenessResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	training, err := s.db.GetTrainingAwarenessByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceTrainingAwarenessResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbTrainingsAttended, err := s.db.GetDPOTrainingsByTrainingAwarenessID(ctx, training.ID)
	trainingsAttended := make([]DpoTrainingAttended, 0)
	for _, dpoTraining := range dbTrainingsAttended {
		trainingsAttended = append(trainingsAttended, DpoTrainingAttended{
			TrainingTitle: dpoTraining.TrainingTitle,
			ConductedBy:   dpoTraining.ConductedBy,
			TrainingDate:  dpoTraining.TrainingDate.Format(time.DateOnly),
			EvidencePath:  utils.SQLNullStringToString(dpoTraining.EvidencePath),
		})
	}

	dbStaffTrainings, err := s.db.GetStaffTrainingsConductedByTrainingAwarenessID(ctx, training.ID)
	staffTrainings := make([]DpoStaffTrainingConducted, 0)
	for _, staffTraining := range dbStaffTrainings {
		staffTrainings = append(staffTrainings, DpoStaffTrainingConducted{
			Department:             staffTraining.Department,
			TotalStaffToTrain:      staffTraining.TotalStaffToTrain,
			StaffCompletedTraining: staffTraining.StaffCompletedTraining,
			EvidencePath:           utils.SQLNullStringToString(staffTraining.EvidencePath),
		})
	}

	dbThirdPartyTrainings, err := s.db.GetThirdPartyTrainingsByTrainingAwarenessID(ctx, training.ID)
	thirdPartyTrainings := make([]ThirdPartyTrainingConducted, 0)
	for _, tp := range dbThirdPartyTrainings {
		thirdPartyTrainings = append(thirdPartyTrainings, ThirdPartyTrainingConducted{
			ThirdPartyName:    tp.ThirdPartyName,
			TotalToTrain:      tp.TotalToTrain,
			CompletedTraining: tp.CompletedTraining,
			EvidencePath:      utils.SQLNullStringToString(tp.EvidencePath),
		})
	}

	return ComplianceTrainingAwarenessResponse{
		PrivacyDayReport:             training.PrivacyDayReport,
		PrivacyDayReportFilename:     training.PrivacyDayReportFilename,
		TrainingsAttended:            trainingsAttended,
		StaffTrainingsConducted:      staffTrainings,
		ThirdPartyTrainingsConducted: thirdPartyTrainings,
	}, nil
}

func (s service) GetComplaints(ctx context.Context, request httpRequests.PagedRequest) (ComplianceComplaintResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceComplaintResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceComplaintResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceComplaintResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	complaint, err := s.db.GetComplaintByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceComplaintResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbDetails, err := s.db.GetComplaintDetailsByComplaintID(ctx, complaint.ID)
	if err != nil {
		return ComplianceComplaintResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	details := make([]ComplaintDetailResponse, 0)
	for _, detail := range dbDetails {
		details = append(details, ComplaintDetailResponse{
			NatureOfComplaint: detail.NatureOfComplaint,
			TotalComplaints:   detail.TotalComplaints,
			ResolvedCount:     detail.ResolvedCount,
			PendingCount:      detail.PendingCount,
		})
	}

	return ComplianceComplaintResponse{
		ReceivedComplaints:         complaint.ReceivedComplaints,
		CommonComplaintDescription: utils.SQLNullStringToString(complaint.CommonComplaintDescription),
		PreventiveMeasures:         utils.SQLNullStringToString(complaint.PreventiveMeasures),
		ComplaintDetails:           details,
	}, nil
}

func (s service) GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (ComplianceBreachResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceBreachResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceBreachResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceBreachResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	breach, err := s.db.GetComplianceBreachByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceBreachResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbDetails, err := s.db.GetBreachDetailsByBreachID(ctx, breach.ID)
	if err != nil {
		return ComplianceBreachResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	details := make([]BreachDetailResponse, 0)
	for _, detail := range dbDetails {
		details = append(details, BreachDetailResponse{
			BreachTypeId:     detail.BreachTypeID.UUID,
			BreachTypeName:   detail.BreachTypeName,
			BreachTypeOther:  utils.SQLNullStringToString(detail.BreachTypeOther),
			NumberOfBreaches: detail.NumberOfBreaches,
			BreachYear:       detail.BreachYear,
			ResolvedCount:    detail.ResolvedCount,
			PendingCount:     detail.PendingCount,
		})
	}

	return ComplianceBreachResponse{
		SufferedBreaches:              breach.SufferedBreaches,
		FrequentCauseDescription:      utils.SQLNullStringToString(breach.FrequentCauseDescription),
		PreventiveMeasuresImplemented: utils.SQLNullStringToString(breach.PreventiveMeasuresImplemented),
		BreachDetails:                 details,
	}, nil
}

func (s service) GetImpactAssessment(ctx context.Context, request httpRequests.PagedRequest) (ComplianceImpactAssessmentResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceImpactAssessmentResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceImpactAssessmentResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceImpactAssessmentResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	assessment, err := s.db.GetImpactAssessmentByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceImpactAssessmentResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	details, err := s.db.GetImpactAssessmentDetailsByAssessmentID(ctx, assessment.ID)
	if err != nil {
		return ComplianceImpactAssessmentResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	detailResponses := make([]ImpactAssessmentDetailResponse, 0)
	for _, assessmentDetail := range details {
		detailResponses = append(detailResponses, ImpactAssessmentDetailResponse{
			DataActivity:             assessmentDetail.DataActivity,
			AssessmentConclusionDate: assessmentDetail.AssessmentConclusionDate.Format(time.DateOnly),
			AssessmentDocumentPath:   assessmentDetail.AssessmentDocumentPath,
		})
	}

	return ComplianceImpactAssessmentResponse{
		ConductedAssessments:       assessment.ConductedAssessments,
		KeyFindingsRecommendations: utils.SQLNullStringToString(assessment.KeyFindingsRecommendations),
		ImplementedMeasures:        utils.SQLNullStringToString(assessment.ImplementedMeasures),
		AssessmentDetails:          detailResponses,
	}, nil
}

func (s service) GetAudit(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAuditResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceAuditResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceAuditResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceAuditResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbAudit, err := s.db.GetComplianceAuditByComplianceID(ctx, compliance.ID)
	if err != nil {
		return ComplianceAuditResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbCategories, err := s.db.GetAuditCategoriesByAuditID(ctx, dbAudit.ID)
	if err != nil {
		return ComplianceAuditResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	detailResponses := make([]ComplianceAuditDetailResponse, 0)
	for _, auditDetail := range dbCategories {
		detailResponses = append(detailResponses, ComplianceAuditDetailResponse{
			CategoryType:             auditDetail.CategoryType,
			CategoryName:             auditDetail.CategoryName,
			NumberOfAudits:           auditDetail.NumberOfAudits,
			ImplementationPercentage: auditDetail.ImplementationPercentage,
			AuditDocumentPath:        utils.SQLNullStringToString(auditDetail.AuditDocumentPath),
		})
	}

	return ComplianceAuditResponse{
		ConductedAudits:     dbAudit.ConductedAudits,
		KeyFindingsSummary:  utils.SQLNullStringToString(dbAudit.KeyFindingsSummary),
		ImplementedMeasures: utils.SQLNullStringToString(dbAudit.ImplementedMeasures),
		AuditDetails:        detailResponses,
	}, nil
}

func (s service) GetDeclaration(ctx context.Context, request httpRequests.PagedRequest) (DeclarationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DeclarationResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DeclarationResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return DeclarationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	declaration, err := s.db.FindComplianceDeclarationByComplianceID(ctx, compliance.ID)
	return DeclarationResponse{
		ID:                    declaration.ID,
		DeclarantName:         declaration.DeclarantName,
		PersonSubmittingName:  declaration.PersonSubmittingName,
		PersonSubmittingTitle: declaration.PersonSubmittingTitle,
		DateSubmitted:         declaration.DateSubmitted.Format(time.DateTime),
		ConclusionText:        utils.SQLNullStringToString(compliance.ConclusionText),
	}, nil
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAttachmentsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceAttachmentsResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplianceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceAttachmentsResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceAttachmentsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dbAttachments, err := s.db.GetAttachmentsByApplicationId(ctx, compliance.ApplicationID)
	if err != nil {
		return ComplianceAttachmentsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	detailResponses := make([]AttachmentResponse, 0)
	for _, attachment := range dbAttachments {
		detailResponses = append(detailResponses, AttachmentResponse{
			Key:      attachment.Key,
			Section:  utils.SQLNullStringToString(attachment.Section),
			FileName: attachment.FileName,
		})
	}
	return ComplianceAttachmentsResponse{
		detailResponses,
	}, nil
}

func (s service) GetUserCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterCompliances(ctx, user.ID(), request)
}

func (s service) GetCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterCompliances(ctx, uuid.Nil, request)
}
func (s service) FilterCompliances(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

	pagination := httpRequests.Pagination{}

	limit := request.Limit
	page := request.Page
	if page < 1 {
		return pagination, pkgError.ValidationError[any](errors.New("Page should be 1 and above "), request)
	}

	if limit < 1 {
		return pagination, pkgError.ValidationError[any](errors.New("Limit should be 1 and above "), request)
	}

	pagination.Page = int(page)
	pagination.Limit = int(limit)

	startDate_ := request.StartDate
	endDate_ := request.EndDate

	var startDate, endDate time.Time
	if startDate_ != "" {
		startDate = utils.StringToTime(startDate_)
	}

	if endDate_ != "" {
		endDate = utils.StringToTime(endDate_)
	}

	count, err := s.db.ListCompliancesCount(ctx, db.ListCompliancesCountParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
	})

	pagination.TotalPages = int(math.Ceil(float64(count) / float64(limit)))
	pagination.TotalRows = count

	data, err := s.db.ListCompliances(ctx, db.ListCompliancesParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasStatus: request.Status != "",
		Status:    request.Status,
		HasUserID: userId != uuid.Nil,
		UserID:    utils.NullUUID(userId),
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     limit,
		Offset:    (page - 1) * limit,
	})

	if err != nil {
		return pagination, pkgError.SQLError[any](err, nil)
	}

	res := make([]ComplianceResponse, 0)

	for _, item := range data {
		res = append(res, ComplianceResponse{
			ID:             item.ID,
			Name:           item.Name,
			Email:          item.Email,
			ReportMonth:    item.ReportMonth,
			ReportYear:     item.ReportYear,
			Overview:       item.Overview,
			Filename:       utils.SQLNullStringToString(item.Filename),
			ConclusionText: utils.SQLNullStringToString(item.ConclusionText),
			Phone:          item.Phone,
			Handlers:       item.Handlers,
			CreatedAt:      item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:      item.BusinessUpdatedAt.Format(time.DateTime),
			Status:         item.ApplicationStatus,
			TrackingNumber: item.TrackingNumber,
			ApplicationId:  item.ApplicationID,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitCompliance(ctx context.Context, request SubmitComplianceRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("User making request not autenticated. "), nil)
	}
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())

	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			fmt.Println("Rolling back transaction:", err)
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     compliance.ApplicationId,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	var data pgtype.JSONB
	data.Set(nil)
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: compliance.ApplicationId,
		Status:        utils.ApplicationStatusSubmitted,
		UserID:        utils.NullUUID(user.ID()),
		Data:          data,
		Type:          "USER",
		Level:         1,
		Description:   utils.StringToNullString("Compliance submitted"),
	})

	batchResults := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: compliance.ApplicationId, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: compliance.ApplicationId, UserType: "LEGAL", ApprovalLevel: 1},
		{ApplicationID: compliance.ApplicationId, UserType: "COMPLIANCE", ApprovalLevel: 1},
	})

	// Check for errors during batch execution
	var hasError bool
	batchResults.Query(func(i int, actions []db.PendingAction, err error) {
		if err != nil {
			hasError = true
		}
	})

	// Close and check for close errors
	if err := batchResults.Close(); err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	if hasError {
		return "", pkgError.SQLError[any](err, request)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return request.TrackingNumber, nil
}
