package applicationqueue

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
	"github.com/riverqueue/river"
)

type jobProcessor struct {
	workerDeps
	addressService addresses.AddressServiceImpl
}

func newJobProcessor(deps workerDeps, addressService addresses.AddressServiceImpl) jobProcessor {
	return jobProcessor{
		workerDeps:     deps,
		addressService: addressService,
	}
}

func (p jobProcessor) Process(ctx context.Context, args river.JobArgs) error {
	switch a := args.(type) {
	case NotificationOnlyArgs:
		return p.processNotificationOnly(ctx, a)
	case BreachApprovalArgs:
		return p.processBreachApproval(ctx, a)
	case ComplaintApprovalArgs:
		return p.processComplaintApproval(ctx, a)
	case ComplianceApprovalArgs:
		return p.processComplianceApproval(ctx, a)
	case DpiaApprovalArgs:
		return p.processDpiaApproval(ctx, a)
	case AdequacyAssessmentApprovalArgs:
		return p.processAdequacyAssessmentApproval(ctx, a)
	case DocumentCertificationApprovalArgs:
		return p.processDocumentCertificationApproval(ctx, a)
	default:
		return fmt.Errorf("unsupported async job kind: %s", args.Kind())
	}
}

func (p jobProcessor) processNotificationOnly(ctx context.Context, a NotificationOnlyArgs) error {
	recipients := []external.Recipient{{
		Name:  a.Name,
		Email: a.Email,
		Phone: utils.FormatUgandanNumber(a.Phone),
	}}
	return p.notificationClient.Send(ctx, external.NotificationPayload{
		Template:    a.Template,
		Recipients:  recipients,
		Data:        a.Data,
		Attachments: a.Attachments,
	})
}

func (p jobProcessor) processBreachApproval(ctx context.Context, a BreachApprovalArgs) error {
	signature, err := p.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("breach worker: find signature: %w", err)
	}

	breach, err := p.db.GetBreachByApplicationID(ctx, a.ApplicationID)
	if err != nil {
		return fmt.Errorf("breach worker: get breach: %w", err)
	}

	var report BreachReport
	if breach.Report.Status == pgtype.Present {
		if err = json.Unmarshal(breach.Report.Bytes, &report); err != nil {
			return fmt.Errorf("breach worker: unmarshal report: %w", err)
		}
	}

	approvedAt := time.Now()
	fileName, err := p.docfyService.GenerateBinaryDocument(ctx,
		"BREACH_INVESTIGATION_REPORT",
		a.TrackingNumber,
		map[string]any{
			"ApprovalDate": utils.FormatDate(approvedAt),
			"Entity": map[string]string{
				"Name": utils.SQLNullStringToString(breach.Name),
			},
			"Breach": map[string]string{
				"Background":               report.Background,
				"PotentialRiskAssessment":  report.PotentialRiskAssessment,
				"PotentialHarmsAssessment": report.PotentialHarmsAssessment,
				"ConsequencesAssessment":   report.ConsequencesAssessment,
			},
			"Investigation": map[string]string{
				"Summary": report.InvestigationSummary,
			},
			"Findings": map[string]any{
				"DataSecurityBreach": report.DataSecurityBreach,
				"BreachCauses":       report.BreachCauses,
				"ActionsTaken":       report.ActionsTaken,
			},
			"Data": map[string]string{
				"SubjectNotification": report.SubjectNotification,
			},
			"Conclusion":      report.Conclusion,
			"Recommendations": report.Recommendations,
			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				p.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return fmt.Errorf("breach worker: generate document: %w", err)
	}

	return p.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateBreachReviewed,
		Recipients: []external.Recipient{{
			Name:  utils.SQLNullStringToString(breach.Name),
			Email: utils.SQLNullStringToString(breach.Email),
			Phone: utils.FormatUgandanNumber(utils.SQLNullStringToString(breach.Phone)),
		}},
		Data: map[string]any{
			"name": utils.SQLNullStringToString(breach.Name),
		},
		Attachments: []string{fmt.Sprintf("%s/%s", p.config.Storage.Bucket, fileName)},
	})
}

func (p jobProcessor) processComplaintApproval(ctx context.Context, a ComplaintApprovalArgs) error {
	signature, err := p.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("complaint worker: find signature: %w", err)
	}

	complaint, err := p.db.GetComplaintByApplicationID(ctx, a.ApplicationID)
	if err != nil {
		return fmt.Errorf("complaint worker: get complaint: %w", err)
	}

	person, err := p.db.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
	if err != nil {
		return fmt.Errorf("complaint worker: get person: %w", err)
	}

	var decision Decision
	if err = json.Unmarshal(complaint.Decision.Bytes, &decision); err != nil {
		return fmt.Errorf("complaint worker: unmarshal decision: %w", err)
	}

	resolvedIssues := make([]map[string]string, len(decision.ResolvedIssues))
	for i, issue := range decision.ResolvedIssues {
		resolvedIssues[i] = map[string]string{
			"Title":                  issue.Title,
			"ComplainantsSubmission": issue.ComplainantsSubmission,
			"RespondentSubmission":   issue.RespondentSubmission,
			"Determination":          issue.Determination,
		}
	}

	dbNatures, _ := p.db.ListComplaintNaturesByComplaintId(ctx, complaint.ID)

	natures := make([]string, len(dbNatures))
	types := make([]string, 0)
	typeSet := make(map[string]struct{})

	for i, dn := range dbNatures {
		if dn.Name == "Other" {
			natures[i] = fmt.Sprintf("%s (%s)", dn.Name, utils.SQLNullStringToString(dn.OtherNatureDescription))
		} else {
			natures[i] = dn.Name
		}
		if _, exists := typeSet[dn.TypeName]; !exists {
			typeSet[dn.TypeName] = struct{}{}
			types = append(types, strings.ToTitle(dn.TypeName))
		}
	}

	approvalTime := time.Now()
	fileName, err := p.docfyService.GenerateBinaryDocument(ctx,
		"COMPLAINT_DECISION",
		a.TrackingNumber,
		map[string]any{
			"TrackingNumber": a.TrackingNumber,
			"ComplaintTypes": strings.Join(types, ","),
			"Description":    complaint.Description,
			"ComplaintDate":  utils.FormatDate(complaint.CreatedAt),
			"ApprovalDate":   utils.FormatDate(approvalTime),
			"Complainant":    fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			"Respondent": map[string]string{
				"Name":    complaint.OrganizationName,
				"Address": utils.SQLNullStringToString(complaint.OrganizationAddress),
			},
			"Decision": map[string]any{
				"Summary":         decision.Summary,
				"BackgroundFacts": decision.BackgroundFacts,
				"Issues":          decision.Issues,
				"ResolvedIssues":  resolvedIssues,
				"Declarations":    decision.Declarations,
				"Orders":          decision.Orders,
			},
			"Signatory": map[string]string{
				"Name":  a.SignatoryName,
				"Title": "NATIONAL PERSONAL DATA PROTECTION DIRECTOR",
				"Signature": fmt.Sprintf(
					"%s/storage/preview?fileName=%s",
					p.config.App.Docfy.BaseUrl,
					signature.FileName,
				),
			},
		},
	)
	if err != nil {
		return fmt.Errorf("complaint worker: generate document: %w", err)
	}

	if err = p.db.UpdateComplaintDecisionFileName(ctx, db.UpdateComplaintDecisionFileNameParams{
		ID:               complaint.ID,
		DecisionFilename: utils.StringToNullString(fileName),
	}); err != nil {
		return fmt.Errorf("complaint worker: update decision filename: %w", err)
	}

	_ = p.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplaintReviewed,
		Recipients: []external.Recipient{{
			Name:  fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			Email: person.EmailAddress,
			Phone: utils.FormatUgandanNumber(person.PhoneNumber),
		}},
		Data: map[string]any{
			"name": fmt.Sprintf("%s %s", person.FirstName, person.LastName),
		},
		Attachments: []string{fmt.Sprintf("%s/%s", p.config.Storage.Bucket, fileName)},
	})

	return nil
}

func (p jobProcessor) processComplianceApproval(ctx context.Context, a ComplianceApprovalArgs) error {
	signature, err := p.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("compliance worker: find signature: %w", err)
	}

	compliance, err := p.db.GetComplianceByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("compliance worker: get compliance: %w", err)
	}

	dbRecommendations, err := p.db.ListRecommendations(ctx, compliance.ApplicationID)
	if err != nil {
		return fmt.Errorf("compliance worker: list recommendations: %w", err)
	}
	recommendations := make([]map[string]any, len(dbRecommendations))
	for i, r := range dbRecommendations {
		recommendations[i] = map[string]any{
			"Section":        r.Section,
			"Recommendation": r.Recommendation,
			"Position":       r.Position,
		}
	}

	fileName, err := p.docfyService.GenerateBinaryDocument(ctx, "COMPLIANCE_REPORT", a.TrackingNumber, map[string]any{
		"Cover": map[string]any{
			"Address":     compliance.StreetAddress,
			"CompanyName": compliance.Name,
			"Date":        compliance.ApplicationCreatedAt.Format(time.DateOnly),
			"Ref":         compliance.RegistrationNumber,
		},
		"FinancialYear":      compliance.ReportYear,
		"OrganizationName":   compliance.Name,
		"Sections":           recommendations,
		"SignatoryName":      a.SignatoryName,
		"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", p.config.App.Docfy.BaseUrl, signature.FileName),
	})
	if err != nil {
		return fmt.Errorf("compliance worker: generate document: %w", err)
	}

	if _, err = p.db.UpdateComplianceFileName(ctx, db.UpdateComplianceFileNameParams{
		ID:       compliance.ID,
		Filename: utils.StringToNullString(fileName),
	}); err != nil {
		return fmt.Errorf("compliance worker: update filename: %w", err)
	}

	return p.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplianceReviewed,
		Recipients: []external.Recipient{{
			Name:  compliance.Name,
			Email: compliance.Email,
			Phone: utils.FormatUgandanNumber(compliance.Phone),
		}},
		Data:        map[string]any{"name": compliance.Name},
		Attachments: []string{fmt.Sprintf("%s/%s", p.config.Storage.Bucket, fileName)},
	})
}

func (p jobProcessor) processDpiaApproval(ctx context.Context, a DpiaApprovalArgs) error {
	signature, err := p.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("dpia worker: find signature: %w", err)
	}

	dpia, err := p.db.GetDpiaFullByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("dpia worker: get dpia: %w", err)
	}

	dbRecommendations, err := p.db.ListRecommendations(ctx, dpia.ApplicationID)
	if err != nil {
		return fmt.Errorf("dpia worker: list recommendations: %w", err)
	}
	recommendations := make([]Recommendation, 0, len(dbRecommendations))
	for _, r := range dbRecommendations {
		recommendations = append(recommendations, Recommendation{
			ID:             r.ID.String(),
			Section:        r.Section,
			Recommendation: r.Recommendation,
			Position:       r.Position,
		})
	}
	sort.SliceStable(recommendations, func(i, j int) bool {
		return recommendations[i].Position < recommendations[j].Position
	})

	fileName, err := p.docfyService.GenerateBinaryDocument(ctx, "DATA_PROTECTION_AND_IMPACT_ASSESSMENT_REPORT", a.TrackingNumber, map[string]any{
		"Cover": map[string]any{
			"Address":     dpia.StreetAddress,
			"CompanyName": dpia.Name,
			"Date":        dpia.ApplicationCreatedAt.Format(time.DateOnly),
			"Ref":         dpia.RegistrationNumber,
		},
		"OrganizationName":   dpia.Name,
		"Sections":           recommendations,
		"SignatoryName":      a.SignatoryName,
		"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", p.config.App.Docfy.BaseUrl, signature.FileName),
	})
	if err != nil {
		return fmt.Errorf("dpia worker: generate document: %w", err)
	}

	return p.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateDpiaReviewed,
		Recipients: []external.Recipient{{
			Name:  dpia.Name,
			Email: dpia.Email,
			Phone: utils.FormatUgandanNumber(dpia.Phone),
		}},
		Data: map[string]any{
			"name":       dpia.Name,
			"trackingNo": dpia.TrackingNumber,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", p.config.Storage.Bucket, fileName)},
	})
}

func (p jobProcessor) processAdequacyAssessmentApproval(ctx context.Context, a AdequacyAssessmentApprovalArgs) error {
	signature, err := p.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("adequacy worker: find signature: %w", err)
	}

	userProfile, err := qtx.GetUserProfileByUserID(ctx, user.ID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pkgError.ValidationError[any](fmt.Errorf("user profile not found"), nil), registrationResp
		}
		return pkgError.SQLError[any](fmt.Errorf("failed to get user profile: %w", err), nil), registrationResp
	}

	SignatoryName := userProfile.Name

	adq, err := p.db.GetAdequacyAssessmentByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("adequacy worker: get adequacy assessment: %w", err)
	}

	registry, err := p.db.GetRegistryEntityById(ctx, adq.RegistryID)
	if err != nil {
		return fmt.Errorf("adequacy worker: get registry: %w", err)
	}

	dbRequirements, err := p.db.ListAdequacyAssessmentComplianceRequirementByID(ctx, adq.ID)
	if err != nil {
		return fmt.Errorf("adequacy worker: list compliance requirements: %w", err)
	}
	transferDetails := buildAdequacyTransferDetails(dbRequirements)

	var letter AdequacyAssessmentLetter
	if adq.Letter.Status == pgtype.Present {
		if err = json.Unmarshal(adq.Letter.Bytes, &letter); err != nil {
			return fmt.Errorf("adequacy worker: unmarshal letter: %w", err)
		}
	}

	approvedAt := time.Now()
	fileName, err := p.docfyService.GenerateBinaryDocument(ctx,
		"LETTER_OF_NO_OBJECTION",
		a.TrackingNumber,
		map[string]any{
			"Address":            registry.StreetAddress,
			"Date":               approvedAt.Format(time.DateOnly),
			"OrganizationName":   registry.Name,
			"RecipientTitle":     letter.AddresseName,
			"ReferenceNumber":    letter.Reference,
			"RequestLetterDate":  adq.CreatedAt.Format(time.DateOnly),
			"TransferDetails":    transferDetails,
			"SignatoryName":      SignatoryName,
			"Recommendations":    letter.Recommendation,
			"SignatoryTitle":     "NATIONAL PERSONAL DATA PROTECTION DIRECTOR",
			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				p.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return fmt.Errorf("adequacy worker: generate document: %w", err)
	}

	if err = p.db.UpdateAdequacyAssessmentLetterFileName(ctx, db.UpdateAdequacyAssessmentLetterFileNameParams{
		ID:             adq.ID,
		LetterFilename: utils.StringToNullString(fileName),
	}); err != nil {
		return fmt.Errorf("adequacy worker: update letter filename: %w", err)
	}

	return p.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateAdequacyAssessmentReviewed,
		Recipients: []external.Recipient{{
			Name:  registry.Name,
			Email: registry.Email,
			Phone: utils.FormatUgandanNumber(registry.Phone),
		}},
		Data: map[string]any{
			"name":       registry.Name,
			"trackingNo": a.TrackingNumber,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", p.config.Storage.Bucket, fileName)},
	})
}


func (p jobProcessor) processDocumentCertificationApproval(ctx context.Context, a DocumentCertificationApprovalArgs) error {
	stamp, err := p.db.GetSettingByKey(ctx, utils.SettingsStamp)
	if err != nil {
		return fmt.Errorf("doc cert worker: get stamp: %w", err)
	}

	certification, err := p.db.GetCertificationByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("doc cert worker: get certification: %w", err)
	}

	type fileToStamp struct {
		Key      string
		FileName string
	}

	var fileNames []fileToStamp

	if certification.CertificationType == db.CertificationTypeCERTIFICATEOFREGISTRATION {
		certificate, err := p.db.GetActiveCertificateByRegistryID(ctx, certification.RegistryID)
		if err != nil {
			return fmt.Errorf("doc cert worker: get active certificate: %w", err)
		}
		if !certificate.Filename.Valid {
			return fmt.Errorf("doc cert worker: certificate has no file to certify")
		}
		fileNames = append(fileNames, fileToStamp{
			Key:      "certificate",
			FileName: certificate.Filename.String,
		})
	} else {
		sections, _ := utils.JSONBToStringSlice(certification.Sections)
		registry, err := p.db.GetRegistryEntityById(ctx, certification.RegistryID)
		if err != nil {
			return fmt.Errorf("doc cert worker: get registry: %w", err)
		}
		registration, err := p.db.GetRegistrationByApplicationID(ctx, registry.ApplicationID)
		if err != nil {
			return fmt.Errorf("doc cert worker: get registration: %w", err)
		}

		svc := &service{
			db:             p.db,
			config:         p.config,
			docfyService:   p.docfyService,
			addressService: p.addressService,
		}

		for _, sec := range sections {
			var secFileName string
			switch sec {
			case "organization_details":
				secFileName, err = svc.generateRegistrationDetailsSection(ctx, p.db.Queries, registration)
			case "dpo_details":
				secFileName, err = svc.generateDpoSection(ctx, p.db.Queries, registration)
			case "data_categories":
				secFileName, err = svc.generateDataCategoriesSection(ctx, p.db.Queries, registration)
			case "children_data":
				secFileName, err = svc.generateChildrenDataSection(ctx, p.db.Queries, registration)
			case "collection_purpose":
				secFileName, err = svc.generateDataCollectionPurpose(ctx, p.db.Queries, registration)
			case "data_disclosure":
				secFileName, err = svc.generateDataDisclosure(ctx, p.db.Queries, registration)
			case "security_measures":
				secFileName, err = svc.generateSecurityMeasuresSection(ctx, p.db.Queries, registration)
			}
			if err != nil {
				return fmt.Errorf("doc cert worker: generate section %s: %w", sec, err)
			}
			if secFileName != "" {
				fileNames = append(fileNames, fileToStamp{
					Key:      sec,
					FileName: secFileName,
				})
			}
		}
	}

	stampedFiles := make([]string, len(fileNames))
	appFiles := make([]db.CreateAttachmentsBatchParams, len(fileNames))
	for i, toStamp := range fileNames {
		stampedFile, err := p.docfyService.SignDocument(ctx, external.SignDocumentRequest{
			FileKey:      toStamp.FileName,
			ResponseType: "json",
			PropertyItems: []external.PropertyItem{
				{
					Type:        "sign",
					PropertyKey: stamp.Value,
					Position:    "BottomCenter",
					Size:        5,
				},
			},
		})
		if err != nil {
			return fmt.Errorf("doc cert worker: stamp document %d: %w", i, err)
		}
		appFiles[i] = db.CreateAttachmentsBatchParams{
			ApplicationID: a.ApplicationID,
			FileName:      stampedFile,
			Key:           toStamp.Key,
			MimeType:      "pdf",
		}
		stampedFiles[i] = fmt.Sprintf("%s/%s", p.config.Storage.Bucket, stampedFile)
	}

	p.db.CreateAttachmentsBatch(ctx, appFiles)

	return p.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateCertificationApproved,
		Recipients: []external.Recipient{{
			Name:  certification.ApplicantName,
			Email: certification.ApplicantEmail,
			Phone: utils.FormatUgandanNumber(certification.ApplicantPhone),
		}},
		Data: map[string]any{
			"name": certification.ApplicantName,
		},
		Attachments: stampedFiles,
	})
}
