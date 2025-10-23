package compliance

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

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
	SaveComplaince(ctx context.Context, request ComplainceRequest) (string, pkgError.Error)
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

	GetComplaince(ctx context.Context, request httpRequests.PagedRequest) (ComplainceResponse, pkgError.Error)
	GetPdpoRegistrationDetails(ctx context.Context, request httpRequests.PagedRequest) (ComplaincePdpoRegistrationResponse, pkgError.Error)
	GetLeadershipAndOversight(ctx context.Context, request httpRequests.PagedRequest) (ComplainceLeadershipAndOversightResponse, pkgError.Error)
	GetPolicies(ctx context.Context, request httpRequests.PagedRequest) (ComplainceNoticesPolicyProcedureResponse, pkgError.Error)
	GetTrainingAwareness(ctx context.Context, request httpRequests.PagedRequest) (ComplainceTrainingAwarenessResponse, pkgError.Error)
	GetComplaints(ctx context.Context, request httpRequests.PagedRequest) (ComplianceComplaintResponse, pkgError.Error)
	GetBreaches(ctx context.Context, request httpRequests.PagedRequest) (ComplianceBreachResponse, pkgError.Error)
	GetImpactAssessment(ctx context.Context, request httpRequests.PagedRequest) (ComplianceImpactAssessmentResponse, pkgError.Error)
	GetAudit(ctx context.Context, request httpRequests.PagedRequest) (ComplianceAuditResponse, pkgError.Error)
	GetConclusion(ctx context.Context, request httpRequests.PagedRequest) (ComplainceConclusionResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (ComplainceAttachmentsResponse, pkgError.Error)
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

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetComplainceByTrackingNumberRow, error) {

	registration, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetComplainceByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if registration.ApplicationStatus != utils.ApplicationStatusDraft && registration.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetComplainceByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the registration status is: %s", trackingNumber)), nil)
	}

	return registration, nil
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

func (s service) SaveComplaince(ctx context.Context, request ComplainceRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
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

	// Upsert main oversight record
	oversight, txErr := qtx.UpsertComplainceLeadershipAndOversight(ctx, db.UpsertComplainceLeadershipAndOversightParams{
		ComplainceID:                     complaince.ID,
		ReportingLine:                    request.ReportingLine,
		HasSeniorManagementAccess:        request.HasSeniorManagementAccess,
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
				Filename:           utils.StringToNullString(policy.Filename),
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
		_, err = qtx.CreateComplainceAttachment(ctx, db.CreateComplainceAttachmentParams{
			ComplainceID: complaince.ID,
			Key:          att.Key,
			FileName:     att.FileName,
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

func (s service) GetComplaince(ctx context.Context, request httpRequests.PagedRequest) (ComplainceResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplainceResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplainceResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplainceResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	return ComplainceResponse{
		ReportMonth: complaince.ReportMonth,
		ReportYear:  complaince.ReportYear,
		Overview:    complaince.Overview,
	}, nil
}

func (s service) GetPdpoRegistrationDetails(ctx context.Context, request httpRequests.PagedRequest) (ComplaincePdpoRegistrationResponse, pkgError.Error) {
	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return ComplaincePdpoRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required!"), nil)
	}

	complaince, err := s.db.GetComplainceByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ComplaincePdpoRegistrationResponse{}, pkgError.ValidationError[any](errors.New("Invalid tracking number"), request.TrackingNumber)
		}
		return ComplaincePdpoRegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	pr, err := s.db.GetComplaincePdpoRegistrationByComplainceID(ctx, complaince.ID)
	if err != nil {
		return ComplaincePdpoRegistrationResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}
	var data map[string]any
	if err := json.Unmarshal(pr.ChangesMade.Bytes, &data); err != nil {
		return ComplaincePdpoRegistrationResponse{}, pkgError.ValidationError[any](err, "Failed to convert data")
	}
	return ComplaincePdpoRegistrationResponse{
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
		policies = append(policies, ComplaincePolicy{
			PolicyTitle:        policyDetail.PolicyTitle,
			IsSelected:         policyDetail.IsSelected,
			ApprovalDate:       policyDetail.ApprovalDate.Format("2006-01-02"),
			ReviewDate:         policyDetail.ReviewDate.Format("2006-01-02"),
			TrainingsConducted: policyDetail.TrainingsConducted,
			Filename:           policyDetail.Filename.String,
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

	dbAttachments, err := s.db.GetComplainceAttachmentsByComplainceId(ctx, complaince.ID)
	if err != nil {
		return ComplainceAttachmentsResponse{}, pkgError.SQLError[any](errors.New(err.Error()), request)
	}

	detailResponses := make([]AttachmentResponse, 0)
	for _, attachment := range dbAttachments {
		detailResponses = append(detailResponses, AttachmentResponse{
			Key:      attachment.Key,
			FileName: attachment.FileName,
		})
	}
	return ComplainceAttachmentsResponse{
		detailResponses,
	}, nil
}
