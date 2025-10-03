package applicationattachments

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/govnet-trade/ims/pkg/utils"
	"github.com/govnet-trade/ims/sql"
	"github.com/govnet-trade/ims/sql/db"
)

type (
	AttachmentResponse struct {
		Position     int                     `json:"position"`
		Id           uuid.UUID               `json:"id"`
		FileName     string                  `json:"fileName"`
		DownloadPath string                  `json:"downloadPath"`
		FileType     string                  `json:"fileType"`
		Purpose      string                  `json:"purpose"`
		Description  string                  `json:"description"`
		CreatedAt    utils.ImsDateTimeSecond `json:"createdAt"`
		UpdatedAt    utils.ImsDateTimeSecond `json:"updatedAt"`
	}
	RequiredAttachmentResponse struct {
		Position    int    `json:"position"`
		Purpose     string `json:"purpose"`
		Description string `json:"description"`
		Optional    bool   `json:"optional"`
	}

	RequiredAttachmentType         string
	LicenceRequiredAttachment      string
	BubuRequiredAttachment         string
	IdentityAttachment             string
	StartUpRequirement             string
	ApplicationAttachmentsResponse struct {
		TrackingNumber      string
		Type                db.ImsApplicationType        `json:"type"`
		Attachments         []AttachmentResponse         `json:"attachments"`
		RequiredAttachments []RequiredAttachmentResponse `json:"requiredAttachments"`
	}

	CoopRegistrationAttachment string
	ReturnRequiredAttachment   string
)

const (
	RequiredAttachmentTypeExtraAttachment RequiredAttachmentType = "EXTRA_ATTACHMENT"
)

const (
	LicenceRequiredAttachmentForm1                             LicenceRequiredAttachment = "OPEN_GENERAL_LICENSE_FORM_1"
	LicenceRequiredAttachmentCertificate                       LicenceRequiredAttachment = "CERTIFIED_CERTIFICATE"
	LicenceRequiredAttachmentMemArts                           LicenceRequiredAttachment = "MEMARTS"
	LicenceRequiredAttachmentTaxClearance                      LicenceRequiredAttachment = "TAX_CLEARANCE_CERTIFICATE"
	LicenceRequiredAttachmentTradingLicence                    LicenceRequiredAttachment = "TRADING_LICENCE"
	LicenceRequiredAttachmentPreExportVerificationOfConformity LicenceRequiredAttachment = "PRE_EXPORT_VERIFICATION_OF_CONFORMITY"

	BubuRequiredAttachmentUraCertificate     BubuRequiredAttachment = "URA_TAX_COMPLIANCE_CERTIFICATE"
	BubuRequiredAttachmentNema               BubuRequiredAttachment = "NEMA_COMPLIANCE_CERTIFICATE"
	BubuRequiredAttachmentTradeLicence       BubuRequiredAttachment = "TRADING_LICENCE"
	BubuRequiredAttachmentLaborLawCompliance BubuRequiredAttachment = "LABOR_LAW_COMPLIANCE"
	BubuRequiredAttachmentApplicationForm    BubuRequiredAttachment = "BUBU_APPLICATION_FORM"

	LIST_OF_SHAREHOLDERS StartUpRequirement = "LIST_OF_SHAREHOLDERS"
	PITCH_DECK           StartUpRequirement = "PITCH_DECK"

	CoopRegistrationAttachmentByLaws                CoopRegistrationAttachment = "BY_LAWS"
	CoopRegistrationAttachmentSignedMemberList      CoopRegistrationAttachment = "SIGNED_MEMBER_LIST"
	CoopRegistrationAttachmentInterimFinancialAudit CoopRegistrationAttachment = "INTERIM_FINANCIAL_AUDIT"
	CoopRegistrationAttachmentDCOTrainingAttendence CoopRegistrationAttachment = "DCO_TRAINING_ATTENDENCE"

	ReturnAttachmentCustomsDeclaration ReturnRequiredAttachment = "CUSTOMS_DECLARATION"
)

const (
	IdentityAttachmentNIN         IdentityAttachment = "NATIONAL_ID"
	IdentityAttachmentCertificate IdentityAttachment = "CERTIFICATE"
)

func OGLRequiredAttachments(appType db.ImsApplicationType) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		// {
		// 	Position:    1,
		// 	Purpose:     string(LicenceRequiredAttachmentForm1),
		// 	Description: "Copy of Form 1",
		// 	Optional:    false,
		// },
		{
			Position:    2,
			Purpose:     string(LicenceRequiredAttachmentCertificate),
			Description: "Certified Copy of Certificate Of Incorporation/Registration",
			Optional:    false,
		},
		{
			Position:    3,
			Purpose:     string(LicenceRequiredAttachmentMemArts),
			Description: "Certified Copy of Memorandum and Articles of Association",
			Optional:    false,
		},
		{
			Position:    4,
			Purpose:     string(LicenceRequiredAttachmentTaxClearance),
			Description: "Tax Clearance Certificate (if applicable)",
			Optional:    true,
		},
		{
			Position:    5,
			Purpose:     string(LicenceRequiredAttachmentTradingLicence),
			Description: "Trading Licence (if applicable)",
			Optional:    true,
		},
	}

	if appType == db.ImsApplicationTypeIMPORTLICENSE {
		reqs = append(reqs, RequiredAttachmentResponse{
			Position:    6,
			Purpose:     string(LicenceRequiredAttachmentPreExportVerificationOfConformity),
			Description: "Pre-Export Verification of Conformity ",
			Optional:    false,
		})
	}

	return reqs
}

func BubuRequiredAttachments() []RequiredAttachmentResponse {

	return []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     string(BubuRequiredAttachmentUraCertificate),
			Description: "Tax compliance-URA Certificate",
			Optional:    false,
		},
		{
			Position:    2,
			Purpose:     string(BubuRequiredAttachmentNema),
			Description: "NEMA regulations compliance-Environmental Impact Assessment Certificate",
			Optional:    false,
		},
		{
			Position:    3,
			Purpose:     string(BubuRequiredAttachmentTradeLicence),
			Description: "Trading Licence",
			Optional:    false,
		},
		{
			Position:    4,
			Purpose:     string(BubuRequiredAttachmentLaborLawCompliance),
			Description: "Labour law compliance-Work permit",
			Optional:    false,
		},
	}
}

func MsmeRegistrationRequiredAttachments(
	ctx context.Context,
	store *sql.SqlDB,
	applicationId uuid.UUID,
) []RequiredAttachmentResponse {

	reqs := make([]RequiredAttachmentResponse, 0)

	isCorporative, err := store.IsCoporativeByApplicationId(ctx, applicationId)
	if err != nil {
		return reqs
	}

	if isCorporative {
		reqs = append(reqs, RequiredAttachmentResponse{
			Position:    len(reqs) + 1,
			Purpose:     string(IdentityAttachmentCertificate),
			Description: "Certified copy of Corporate Registration Certificate",
			Optional:    false,
		})
	}

	return reqs
}

func GetRequiredAttachments(ctx context.Context, txdb *sql.SqlDB, application db.ImsApplication, uploaded map[string]bool) ([]RequiredAttachmentResponse, error) {
	requiredAttachments := make([]RequiredAttachmentResponse, 0)

	switch application.Type {
	case db.ImsApplicationTypeEXPORTLICENSE, db.ImsApplicationTypeIMPORTLICENSE:
		oglReqs := OGLRequiredAttachments(application.Type)
		for _, req := range oglReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeBUBU:
		bubuReqs := BubuRequiredAttachments()
		for _, req := range bubuReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeMSMEREGISTRATION:
		msmeReqs := MsmeRegistrationRequiredAttachments(ctx, txdb, application.ID)
		for _, req := range msmeReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeSTARTUP:
		startUpReqs := StartUpRegistrationRequiredAttachments(ctx, txdb, application.ID)
		for _, req := range startUpReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeCOOPERATIVE:
		coopReqs := CooperativeRegistrationAttachments(ctx, txdb, &application)
		for _, req := range coopReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeEXPORTRETURN, db.ImsApplicationTypeIMPORTRETURN:
		retReqs := ReturnAttachments(ctx, txdb, &application)
		for _, req := range retReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeHIREPURCHASE:
		hireReqs := HirePurchaseAttachments(ctx, txdb, &application)
		for _, req := range hireReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeFOREIGNTRADERS:
		foreignReqs := ForeignTraderAttachments(ctx, txdb, &application)
		for _, req := range foreignReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}

	case db.ImsApplicationTypeHAWKERSLICENSE:
		hawkerReqs := HawkerLicenseAttachments(ctx, txdb, &application)
		for _, req := range hawkerReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	case db.ImsApplicationTypeTRAVELINGWHOLESALERS:
		travelingWholeSalerReqs := TravelingWholeSalerAttachments(ctx, txdb, &application)
		for _, req := range travelingWholeSalerReqs {
			if !uploaded[req.Purpose] {
				requiredAttachments = append(requiredAttachments, req)
			}
		}
	}

	requiredAttachments = append(requiredAttachments, RequiredAttachmentResponse{
		Position:    6,
		Purpose:     string(RequiredAttachmentTypeExtraAttachment),
		Description: "Any extra attachments eg purchase orders (if applicable)",
		Optional:    true,
	})

	return requiredAttachments, nil
}

func StartUpRegistrationRequiredAttachments(
	ctx context.Context,
	store *sql.SqlDB,
	applicationId uuid.UUID,
) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     string(PITCH_DECK),
			Description: "Pitch deck",
			Optional:    false,
		},
	}

	isFormal, err := store.IsStartUpApplicationFormalByApplicationId(ctx, applicationId)
	if err != nil {
		return reqs
	}

	if isFormal {
		reqs = append(reqs, RequiredAttachmentResponse{
			Position:    len(reqs) + 1,
			Purpose:     string(IdentityAttachmentCertificate),
			Description: "Certified copy of Corporate Registration Certificate",
			Optional:    false,
		})
		reqs = append(reqs, RequiredAttachmentResponse{
			Position:    len(reqs) + 1,
			Purpose:     string(LIST_OF_SHAREHOLDERS),
			Description: "List of shareholders",
			Optional:    false,
		})
	}

	return reqs
}

func CooperativeRegistrationAttachments(
	ctx context.Context,
	store *sql.SqlDB,
	application *db.ImsApplication,
) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     string(CoopRegistrationAttachmentByLaws),
			Description: "By laws",
			Optional:    false,
		},
		{
			Position:    2,
			Purpose:     string(CoopRegistrationAttachmentSignedMemberList),
			Description: "Signed member list",
			Optional:    false,
		},
		{
			Position:    3,
			Purpose:     string(CoopRegistrationAttachmentInterimFinancialAudit),
			Description: "Interim financial audit",
			Optional:    false,
		},
	}

	if application.Status == db.ImsApplicationStatusDCORECEIVED {
		reqs = append(reqs, RequiredAttachmentResponse{
			Position:    len(reqs) + 1,
			Purpose:     string(CoopRegistrationAttachmentDCOTrainingAttendence),
			Description: "DCO training attendence list",
			Optional:    false,
		})
	}

	return reqs
}

func ReturnAttachments(ctx context.Context, store *sql.SqlDB, application *db.ImsApplication) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     string(ReturnAttachmentCustomsDeclaration),
			Description: "Customs declaration",
			Optional:    false,
		},
	}

	return reqs
}

func TravelingWholeSalerAttachments(
	ctx context.Context,
	store *sql.SqlDB,
	application *db.ImsApplication,
) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     string(LicenceRequiredAttachmentMemArts),
			Description: "Certified Copy of Memorandum and Articles of Association",
			Optional:    false,
		},
		{
			Position:    2,
			Purpose:     string(LicenceRequiredAttachmentCertificate),
			Description: "Certified Copy of Certificate Of Incorporation/Registration",
			Optional:    false,
		},
		{
			Position:    3,
			Purpose:     "AUDITED_BOOK_OF_ACCOUNTS",
			Description: "Audited books of Accounts for the previous year",
			Optional:    false,
		},

		{
			Position:    4,
			Purpose:     "ANNUAL_RETURNS",
			Description: "Annual Returns for the previous year",
			Optional:    false,
		},
		{
			Position:    5,
			Purpose:     "COMPANY_DIRECTORS_FORM",
			Description: "Certified Copy of Company Directors Form",
			Optional:    false,
		},
	}

	return reqs
}

func HirePurchaseAttachments(
	ctx context.Context,
	store *sql.SqlDB,
	application *db.ImsApplication,
) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     string(LicenceRequiredAttachmentMemArts),
			Description: "Certified Copy of Memorandum and Articles of Association",
			Optional:    false,
		},
		{
			Position:    2,
			Purpose:     string(LicenceRequiredAttachmentCertificate),
			Description: "Certified Copy of Certificate Of Incorporation/Registration",
			Optional:    false,
		},
		{
			Position:    3,
			Purpose:     "AUDITED_BOOK_OF_ACCOUNTS",
			Description: "Audited books of Accounts for the previous year",
			Optional:    false,
		},
		{
			Position:    4,
			Purpose:     "INVESTMENT_LICENSE",
			Description: "Investment LIcense",
			Optional:    false,
		},
		{
			Position:    5,
			Purpose:     "COMPANY_DIRECTORS_FORM",
			Description: "Certified Copy of Company Directors form (Form 20 or 23) (Directors)",
			Optional:    false,
		},
	}

	return reqs
}

func ForeignTraderAttachments(
	ctx context.Context,
	store *sql.SqlDB,
	application *db.ImsApplication,
) []RequiredAttachmentResponse {

	foreignTrader, err := store.GetForeignTraderApplicationByID(ctx, application.ID)
	if err != nil {
		fmt.Printf("failed to get foreign trader application: %v\n", err)
	}

	directors := make([]utils.DirectorRequest, 0)

	if len(foreignTrader.Directors) > 0 {
		err = json.Unmarshal(foreignTrader.Directors, &directors)
		if err != nil {
			fmt.Printf("failed to unmarshal directors: %v\n", err)
		}
	}

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     "PREVIOUS_LICENSE",
			Description: "Copy of previous license (if any)",
			Optional:    true,
		},
		{
			Position:    2,
			Purpose:     string(LicenceRequiredAttachmentCertificate),
			Description: "Certified Copy of Certificate Of Incorporation/Registration",
			Optional:    false,
		},
		{
			Position:    3,
			Purpose:     "AUDITED_BOOK_OF_ACCOUNTS",
			Description: "Audited books of Accounts for the previous year",
			Optional:    false,
		},
		{
			Position:    4,
			Purpose:     "ANNUAL_RETURNS",
			Description: "Annual Returns for the previous year",
			Optional:    false,
		},
		{
			Position:    5,
			Purpose:     "COMPANY_DIRECTORS_FORM",
			Description: "Certified Copy of Company Directors Form",
			Optional:    false,
		},
	}

	for _, director := range directors {
		if director.Individual != nil {
			reqs = append(reqs, RequiredAttachmentResponse{
				Position:    len(reqs) + 1,
				Purpose:     fmt.Sprintf("%s_%s", director.Individual.IDType, director.Individual.IDNumber),
				Description: fmt.Sprintf("copy of Director %s %s's %s(%s)", director.Individual.Surname, director.Individual.GivenName, director.Individual.IDType, director.Individual.IDNumber),
				Optional:    false,
			})
		}
		if director.Corporate != nil {
			reqs = append(reqs, RequiredAttachmentResponse{
				Position:    len(reqs) + 1,
				Purpose:     fmt.Sprintf("CERTIFIED_COPY__%s", director.Corporate.Rn),
				Description: fmt.Sprintf("Certified copy of Certificate of Director  %s's Certificate (%s)", director.Corporate.Name, director.Corporate.Rn),
				Optional:    false,
			})
		}
	}

	return reqs
}

func HawkerLicenseAttachments(ctx context.Context, store *sql.SqlDB, application *db.ImsApplication) []RequiredAttachmentResponse {

	reqs := []RequiredAttachmentResponse{
		{
			Position:    1,
			Purpose:     "NATIONAL_ID",
			Description: "Copy of your National ID",
			Optional:    false,
		},
	}
	return reqs
}
