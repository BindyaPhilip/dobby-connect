package compliance

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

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

type ComplainceServiceImpl interface {
	SaveComplaince(ctx context.Context, request ComplainceInitRequest) (string, pkgError.Error)
	SavePdpoRegistrationDetails(ctx context.Context, request ComplaincePdpoRegistration) (string, pkgError.Error)
	SaveLeadershipAndOversight(ctx context.Context, request ComplainceLeadershipAndOversightRequest) (string, pkgError.Error)
	SavePolicies(ctx context.Context, request ComplainceNoticesPolicyProcedureRequest) (string, pkgError.Error)
	SaveTrainingAwareness(ctx context.Context, request ComplainceTrainingAwarenessRequest) (string, pkgError.Error)
	SaveComplaints(ctx context.Context, request ComplianceComplaintRequest) (string, pkgError.Error)
	SaveBreaches(ctx context.Context, request ComplianceBreachRequest) (string, pkgError.Error)
	SaveImpactAssessment(ctx context.Context, request ComplianceImpactAssessmentRequest) (string, pkgError.Error)
	SaveAudit(ctx context.Context, request ComplianceAuditRequest) (string, pkgError.Error)
	SaveConclusion(ctx context.Context, request ComplainceConclusionRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request ComplainceAttachmentsRequest) (string, pkgError.Error)
	SubmitCompliance(ctx context.Context, request SubmitComplianceRequest) (string, pkgError.Error)

	GetComplaince(ctx context.Context, request httpRequests.PagedRequest) (ComplianceResponse, pkgError.Error)
	GetPdpoRegistrationDetails(ctx context.Context, request httpRequests.PagedRequest) (ComplaincePdpoRegistration, pkgError.Error)
	GetLeadershipAndOversight(ctx context.Context, request httpRequests.PagedRequest) (ComplainceLeadershipAndOversightResponse, pkgError.Error)
	GetPolicies(ctx context.Context, request httpRequests.PagedRequest) (ComplainceNoticesPolicyProcedureResponse, pkgError.Error)
	GetTrainingAwareness(ctx context.Context, request httpRequests.PagedRequest) (ComplainceTrainingAwarenessResponse, pkgError.Error)
	GetComplaints(ctx context.Context, request httpRequests.PagedRequest) (ComplianceComplaintResponse, pkgError.Error)
	GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (ComplianceBreachResponse, pkgError.Error)
	GetImpactAssessment(ctx context.Context, request httpRequests.PagedRequest) (ComplianceImpactAssessmentResponse, pkgError.Error)
	GetAudit(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAuditResponse, pkgError.Error)
	GetConclusion(ctx context.Context, request httpRequests.PagedRequest) (ComplainceConclusionResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplainceAttachmentsResponse, pkgError.Error)

	ApproveCompliance(ctx context.Context, request ApproveComplianceRequest) (string, pkgError.Error)
	QueryCompliance(ctx context.Context, request QueryComplianceRequest) (string, pkgError.Error)
	SaveDeclaration(ctx context.Context, request DeclarationRequest) (string, pkgError.Error)

	GetCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetRecommendations(ctx context.Context, request httpRequests.PagedRequest) ([]Recommendation, pkgError.Error)
	GetUserCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error)
	GetDeclaration(ctx context.Context, request httpRequests.PagedRequest) (DeclarationResponse, pkgError.Error)
}

func NewComplainceServiceImpl(db *internalSql.SqlDB, config *config.Config, docfyService external.DocfyService, notificationClient external.NotificationClient) ComplainceServiceImpl {
	return &service{
		db:                 db,
		config:             config,
		docfyService:       docfyService,
		notificationClient: notificationClient,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
}

func (s service) GetDeclaration(ctx context.Context, request httpRequests.PagedRequest) (DeclarationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return DeclarationResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	declarant, err := s.db.FindComplianceDeclarationByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DeclarationResponse{}, pkgError.ValidationError[any](errors.New("Individual details not submitted for this tracking number!"), trackingNumber)
		}
		return DeclarationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	return DeclarationResponse{
		ID:                    declarant.ID,
		DeclarantName:         declarant.DeclarantName,
		PersonSubmittingName:  declarant.PersonSubmittingName,
		PersonSubmittingTitle: declarant.PersonSubmittingTitle,
		DateSubmitted:         declarant.DateSubmitted.Format(time.DateOnly),
	}, nil
}

func (s service) SaveDeclaration(ctx context.Context, request DeclarationRequest) (string, pkgError.Error) {
	compliance, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = s.db.UpsertComplianceDeclaration(ctx, db.UpsertComplianceDeclarationParams{
		ComplianceID:          compliance.ID,
		DeclarantName:         request.DeclarantName,
		PersonSubmittingName:  request.PersonSubmittingName,
		PersonSubmittingTitle: request.PersonSubmittingTitle,
		DateSubmitted:         utils.StringToTime(request.DateSubmitted),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) GetPreview(ctx context.Context, request httpRequests.PagedRequest) (string, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return "", pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	compliance, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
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
			"ImplementationPct": fmt.Sprintf("%s%", strconv.FormatInt(cty.ImplementationPercentage, 10)),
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
			"Type":          string(brc.BreachType),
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
		"Conclusion":  compliance.ConclusionText,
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
				"RegistrationNumber": registry.PdpoRegistrationNumber,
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
	d, err := json.Marshal(body)
	if err != nil {

	}
	fmt.Println(string(d))
	fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "ANNUAL_COMPLIANCE_REPORT", request.TrackingNumber, body)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return fileName, nil
}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (ComplianceResponse, error) {

	item, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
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
		Filename:       item.Filename.String,
		ConclusionText: item.ConclusionText.String,
		Phone:          item.Phone,
		CreatedAt:      item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:      item.ApplicationUpdatedAt.Format(time.DateOnly),
		Status:         item.ApplicationStatus,
		TrackingNumber: item.TrackingNumber,
		ApplicationId:  item.ApplicationID,
	}, nil
}

func (s service) createApplication(ctx context.Context, appType, prefix string) (db.Application, error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return db.Application{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}

	app, err := s.db.CreateApplication(ctx, db.CreateApplicationParams{
		Prefix: prefix,
		Type:   appType,
		Status: utils.ApplicationStatusDraft,
		UserID: utils.NullUUID(user.ID()),
	})

	if err != nil {
		return db.Application{}, pkgError.SQLError[any](err, nil)
	}

	return app, nil
}

func (s service) SaveComplaince(ctx context.Context, request ComplainceInitRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	var applicationID uuid.UUID
	var trackingNumber string
	if request.TrackingNumber == "" {
		application, err := s.createApplication(ctx, utils.ApplicationTypeComplaince, "CM")
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		applicationID = application.ID
		trackingNumber = application.TrackingNumber
	} else {
		application, err := s.db.GetApplicationByTrackingNumber(ctx, request.TrackingNumber)

		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		applicationID = application.ID
		trackingNumber = application.TrackingNumber
	}

	registry, err := s.db.GetRegistryEntityByUserId(ctx, utils.NullUUID(user.ID()))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	_, err = s.db.UpsertComplaince(ctx, db.UpsertComplainceParams{
		ApplicationID: applicationID,
		RegistryID:    registry.ID,
		ReportMonth:   request.ReportMonth,
		ReportYear:    request.ReportYear,
		Overview:      request.Overview,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return trackingNumber, nil
}

func (s service) SavePdpoRegistrationDetails(ctx context.Context, request ComplaincePdpoRegistration) (string, pkgError.Error) {
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	changes, err := json.Marshal(request.ChangesMade)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = s.db.UpsertComplaincePdpoRegistration(ctx, db.UpsertComplaincePdpoRegistrationParams{
		ComplainceID: complaince.ID,
		StartDate:    utils.StringToTime(request.StartDate),
		ExpiryDate:   utils.StringToTime(request.ExpiryDate),
		ChangesMade:  utils.ByteArrayToJsonB(changes),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveLeadershipAndOversight(ctx context.Context, request ComplainceLeadershipAndOversightRequest) (string, pkgError.Error) {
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
	oversight, txErr := qtx.UpsertComplainceLeadershipAndOversight(ctx, db.UpsertComplainceLeadershipAndOversightParams{
		ComplainceID:                     complianceResponse.ID,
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
		txErr = qtx.DeleteComplainceLeadershipTeamMembers(ctx, oversight.ID)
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

			_, txErr = qtx.AddComplainceLeadershipTeamMember(ctx, db.AddComplainceLeadershipTeamMemberParams{
				ComplainceLaoID: oversight.ID,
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
		txErr = qtx.DeleteComplainceLeadershipTeamMembers(ctx, oversight.ID)
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	// Clear txErr to prevent rollback in defer
	txErr = nil
	return request.TrackingNumber, nil
}

func (s service) SavePolicies(ctx context.Context, request ComplainceNoticesPolicyProcedureRequest) (string, pkgError.Error) {
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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

	// Upsert main complaincePolicy record
	complaincePolicy, txErr := qtx.UpsertComplaincePolicy(ctx, db.UpsertComplaincePolicyParams{
		ComplainceID:              complaince.ID,
		PoliciesAvailableToStaff:  request.PoliciesAvailableToStaff,
		PolicyCommunicationMethod: utils.StringToNullString(request.PolicyCommunicationMethod),
	})
	if txErr != nil {
		return "", pkgError.SQLError[any](txErr, request)
	}

	// Delete existing team members only if we have new ones or want to clear
	if len(request.Policies) > 0 {
		txErr = qtx.DeleteComplaincePolicyDetails(ctx, complaincePolicy.ID)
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

			_, txErr = qtx.AddComplaincePolicyDetail(ctx, db.AddComplaincePolicyDetailParams{
				ComplaincePolicyID: complaincePolicy.ID,
				PolicyTitle:        policy.PolicyTitle,
				IsSelected:         policy.IsSelected,
				ApprovalDate:       utils.StringToTime(policy.ApprovalDate),
				ReviewDate:         utils.StringToTime(policy.ReviewDate),
				Attachments:        utils.StringSliceToJsonB(policy.Attachments),
			})
			if txErr != nil {
				return "", pkgError.SQLError[any](txErr, request)
			}
		}
	} else {
		// Optional: Delete all team members if the list is empty
		// If you want to keep existing members when list is empty, remove this
		txErr = qtx.DeleteComplaincePolicyDetails(ctx, complaincePolicy.ID)
		if txErr != nil {
			return "", pkgError.SQLError[any](txErr, request)
		}
	}

	// Clear txErr to prevent rollback in defer
	txErr = nil
	return request.TrackingNumber, nil
}

func (s service) SaveTrainingAwareness(ctx context.Context, request ComplainceTrainingAwarenessRequest) (string, pkgError.Error) {
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
		ComplainceID:             complaince.ID,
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
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
		ComplainceID:               complaince.ID,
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
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
	breach, txErr := qtx.UpsertComplianceBreach(ctx, db.UpsertComplianceBreachParams{
		ComplainceID:                  complaince.ID,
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

	for _, breachDetail := range request.BreachDetails {
		// Validate team trainingAttended data
		_, txErr = qtx.AddBreachDetail(ctx, db.AddBreachDetailParams{
			BreachesID:       breach.ID,
			BreachType:       breachDetail.BreachType,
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
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
		ComplainceID:               complaince.ID,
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
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
		ComplainceID:        complaince.ID,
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

func (s service) SaveConclusion(ctx context.Context, request ComplainceConclusionRequest) (string, pkgError.Error) {
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	err = s.db.UpdateComplainceConclusion(ctx, db.UpdateComplainceConclusionParams{
		ID:             complaince.ID,
		ConclusionText: utils.StringToNullString(request.ConclusionText),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return request.TrackingNumber, nil
}

func (s service) SaveAttachments(ctx context.Context, request ComplainceAttachmentsRequest) (string, pkgError.Error) {
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
			ApplicationID: complaince.ApplicationId,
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

func (s service) GetComplaince(ctx context.Context, request httpRequests.PagedRequest) (ComplianceResponse, pkgError.Error) {
	if request.TrackingNumber == "" {
		return ComplianceResponse{}, pkgError.ValidationError[any](fmt.Errorf("tracking number is required"), request)
	}
	item, err := s.db.GetComplainceByTrackingNumber(ctx, request.TrackingNumber)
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
		ConclusionText: item.ConclusionText.String,
		Phone:          item.Phone,
		CreatedAt:      item.ApplicationCreatedAt.Format(time.DateOnly),
		UpdatedAt:      item.ApplicationUpdatedAt.Format(time.DateOnly),
		Status:         item.ApplicationStatus,
		Filename:       item.Filename.String,
		TrackingNumber: item.TrackingNumber,
		ApplicationId:  item.ApplicationID,
	}, nil
}

func (s service) GetPdpoRegistrationDetails(ctx context.Context, request httpRequests.PagedRequest) (ComplaincePdpoRegistration, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplaincePdpoRegistration{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplaincePdpoRegistration{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplaincePdpoRegistration{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	pr, err := s.db.GetComplaincePdpoRegistrationByComplainceID(ctx, complaince.ID)
	if err != nil {
		return ComplaincePdpoRegistration{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	var data map[string]any
	if err := json.Unmarshal(pr.ChangesMade.Bytes, &data); err != nil {
		return ComplaincePdpoRegistration{}, pkgError.ValidationError[any](err, "Failed to convert data")
	}
	return ComplaincePdpoRegistration{
		StartDate:   pr.StartDate.Format("2006-01-02"),
		ExpiryDate:  pr.ExpiryDate.Format("2006-01-02"),
		ChangesMade: data,
	}, nil
}

func (s service) GetLeadershipAndOversight(ctx context.Context, request httpRequests.PagedRequest) (ComplainceLeadershipAndOversightResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplainceLeadershipAndOversightResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplainceLeadershipAndOversightResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplainceLeadershipAndOversightResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	lao, err := s.db.GetComplainceLeadershipAndOversightByComplainceID(ctx, complaince.ID)
	if err != nil {
		return ComplainceLeadershipAndOversightResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	members, err := s.db.GetComplainceLeadershipTeamMembersByLeadershipID(ctx, lao.ID)
	if err != nil {
		return ComplainceLeadershipAndOversightResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	teamMembers := make([]ComplainceDpoTeamMemberResponse, 0)
	for _, member := range members {
		teamMembers = append(teamMembers, ComplainceDpoTeamMemberResponse{
			ID:       member.ID,
			Name:     member.Name,
			Position: member.Position,
		})
	}

	return ComplainceLeadershipAndOversightResponse{
		ReportingLine:                    lao.ReportingLine,
		HasSeniorManagementAccess:        lao.HasSeniorManagementAccess,
		HasPerformanceAppraisal:          lao.HasPerformanceAppraisal,
		PerformanceAppraisalFilename:     utils.SQLNullStringToString(lao.PerformanceAppraisalFilename),
		HasJobDescription:                lao.HasJobDescription,
		JobDescriptionFilename:           utils.SQLNullStringToString(lao.JobDescriptionFilename),
		SeniorManagementMeetingFrequency: string(lao.SeniorManagementMeetingFrequency),
		AllocatedResources:               lao.AllocatedResources.String,
		TeamMembers:                      teamMembers,
	}, nil
}

func (s service) GetPolicies(ctx context.Context, request httpRequests.PagedRequest) (ComplainceNoticesPolicyProcedureResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplainceNoticesPolicyProcedureResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplainceNoticesPolicyProcedureResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplainceNoticesPolicyProcedureResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	policy, err := s.db.GetComplaincePolicyByComplainceID(ctx, complaince.ID)
	if err != nil {
		return ComplainceNoticesPolicyProcedureResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	details, err := s.db.GetComplaincePolicyDetailsByPolicyID(ctx, policy.ID)
	if err != nil {
		return ComplainceNoticesPolicyProcedureResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	policies := make([]ComplaincePolicy, 0)
	for _, policyDetail := range details {
		attachments, err := utils.JSONBToStringSlice(policyDetail.Attachments)
		if err != nil {
			return ComplainceNoticesPolicyProcedureResponse{}, pkgError.ValidationError[any](err, nil)
		}
		policies = append(policies, ComplaincePolicy{
			PolicyTitle:        policyDetail.PolicyTitle,
			IsSelected:         policyDetail.IsSelected,
			ApprovalDate:       policyDetail.ApprovalDate.Format("2006-01-02"),
			ReviewDate:         policyDetail.ReviewDate.Format("2006-01-02"),
			TrainingsConducted: policyDetail.TrainingsConducted,
			Attachments:        attachments,
		})
	}

	return ComplainceNoticesPolicyProcedureResponse{
		PoliciesAvailableToStaff:  policy.PoliciesAvailableToStaff,
		PolicyCommunicationMethod: policy.PolicyCommunicationMethod.String,
		Policies:                  policies,
	}, nil
}

func (s service) GetTrainingAwareness(ctx context.Context, request httpRequests.PagedRequest) (ComplainceTrainingAwarenessResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplainceTrainingAwarenessResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplainceTrainingAwarenessResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplainceTrainingAwarenessResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	training, err := s.db.GetTrainingAwarenessByComplianceID(ctx, complaince.ID)
	if err != nil {
		return ComplainceTrainingAwarenessResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbTrainingsAttended, err := s.db.GetDPOTrainingsByTrainingAwarenessID(ctx, training.ID)
	trainingsAttended := make([]DpoTrainingAttended, 0)
	for _, dpoTraining := range dbTrainingsAttended {
		trainingsAttended = append(trainingsAttended, DpoTrainingAttended{
			TrainingTitle: dpoTraining.TrainingTitle,
			ConductedBy:   dpoTraining.ConductedBy,
			TrainingDate:  dpoTraining.TrainingDate.Format("2006-01-02"),
			EvidencePath:  dpoTraining.EvidencePath.String,
		})
	}

	dbStaffTrainings, err := s.db.GetStaffTrainingsConductedByTrainingAwarenessID(ctx, training.ID)
	staffTrainings := make([]DpoStaffTrainingConducted, 0)
	for _, staffTraining := range dbStaffTrainings {
		staffTrainings = append(staffTrainings, DpoStaffTrainingConducted{
			Department:             staffTraining.Department,
			TotalStaffToTrain:      staffTraining.TotalStaffToTrain,
			StaffCompletedTraining: staffTraining.StaffCompletedTraining,
			EvidencePath:           staffTraining.EvidencePath.String,
		})
	}

	dbThirdPartyTrainings, err := s.db.GetThirdPartyTrainingsByTrainingAwarenessID(ctx, training.ID)
	thirdPartyTrainings := make([]ThirdPartyTrainingConducted, 0)
	for _, tp := range dbThirdPartyTrainings {
		thirdPartyTrainings = append(thirdPartyTrainings, ThirdPartyTrainingConducted{
			ThirdPartyName:    tp.ThirdPartyName,
			TotalToTrain:      tp.TotalToTrain,
			CompletedTraining: tp.CompletedTraining,
			EvidencePath:      tp.EvidencePath.String,
		})
	}

	return ComplainceTrainingAwarenessResponse{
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

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceComplaintResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceComplaintResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	complaint, err := s.db.GetComplaintByComplianceID(ctx, complaince.ID)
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
		CommonComplaintDescription: complaint.CommonComplaintDescription.String,
		PreventiveMeasures:         complaint.PreventiveMeasures.String,
		ComplaintDetails:           details,
	}, nil
}

func (s service) GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (ComplianceBreachResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceBreachResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceBreachResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceBreachResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	breach, err := s.db.GetComplianceBreachByComplianceID(ctx, complaince.ID)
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
			BreachType:       detail.BreachType,
			BreachTypeOther:  detail.BreachTypeOther.String,
			NumberOfBreaches: detail.NumberOfBreaches,
			BreachYear:       detail.BreachYear,
			ResolvedCount:    detail.ResolvedCount,
			PendingCount:     detail.PendingCount,
		})
	}

	return ComplianceBreachResponse{
		SufferedBreaches:              breach.SufferedBreaches,
		FrequentCauseDescription:      breach.FrequentCauseDescription.String,
		PreventiveMeasuresImplemented: breach.PreventiveMeasuresImplemented.String,
		BreachDetails:                 details,
	}, nil
}

func (s service) GetImpactAssessment(ctx context.Context, request httpRequests.PagedRequest) (ComplianceImpactAssessmentResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceImpactAssessmentResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceImpactAssessmentResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceImpactAssessmentResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	assessment, err := s.db.GetImpactAssessmentByComplianceID(ctx, complaince.ID)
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
			AssessmentConclusionDate: assessmentDetail.AssessmentConclusionDate.Format("2006-01-02"),
			AssessmentDocumentPath:   assessmentDetail.AssessmentDocumentPath,
		})
	}

	return ComplianceImpactAssessmentResponse{
		ConductedAssessments:       assessment.ConductedAssessments,
		KeyFindingsRecommendations: assessment.KeyFindingsRecommendations.String,
		ImplementedMeasures:        assessment.ImplementedMeasures.String,
		AssessmentDetails:          detailResponses,
	}, nil
}

func (s service) GetAudit(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAuditResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplianceAuditResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplianceAuditResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplianceAuditResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	dbAudit, err := s.db.GetComplianceAuditByComplianceID(ctx, complaince.ID)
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
			AuditDocumentPath:        auditDetail.AuditDocumentPath.String,
		})
	}

	return ComplianceAuditResponse{
		ConductedAudits:     dbAudit.ConductedAudits,
		KeyFindingsSummary:  dbAudit.KeyFindingsSummary.String,
		ImplementedMeasures: dbAudit.ImplementedMeasures.String,
		AuditDetails:        detailResponses,
	}, nil
}

func (s service) GetConclusion(ctx context.Context, request httpRequests.PagedRequest) (ComplainceConclusionResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplainceConclusionResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplainceConclusionResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplainceConclusionResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	return ComplainceConclusionResponse{
		ConclusionText: complaince.ConclusionText.String,
	}, nil
}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplainceAttachmentsResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplainceAttachmentsResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplainceAttachmentsResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplainceAttachmentsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	dbAttachments, err := s.db.GetAttachmentsByApplicationId(ctx, complaince.ApplicationID)
	if err != nil {
		return ComplainceAttachmentsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	detailResponses := make([]AttachmentResponse, 0)
	for _, attachment := range dbAttachments {
		detailResponses = append(detailResponses, AttachmentResponse{
			Key:      attachment.Key,
			Section:  attachment.Section.String,
			FileName: attachment.FileName,
		})
	}
	return ComplainceAttachmentsResponse{
		detailResponses,
	}, nil
}

//func (s service) TechnicalApproveCompliance(ctx context.Context, request ApproveComplianceRequest) (string, pkgError.Error) {
//	var user = auth.User{}
//	if err := user.ContextLoad(ctx); err != nil {
//		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
//	}
//	if len(request.Recommendations) < 1 {
//		return "", pkgError.ValidationError[any](errors.New("Recommendations are required"), request)
//	}
//
//	recommendations, err := json.Marshal(request.Recommendations)
//	if err != nil {
//		return "", pkgError.ValidationError[any](err, request)
//	}
//
//	reg, err := s.db.GetComplainceByTrackingNumber(ctx, request.TrackingNumber)
//
//	if reg.ApplicationStatus != utils.ApplicationStatusSubmitted && reg.ApplicationStatus != utils.ApplicationStatusAwaitingTechnicalReview {
//		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Application status must be submitted or Awaiting technical review not '%s'", reg.ApplicationStatus)), request.TrackingNumber)
//	}
//
//	checkTech, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
//		ApplicationID: reg.ApplicationID,
//		UserType:      "TECHNICAL",
//		Status:        utils.ApplicationStatusApproved,
//	})
//	if checkTech {
//		///TODO Check if it was bounced back by director, other wise block 2nd approval
//		return request.TrackingNumber, pkgError.ValidationError[any](errors.New("Technical already approved the reg. "), request)
//	}
//
//	newApplicationStatus := utils.ApplicationStatusAwaitingComplianceReview
//	checkLegal, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
//		ApplicationID: reg.ApplicationID,
//		UserType:      "COMPLIANCE",
//		Status:        utils.ApplicationStatusApproved,
//	})
//
//	if checkLegal {
//		newApplicationStatus = utils.ApplicationStatusAwaitingDirectorReview
//	}
//
//	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
//	}
//
//	defer func() {
//		if r := recover(); r != nil {
//			_ = tx.Rollback(ctx)
//			panic(r)
//		} else if err != nil {
//			fmt.Println("Rolling back transaction:", err)
//			_ = tx.Rollback(ctx)
//		}
//	}()
//
//	qtx := s.db.WithTx(tx)
//
//	if err != nil {
//		return "", pkgError.ValidationError[any](err, request)
//	}
//
//	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
//		ApplicationID: reg.ApplicationID,
//		Status:        utils.ApplicationStatusApproved,
//		Type:          "TECHNICAL",
//		Data:          utils.ByteArrayToJsonB(recommendations),
//		UserID:        user.ID()})
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
//	}
//
//	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
//		ID:     reg.ApplicationID,
//		Status: strings.ToUpper(newApplicationStatus),
//	})
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
//	}
//
//	err = tx.Commit(ctx)
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction"), request)
//	}
//
//	return request.TrackingNumber, nil
//}

//func (s service) LegalApproveCompliance(ctx context.Context, request ApproveComplianceRequest) (string, pkgError.Error) {
//	var user = auth.User{}
//	if err := user.ContextLoad(ctx); err != nil {
//		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
//	}
//	if len(request.Recommendations) < 1 {
//		return "", pkgError.ValidationError[any](errors.New("Recommendations are required"), request)
//	}
//	recommendations, err := json.Marshal(request.Recommendations)
//	if err != nil {
//		return "", pkgError.ValidationError[any](err, request)
//	}
//	reg, err := s.db.GetComplainceByTrackingNumber(ctx, request.TrackingNumber)
//
//	if err != nil {
//		if errors.Is(err, pgx.ErrNoRows) {
//			return "", pkgError.ValidationError[any](errors.New("Invalid tracking number! "), request.TrackingNumber)
//		}
//		return "", pkgError.SQLError[any](errors.New(err.Error()), request)
//	}
//
//	if reg.ApplicationStatus != utils.ApplicationStatusSubmitted && reg.ApplicationStatus != utils.ApplicationStatusAwaitingComplianceReview {
//		return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Application status must be submitted or awaiting compliance review not '%s'", reg.ApplicationStatus)), request.TrackingNumber)
//	}
//
//	checkLegal, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
//		ApplicationID: reg.ApplicationID,
//		UserType:      "COMPLIANCE",
//		Status:        utils.ApplicationStatusApproved,
//	})
//	if checkLegal {
//		///TODO Check if it was bounced back by director, other wise block 2nd approval
//		return request.TrackingNumber, pkgError.ValidationError[any](errors.New("Compliance already approved the application. "), request)
//	}
//
//	newApplicationStatus := utils.ApplicationStatusAwaitingTechnicalReview
//	checkTech, err := s.db.ExistsByApplicationIdTypeAndStatus(ctx, db.ExistsByApplicationIdTypeAndStatusParams{
//		ApplicationID: reg.ApplicationID,
//		UserType:      "TECHNICAL",
//		Status:        utils.ApplicationStatusApproved,
//	})
//	if checkTech {
//		newApplicationStatus = utils.ApplicationStatusAwaitingDirectorReview
//	}
//
//	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to start transaction "), request)
//	}
//
//	defer func() {
//		if r := recover(); r != nil {
//			_ = tx.Rollback(ctx)
//			panic(r)
//		} else if err != nil {
//			fmt.Println("Rolling back transaction:", err)
//			_ = tx.Rollback(ctx)
//		}
//	}()
//
//	qtx := s.db.WithTx(tx)
//	if err != nil {
//		return "", pkgError.ValidationError[any](err, request)
//	}
//	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
//		ApplicationID: reg.ApplicationID,
//		Status:        utils.ApplicationStatusApproved,
//		Type:          "COMPLIANCE",
//		UserID:        user.ID(),
//		Data:          utils.ByteArrayToJsonB(recommendations),
//	})
//
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
//	}
//
//	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
//		ID:     reg.ApplicationID,
//		Status: strings.ToUpper(newApplicationStatus),
//	})
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to update technical task status "), request)
//	}
//
//	err = tx.Commit(ctx)
//	if err != nil {
//		return "", pkgError.SQLError[any](errors.New("Unable to commit transaction "), request)
//	}
//
//	return request.TrackingNumber, nil
//}

func formatUgandanNumber(phone string) string {
	// Remove any existing spaces or dashes
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")

	// Remove leading zero if present
	if strings.HasPrefix(cleaned, "0") {
		cleaned = cleaned[1:]
	} else if strings.HasPrefix(cleaned, "+256") {
		return cleaned
	} else if strings.HasPrefix(cleaned, "256") {
		return "+" + cleaned
	}

	// Add Uganda country code
	return "+256" + cleaned
}

func (s service) QueryCompliance(ctx context.Context, request QueryComplianceRequest) (string, pkgError.Error) {
	var user auth.User
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	// Use a named return value for proper rollback handling
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskId))
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
	}
	if task.Status != db.ApplicationTaskQueueStatusASSIGNED {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task is not ASSIGNED"), nil)
	}
	exists, err := qtx.ExistsApplicationStatusByTaskID(ctx, db.ExistsApplicationStatusByTaskIDParams{
		TaskID: task.ID,
		Status: utils.ApplicationStatusApproved,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if exists {
		return "", pkgError.ValidationError[any](fmt.Errorf("task already approved"), request)
	}
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusQueried,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusQUERIED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	data, err := json.Marshal(request.Data)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}

	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusQueried,
		Type:          string(task.Type),
		Data:          utils.ByteArrayToJsonB(data),
		UserID:        task.ToUserID.UUID,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](errors.New("Unable to update task status "), request)
	}
	registration, err := qtx.GetRegistrationByApplicationID(ctx, app.ID)

	err = s.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplianceQueried,
		Recipients: []external.Recipient{{
			Email: registration.Email,
			Phone: utils.FormatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"trackingNo": registration.TrackingNumber,
		},
	})
	if err != nil {
		return "", pkgError.ValidationError[any](err, "Failed to send notification")
	}

	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to commit transaction: %w", err), request)
	}
	return app.TrackingNumber, nil
}

func (s service) ApproveCompliance(ctx context.Context, request ApproveComplianceRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not autenticated"), nil)
	}
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}

	// Use a named return value for proper rollback handling
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p) // re-throw panic after rollback
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	qtx := s.db.WithTx(tx)

	task, err := qtx.FindApplicationTaskQueueByID(ctx, utils.StringToUUID(request.TaskID))
	if err != nil {

		return "", pkgError.SQLError[any](errors.New("Find application task queue by id"), request)
	}
	if task.ToUserID.UUID != user.ID() {
		return "", pkgError.ValidationError[any](fmt.Errorf("task task does not belong to user"), nil)
	}

	exists, err := qtx.ExistsApplicationTaskQueueByTaskID(ctx, db.ExistsApplicationTaskQueueByTaskIDParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	if exists {
		return "", pkgError.ValidationError[any](fmt.Errorf("task already approved"), request)
	}
	app, err := qtx.FindApplicationByID(ctx, task.ApplicationID)
	if err != nil {

		return "", pkgError.SQLError[any](err, request)
	}
	_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		ID:     app.ID,
		Status: utils.ApplicationStatusUnderReview,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to update application status to under review"), request)
	}
	err = qtx.UpdateTaskAndRelease(ctx, db.UpdateTaskAndReleaseParams{
		ID:     task.ID,
		Status: db.ApplicationTaskQueueStatusAPPROVED,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("Failed to update tasks to Approved"), request)
	}
	var data pgtype.JSONB
	err = data.Set(nil)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusApproved,
		Type:          string(task.Type),
		Data:          data,
		UserID:        task.ToUserID.UUID,
		Description:   utils.StringToNullString(request.Comment),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("Unable to update task status "), request)
	}

	if task.Type != db.ApplicationTaskQueueTypeDIRECTOR {
		if task.ApprovalLevel == 1 {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: task.ApplicationID,
				ApprovalLevel: task.ApprovalLevel + 1,
				UserType:      string(task.Type),
			})
			if err != nil {
				return "", pkgError.SQLError[any](fmt.Errorf("failed to create director pending action"), request)
			}
		}
		// Check if we need to create director pending action
		hasTasks, err := qtx.ExistsUnApprovedTasksForApplication(ctx, app.ID)
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to check director tasks: %w", err), request)
		}

		hasPendingActions, err := qtx.ExistsPendingActionsForApplication(ctx, app.ID)
		if err != nil {
			return "", pkgError.SQLError[any](fmt.Errorf("failed to check director pending actions: %w", err), request)
		}

		// Only create director pending action if no existing tasks or pending actions
		if !hasTasks && !hasPendingActions {
			_, err := qtx.CreatePendingActions(ctx, db.CreatePendingActionsParams{
				ApplicationID: app.ID,
				ApprovalLevel: 1,
				UserType:      string(db.ApplicationTaskQueueTypeDIRECTOR),
			})
			if err != nil {
				return "", pkgError.SQLError[any](fmt.Errorf("failed to create director task %w", err), request)
			}
		}

	} else {
		signature, err := qtx.FindActiveSignaturesByUserId(ctx, user.ID())
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", pkgError.ValidationError[any](fmt.Errorf("No signature configured for you! "), nil)
			}

			return "", pkgError.SQLError[any](fmt.Errorf("failed to find user active signature: %w", err), nil)
		}

		// Get registration first and check for errors
		compliance, err := s.db.GetComplainceByTrackingNumber(ctx, app.TrackingNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", pkgError.ValidationError[any](errors.New("application not found"), app.TrackingNumber)
			}
			return "", pkgError.SQLError[any](err, request)
		}

		tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
		if err != nil {
			return "", pkgError.SQLError[any](errors.New("unable to start transaction"), request)
		}

		// Use a named return variable for proper error handling in defer
		var resultErr pkgError.Error
		defer func() {
			if r := recover(); r != nil {
				_ = tx.Rollback(ctx)
				fmt.Printf("Recovered from panic in ApproveCompliance: %v\n", r)
				resultErr = pkgError.InternalError[any](fmt.Errorf("panic occurred: %v", r), nil)
			} else if resultErr != nil {
				fmt.Printf("Rolling back transaction due to error: %v\n", resultErr)
				_ = tx.Rollback(ctx)
			}
		}()

		var data pgtype.JSONB
		err = data.Set(nil)
		if err != nil {
			resultErr = pkgError.ValidationError[any](err, request)
			return "", resultErr
		}
		statuses, err := s.db.ListApplicationStatusByIDAndStatus(ctx, db.ListApplicationStatusByIDAndStatusParams{
			ApplicationID: compliance.ApplicationID,
			Status:        utils.ApplicationStatusApproved,
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		if len(statuses) < 1 {
			resultErr = pkgError.SQLError[any](errors.New("No statuses"), request)
			return "", resultErr
		}

		qtx := s.db.WithTx(tx)

		// Create director task
		_, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
			ApplicationID: compliance.ApplicationID,
			Type:          "DIRECTOR",
			Data:          data,
			Status:        utils.ApplicationStatusApproved,
			UserID:        user.ID(),
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}

		recommendations := make([]Recommendation, 0)
		for _, status := range statuses {
			// Skip if data is nil or empty
			if status.Data.Bytes == nil || len(status.Data.Bytes) == 0 {
				continue
			}

			var recommendation []Recommendation
			if err := json.Unmarshal(status.Data.Bytes, &recommendation); err != nil {
				resultErr = pkgError.SQLError[any](err, request)
				return "", resultErr
			}
			recommendations = append(recommendations, recommendation...)
		}
		sort.SliceStable(recommendations, func(i, j int) bool {
			return recommendations[i].Position < recommendations[j].Position
		})

		fileName, err := s.docfyService.GenerateBinaryDocument(ctx, "COMPLIANCE_REPORT", app.TrackingNumber, map[string]interface{}{
			"Cover": map[string]interface{}{
				"Address":     compliance.StreetAddress,
				"CompanyName": compliance.Name,
				"Date":        compliance.ApplicationCreatedAt.Format(time.DateOnly),
				"Ref":         compliance.PdpoRegistrationNumber,
			},
			"FinancialYear":      compliance.ReportYear,
			"OrganizationName":   compliance.Name,
			"Sections":           recommendations,
			"SignatoryName":      user.FirstName,
			"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", s.config.App.Docfy.BaseUrl, signature.FileName),
		})
		if err != nil {
			resultErr = pkgError.ValidationError[any](err, request)
			return "", resultErr
		}

		_, err = qtx.UpdateComplianceFileName(ctx, db.UpdateComplianceFileNameParams{
			ID:       compliance.ID,
			Filename: utils.StringToNullString(fileName),
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}
		_, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
			ID:     compliance.ApplicationID,
			Status: utils.ApplicationStatusApproved,
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](errors.New("unable to update application status"), request)
			return "", resultErr
		}
		if err := tx.Commit(ctx); err != nil {
			resultErr = pkgError.SQLError[any](fmt.Errorf("unable to commit transaction: %w", err), request)
			return "", resultErr
		}

		err = s.notificationClient.Send(ctx, external.NotificationPayload{
			Template: external.TemplateComplianceApproved,
			Recipients: []external.Recipient{{
				Name:  compliance.Name,
				Email: compliance.Email,
				Phone: formatUgandanNumber(compliance.Phone),
			}},
			Data: map[string]any{
				"name": compliance.Name,
			},
			Attachments: []string{fmt.Sprintf("%s/%s", s.config.Storage.Minio.Bucket, fileName)},
		})
		if err != nil {
			resultErr = pkgError.SQLError[any](err, request)
			return "", resultErr
		}

	}
	return app.TrackingNumber, nil
}

func (s service) GetQueryResponse(ctx context.Context, request httpRequests.PagedRequest) ([]QueryResponse, pkgError.Error) {
	data, err := s.db.ListApplicationStatusByIDAndStatus(ctx, db.ListApplicationStatusByIDAndStatusParams{
		utils.StringToUUID(request.Query.(string)), utils.ApplicationStatusQueried,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]QueryResponse, 0), nil
		}

		return nil, pkgError.SQLError[any](err, nil)
	}

	response := make([]QueryResponse, 0)
	for _, d := range data {
		var data QueryData
		if err := json.Unmarshal(d.Data.Bytes, &data); err != nil {
			return nil, pkgError.ValidationError[any](err, "Failed to convert data")
		}
		response = append(response, QueryResponse{
			ID:            d.ID,
			ApplicationID: d.ApplicationID,
			Status:        d.Status,
			UserID:        d.UserID,
			Type:          d.Type,
			Comment:       d.Description.String,
			Data:          data,
			CreatedAt:     d.CreatedAt.Format(time.DateOnly),
		})
	}

	return response, nil
}

func (s service) GetUserCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	request.UserId = user.ID().String()
	return s.GetCompliances(ctx, request)
}

func (s service) GetCompliances(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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
		HasUserID: request.UserId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(request.UserId)),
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
		HasUserID: request.UserId != "",
		UserID:    utils.NullUUID(utils.StringToUUID(request.UserId)),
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
			Filename:       item.Filename.String,
			ConclusionText: item.ConclusionText.String,
			Phone:          item.Phone,
			CreatedAt:      item.ApplicationCreatedAt.Format(time.DateOnly),
			UpdatedAt:      item.BusinessUpdatedAt.Format(time.DateOnly),
			Status:         item.ApplicationStatus,
			TrackingNumber: item.TrackingNumber,
			ApplicationId:  item.ApplicationID,
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) SubmitCompliance(ctx context.Context, request SubmitComplianceRequest) (string, pkgError.Error) {
	complaince, err := s.canUpdate(ctx, request.TrackingNumber)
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
		ID:     complaince.ApplicationId,
		Status: utils.ApplicationStatusSubmitted,
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	batchResults := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: complaince.ApplicationId, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: complaince.ApplicationId, UserType: "LEGAL", ApprovalLevel: 1},
		{ApplicationID: complaince.ApplicationId, UserType: "COMPLIANCE", ApprovalLevel: 1},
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

func (s service) GetRecommendations(ctx context.Context, request httpRequests.PagedRequest) ([]Recommendation, pkgError.Error) {
	// Get registration first and check for errors
	compliance, err := s.db.GetComplainceByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []Recommendation{}, pkgError.ValidationError[any](errors.New("application not found"), request.TrackingNumber)
		}
		return []Recommendation{}, pkgError.SQLError[any](err, request)
	}

	statuses, _ := s.db.ListApplicationStatusByIDAndStatus(ctx, db.ListApplicationStatusByIDAndStatusParams{
		ApplicationID: compliance.ApplicationID,
		Status:        utils.ApplicationStatusApproved,
	})
	recommendations := make([]Recommendation, 0)
	for _, status := range statuses {
		var recommendation []Recommendation
		if err := json.Unmarshal(status.Data.Bytes, &recommendation); err != nil {
			continue
		}
		recommendations = append(recommendations, recommendation...)
	}
	sort.SliceStable(recommendations, func(i, j int) bool {
		return recommendations[i].Position < recommendations[j].Position
	})
	return recommendations, nil
}
