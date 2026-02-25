package configurations

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	pkgErrors "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgx/v4"
)

type ServiceImp interface {
	DeleteClassifications(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	Classifications(ctx context.Context, request httpRequests.PagedRequest) ([]ClassificationResponse, pkgErrors.Error)
	ClassificationsRegulators(ctx context.Context, request ClassificationRegulatorFilter) ([]ClassificationRegulatorResponse, pkgErrors.Error)
	DataDisclosureBodyPurposes(ctx context.Context, request DisclosureBodyPurposeFilter) ([]BodyPurposeResponse, pkgErrors.Error)
	Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, pkgErrors.Error)
	DeleteRegulators(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	NatureOfBusiness(ctx context.Context, request NatureOfBusinessFilter) ([]NatureOfBusinessResponse, pkgErrors.Error)
	DeleteNatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	DpoTitles(ctx context.Context, request httpRequests.PagedRequest) ([]DpoTitleResponse, pkgErrors.Error)
	DeleteDpoTitles(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	EducationQualifications(ctx context.Context, request httpRequests.PagedRequest) ([]EducationQualificationResponse, pkgErrors.Error)
	DeleteEducationQualifications(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	ProfessionalCertifications(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalCertificationResponse, pkgErrors.Error)
	DeleteProfessionalCertifications(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	ProfessionalMemberships(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalMembershipResponse, pkgErrors.Error)
	DeleteProfessionalMemberships(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	DataCollections(ctx context.Context, request DataCollectionFilter) ([]DataToBeCollectedResponse, pkgErrors.Error)
	LawsForDataCollection(ctx context.Context, request httpRequests.PagedRequest) ([]LawsForDataCollectionResponse, pkgErrors.Error)
	BreachTypes(ctx context.Context, request httpRequests.PagedRequest) ([]BreachTypeResponse, pkgErrors.Error)
	ComplaintTypes(ctx context.Context, request httpRequests.PagedRequest) ([]ComplaintTypeResponse, pkgErrors.Error)
	NatureOfComplaints(ctx context.Context, request NatureOfComplaintFilter) ([]NatureOfComplaintResponse, pkgErrors.Error)
	GetSettings(ctx context.Context, request httpRequests.PagedRequest) ([]SettingResponse, pkgErrors.Error)

	DeleteDataToBeCollected(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	DeleteBreachType(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	DeleteLawsForDataCollection(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	DataDisclosureBodies(ctx context.Context, request httpRequests.PagedRequest) ([]DisclosureBodyResponse, pkgErrors.Error)
	DeleteDataDisclosurePersonBodies(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
	DataDisclosurePurposes(ctx context.Context, request httpRequests.PagedRequest) ([]DisclosurePurposeResponse, pkgErrors.Error)
	DeleteDisclosurePurposes(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)

	AddClassifications(ctx context.Context, request ClassificationsRequest) (ClassificationResponse, pkgErrors.Error)
	AddRegulators(ctx context.Context, request RegulatorRequest) (RegulatorResponse, pkgErrors.Error)
	AddClassificationRegulator(ctx context.Context, request ClassificationRegulatorRequest) (ClassificationRegulatorResponse, pkgErrors.Error)
	AddDisclosureBodyPurpose(ctx context.Context, request BodyPurposeRequest) (BodyPurposeResponse, pkgErrors.Error)
	AddNatureOfBusiness(ctx context.Context, request NatureOfBusinessRequest) (NatureOfBusinessResponse, pkgErrors.Error)
	AddDpoTitles(ctx context.Context, request DpoTitleRequest) (DpoTitleResponse, pkgErrors.Error)
	AddEducationQualifications(ctx context.Context, request EducationQualificationRequest) (EducationQualificationResponse, pkgErrors.Error)
	AddProfessionalCertifications(ctx context.Context, request ProfessionalCertificationRequest) (ProfessionalCertificationResponse, pkgErrors.Error)
	AddProfessionalMemberships(ctx context.Context, request ProfessionalMembershipRequest) (ProfessionalMembershipResponse, pkgErrors.Error)
	AddDataCollections(ctx context.Context, request DataToBeCollectedRequest) (DataToBeCollectedResponse, pkgErrors.Error)
	AddDisclosureBody(ctx context.Context, request DataDisclosurePersonBodyRequest) (DisclosureBodyResponse, pkgErrors.Error)
	AddLawsForDataCollection(ctx context.Context, request LawsForDataCollectionRequest) (LawsForDataCollectionResponse, pkgErrors.Error)
	AddDisclosurePurpose(ctx context.Context, request DisclosurePurposeRequest) (DisclosurePurposeResponse, pkgErrors.Error)
	AddBreachType(ctx context.Context, request BreachTypeRequest) (BreachTypeResponse, pkgErrors.Error)
	AddStamp(ctx context.Context, request Stamp) (Stamp, pkgErrors.Error)
	AddTaxHead(ctx context.Context, request TaxHeadRequest) (TaxHeadResponse, pkgErrors.Error)

	DpiaRisks(ctx context.Context, request httpRequests.PagedRequest) ([]DpiaRiskResponse, pkgErrors.Error)
	AdequacyAssessmentSections(ctx context.Context, request httpRequests.PagedRequest) ([]AdequacyAssessmentSectionResponse, pkgErrors.Error)

	SaveSettings(ctx context.Context, request SettingsRequest) (SettingResponse, pkgErrors.Error)
	GetStamp(ctx context.Context, request httpRequests.PagedRequest) (Stamp, pkgErrors.Error)

	GetTaxHeads(ctx context.Context, request httpRequests.PagedRequest) ([]TaxHeadResponse, pkgErrors.Error)
	GetApplicationTaxHeads(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationTaxHeadResponse, pkgErrors.Error)
	AddApplicationTaxHead(ctx context.Context, request ApplicationTaxHeadRequest) (ApplicationTaxHeadResponse, pkgErrors.Error)

	GetServiceCosts(ctx context.Context, request httpRequests.PagedRequest) ([]ServiceCostResponse, pkgErrors.Error)
	AddServiceCost(ctx context.Context, request ServiceCostRequest) (ServiceCostResponse, pkgErrors.Error)
	DeleteServiceCost(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)

	GetBillableServices(ctx context.Context, request BillableServiceFilter) ([]BillableServiceResponse, pkgErrors.Error)
	AddBillableService(ctx context.Context, request BillableServiceRequest) (BillableServiceResponse, pkgErrors.Error)
	DeleteBillableService(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error)
}

func NewConfigurationsServiceImpl(db *sql.SqlDB, config *config.Config) ServiceImp {
	return &service{
		db:     db,
		config: config,
	}
}

type service struct {
	db     *sql.SqlDB
	config *config.Config
}

func (s service) GetStamp(ctx context.Context, request httpRequests.PagedRequest) (Stamp, pkgErrors.Error) {
	stamp, err := s.db.GetSettingByKey(ctx, utils.SettingsStamp)
	if err != nil {
		return Stamp{}, nil
	}
	return Stamp{StampFileName: stamp.Value}, nil
}

func (s service) AddStamp(ctx context.Context, request Stamp) (Stamp, pkgErrors.Error) {
	stamp, err := s.db.CreateSystemSetting(ctx, db.CreateSystemSettingParams{
		Type:  "string",
		Value: request.StampFileName,
		Key:   utils.SettingsStamp,
	})
	if err != nil {
		return Stamp{}, nil
	}
	return Stamp{StampFileName: stamp.Value}, nil
}

func (s service) SaveSettings(ctx context.Context, request SettingsRequest) (SettingResponse, pkgErrors.Error) {

	// --- begin tx ---
	tx, err := s.db.DB.BeginTx(ctx, utils.TxOptions())
	if err != nil {
		return SettingResponse{}, pkgErrors.InternalError[any](fmt.Errorf("failed to start transaction"), request)
	}

	qtx := s.db.WithTx(tx)

	// rollback on error
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	for _, s := range request.Settings {
		_, err = qtx.CreateSystemSetting(ctx, db.CreateSystemSettingParams{
			Type:  s.Type,
			Key:   s.Key,
			Value: s.Value,
		})
	}
	err = tx.Commit(ctx)
	if err != nil {
		return SettingResponse{}, pkgErrors.SQLError[any](errors.New("Unable to commit transaction "), request)
	}

	return SettingResponse{}, nil
}

func (s service) GetSettings(ctx context.Context, request httpRequests.PagedRequest) ([]SettingResponse, pkgErrors.Error) {
	data, err := s.db.ListSettings(ctx, db.ListSettingsParams{
		Limit:  1000,
		Offset: 0,
	})
	if err != nil {
		return []SettingResponse{}, pkgErrors.SQLError[any](err, request)
	}
	settings := make([]SettingResponse, len(data))
	for i, sett := range data {
		settings[i] = SettingResponse{
			Key:   sett.Key,
			Type:  sett.Type,
			Value: sett.Value,
		}
	}
	return settings, nil
}

func (s service) ComplaintTypes(ctx context.Context, request httpRequests.PagedRequest) ([]ComplaintTypeResponse, pkgErrors.Error) {
	data, err := s.db.ListComplaintTypes(ctx)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []ComplaintTypeResponse{}, nil
		}
	}

	response := make([]ComplaintTypeResponse, 0)

	for _, i := range data {
		response = append(response, ComplaintTypeResponse{
			Id:   i.ID,
			Name: i.Name,
		})
	}

	return response, nil
}

func (s service) GetTaxHeads(ctx context.Context, request httpRequests.PagedRequest) ([]TaxHeadResponse, pkgErrors.Error) {
	data, err := s.db.ListTaxHeads(ctx, db.ListTaxHeadsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []TaxHeadResponse{}, nil
		}
	}

	response := make([]TaxHeadResponse, len(data))

	for i, taxHead := range data {
		response[i] = TaxHeadResponse{
			Id:          taxHead.ID,
			Name:        taxHead.Name,
			Code:        taxHead.Code,
			Description: taxHead.Description,
			Status:      taxHead.Status,
		}
	}

	return response, nil
}

func (s service) GetApplicationTaxHeads(ctx context.Context, request httpRequests.PagedRequest) ([]ApplicationTaxHeadResponse, pkgErrors.Error) {
	data, err := s.db.ListApplicationTaxHeads(ctx, db.ListApplicationTaxHeadsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []ApplicationTaxHeadResponse{}, nil
		}
	}

	response := make([]ApplicationTaxHeadResponse, len(data))

	for i, taxHead := range data {
		response[i] = ApplicationTaxHeadResponse{
			Id:              taxHead.ID,
			TaxHeadId:       taxHead.TaxHeadID,
			ApplicationType: taxHead.ApplicationType,
			TaxHeadName:     taxHead.TaxHeadName,
			TaxHeadCode:     taxHead.TaxHeadCode,
		}
	}

	return response, nil
}

func (s service) NatureOfComplaints(ctx context.Context, request NatureOfComplaintFilter) ([]NatureOfComplaintResponse, pkgErrors.Error) {
	data, err := s.db.ListNatureOfComplaints(ctx, db.ListNatureOfComplaintsParams{
		HasSearch:          request.Search != "",
		Search:             request.Search,
		HasComplaintTypeID: request.ComplaintTypeId != "",
		ComplaintTypeID:    utils.StringToUUID(request.ComplaintTypeId),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []NatureOfComplaintResponse{}, nil
		}
	}

	response := make([]NatureOfComplaintResponse, 0)

	for _, i := range data {
		response = append(response, NatureOfComplaintResponse{
			Id:              i.ID,
			ComplaintTypeId: i.ComplaintTypeID,
			Name:            i.Name,
		})
	}

	return response, nil
}

func (s service) AddDisclosureBodyPurpose(ctx context.Context, request BodyPurposeRequest) (BodyPurposeResponse, pkgErrors.Error) {
	var disclosureBodyPurpose db.DisclosureBodyPurpose
	var err error
	if request.Id == "" {
		disclosureBodyPurpose, err = s.db.CreateDisclosureBodyPurpose(ctx, db.CreateDisclosureBodyPurposeParams{
			BodyID:    utils.StringToUUID(request.BodyId),
			PurposeID: utils.StringToUUID(request.PurposeId),
		})
	} else {
		disclosureBodyPurpose, err = s.db.UpdateDisclosureBodyPurpose(ctx, db.UpdateDisclosureBodyPurposeParams{
			ID:        utils.StringToUUID(request.Id),
			BodyID:    utils.StringToUUID(request.BodyId),
			PurposeID: utils.StringToUUID(request.PurposeId),
		})
	}
	if err != nil {
		return BodyPurposeResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return BodyPurposeResponse{
		Id:        disclosureBodyPurpose.ID,
		BodyId:    disclosureBodyPurpose.BodyID,
		PurposeId: disclosureBodyPurpose.PurposeID,
	}, nil
}

func (s service) AdequacyAssessmentSections(ctx context.Context, request httpRequests.PagedRequest) ([]AdequacyAssessmentSectionResponse, pkgErrors.Error) {
	status := request.Status
	if status == "" {
		status = utils.StatusActive
	}

	data, err := s.db.ListAdequacyAssessmentSections(ctx, db.ListAdequacyAssessmentSectionsParams{
		Column1: request.Search,
		Column2: status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []AdequacyAssessmentSectionResponse{}, nil
		}
	}

	response := make([]AdequacyAssessmentSectionResponse, 0)

	for _, i := range data {
		response = append(response, AdequacyAssessmentSectionResponse{
			Id:          i.ID,
			Status:      i.Status,
			Description: i.Description,
		})
	}

	return response, nil
}

func (s service) DpiaRisks(ctx context.Context, request httpRequests.PagedRequest) ([]DpiaRiskResponse, pkgErrors.Error) {
	status := request.Status
	if status == "" {
		status = utils.StatusActive
	}

	data, err := s.db.ListDpiaRisks(ctx, db.ListDpiaRisksParams{
		Column1: request.Search,
		Column2: status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []DpiaRiskResponse{}, nil
		}
	}

	response := make([]DpiaRiskResponse, 0)

	for _, i := range data {
		response = append(response, DpiaRiskResponse{
			Id:          i.ID,
			Name:        i.Name,
			Status:      i.Status,
			Description: i.Description.String,
		})
	}

	return response, nil

}

func (s service) DeleteBreachType(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetBreachTypeById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteBreachTypeById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateBreachTypeById(ctx, db.UpdateBreachTypeByIdParams{
		Status:      utils.StatusInActive,
		ID:          id,
		Name:        data.Name,
		Description: data.Description,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) AddBreachType(ctx context.Context, request BreachTypeRequest) (BreachTypeResponse, pkgErrors.Error) {
	var breachType db.BreachType
	var err error
	breachType, err = s.db.CreateBreachType(ctx, db.CreateBreachTypeParams{
		Upper:       request.Name,
		Description: utils.StringToNullString(request.Description),
		Column3:     utils.StatusActive,
	})

	if err != nil {
		return BreachTypeResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return BreachTypeResponse{
		Id:          breachType.ID,
		Name:        breachType.Name,
		Description: breachType.Description.String,
		Status:      breachType.Status,
	}, nil
}

func (s service) BreachTypes(ctx context.Context, request httpRequests.PagedRequest) ([]BreachTypeResponse, pkgErrors.Error) {
	status := request.Status
	if status == "" {
		status = utils.StatusActive
	}

	data, err := s.db.ListBreachTypes(ctx, db.ListBreachTypesParams{
		Column1: request.Search,
		Column2: status,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []BreachTypeResponse{}, nil
		}
	}

	response := make([]BreachTypeResponse, 0)

	for _, i := range data {
		response = append(response, BreachTypeResponse{
			Id:          i.ID,
			Name:        i.Name,
			Status:      i.Status,
			Description: i.Description.String,
		})
	}

	return response, nil
}

func (s service) DeleteClassifications(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetClassificationById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteClassificationById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateClassification(ctx, db.UpdateClassificationParams{
		Status:      utils.StatusInActive,
		ID:          id,
		Description: data.Description,
		Code:        data.Code,
		ParentID:    data.ParentID,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteRegulators(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetRegulatorById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteRegulatorById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateRegulator(ctx, db.UpdateRegulatorParams{
		Status: utils.StatusInActive,
		ID:     id,
		Name:   data.Name,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteNatureOfBusiness(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetNatureOfBusinessById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteNatureOfBusinessById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateNatureOfBusiness(ctx, db.UpdateNatureOfBusinessParams{
		Status: utils.StatusInActive,
		ID:     id,
		Name:   data.Name,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteDpoTitles(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetPdpoDpoTitleById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeletePdpoDpoTitleById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdatePdpoDpoTitle(ctx, db.UpdatePdpoDpoTitleParams{
		Status:      utils.StatusInActive,
		ID:          id,
		Name:        data.Name,
		Description: data.Description,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteEducationQualifications(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetEducationQualificationById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteEducationQualificationById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateEducationQualification(ctx, db.UpdateEducationQualificationParams{
		ProvideCourse: true,
		ID:            id,
		Name:          data.Name,
		Description:   data.Description,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteProfessionalCertifications(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetProfessionalCertificationById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteProfessionalCertificationById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateProfessionalCertification(ctx, db.UpdateProfessionalCertificationParams{
		Status:      utils.StatusInActive,
		ID:          id,
		Name:        data.Name,
		Description: data.Description,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteProfessionalMemberships(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetProfessionalMembershipById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteProfessionalMembershipById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateProfessionalMembership(ctx, db.UpdateProfessionalMembershipParams{
		Status:      utils.StatusInActive,
		ID:          id,
		Name:        data.Name,
		Description: data.Description,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteLawsForDataCollection(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetLawForDataCollectionById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteLawForDataCollectionById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateLawForDataCollectionById(ctx, db.UpdateLawForDataCollectionByIdParams{
		Status:      utils.StatusInActive,
		ID:          id,
		Name:        data.Name,
		Description: data.Description,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteDataDisclosurePersonBodies(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	data, err := s.db.GetDisclosureBody(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteDisclosureBody(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateDisclosureBody(ctx, db.UpdateDisclosureBodyParams{
		Status: utils.StatusInActive,
		ID:     id,
		Name:   data.Name,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteDisclosurePurposes(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {

	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	_, err := s.db.GetDisclosurePurpose(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Data disclosure purpose does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteDisclosurePurpose(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateDisclosurePurposeStatus(ctx, db.UpdateDisclosurePurposeStatusParams{
		Status: utils.StatusInActive,
		ID:     id,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status updated", nil
}

func (s service) DeleteDataToBeCollected(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID. "), request.Query)
	}

	id := utils.StringToUUID(idString)
	_, err := s.db.GetDataCollectionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist "), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteDataCollectionById(ctx, id)
	if err == nil {
		return "Deleted successfully", nil
	}

	_, err = s.db.UpdateDataCollectionStatusById(ctx, db.UpdateDataCollectionStatusByIdParams{
		Status: utils.StatusInActive,
		ID:     id,
	})

	if err != nil {
		return "", pkgErrors.ValidationError[any](errors.New("Inactivating item failed!, try again later "), err.Error())
	}

	return "Could not delete, status", nil
}

func (s service) AddClassifications(ctx context.Context, request ClassificationsRequest) (ClassificationResponse, pkgErrors.Error) {
	var (
		classification db.Classification
		err            error
	)
	if request.Id == "" {
		classification, err = s.db.CreateClassification(ctx, db.CreateClassificationParams{
			Code:        request.Code,
			Description: request.Description,
			Column4:     utils.StatusActive,
			ParentID:    utils.NullUUID(utils.StringToUUID(request.ParentId)),
		})
	} else {
		classification, err = s.db.UpdateClassification(ctx, db.UpdateClassificationParams{
			ID:          utils.StringToUUID(request.Id),
			Code:        request.Code,
			Description: request.Description,
			Status:      utils.StatusActive,
			ParentID:    utils.NullUUID(utils.StringToUUID(request.ParentId)),
		})
	}

	if err != nil {
		return ClassificationResponse{}, pkgErrors.SQLError[any](err, request)
	}

	return ClassificationResponse{
		Id:          classification.ID,
		ParentId:    classification.ParentID,
		Code:        classification.Code,
		Description: classification.Description,
		Status:      utils.StatusActive,
	}, nil
}

func (s service) AddRegulators(ctx context.Context, request RegulatorRequest) (RegulatorResponse, pkgErrors.Error) {
	var regulator db.Regulator
	var err error
	if request.Id == "" {
		regulator, err = s.db.CreateRegulator(ctx, db.CreateRegulatorParams{
			Name:    request.Name,
			Column2: utils.StatusActive,
		})
	} else {
		regulator, err = s.db.UpdateRegulator(ctx, db.UpdateRegulatorParams{
			ID:   utils.StringToUUID(request.Id),
			Name: request.Name,
		})
	}
	if err != nil {
		return RegulatorResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return RegulatorResponse{
		Id:     regulator.ID,
		Name:   regulator.Name,
		Status: regulator.Status,
	}, nil
}
func (s service) AddClassificationRegulator(ctx context.Context, request ClassificationRegulatorRequest) (ClassificationRegulatorResponse, pkgErrors.Error) {
	var regulator db.ClassificationRegulator
	var err error
	if request.Id == "" {
		regulator, err = s.db.CreateClassificationRegulator(ctx, db.CreateClassificationRegulatorParams{
			ClassificationID: utils.StringToUUID(request.ClassificationId),
			RegulatorID:      utils.StringToUUID(request.RegulatorId),
		})
	} else {
		regulator, err = s.db.UpdateClassificationRegulator(ctx, db.UpdateClassificationRegulatorParams{
			ID:               utils.StringToUUID(request.Id),
			ClassificationID: utils.StringToUUID(request.ClassificationId),
			RegulatorID:      utils.StringToUUID(request.RegulatorId),
		})
	}
	if err != nil {
		return ClassificationRegulatorResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ClassificationRegulatorResponse{
		Id:               regulator.ID,
		ClassificationId: regulator.ClassificationID,
		RegulatorId:      regulator.RegulatorID,
	}, nil
}

func (s service) AddNatureOfBusiness(ctx context.Context, request NatureOfBusinessRequest) (NatureOfBusinessResponse, pkgErrors.Error) {
	var nob db.NatureOfBusiness
	var err error
	if request.ClassificationId == "" {
		return NatureOfBusinessResponse{}, pkgErrors.ValidationError[any](errors.New("classification is required"), request)
	}

	if request.Id == "" {
		nob, err = s.db.CreateNatureOfBusiness(ctx, db.CreateNatureOfBusinessParams{
			Name:             request.Name,
			ClassificationID: utils.StringToUUID(request.ClassificationId),
		})
	} else {
		nob, err = s.db.UpdateNatureOfBusiness(ctx, db.UpdateNatureOfBusinessParams{
			ID:               utils.StringToUUID(request.Id),
			Name:             request.Name,
			Status:           "ACTIVE",
			ClassificationID: utils.StringToUUID(request.ClassificationId),
		})
	}
	if err != nil {
		return NatureOfBusinessResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return NatureOfBusinessResponse{
		Id:               nob.ID,
		ClassificationId: nob.ClassificationID,
		Name:             nob.Name,
		Status:           nob.Status,
	}, nil
}

func (s service) AddDpoTitles(ctx context.Context, request DpoTitleRequest) (DpoTitleResponse, pkgErrors.Error) {
	var title db.PdpoDpoTitle
	var err error
	if request.Id == "" {
		title, err = s.db.CreatePdpoDpoTitle(ctx, db.CreatePdpoDpoTitleParams{
			Name:        request.Name,
			Description: utils.StringToNullString(request.Description),
			Column3:     request.Status,
		})
	} else {
		title, err = s.db.UpdatePdpoDpoTitle(ctx, db.UpdatePdpoDpoTitleParams{
			ID:          utils.StringToUUID(request.Id),
			Name:        request.Name,
			Description: utils.StringToNullString(request.Description),
			Status:      request.Status,
		})
	}
	if err != nil {
		return DpoTitleResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return DpoTitleResponse{
		Id:          title.ID,
		Name:        title.Name,
		Description: title.Description.String,
		Status:      title.Status,
	}, nil
}

func (s service) AddEducationQualifications(ctx context.Context, request EducationQualificationRequest) (EducationQualificationResponse, pkgErrors.Error) {
	var qualification db.EducationQualification
	var err error
	if request.Id == "" {
		qualification, err = s.db.CreateEducationQualification(ctx, db.CreateEducationQualificationParams{
			Name:          request.Name,
			Description:   utils.StringToNullString(request.Description),
			ProvideCourse: request.ProvideCourse,
		})
	} else {
		qualification, err = s.db.UpdateEducationQualification(ctx, db.UpdateEducationQualificationParams{
			ID:            utils.StringToUUID(request.Id),
			Name:          request.Name,
			Description:   utils.StringToNullString(request.Description),
			ProvideCourse: true,
		})
	}
	if err != nil {
		return EducationQualificationResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return EducationQualificationResponse{
		Id:            qualification.ID,
		Name:          qualification.Name,
		Description:   qualification.Description.String,
		ProvideCourse: qualification.ProvideCourse,
	}, nil
}

func (s service) AddProfessionalCertifications(ctx context.Context, request ProfessionalCertificationRequest) (ProfessionalCertificationResponse, pkgErrors.Error) {
	var certification db.ProfessionalCertification
	var err error
	if request.Id == "" {
		certification, err = s.db.CreateProfessionalCertification(ctx, db.CreateProfessionalCertificationParams{
			Name:        request.Name,
			Description: utils.StringToNullString(request.Description),
			Column3:     request.Status,
		})
	} else {
		certification, err = s.db.UpdateProfessionalCertification(ctx, db.UpdateProfessionalCertificationParams{
			ID:          utils.StringToUUID(request.Id),
			Name:        request.Name,
			Description: utils.StringToNullString(request.Description),
			Status:      request.Status,
		})
	}
	if err != nil {
		return ProfessionalCertificationResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ProfessionalCertificationResponse{
		Id:          certification.ID,
		Name:        certification.Name,
		Description: certification.Description.String,
		Status:      certification.Status,
	}, nil
}

func (s service) AddProfessionalMemberships(ctx context.Context, request ProfessionalMembershipRequest) (ProfessionalMembershipResponse, pkgErrors.Error) {
	var membership db.ProfessionalMembership
	var err error
	if request.Id == "" {
		membership, err = s.db.CreateProfessionalMembership(ctx, db.CreateProfessionalMembershipParams{
			Name:        request.Name,
			Description: utils.StringToNullString(request.Description),
			Column3:     request.Status,
		})
	} else {
		membership, err = s.db.UpdateProfessionalMembership(ctx, db.UpdateProfessionalMembershipParams{
			ID:          utils.StringToUUID(request.Id),
			Name:        request.Name,
			Description: utils.StringToNullString(request.Description),
			Status:      request.Status,
		})
	}
	if err != nil {
		return ProfessionalMembershipResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ProfessionalMembershipResponse{
		Id:          membership.ID,
		Name:        membership.Name,
		Description: membership.Description.String,
		Status:      membership.Status,
	}, nil
}

func (s service) AddDataCollections(ctx context.Context, request DataToBeCollectedRequest) (DataToBeCollectedResponse, pkgErrors.Error) {
	var data db.DataCollection
	var err error
	if request.Id == "" {
		data, err = s.db.CreateDataCollection(ctx, db.CreateDataCollectionParams{
			Upper:         request.Name,
			Description:   utils.StringToNullString(request.Description),
			Column3:       utils.StringSliceToJsonB(request.Options),
			Column4:       utils.StatusActive,
			SelectionType: request.SelectionType,
			Position:      request.Position,
			Scope:         request.Scope,
		})
	} else {
		data, err = s.db.UpdateDataCollection(ctx, db.UpdateDataCollectionParams{
			ID:            utils.StringToUUID(request.Id),
			Upper:         request.Name,
			Description:   utils.StringToNullString(request.Description),
			Column4:       utils.StringSliceToJsonB(request.Options),
			Status:        utils.StatusActive,
			SelectionType: request.SelectionType,
			Position:      request.Position,
			Scope:         request.Scope,
		})
	}

	if err != nil {
		return DataToBeCollectedResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return DataToBeCollectedResponse{
		Id:            data.ID,
		Name:          data.Name,
		Description:   data.Description.String,
		SelectionType: data.SelectionType,
		Options:       data.Options,
		Position:      data.Position,
		Scope:         data.Scope,
		Status:        data.Status,
	}, nil
}

func (s service) AddDisclosureBody(ctx context.Context, request DataDisclosurePersonBodyRequest) (DisclosureBodyResponse, pkgErrors.Error) {
	var body db.DisclosureBody
	var err error
	if request.Id == "" {
		body, err = s.db.CreateDisclosureBody(ctx, db.CreateDisclosureBodyParams{
			Name:   request.Name,
			Status: "ACTIVE",
		})
	} else {
		body, err = s.db.UpdateDisclosureBody(ctx, db.UpdateDisclosureBodyParams{
			ID:   utils.StringToUUID(request.Id),
			Name: request.Name,
		})
	}
	if err != nil {
		return DisclosureBodyResponse{}, nil
	}
	return DisclosureBodyResponse{
		Id:     body.ID,
		Name:   body.Name,
		Status: body.Status,
	}, nil
}

func (s service) AddLawsForDataCollection(ctx context.Context, request LawsForDataCollectionRequest) (LawsForDataCollectionResponse, pkgErrors.Error) {
	var lawsForDataCollection db.LawsForDataCollection
	var err error
	lawsForDataCollection, err = s.db.CreateLawForDataCollection(ctx, db.CreateLawForDataCollectionParams{
		Upper:       request.Name,
		Description: utils.StringToNullString(request.Description),
		Column3:     "ACTIVE",
	})

	if err != nil {
		return LawsForDataCollectionResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return LawsForDataCollectionResponse{
		Id:          lawsForDataCollection.ID,
		Name:        lawsForDataCollection.Name,
		Description: lawsForDataCollection.Description.String,
		Status:      lawsForDataCollection.Status,
	}, nil
}

func (s service) AddTaxHead(ctx context.Context, request TaxHeadRequest) (TaxHeadResponse, pkgErrors.Error) {
	taxHead, err := s.db.UpsertTaxHead(ctx, db.UpsertTaxHeadParams{
		Name:        request.Name,
		Code:        request.Code,
		Description: request.Description,
		Column4:     request.Status,
	})

	if err != nil {
		return TaxHeadResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return TaxHeadResponse{
		Id:          taxHead.ID,
		Name:        taxHead.Name,
		Description: taxHead.Description,
		Status:      taxHead.Status,
	}, nil
}

func (s service) AddApplicationTaxHead(ctx context.Context, request ApplicationTaxHeadRequest) (ApplicationTaxHeadResponse, pkgErrors.Error) {
	applicationTaxHead, err := s.db.UpsertApplicationTaxHead(ctx, db.UpsertApplicationTaxHeadParams{
		ApplicationType: request.ApplicationType,
		TaxHeadID:       utils.StringToUUID(request.TaxHeadId),
	})

	if err != nil {
		return ApplicationTaxHeadResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ApplicationTaxHeadResponse{
		Id:              applicationTaxHead.ID,
		ApplicationType: applicationTaxHead.ApplicationType,
		TaxHeadId:       applicationTaxHead.TaxHeadID,
	}, nil
}

func (s service) AddDisclosurePurpose(ctx context.Context, request DisclosurePurposeRequest) (DisclosurePurposeResponse, pkgErrors.Error) {
	var disclosurePurpose db.DisclosurePurpose
	var err error
	if request.Id == "" {
		disclosurePurpose, err = s.db.CreateDisclosurePurpose(ctx, db.CreateDisclosurePurposeParams{
			Name:   request.Name,
			Status: "Active",
		})
	} else {
		disclosurePurpose, err = s.db.UpdateDisclosurePurpose(ctx, db.UpdateDisclosurePurposeParams{
			ID:   utils.StringToUUID(request.Id),
			Name: request.Name,
		})
	}
	if err != nil {
		return DisclosurePurposeResponse{}, nil
	}
	return DisclosurePurposeResponse{
		Id:     disclosurePurpose.ID,
		Name:   disclosurePurpose.Name,
		Status: disclosurePurpose.Status,
	}, nil
}

func (s service) LawsForDataCollection(ctx context.Context, request httpRequests.PagedRequest) ([]LawsForDataCollectionResponse, pkgErrors.Error) {
	status := request.Status
	if status == "" {
		status = utils.StatusActive
	}

	data, err := s.db.ListLawForDataCollection(ctx, db.ListLawForDataCollectionParams{
		Column1: request.Search,
		Column2: status,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []LawsForDataCollectionResponse{}, nil
		}
	}

	response := make([]LawsForDataCollectionResponse, 0)

	for _, i := range data {
		response = append(response, LawsForDataCollectionResponse{
			Id:          i.ID,
			Name:        i.Name,
			Status:      i.Status,
			Description: i.Description.String,
		})
	}

	return response, nil
}

func (s service) DataCollections(ctx context.Context, request DataCollectionFilter) ([]DataToBeCollectedResponse, pkgErrors.Error) {

	data, err := s.db.ListDataCollections(ctx, db.ListDataCollectionsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
		HasScope:  request.Scope != "",
		Scope:     request.Scope,
		HasStatus: request.Status != "",
		Status:    request.Status,
	})

	response := make([]DataToBeCollectedResponse, 0)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response, nil
		}
		return response, pkgErrors.SQLError[any](err, request)
	}
	for _, item := range data {

		response = append(response, DataToBeCollectedResponse{
			Id:            item.ID,
			Name:          item.Name,
			SelectionType: item.SelectionType,
			Options:       item.Options,
			Description:   item.Description.String,
			Position:      item.Position,
			Scope:         item.Scope,
			Status:        item.Status,
		})
	}

	return response, nil
}

func (s service) ProfessionalMemberships(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalMembershipResponse, pkgErrors.Error) {
	data, err := s.db.ListProfessionalMemberships(ctx, db.ListProfessionalMembershipsParams{
		Column1: request.Search,
		Column2: request.Status,
	})
	response := make([]ProfessionalMembershipResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {
		response = append(response, ProfessionalMembershipResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: item.Description.String,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) ProfessionalCertifications(ctx context.Context, request httpRequests.PagedRequest) ([]ProfessionalCertificationResponse, pkgErrors.Error) {
	data, err := s.db.ListProfessionalCertifications(ctx, db.ListProfessionalCertificationsParams{
		Column1: request.Search,
		Column2: request.Status,
	})
	response := make([]ProfessionalCertificationResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {
		response = append(response, ProfessionalCertificationResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: item.Description.String,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) EducationQualifications(ctx context.Context, request httpRequests.PagedRequest) ([]EducationQualificationResponse, pkgErrors.Error) {
	data, err := s.db.ListEducationQualifications(ctx, db.ListEducationQualificationsParams{
		Column1: request.Search,
		Column2: request.Status,
	})
	response := make([]EducationQualificationResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {

		response = append(response, EducationQualificationResponse{
			Id:            item.ID,
			Name:          item.Name,
			Description:   item.Description.String,
			ProvideCourse: item.ProvideCourse,
		})
	}

	return response, nil
}

func (s service) DpoTitles(ctx context.Context, request httpRequests.PagedRequest) ([]DpoTitleResponse, pkgErrors.Error) {
	data, err := s.db.ListPdpoDpoTitles(ctx, request.Search)
	response := make([]DpoTitleResponse, 0)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return response, pkgErrors.SQLError[any](err, request)
		}

		return response, nil
	}

	for _, item := range data {

		response = append(response, DpoTitleResponse{
			Id:          item.ID,
			Name:        item.Name,
			Description: item.Description.String,
			Status:      item.Status,
		})
	}

	return response, nil
}

func (s service) Classifications(ctx context.Context, request httpRequests.PagedRequest) ([]ClassificationResponse, pkgErrors.Error) {

	data, err := s.db.ListClassifications(ctx, db.ListClassificationsParams{
		HasParentID: request.ParentId != "",
		ParentID:    utils.NullUUID(utils.StringToUUID(request.ParentId)),
		HasStatus:   request.Status != "",
		Status:      request.Status,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]ClassificationResponse, 0), nil
		}
		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]ClassificationResponse, 0)

	for _, d := range data {
		row := ClassificationResponse{
			Description: d.Description,
			Id:          d.ID,
			ParentId:    d.ParentID,
			Code:        d.Code,
			Status:      d.Status,
		}

		response = append(response, row)
	}

	return response, nil
}

func (s service) ClassificationsRegulators(ctx context.Context, request ClassificationRegulatorFilter) ([]ClassificationRegulatorResponse, pkgErrors.Error) {
	data, err := s.db.ListClassificationRegulators(ctx, db.ListClassificationRegulatorsParams{
		HasClassificationID: request.ClassificationId != "",
		ClassificationID:    utils.StringToUUID(request.ClassificationId),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []ClassificationRegulatorResponse{}, nil
		}
		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]ClassificationRegulatorResponse, 0)
	for _, d := range data {
		response = append(response, ClassificationRegulatorResponse{
			Id:                 d.ID,
			ClassificationId:   d.ClassificationID,
			RegulatorId:        d.RegulatorID,
			RegulatorName:      d.RegulatorName,
			ClassificationName: d.ClassificationName,
		})
	}

	return response, nil
}

func (s service) DataDisclosureBodyPurposes(ctx context.Context, request DisclosureBodyPurposeFilter) ([]BodyPurposeResponse, pkgErrors.Error) {
	data, err := s.db.ListDisclosureBodyPurposes(ctx, db.ListDisclosureBodyPurposesParams{
		HasBodyID: request.BodyId != "",
		BodyID:    utils.StringToUUID(request.BodyId),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []BodyPurposeResponse{}, nil
		}
		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]BodyPurposeResponse, 0)
	for _, d := range data {
		response = append(response, BodyPurposeResponse{
			Id:          d.ID,
			BodyId:      d.BodyID,
			PurposeId:   d.PurposeID,
			BodyName:    d.BodyName,
			PurposeName: d.PurposeName,
		})
	}

	return response, nil
}

func (s service) Regulators(ctx context.Context, request httpRequests.PagedRequest) ([]RegulatorResponse, pkgErrors.Error) {
	data, err := s.db.ListRegulators(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]RegulatorResponse, 0), nil
		}
		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]RegulatorResponse, 0)
	for _, d := range data {
		response = append(response, RegulatorResponse{
			Id:     d.ID,
			Name:   d.Name,
			Status: d.Status,
		})
	}

	return response, nil
}

func (s service) NatureOfBusiness(ctx context.Context, request NatureOfBusinessFilter) ([]NatureOfBusinessResponse, pkgErrors.Error) {
	data, err := s.db.ListNatureOfBusinesses(ctx, db.ListNatureOfBusinessesParams{
		HasSearch:           request.Search != "",
		Search:              request.Search,
		HasClassificationID: request.ClassificationId != "",
		ClassificationID:    utils.StringToUUID(request.ClassificationId),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]NatureOfBusinessResponse, 0), nil
		}

		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]NatureOfBusinessResponse, 0)
	for _, d := range data {
		response = append(response, NatureOfBusinessResponse{
			Id:               d.ID,
			ClassificationId: d.ClassificationID,
			Classification:   d.Classification,
			Name:             d.Name,
			Status:           d.Status,
		})
	}

	return response, nil
}

func (s service) DataDisclosureBodies(ctx context.Context, request httpRequests.PagedRequest) ([]DisclosureBodyResponse, pkgErrors.Error) {
	data, err := s.db.ListDisclosureBodies(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]DisclosureBodyResponse, 0), nil
		}

		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]DisclosureBodyResponse, 0)
	for _, d := range data {
		response = append(response, DisclosureBodyResponse{
			Id:     d.ID,
			Name:   d.Name,
			Status: d.Status,
		})
	}

	return response, nil
}

func (s service) DataDisclosurePurposes(ctx context.Context, request httpRequests.PagedRequest) ([]DisclosurePurposeResponse, pkgErrors.Error) {
	data, err := s.db.ListDisclosurePurposes(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return make([]DisclosurePurposeResponse, 0), nil
		}

		return nil, pkgErrors.SQLError[any](err, nil)
	}

	response := make([]DisclosurePurposeResponse, 0)
	for _, d := range data {
		response = append(response, DisclosurePurposeResponse{
			Id:     d.ID,
			Name:   d.Name,
			Status: d.Status,
		})
	}

	return response, nil
}

func (s service) resolveParent(ctx context.Context, id uuid.UUID) (ClassificationResponse, error) {
	data, err := s.db.GetClassificationById(ctx, id)
	if err != nil {
		return ClassificationResponse{}, pkgErrors.SQLError[any](err, nil)
	}

	return ClassificationResponse{
		Description: data.Description,
		Id:          data.ID,
	}, nil
}

func (s service) GetServiceCosts(ctx context.Context, request httpRequests.PagedRequest) ([]ServiceCostResponse, pkgErrors.Error) {
	data, err := s.db.ListServiceCosts(ctx, db.ListServiceCostsParams{
		HasSearch: request.Search != "",
		Search:    request.Search,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []ServiceCostResponse{}, nil
		}
		return nil, pkgErrors.SQLError[any](err, request)
	}

	response := make([]ServiceCostResponse, len(data))
	for i, sc := range data {
		response[i] = ServiceCostResponse{
			Id:          sc.ID,
			Name:        sc.Name,
			Code:        sc.Code,
			Currency:    sc.Currency,
			Amount:      utils.NumericToFloat(sc.Amount),
			IsSurcharge: sc.IsSurcharge,
		}
	}
	return response, nil
}

func (s service) AddServiceCost(ctx context.Context, request ServiceCostRequest) (ServiceCostResponse, pkgErrors.Error) {
	sc, err := s.db.UpsertServiceCost(ctx, db.UpsertServiceCostParams{
		Name:        request.Name,
		Code:        request.Code,
		Currency:    request.Currency,
		Amount:      utils.FloatToNumeric(request.Amount),
		IsSurcharge: request.IsSurcharge,
	})
	if err != nil {
		return ServiceCostResponse{}, pkgErrors.SQLError[any](err, request)
	}
	return ServiceCostResponse{
		Id:          sc.ID,
		Name:        sc.Name,
		Code:        sc.Code,
		Currency:    sc.Currency,
		Amount:      utils.NumericToFloat(sc.Amount),
		IsSurcharge: sc.IsSurcharge,
	}, nil
}

func (s service) DeleteServiceCost(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID."), request.Query)
	}

	id := utils.StringToUUID(idString)
	_, err := s.db.GetServiceCostById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist"), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteServiceCostById(ctx, id)
	if err != nil {
		return "", pkgErrors.SQLError[any](errors.New("Failed to delete service cost"), request)
	}
	return "Deleted successfully", nil
}

func (s service) GetBillableServices(ctx context.Context, request BillableServiceFilter) ([]BillableServiceResponse, pkgErrors.Error) {

	data, err := s.db.ListBillableServices(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []BillableServiceResponse{}, nil
		}
		return nil, pkgErrors.SQLError[any](err, request)
	}

	response := make([]BillableServiceResponse, len(data))
	for i, bs := range data {
		response[i] = BillableServiceResponse{
			Id:              bs.ID,
			ApplicationType: bs.ApplicationType,
			ServiceCostId:   bs.ServiceCostID,
			ServiceCostName: bs.ServiceCostName,
			ServiceCostCode: bs.ServiceCostCode,
			Amount:          utils.NumericToFloat(bs.Amount),
			Currency:        bs.Currency,
			IsSurcharge:     bs.IsSurcharge,
		}
	}
	return response, nil
}

func (s service) AddBillableService(ctx context.Context, request BillableServiceRequest) (BillableServiceResponse, pkgErrors.Error) {
	bs, err := s.db.UpsertBillableService(ctx, db.UpsertBillableServiceParams{
		ApplicationType: request.ApplicationType,
		ServiceCostID:   utils.StringToUUID(request.ServiceCostId),
	})
	if err != nil {
		return BillableServiceResponse{}, pkgErrors.SQLError[any](err, request)
	}

	sc, err := s.db.GetServiceCostById(ctx, bs.ServiceCostID)
	if err != nil {
		return BillableServiceResponse{}, pkgErrors.SQLError[any](err, request)
	}

	return BillableServiceResponse{
		Id:              bs.ID,
		ApplicationType: bs.ApplicationType,
		ServiceCostId:   bs.ServiceCostID,
		ServiceCostName: sc.Name,
		ServiceCostCode: sc.Code,
		Amount:          utils.NumericToFloat(sc.Amount),
		Currency:        sc.Currency,
		IsSurcharge:     sc.IsSurcharge,
	}, nil
}

func (s service) DeleteBillableService(ctx context.Context, request httpRequests.PagedRequest) (string, pkgErrors.Error) {
	idString := request.Query.(string)
	if idString == "" {
		return "", pkgErrors.ValidationError[any](errors.New("Provide item ID."), request.Query)
	}

	id := utils.StringToUUID(idString)
	_, err := s.db.GetBillableServiceById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", pkgErrors.ValidationError[any](errors.New("Item does not exist"), idString)
		}
		return "", pkgErrors.ValidationError[any](err, idString)
	}

	err = s.db.DeleteBillableServiceById(ctx, id)
	if err != nil {
		return "", pkgErrors.SQLError[any](errors.New("Failed to delete billable service"), request)
	}
	return "Deleted successfully", nil
}
