package dpia

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/application"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgError "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
	"github.com/pkg/errors"
)

type DpiaServiceImpl interface {
	SaveBackGroundInformation(ctx context.Context, request BackgroundInformationRequest) (string, pkgError.Error)
	SavePrivacyAssessment(ctx context.Context, request PrivacyAssessmentRequest) (string, pkgError.Error)
	SaveScopeOfProcessing(ctx context.Context, request ScopeOfProcessingRequest) (string, pkgError.Error)
	SaveNatureOfProcessing(ctx context.Context, request NatureOfDataProcessingRequest) (string, pkgError.Error)
	SaveContextOfProcessing(ctx context.Context, request ContextOfProcessingRequest) (string, pkgError.Error)
	SaveConsultationAndRights(ctx context.Context, request ConsultationAndRightsRequest) (string, pkgError.Error)
	SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error)
	SaveRiskAssessmentMatrix(ctx context.Context, request RiskAssessmentMatrixRequest) (string, pkgError.Error)
	Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error)

	GetBackGroundInformation(ctx context.Context, request httpRequests.PagedRequest) (BackgroundInformationResponse, pkgError.Error)
	GetPrivacyAssessment(ctx context.Context, request httpRequests.PagedRequest) (PrivacyAssessmentResponse, pkgError.Error)
	GetScopeOfProcessing(ctx context.Context, request httpRequests.PagedRequest) (ScopeOfProcessingResponse, pkgError.Error)
	GetNatureOfProcessing(ctx context.Context, request httpRequests.PagedRequest) (NatureOfDataProcessingResponse, pkgError.Error)
	GetContextOfProcessing(ctx context.Context, request httpRequests.PagedRequest) (ContextOfProcessingResponse, pkgError.Error)
	GetConsultationAndRights(ctx context.Context, request httpRequests.PagedRequest) (ConsultationAndRightsResponse, pkgError.Error)
	GetRiskAssessmentMatrix(ctx context.Context, request httpRequests.PagedRequest) (RiskAssessmentMatrixResponse, pkgError.Error)
	GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error)
	GetDpiaApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetUserDpiaApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error)
	GetDpiaByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (DpiaRowResponse, pkgError.Error)
}

func NewDpiaServiceImpl(db *internalSql.SqlDB,
	config *config.Config,
	applicationService application.ApplicationServiceImpl,
	attachmentService attachments.AttachmentServiceImpl) DpiaServiceImpl {

	return &service{
		db:                 db,
		config:             config,
		applicationService: applicationService,
		attachmentService:  attachmentService,
	}
}

type service struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	applicationService application.ApplicationServiceImpl
	attachmentService  attachments.AttachmentServiceImpl
}

func (s service) GetDpiaByTrackingNumber(ctx context.Context, request httpRequests.PagedRequest) (DpiaRowResponse, pkgError.Error) {
	dpia, err := s.db.GetDpiaFullByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DpiaRowResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}
	return DpiaRowResponse{
		TrackingNumber:    dpia.TrackingNumber,
		ApplicationID:     dpia.ApplicationID,
		ApplicationStatus: dpia.ApplicationStatus,
		RegistryID:        dpia.RegistryID,
		Name:              dpia.Name,
		Email:             dpia.Email,
		Address:           dpia.StreetAddress,
		Phone:             dpia.Phone,
		VillageID:         dpia.VillageID,
		CreatedAt:         dpia.CreatedAt.Format(time.DateTime),
		UpdatedAt:         dpia.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetBackGroundInformation(ctx context.Context, request httpRequests.PagedRequest) (BackgroundInformationResponse, pkgError.Error) {
	dpia, err := s.db.GetDpiaByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return BackgroundInformationResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}
	return BackgroundInformationResponse{
		Id:                            dpia.ID,
		ProcessingActivityDescription: dpia.ProcessingActivityDescription,
		ProcessingActivityPurpose:     dpia.ProcessingActivityPurpose,
		ProcessingActivityLegalBasis:  dpia.ProcessingActivityLegalBasis,
		DataCollectedSecondaryPurpose: dpia.DataCollectedSecondaryPurpose,
		SecondaryProcessingLegalBasis: dpia.SecondaryProcessingLegalBasis,
		FunctionCreepPrevention:       dpia.FunctionCreepPrevention,
		IndividualProcessingBenefits:  dpia.IndividualProcessingBenefits,
		CompanyProcessingBenefits:     dpia.CompanyProcessingBenefits,
		CreatedAt:                     dpia.CreatedAt.Format(time.DateTime),
		UpdatedAt:                     dpia.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetPrivacyAssessment(ctx context.Context, request httpRequests.PagedRequest) (PrivacyAssessmentResponse, pkgError.Error) {
	privacyAssessment, err := s.db.GetDpiaPrivacyAssessmentByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PrivacyAssessmentResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	options, err := utils.JSONBToStringSlice(privacyAssessment.Options)
	if err != nil {
		return PrivacyAssessmentResponse{}, pkgError.ValidationError[any](err, nil)
	}

	return PrivacyAssessmentResponse{
		Id:               privacyAssessment.ID,
		DataCollectionID: privacyAssessment.DataCollectionID,
		Name:             privacyAssessment.Name,
		Options:          options,
		DpiaPlace:        utils.SQLNullStringToString(privacyAssessment.DpiaPlace),
		OtherDescription: utils.SQLNullStringToString(privacyAssessment.OtherDescription),
		CreatedAt:        privacyAssessment.CreatedAt.Format(time.DateTime),
		UpdatedAt:        privacyAssessment.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetScopeOfProcessing(ctx context.Context, request httpRequests.PagedRequest) (ScopeOfProcessingResponse, pkgError.Error) {
	processingScope, err := s.db.GetDpiaProcessingScopeByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ScopeOfProcessingResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	dbPersonalData, err := s.db.GetDpiaProcessingScopePersonDataByDpiaID(ctx, processingScope.DpiaID)
	if err != nil {
		return ScopeOfProcessingResponse{}, pkgError.SQLError[any](err, request)
	}
	personalData := make([]utils.SingleDataCategoryResponse, 0)

	for _, pd := range dbPersonalData {
		options, _ := utils.JSONBToStringSlice(pd.Options)
		personalData = append(personalData, utils.SingleDataCategoryResponse{
			ItemId:            pd.DataCollectionID,
			ItemName:          pd.Name,
			Options:           options,
			OtherDataCategory: utils.SQLNullStringToString(pd.OtherDataCategory),
		})
	}

	procedures, err := utils.JSONBToStringSlice(processingScope.DataCollectionProcedures)

	return ScopeOfProcessingResponse{
		Id:                                   processingScope.ID,
		PersonalData:                         personalData,
		DataProcessingJustification:          processingScope.DataProcessingJustification,
		DataCollectionFrequency:              processingScope.DataCollectionFrequency,
		DataCollectionProcedures:             procedures,
		RetentionPolicy:                      processingScope.RetentionPolicy,
		RetentionJustification:               processingScope.RetentionJustification,
		GeographicalScopeAndRegulatoryImpact: processingScope.GeographicalScopeAndRegulatoryImpact,
		StorageMethodsAndSecurity:            processingScope.StorageMethodsAndSecurity,
		ProcessingIntrusivenessAssessment:    processingScope.ProcessingIntrusivenessAssessment,
		CreatedAt:                            processingScope.CreatedAt.Format(time.DateTime),
		UpdatedAt:                            processingScope.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetNatureOfProcessing(ctx context.Context, request httpRequests.PagedRequest) (NatureOfDataProcessingResponse, pkgError.Error) {
	processingNature, err := s.db.GetDpiaProcessingNatureByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NatureOfDataProcessingResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	dataSource, err := utils.JSONBToStringSlice(processingNature.DataSources)
	if err != nil {
		return NatureOfDataProcessingResponse{}, pkgError.ValidationError[any](err, nil)
	}

	return NatureOfDataProcessingResponse{
		Id:                               processingNature.ID,
		DataDeletionProtocol:             processingNature.DataDeletionProtocol,
		DataSources:                      dataSource,
		DataSourcesOtherDescription:      utils.SQLNullStringToString(processingNature.DataSourcesOtherDescription),
		DataRecipients:                   utils.SQLNullStringToString(processingNature.DataRecipients),
		DataAutomatedDecisionsProcessing: utils.SQLNullStringToString(processingNature.DataAutomatedDecisionsProcessing),
		CreatedAt:                        processingNature.CreatedAt.Format(time.DateTime),
		UpdatedAt:                        processingNature.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetContextOfProcessing(ctx context.Context, request httpRequests.PagedRequest) (ContextOfProcessingResponse, pkgError.Error) {
	processingContext, err := s.db.GetDpiaProcessingContextByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ContextOfProcessingResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}
	rels, _ := utils.JSONBToStringSlice(processingContext.IndividualRelationship)

	return ContextOfProcessingResponse{
		Id:                               processingContext.ID,
		IndividualRelationship:           rels,
		OtherIndividualRelationship:      utils.SQLNullStringToString(processingContext.OtherIndividualRelationship),
		IndividualDataControl:            processingContext.IndividualDataControl,
		IndividualsExpectDataUsage:       processingContext.IndividualsExpectDataUsage,
		IncludesChildrenOrVulnerableData: processingContext.IncludesChildrenOrVulnerableData,
		IndividualsArePaid:               processingContext.IndividualsArePaid,
		DataAccuracyMeasures:             processingContext.DataAccuracyMeasures,
		PriorRiskAndInnovationAssessment: processingContext.PriorRiskAndInnovationAssessment,
		IsNovelProcessing:                processingContext.IsNovelProcessing,
		StateOfTechnology:                processingContext.StateOfTechnology,
		HasPublicConcern:                 processingContext.HasPublicConcern,
		AdheresToApprovedCodeOfConduct:   processingContext.AdheresToApprovedCodeOfConduct,
		CreatedAt:                        processingContext.CreatedAt.Format(time.DateTime),
		UpdatedAt:                        processingContext.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetConsultationAndRights(ctx context.Context, request httpRequests.PagedRequest) (ConsultationAndRightsResponse, pkgError.Error) {
	consultationAndRights, err := s.db.GetDpiaConsultationAndRightsByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ConsultationAndRightsResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
	}

	return ConsultationAndRightsResponse{
		Id:                                      consultationAndRights.ID,
		IndividualDataControl:                   consultationAndRights.IndividualDataControl,
		HasSufficientInformationForTransparency: consultationAndRights.HasSufficientInformationForTransparency,
		StakeholderConsultation:                 consultationAndRights.StakeholderConsultation,
		UnplannedConsultationJustification:      consultationAndRights.UnplannedConsultationJustification,
		OrganizationInvolvement:                 consultationAndRights.OrganizationInvolvement,
		NotificationMechanism:                   consultationAndRights.NotificationMechanism,
		RequiresProcessorAssistance:             consultationAndRights.RequiresProcessorAssistance,
		RequiresExpertAssistance:                consultationAndRights.RequiresExpertAssistance,
		DataSubjectRights:                       consultationAndRights.DataSubjectRights,
		ReliesOnConsent:                         consultationAndRights.ReliesOnConsent,
		ConsentMechanism:                        utils.SQLNullStringToString(consultationAndRights.ConsentMechanism),
		InternationalSafeguardMechanisms:        utils.SQLNullStringToString(consultationAndRights.InternationalSafeguardMechanisms),
		CreatedAt:                               consultationAndRights.CreatedAt.Format(time.DateTime),
		UpdatedAt:                               consultationAndRights.UpdatedAt.Format(time.DateTime),
	}, nil
}

func (s service) GetRiskAssessmentMatrix(ctx context.Context, request httpRequests.PagedRequest) (RiskAssessmentMatrixResponse, pkgError.Error) {
	dpia, err := s.db.GetDpiaByTrackingNumber(ctx, request.TrackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RiskAssessmentMatrixResponse{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", request.TrackingNumber)), nil)
		}
		return RiskAssessmentMatrixResponse{}, pkgError.SQLError[any](err, request)
	}
	riskAssessmentMatrix := RiskAssessmentMatrixResponse{}
	dbRiskMatrix, err := s.db.GetDpiaRiskAssessmentMatrixByDpiaID(ctx, dpia.ID)
	if err != nil {
		return RiskAssessmentMatrixResponse{}, pkgError.SQLError[any](err, request)
	}
	dbRiskConsultation, err := s.db.GetDpiaRiskAssessmentConsultationByDpiaID(ctx, dpia.ID)
	if err != nil {
		return RiskAssessmentMatrixResponse{}, pkgError.SQLError[any](err, request)
	}
	dbRiskActionPlan, err := s.db.GetDpiaRiskAssessmentActionPlanAndProgressByDpiaID(ctx, dpia.ID)
	if err != nil {
		return RiskAssessmentMatrixResponse{}, pkgError.SQLError[any](err, request)
	}
	dbMitigationMeasures, err := s.db.GetDpiaRiskMitigationMeasuresByDpiaID(ctx, dpia.ID)
	if err != nil {
		return RiskAssessmentMatrixResponse{}, pkgError.SQLError[any](err, request)
	}

	signOffData, err := s.db.GetDpiaSignOffAndRecordOutcomeByDpiaID(ctx, dpia.ID)
	if err != nil {
		return RiskAssessmentMatrixResponse{}, pkgError.SQLError[any](err, request)
	}
	riskMatrix := make([]RiskAssessment, 0)
	for _, matrix := range dbRiskMatrix {
		riskMatrix = append(riskMatrix, RiskAssessment{
			RiskID:          matrix.RiskID.String(),
			RiskName:        matrix.Name,
			RiskDescription: utils.SQLNullStringToString(matrix.Description),
			LikelyHood:      matrix.LikelyHood,
			Severity:        matrix.Severity,
			Overall:         matrix.Overall,
		})
	}
	riskAssessmentMatrix.Risks = riskMatrix

	riskConsultation := make([]RiskConsultation, 0)
	for _, consultation := range dbRiskConsultation {
		riskConsultation = append(riskConsultation, RiskConsultation{
			Type:           consultation.Type,
			PeopleInvolved: consultation.PeopleInvolved,
			AdviceSummary:  consultation.AdviceSummary,
			SignoffDate:    consultation.SignoffDate.Format(time.DateOnly),
		})
	}
	riskAssessmentMatrix.Consultations = riskConsultation

	riskActionPlan := make([]RiskActionPlan, 0)
	for _, plan := range dbRiskActionPlan {
		riskActionPlan = append(riskActionPlan, RiskActionPlan{
			Action:      plan.Action,
			Date:        plan.Date.Format(time.DateOnly),
			Responsible: plan.Responsible,
			Status:      plan.Status,
		})
	}
	riskAssessmentMatrix.ActionPlans = riskActionPlan
	mitigationMeasures := make([]RiskMitigationMeasures, 0)
	for _, mm := range dbMitigationMeasures {
		mitigationMeasures = append(mitigationMeasures, RiskMitigationMeasures{
			RiskReference:     mm.RiskReference,
			MitigationControl: mm.MitigationControl,
			ResidualRisk:      mm.ResidualRisk,
			Effect:            mm.Effect,
			Status:            mm.Status,
		})
	}
	riskAssessmentMatrix.MitigationMeasures = mitigationMeasures

	riskAssessmentMatrix.SignOffData = SignOffData{
		MeasuresApprovedBy:         signOffData.MeasuresApprovedBy,
		MeasuresApprovedAt:         signOffData.MeasuresApprovedAt.Format(time.DateOnly),
		MeasuresApprovedNotes:      utils.SQLNullStringToString(signOffData.MeasuresApprovedNotes),
		ResidualRisksApprovedBy:    signOffData.ResidualRisksApprovedBy,
		ResidualRisksApprovedAt:    signOffData.ResidualRisksApprovedAt.Format(time.DateOnly),
		ResidualRisksApprovedNotes: utils.SQLNullStringToString(signOffData.MeasuresApprovedNotes),
		DpoAdviceProvidedAt:        signOffData.DpoAdviceProvidedAt.Format(time.DateOnly),
		DpoAdviceProvidedNotes:     utils.SQLNullStringToString(signOffData.MeasuresApprovedNotes),
		DpoAdviceSummary:           utils.SQLNullStringToString(signOffData.MeasuresApprovedNotes),
		DpiaReviewedBy:             signOffData.DpiaReviewedBy,
		DpiaReviewedAt:             signOffData.DpiaReviewedAt.Format(time.DateOnly),
		DpiaReviewedNotes:          utils.SQLNullStringToString(signOffData.MeasuresApprovedNotes),
	}

	return riskAssessmentMatrix, nil

}

func (s service) GetAttachments(ctx context.Context, request httpRequests.PagedRequest) (attachments.AttachmentUploadResponse, pkgError.Error) {

	trackingNumber := request.TrackingNumber
	if trackingNumber == "" {
		return attachments.AttachmentUploadResponse{}, pkgError.ValidationError[any](errors.New("Tracking number is required! "), nil)
	}

	return s.attachmentService.GetAttachments(ctx, request)

}

func (s service) canUpdate(ctx context.Context, trackingNumber string) (db.GetDpiaByTrackingNumberRow, error) {

	dpiaByTrackingNumberRow, err := s.db.GetDpiaByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetDpiaByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid tracking number: %s", trackingNumber)), nil)
		}
	}

	if dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusDraft && dpiaByTrackingNumberRow.ApplicationStatus != utils.ApplicationStatusQueried {
		return db.GetDpiaByTrackingNumberRow{}, pkgError.ValidationError[any](errors.New(fmt.Sprintf("You can not update while the dpiaByTrackingNumberRow status is: %s", dpiaByTrackingNumberRow.ApplicationStatus)), nil)
	}

	return dpiaByTrackingNumberRow, nil
}

func (s service) validateDataOption(ctx context.Context, itemId uuid.UUID, options []string) (db.DataCollection, error) {
	item, err := s.db.GetDataCollectionByID(ctx, itemId)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return db.DataCollection{}, pkgError.ValidationError[any](errors.New("Invalid item ID "), err)
		}

		return db.DataCollection{}, pkgError.SQLError[any](err, nil)
	}

	check, missingItems := utils.CheckIfElementsExists(options, item.Options)
	if !check {
		return db.DataCollection{}, errors.New(fmt.Sprintf("Invalid item(s) '%s' selected for %s", missingItems, item.Name))
	}

	return item, nil
}

func (s service) SaveBackGroundInformation(ctx context.Context, request BackgroundInformationRequest) (string, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return "", pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	var appID, registryID uuid.UUID
	var trackingNumber string
	if request.TrackingNumber == "" {
		var err error
		app, err := s.applicationService.CreateApplication(ctx, utils.NullUUID(user.ID()), db.ApplicationTypeDATAPROTECTIONANDIMPACTASSESSMENT, "DPIA")
		if err != nil {
			return "", pkgError.SQLError[any](err, nil)
		}
		registry, err := s.db.GetRegistryEntityByUserId(ctx, user.ID())
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		appID = app.ID
		trackingNumber = app.TrackingNumber
		registryID = registry.ID
	} else {
		dpia, err := s.canUpdate(ctx, request.TrackingNumber)
		if err != nil {
			return "", pkgError.SQLError[any](err, request)
		}
		appID = dpia.ApplicationID
		registryID = dpia.RegistryID
		trackingNumber = dpia.TrackingNumber
	}
	_, err := s.db.UpsertDpia(ctx, db.UpsertDpiaParams{
		ApplicationID:                 appID,
		RegistryID:                    registryID,
		ProcessingActivityDescription: request.ProcessingActivityDescription,
		ProcessingActivityPurpose:     request.ProcessingActivityPurpose,
		ProcessingActivityLegalBasis:  request.ProcessingActivityLegalBasis,
		DataCollectedSecondaryPurpose: request.DataCollectedSecondaryPurpose,
		SecondaryProcessingLegalBasis: request.SecondaryProcessingLegalBasis,
		FunctionCreepPrevention:       request.FunctionCreepPrevention,
		IndividualProcessingBenefits:  request.IndividualProcessingBenefits,
		CompanyProcessingBenefits:     request.CompanyProcessingBenefits,
	})

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	return trackingNumber, nil
}

func (s service) SavePrivacyAssessment(ctx context.Context, request PrivacyAssessmentRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	dpia, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	collection, err := s.validateDataOption(ctx, utils.StringToUUID(request.DataCollectionID), request.Options)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	if collection.Scope != utils.DataCollectionScopeDpiaProcessingActivities {
		return "", pkgError.ValidationError[any](errors.New("Invalid scope for the processing activity data"), request)
	}
	_, err = s.db.UpsertDpiaPrivacyAssessment(ctx, db.UpsertDpiaPrivacyAssessmentParams{
		DpiaID:           dpia.ID,
		DataCollectionID: collection.ID,
		Name:             collection.Name,
		Options:          utils.StringSliceToJsonB(request.Options),
		OtherDescription: utils.StringToNullString(request.OtherDescription),
		DpiaPlace:        utils.StringToNullString(request.DpiaPlace),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to privacy assessment: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveScopeOfProcessing(ctx context.Context, request ScopeOfProcessingRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	dpia, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	qtx := s.db.WithTx(tx)

	err = qtx.DeleteDpiaProcessingScopePersonDataByDpiaID(ctx, dpia.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for _, item := range request.PersonalData {

		dataCollection, err := s.validateDataOption(ctx, utils.StringToUUID(item.ItemId), item.Options)
		if err != nil {
			return "", pkgError.ValidationError[any](err, request)
		}

		if dataCollection.Scope != utils.DataCollectionScopePersonalData {
			return "", pkgError.ValidationError[any](errors.New(fmt.Sprintf("Invalid data collection scope: %s, its not for SECURITY_MEASURES", dataCollection.Scope)), request)
		}

		_, err = qtx.CreateDpiaProcessingScopePersonData(ctx, db.CreateDpiaProcessingScopePersonDataParams{
			DpiaID:            dpia.ID,
			DataCollectionID:  dataCollection.ID,
			Name:              dataCollection.Name,
			Options:           utils.StringSliceToJsonB(item.Options),
			OtherDataCategory: utils.StringToNullString(item.OtherDataCategory),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to save personal data collection point: %s:%w", dataCollection.Name, err), request)
		}
	}

	_, err = qtx.UpsertDpiaProcessingScope(ctx, db.UpsertDpiaProcessingScopeParams{
		DpiaID:                               dpia.ID,
		DataProcessingJustification:          request.DataProcessingJustification,
		DataCollectionFrequency:              request.DataCollectionFrequency,
		DataCollectionProcedures:             utils.StringSliceToJsonB(request.DataCollectionProcedure),
		RetentionPolicy:                      request.RetentionPolicy,
		RetentionJustification:               request.RetentionJustification,
		GeographicalScopeAndRegulatoryImpact: request.GeographicalScopeAndRegulatoryImpact,
		StorageMethodsAndSecurity:            request.StorageMethodsAndSecurity,
		ProcessingIntrusivenessAssessment:    request.ProcessingIntrusivenessAssessment,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to save processing scope info: %w", err), request)
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveNatureOfProcessing(ctx context.Context, request NatureOfDataProcessingRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	dpia, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	// Upsert containment_recovery
	_, err = s.db.UpsertDpiaProcessingNature(ctx, db.UpsertDpiaProcessingNatureParams{
		DpiaID:                           dpia.ID,
		DataDeletionProtocol:             request.DataDeletionProtocol,
		DataSources:                      utils.StringSliceToJsonB(request.DataSources),
		DataSourcesOtherDescription:      utils.StringToNullString(request.DataSourcesOtherDescription),
		DataRecipients:                   utils.StringToNullString(request.DataRecipients),
		DataAutomatedDecisionsProcessing: utils.StringToNullString(request.DataAutomatedDecisionsProcessing),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to save nature of processing info: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveContextOfProcessing(ctx context.Context, request ContextOfProcessingRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	dpia, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = s.db.UpsertDpiaProcessingContext(ctx, db.UpsertDpiaProcessingContextParams{
		DpiaID:                           dpia.ID,
		IndividualRelationship:           utils.StringSliceToJsonB(request.IndividualRelationship),
		OtherIndividualRelationship:      utils.StringToNullString(request.OtherIndividualRelationship),
		IndividualDataControl:            request.IndividualDataControl,
		IndividualsExpectDataUsage:       request.IndividualsExpectDataUsage,
		IncludesChildrenOrVulnerableData: request.IncludesChildrenOrVulnerableData,
		IndividualsArePaid:               request.IndividualsArePaid,
		DataAccuracyMeasures:             request.DataAccuracyMeasures,
		PriorRiskAndInnovationAssessment: request.PriorRiskAndInnovationAssessment,
		IsNovelProcessing:                request.IsNovelProcessing,
		StateOfTechnology:                request.StateOfTechnology,
		HasPublicConcern:                 request.HasPublicConcern,
		AdheresToApprovedCodeOfConduct:   request.AdheresToApprovedCodeOfConduct,
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to save context of processing info: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveConsultationAndRights(ctx context.Context, request ConsultationAndRightsRequest) (string, pkgError.Error) {
	err := request.Validate()
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	dpia, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	_, err = s.db.UpsertDpiaConsultationAndRights(ctx, db.UpsertDpiaConsultationAndRightsParams{
		DpiaID:                                  dpia.ID,
		IndividualDataControl:                   request.IndividualDataControl,
		HasSufficientInformationForTransparency: request.HasSufficientInformationForTransparency,
		StakeholderConsultation:                 request.StakeholderConsultation,
		UnplannedConsultationJustification:      request.UnplannedConsultationJustification,
		OrganizationInvolvement:                 request.OrganizationInvolvement,
		NotificationMechanism:                   request.NotificationMechanism,
		RequiresProcessorAssistance:             request.RequiresProcessorAssistance,
		RequiresExpertAssistance:                request.RequiresExpertAssistance,
		DataSubjectRights:                       request.DataSubjectRights,
		ReliesOnConsent:                         request.ReliesOnConsent,
		ConsentMechanism:                        utils.StringToNullString(request.ConsentMechanism),
		InternationalSafeguardMechanisms:        utils.StringToNullString(request.InternationalSafeguardMechanisms),
	})
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to save DPIA consultation and rights info: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveRiskAssessmentMatrix(ctx context.Context, request RiskAssessmentMatrixRequest) (string, pkgError.Error) {
	dpia, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("unable to start transaction: %w", err), request)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback(ctx)
			panic(r)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	qtx := s.db.WithTx(tx)

	err = qtx.DeleteDpiaRiskAssessmentMatrixByDpiaID(ctx, dpia.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	for index, risk := range request.Risks {
		_, err = qtx.CreateDpiaRiskAssessmentMatrix(ctx, db.CreateDpiaRiskAssessmentMatrixParams{
			DpiaID:     dpia.ID,
			RiskID:     utils.StringToUUID(risk.RiskID),
			LikelyHood: risk.LikelyHood,
			Severity:   risk.Severity,
			Overall:    risk.Overall,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to save risk assessment matrix at position %d: %w", index, err), request)
		}
	}
	err = qtx.DeleteDpiaRiskAssessmentActionPlanByDpiaID(ctx, dpia.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for position, ap := range request.ActionPlans {
		_, err = qtx.CreateDpiaRiskAssessmentActionPlanAndProgress(ctx, db.CreateDpiaRiskAssessmentActionPlanAndProgressParams{
			DpiaID:      dpia.ID,
			Action:      ap.Action,
			Date:        utils.StringToTime(ap.Date),
			Responsible: ap.Responsible,
			Column5:     ap.Status,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save risk assessment action plan at position: %d:%w", position, err)), request)
		}
	}

	err = qtx.DeleteDpiaRiskMitigationMeasureByDpiaID(ctx, dpia.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for position, mm := range request.MitigationMeasures {
		_, err = qtx.CreateDpiaRiskMitigationMeasure(ctx, db.CreateDpiaRiskMitigationMeasureParams{
			DpiaID:            dpia.ID,
			RiskReference:     mm.RiskReference,
			MitigationControl: mm.MitigationControl,
			ResidualRisk:      mm.ResidualRisk,
			Effect:            mm.Effect,
			Status:            mm.Status,
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.New(fmt.Sprintf("Unable to save risk mitigation measure at position: %d:%w", position, err)), request)
		}
	}

	err = qtx.DeleteDpiaRiskAssessmentConsultationByDpiaID(ctx, dpia.ID)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}
	for index, con := range request.Consultations {
		_, err = qtx.CreateDpiaRiskAssessmentConsultation(ctx, db.CreateDpiaRiskAssessmentConsultationParams{
			DpiaID:         dpia.ID,
			Type:           con.Type,
			PeopleInvolved: con.PeopleInvolved,
			AdviceSummary:  con.AdviceSummary,
			SignoffDate:    utils.StringToTime(con.SignoffDate),
		})

		if err != nil {
			return "", pkgError.SQLError[any](errors.Errorf("Unable to save risk assessment consultation at position %d: %w", index, err), request)
		}
	}

	_, err = qtx.UpsertDpiaSignOffAndRecordOutcome(ctx, db.UpsertDpiaSignOffAndRecordOutcomeParams{
		DpiaID:                     dpia.ID,
		MeasuresApprovedBy:         request.SignOffData.MeasuresApprovedBy,
		MeasuresApprovedAt:         utils.StringToTime(request.SignOffData.MeasuresApprovedAt),
		MeasuresApprovedNotes:      utils.StringToNullString(request.SignOffData.MeasuresApprovedNotes),
		ResidualRisksApprovedBy:    request.SignOffData.ResidualRisksApprovedBy,
		ResidualRisksApprovedAt:    utils.StringToTime(request.SignOffData.ResidualRisksApprovedAt),
		ResidualRisksApprovedNotes: utils.StringToNullString(request.SignOffData.ResidualRisksApprovedNotes),
		DpoAdviceProvidedAt:        utils.StringToTime(request.SignOffData.DpoAdviceProvidedAt),
		DpoAdviceProvidedNotes:     utils.StringToNullString(request.SignOffData.DpoAdviceProvidedNotes),
		DpoAdviceSummary:           utils.StringToNullString(request.SignOffData.DpoAdviceSummary),
		DpiaReviewedBy:             request.SignOffData.DpiaReviewedBy,
		DpiaReviewedAt:             utils.StringToTime(request.SignOffData.DpiaReviewedAt),
		DpiaReviewedNotes:          utils.StringToNullString(request.SignOffData.DpiaReviewedNotes),
	})
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf(
			"unable to commit transaction: %w", err), request)
	}

	return request.TrackingNumber, nil
}

func (s service) SaveAttachments(ctx context.Context, request attachments.AttachmentUploadRequest) (string, pkgError.Error) {
	_, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.ValidationError[any](err, request)
	}
	return s.attachmentService.SaveAttachments(ctx, request)
}

func (s service) Submit(ctx context.Context, request SubmitRequest) (string, pkgError.Error) {
	reg, err := s.canUpdate(ctx, request.TrackingNumber)
	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	app, err := s.db.FindApplicationByID(ctx, reg.ApplicationID)
	if err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return "", pkgError.SQLError[any](fmt.Errorf("failed to begin tx: %w", err), request)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
			return
		}
		err = tx.Commit(ctx)
	}()

	qtx := s.db.WithTx(tx)
	if _, err = qtx.UpdateApplicationStatus(ctx, db.UpdateApplicationStatusParams{
		Status: "SUBMITTED",
		ID:     app.ID,
	}); err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	var data pgtype.JSONB
	data.Set(nil)

	if _, err = qtx.CreateApplicationStatus(ctx, db.CreateApplicationStatusParams{
		ApplicationID: app.ID,
		Status:        utils.ApplicationStatusSubmitted,
		Type:          "USER",
		UserID:        app.UserID,
		Data:          data,
		Level:         1,
	}); err != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	// batch
	batch := qtx.CreatePendingActionsBatch(ctx, []db.CreatePendingActionsBatchParams{
		{ApplicationID: app.ID, UserType: "TECHNICAL", ApprovalLevel: 1},
		{ApplicationID: app.ID, UserType: "COMPLIANCE", ApprovalLevel: 1},
	})

	errFound := false
	batch.Query(func(i int, actions []db.PendingAction, berr error) {
		if berr != nil {
			errFound = true
		}
	})
	if cerr := batch.Close(); cerr != nil {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}
	if errFound {
		return "", pkgError.ValidationError[any](fmt.Errorf("failed updating app status: %w", err), request)
	}

	if err != nil {
		return "", pkgError.SQLError[any](err, request)
	}

	user, err := utils.ResolveUser(ctx)
	if err != nil {
		fmt.Println(err.Error())
		return reg.TrackingNumber, nil
	}

	notificationPayload := external.NotificationPayload{
		Template:  external.TemplateApplicationSubmitted,
		MessageID: nil,
		Recipients: []external.Recipient{{
			Email: user.Email,
			Phone: utils.FormatUgandanNumber(user.GetPhone()),
			Name:  user.GetFullName(),
		}},
		Data: map[string]any{
			"name":           user.GetFullName(),
			"trackingNumber": request.TrackingNumber,
		},
	}

	notificationClient := external.NewNotificationClient(s.config.App.Notify.BaseUrl)
	notificationClient.AttemptSendingLater(notificationPayload)

	return reg.TrackingNumber, nil

}

func (s service) GetUserDpiaApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil {
		return httpRequests.Pagination{}, pkgError.InternalError[any](fmt.Errorf("user not authorized"), nil)
	}
	return s.FilterDpiaApplications(ctx, user.ID(), request)
}
func (s service) FilterDpiaApplications(ctx context.Context, userId uuid.UUID, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {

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

	count, err := s.db.CountDpiaApplications(ctx, db.CountDpiaApplicationsParams{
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

	data, err := s.db.ListDpiaApplications(ctx, db.ListDpiaApplicationsParams{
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

	res := make([]DpiaRowResponse, 0)

	for _, item := range data {
		res = append(res, DpiaRowResponse{
			ID:                item.ID,
			TrackingNumber:    item.TrackingNumber,
			ApplicationID:     item.ApplicationID,
			ApplicationStatus: item.ApplicationStatus,
			RegistryID:        item.RegistryID,
			Handlers:          item.Handlers,
			Name:              item.Name,
			Email:             item.Email,
			Phone:             item.Phone,
			Address:           item.StreetAddress,
			VillageID:         item.VillageID,
			CreatedAt:         item.ApplicationCreatedAt.Format(time.DateTime),
			UpdatedAt:         item.ApplicationUpdatedAt.Format(time.DateTime),
		})
	}

	pagination.Rows = res

	return pagination, nil
}

func (s service) GetDpiaApplications(ctx context.Context, request httpRequests.PagedRequest) (httpRequests.Pagination, pkgError.Error) {
	return s.FilterDpiaApplications(ctx, uuid.Nil, request)
}
