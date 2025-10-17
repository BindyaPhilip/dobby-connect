package registration

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/pkg/errors"
	"strings"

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
