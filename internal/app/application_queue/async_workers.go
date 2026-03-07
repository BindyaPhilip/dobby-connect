package applicationqueue

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
	"github.com/jackc/pgtype"
	"github.com/riverqueue/river"
)

// workerDeps holds shared dependencies injected into every worker.
type workerDeps struct {
	db                 *internalSql.SqlDB
	config             *config.Config
	docfyService       external.DocfyService
	notificationClient external.NotificationClient
}

// -- NotificationOnlyWorker --

type NotificationOnlyWorker struct {
	river.WorkerDefaults[NotificationOnlyArgs]
	workerDeps
}

func (w *NotificationOnlyWorker) Work(ctx context.Context, job *river.Job[NotificationOnlyArgs]) error {
	a := job.Args
	recipients := []external.Recipient{{
		Name:  a.Name,
		Email: a.Email,
		Phone: utils.FormatUgandanNumber(a.Phone),
	}}
	return w.notificationClient.Send(ctx, external.NotificationPayload{
		Template:    a.Template,
		Recipients:  recipients,
		Data:        a.Data,
		Attachments: a.Attachments,
	})
}

// -- BreachApprovalWorker --

type BreachApprovalWorker struct {
	river.WorkerDefaults[BreachApprovalArgs]
	workerDeps
}

func (w *BreachApprovalWorker) Work(ctx context.Context, job *river.Job[BreachApprovalArgs]) error {
	a := job.Args

	signature, err := w.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("breach worker: find signature: %w", err)
	}

	breach, err := w.db.GetBreachByApplicationID(ctx, a.ApplicationID)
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
	fileName, err := w.docfyService.GenerateBinaryDocument(ctx,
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
				w.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return fmt.Errorf("breach worker: generate document: %w", err)
	}

	return w.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateBreachReviewed,
		Recipients: []external.Recipient{{
			Name:  utils.SQLNullStringToString(breach.Name),
			Email: utils.SQLNullStringToString(breach.Email),
			Phone: utils.FormatUgandanNumber(utils.SQLNullStringToString(breach.Phone)),
		}},
		Data: map[string]any{
			"name": utils.SQLNullStringToString(breach.Name),
		},
		Attachments: []string{fmt.Sprintf("%s/%s", w.config.Storage.Bucket, fileName)},
	})
}

// -- ComplaintApprovalWorker --

type ComplaintApprovalWorker struct {
	river.WorkerDefaults[ComplaintApprovalArgs]
	workerDeps
}

func (w *ComplaintApprovalWorker) Work(ctx context.Context, job *river.Job[ComplaintApprovalArgs]) error {
	a := job.Args

	signature, err := w.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("complaint worker: find signature: %w", err)
	}

	complaint, err := w.db.GetComplaintByApplicationID(ctx, a.ApplicationID)
	if err != nil {
		return fmt.Errorf("complaint worker: get complaint: %w", err)
	}

	person, err := w.db.GetPersonMakingComplaintByComplaintID(ctx, complaint.ID)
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

	dbNatures, _ := w.db.ListComplaintNaturesByComplaintId(ctx, complaint.ID)

	natures := make([]string, len(dbNatures))

	types := make([]string, 0)
	typeSet := make(map[string]struct{}) // dedup set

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
	fileName, err := w.docfyService.GenerateBinaryDocument(ctx,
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
					w.config.App.Docfy.BaseUrl,
					signature.FileName,
				)},
		},
	)
	if err != nil {
		return fmt.Errorf("complaint worker: generate document: %w", err)
	}

	if err = w.db.UpdateComplaintDecisionFileName(ctx, db.UpdateComplaintDecisionFileNameParams{
		ID:               complaint.ID,
		DecisionFilename: utils.StringToNullString(fileName),
	}); err != nil {
		return fmt.Errorf("complaint worker: update decision filename: %w", err)
	}

	_ = w.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplaintReviewed,
		Recipients: []external.Recipient{{
			Name:  fmt.Sprintf("%s %s", person.FirstName, person.LastName),
			Email: person.EmailAddress,
			Phone: utils.FormatUgandanNumber(person.PhoneNumber),
		}},
		Data: map[string]any{
			"name": fmt.Sprintf("%s %s", person.FirstName, person.LastName),
		},
		Attachments: []string{fmt.Sprintf("%s/%s", w.config.Storage.Bucket, fileName)},
	})
	return nil
}

// -- ComplianceApprovalWorker --

type ComplianceApprovalWorker struct {
	river.WorkerDefaults[ComplianceApprovalArgs]
	workerDeps
}

func (w *ComplianceApprovalWorker) Work(ctx context.Context, job *river.Job[ComplianceApprovalArgs]) error {
	a := job.Args

	signature, err := w.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("compliance worker: find signature: %w", err)
	}

	compliance, err := w.db.GetComplianceByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("compliance worker: get compliance: %w", err)
	}

	dbRecommendations, err := w.db.ListRecommendations(ctx, compliance.ApplicationID)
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

	fileName, err := w.docfyService.GenerateBinaryDocument(ctx, "COMPLIANCE_REPORT", a.TrackingNumber, map[string]any{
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
		"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", w.config.App.Docfy.BaseUrl, signature.FileName),
	})
	if err != nil {
		return fmt.Errorf("compliance worker: generate document: %w", err)
	}

	if _, err = w.db.UpdateComplianceFileName(ctx, db.UpdateComplianceFileNameParams{
		ID:       compliance.ID,
		Filename: utils.StringToNullString(fileName),
	}); err != nil {
		return fmt.Errorf("compliance worker: update filename: %w", err)
	}

	return w.notificationClient.Send(ctx, external.NotificationPayload{
		Template: external.TemplateComplianceReviewed,
		Recipients: []external.Recipient{{
			Name:  compliance.Name,
			Email: compliance.Email,
			Phone: utils.FormatUgandanNumber(compliance.Phone),
		}},
		Data:        map[string]any{"name": compliance.Name},
		Attachments: []string{fmt.Sprintf("%s/%s", w.config.Storage.Bucket, fileName)},
	})
}

// -- DpiaApprovalWorker --

type DpiaApprovalWorker struct {
	river.WorkerDefaults[DpiaApprovalArgs]
	workerDeps
}

func (w *DpiaApprovalWorker) Work(ctx context.Context, job *river.Job[DpiaApprovalArgs]) error {
	a := job.Args

	signature, err := w.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("dpia worker: find signature: %w", err)
	}

	dpia, err := w.db.GetDpiaFullByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("dpia worker: get dpia: %w", err)
	}

	dbRecommendations, err := w.db.ListRecommendations(ctx, dpia.ApplicationID)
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

	fileName, err := w.docfyService.GenerateBinaryDocument(ctx, "DATA_PROTECTION_AND_IMPACT_ASSESSMENT_REPORT", a.TrackingNumber, map[string]any{
		"Cover": map[string]any{
			"Address":     dpia.StreetAddress,
			"CompanyName": dpia.Name,
			"Date":        dpia.ApplicationCreatedAt.Format(time.DateOnly),
			"Ref":         dpia.RegistrationNumber,
		},
		"OrganizationName":   dpia.Name,
		"Sections":           recommendations,
		"SignatoryName":      a.SignatoryName,
		"SignatorySignature": fmt.Sprintf("%s/storage/preview?fileName=%s", w.config.App.Docfy.BaseUrl, signature.FileName),
	})
	if err != nil {
		return fmt.Errorf("dpia worker: generate document: %w", err)
	}

	return w.notificationClient.Send(ctx, external.NotificationPayload{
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
		Attachments: []string{fmt.Sprintf("%s/%s", w.config.Storage.Bucket, fileName)},
	})
}

// -- RegistrationApprovalWorker --

type RegistrationApprovalWorker struct {
	river.WorkerDefaults[RegistrationApprovalArgs]
	workerDeps workerDeps
}

func (ww *RegistrationApprovalWorker) Work(ctx context.Context, job *river.Job[RegistrationApprovalArgs]) error {
	a := job.Args
	w := ww.workerDeps

	signature, err := w.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("registration worker: find signature: %w", err)
	}

	cert, err := w.db.GetCertificateByID(ctx, a.CertificateID)
	if err != nil {
		return fmt.Errorf("registration worker: get certificate: %w", err)
	}

	registration, err := w.db.GetRegistrationByApplicationID(ctx, a.ApplicationID)
	if err != nil {
		return fmt.Errorf("registration worker: get registration: %w", err)
	}

	dbCategories, err := utils.JSONBToStringSlice(registration.Category)
	if err != nil {
		return fmt.Errorf("registration worker: parse categories: %w", err)
	}
	categories := make([]string, len(dbCategories))
	for i, cat := range dbCategories {
		categories[i] = utils.ToTitle(strings.ReplaceAll(cat, "_", " "))
	}

	startDate := cert.IssueDate
	expiryDate := cert.ExpiryDate

	fileName, err := w.docfyService.GenerateBinaryDocument(ctx, "CERTIFICATE_OF_REGISTRATION", cert.RegistrationNumber, map[string]any{
		"data": map[string]any{
			"img":         fmt.Sprintf("%s/storage/preview?fileName=%s", w.config.App.Docfy.BaseUrl, signature.FileName),
			"actName":     "Data Protection and Privacy Act, 2019",
			"companyName": registration.Name,
			"issueDate": map[string]any{
				"day":     fmt.Sprintf("%d", startDate.Day()),
				"month":   startDate.Month().String(),
				"ordinal": utils.GetDayOrdinal(startDate.Day()),
				"year":    fmt.Sprintf("%d", startDate.Year()),
			},
			"registrationNumber": cert.RegistrationNumber,
			"registrationType":   strings.Join(categories, " / "),
			"signatoryTitle":     "National Personal Data Protection Director",
			"signatoryName":      a.SignatoryName,
			"validityPeriod":     fmt.Sprintf("%d days", int(expiryDate.Sub(startDate)/(24*time.Hour))),
		},
		"description": fmt.Sprintf("Data Protection and Privacy Act Certificate for %s", registration.Name),
		"folderName":  fmt.Sprintf("PDPO-%s-%d", startDate.Month().String(), startDate.Year()),
		"formNo":      "4",
		"meta": map[string]any{
			"certificateType": "Data Protection Registration",
			"year":            fmt.Sprintf("%d", startDate.Year()),
		},
		"regulationNo": "19(2)",
		"trackingNo":   registration.TrackingNumber,
	})
	if err != nil {
		return fmt.Errorf("registration worker: generate certificate: %w", err)
	}

	newFileName := fmt.Sprintf("signed_%s", fileName)
	signedFileName, err := w.docfyService.SignDocument(ctx, external.SignDocumentRequest{
		FileKey:      fileName,
		FileName:     newFileName,
		ResponseType: "json",
		PropertyItems: []external.PropertyItem{
			{
				Type:        "qr",
				PropertyKey: fmt.Sprintf("%s/storage/preview/%s", w.config.App.Docfy.BaseUrl, newFileName),
				Position:    "TopRight",
				Size:        5,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("registration worker: sign certificate: %w", err)
	}

	if _, err = w.db.UpdateCertificateFileName(ctx, db.UpdateCertificateFileNameParams{
		Filename: utils.StringToNullString(newFileName),
		ID:       a.CertificateID,
	}); err != nil {
		return fmt.Errorf("registration worker: update certificate filename: %w", err)
	}

	notificationTemplate := external.TemplateRegistrationApproved
	switch a.AppType {
	case string(db.ApplicationTypeCHANGEOFPARTICULARS):
		notificationTemplate = external.TemplateChangeOfParticularsApproved
	case string(db.ApplicationTypeRENEWAL):
		notificationTemplate = external.TemplateRenewalApproved
	}

	name := registration.Name.(string)
	return w.notificationClient.Send(ctx, external.NotificationPayload{
		Template: notificationTemplate,
		Recipients: []external.Recipient{{
			Name:  name,
			Email: registration.Email,
			Phone: utils.FormatUgandanNumber(registration.Phone),
		}},
		Data: map[string]any{
			"name":               name,
			"registrationNumber": cert.RegistrationNumber,
		},
		Attachments: []string{fmt.Sprintf("%s/%s", w.config.Storage.Bucket, signedFileName)},
	})
}

// -- AdequacyAssessmentApprovalWorker --

type AdequacyAssessmentApprovalWorker struct {
	river.WorkerDefaults[AdequacyAssessmentApprovalArgs]
	workerDeps
}

type adequacyTransferDetail struct {
	DestinationCountry string
	ForeignCountryLaw  string
	PurposeOfTransfer  string
}

func buildAdequacyTransferDetails(rows []db.ListAdequacyAssessmentComplianceRequirementByIDRow) []map[string]string {
	seen := make(map[adequacyTransferDetail]struct{})
	details := make([]adequacyTransferDetail, 0)

	for _, row := range rows {
		item := adequacyTransferDetail{
			DestinationCountry: row.DestinationCountry,
			ForeignCountryLaw:  row.ForeignCountryLawName,
			PurposeOfTransfer:  row.ReasonForDataTransfer,
		}

		if _, exists := seen[item]; exists {
			continue
		}

		seen[item] = struct{}{}
		details = append(details, item)
	}

	sort.Slice(details, func(i, j int) bool {
		if details[i].DestinationCountry != details[j].DestinationCountry {
			return details[i].DestinationCountry < details[j].DestinationCountry
		}
		if details[i].ForeignCountryLaw != details[j].ForeignCountryLaw {
			return details[i].ForeignCountryLaw < details[j].ForeignCountryLaw
		}
		return details[i].PurposeOfTransfer < details[j].PurposeOfTransfer
	})

	result := make([]map[string]string, len(details))
	for i, item := range details {
		result[i] = map[string]string{
			"DestinationCountry": item.DestinationCountry,
			"ForeignCountryLaw":  item.ForeignCountryLaw,
			"PurposeOfTransfer":  item.PurposeOfTransfer,
		}
	}

	return result
}

func (w *AdequacyAssessmentApprovalWorker) Work(ctx context.Context, job *river.Job[AdequacyAssessmentApprovalArgs]) error {
	a := job.Args

	signature, err := w.db.FindUserSignatureByUserId(ctx, a.UserID)
	if err != nil {
		return fmt.Errorf("adequacy worker: find signature: %w", err)
	}

	adq, err := w.db.GetAdequacyAssessmentByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("adequacy worker: get adequacy assessment: %w", err)
	}

	registry, err := w.db.GetRegistryEntityById(ctx, adq.RegistryID)
	if err != nil {
		return fmt.Errorf("adequacy worker: get registry: %w", err)
	}

	dbRecommendations, err := w.db.ListRecommendations(ctx, adq.ApplicationID)
	if err != nil {
		return fmt.Errorf("adequacy worker: list recommendations: %w", err)
	}
	recommendations := make([]map[string]any, len(dbRecommendations))
	for i, r := range dbRecommendations {
		recommendations[i] = map[string]any{
			"Section":        r.Section,
			"Recommendation": r.Recommendation,
			"Position":       r.Position,
		}
	}

	dbRequirements, err := w.db.ListAdequacyAssessmentComplianceRequirementByID(ctx, adq.ID)
	if err != nil {
		return fmt.Errorf("adequacy worker: list compliance requirements: %w", err)
	}
	transferDetails := buildAdequacyTransferDetails(dbRequirements)

	approvedAt := time.Now()
	fileName, err := w.docfyService.GenerateBinaryDocument(ctx,
		"LETTER_OF_NO_OBJECTION",
		a.TrackingNumber,
		map[string]any{
			"Address":            registry.StreetAddress,
			"Date":               approvedAt.Format(time.DateOnly),
			"OrganizationName":   registry.Name,
			"RecipientTitle":     "Director",
			"ReferenceNumber":    registry.RegistrationNumber,
			"RequestLetterDate":  adq.CreatedAt.Format(time.DateOnly),
			"TransferDetails":    transferDetails,
			"SignatoryName":      a.SignatoryName,
			"Recommendations":    recommendations,
			"SignatoryTitle":     "NATIONAL PERSONAL DATA PROTECTION DIRECTOR",
			"SignatorySignature": fmt.Sprintf(
				"%s/storage/preview?fileName=%s",
				w.config.App.Docfy.BaseUrl,
				signature.FileName,
			),
		},
	)
	if err != nil {
		return fmt.Errorf("adequacy worker: generate document: %w", err)
	}

	return w.notificationClient.Send(ctx, external.NotificationPayload{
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
		Attachments: []string{fmt.Sprintf("%s/%s", w.config.Storage.Bucket, fileName)},
	})
}


// -- DocumentCertificationApprovalWorker --

type DocumentCertificationApprovalWorker struct {
	river.WorkerDefaults[DocumentCertificationApprovalArgs]
	workerDeps
	addressService addresses.AddressServiceImpl
}

func (w *DocumentCertificationApprovalWorker) Work(ctx context.Context, job *river.Job[DocumentCertificationApprovalArgs]) error {
	a := job.Args

	stamp, err := w.db.GetSettingByKey(ctx, utils.SettingsStamp)
	if err != nil {
		return fmt.Errorf("doc cert worker: get stamp: %w", err)
	}

	certification, err := w.db.GetCertificationByTrackingNumber(ctx, a.TrackingNumber)
	if err != nil {
		return fmt.Errorf("doc cert worker: get certification: %w", err)
	}

	type fileToStamp struct {
		Key      string // S3 key or storage identifier of the original file
		FileName string // human-readable or original filename (if needed)
	}

	var fileNames []fileToStamp

	if certification.CertificationType == db.CertificationTypeCERTIFICATEOFREGISTRATION {
		certificate, err := w.db.GetActiveCertificateByRegistryID(ctx, certification.RegistryID)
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
		registry, err := w.db.GetRegistryEntityById(ctx, certification.RegistryID)
		if err != nil {
			return fmt.Errorf("doc cert worker: get registry: %w", err)
		}
		registration, err := w.db.GetRegistrationByApplicationID(ctx, registry.ApplicationID)
		if err != nil {
			return fmt.Errorf("doc cert worker: get registration: %w", err)
		}

		// Reuse service helper methods (same package).
		svc := &service{
			db:             w.db,
			config:         w.config,
			docfyService:   w.docfyService,
			addressService: w.addressService,
		}

		for _, sec := range sections {
			var secFileName string
			switch sec {
			case "organization_details":
				secFileName, err = svc.generateRegistrationDetailsSection(ctx, w.db.Queries, registration)
			case "dpo_details":
				secFileName, err = svc.generateDpoSection(ctx, w.db.Queries, registration)
			case "data_categories":
				secFileName, err = svc.generateDataCategoriesSection(ctx, w.db.Queries, registration)
			case "children_data":
				secFileName, err = svc.generateChildrenDataSection(ctx, w.db.Queries, registration)
			case "collection_purpose":
				secFileName, err = svc.generateDataCollectionPurpose(ctx, w.db.Queries, registration)
			case "data_disclosure":
				secFileName, err = svc.generateDataDisclosure(ctx, w.db.Queries, registration)
			case "security_measures":
				secFileName, err = svc.generateSecurityMeasuresSection(ctx, w.db.Queries, registration)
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
		stampedFile, err := w.docfyService.SignDocument(ctx, external.SignDocumentRequest{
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
		stampedFiles[i] = fmt.Sprintf("%s/%s", w.config.Storage.Bucket, stampedFile)
	}

	w.db.CreateAttachmentsBatch(ctx, appFiles)

	return w.notificationClient.Send(ctx, external.NotificationPayload{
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
