package applicationqueue

import (
	"context"
	"sort"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/external"
	"github.com/govnet-pdpo/pdpo-core-api/internal/app/addresses"
	internalSql "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql"
	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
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
	return newJobProcessor(w.workerDeps, nil).Process(ctx, job.Args)
}

// -- BreachApprovalWorker --

type BreachApprovalWorker struct {
	river.WorkerDefaults[BreachApprovalArgs]
	workerDeps
}

func (w *BreachApprovalWorker) Work(ctx context.Context, job *river.Job[BreachApprovalArgs]) error {
	return newJobProcessor(w.workerDeps, nil).Process(ctx, job.Args)
}

// -- ComplaintApprovalWorker --

type ComplaintApprovalWorker struct {
	river.WorkerDefaults[ComplaintApprovalArgs]
	workerDeps
}

func (w *ComplaintApprovalWorker) Work(ctx context.Context, job *river.Job[ComplaintApprovalArgs]) error {
	return newJobProcessor(w.workerDeps, nil).Process(ctx, job.Args)
}

// -- ComplianceApprovalWorker --

type ComplianceApprovalWorker struct {
	river.WorkerDefaults[ComplianceApprovalArgs]
	workerDeps
}

func (w *ComplianceApprovalWorker) Work(ctx context.Context, job *river.Job[ComplianceApprovalArgs]) error {
	return newJobProcessor(w.workerDeps, nil).Process(ctx, job.Args)
}

// -- DpiaApprovalWorker --

type DpiaApprovalWorker struct {
	river.WorkerDefaults[DpiaApprovalArgs]
	workerDeps
}

func (w *DpiaApprovalWorker) Work(ctx context.Context, job *river.Job[DpiaApprovalArgs]) error {
	return newJobProcessor(w.workerDeps, nil).Process(ctx, job.Args)
}

// -- RegistrationApprovalWorker --

/*type RegistrationApprovalWorker struct {
	river.WorkerDefaults[RegistrationApprovalArgs]
	workerDeps
}*/

/*func (w *RegistrationApprovalWorker) Work(ctx context.Context, job *river.Job[RegistrationApprovalArgs]) error {
	a := job.Args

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
}*/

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
	return newJobProcessor(w.workerDeps, nil).Process(ctx, job.Args)
}


// -- DocumentCertificationApprovalWorker --

type DocumentCertificationApprovalWorker struct {
	river.WorkerDefaults[DocumentCertificationApprovalArgs]
	workerDeps
	addressService addresses.AddressServiceImpl
}

func (w *DocumentCertificationApprovalWorker) Work(ctx context.Context, job *river.Job[DocumentCertificationApprovalArgs]) error {
	return newJobProcessor(w.workerDeps, w.addressService).Process(ctx, job.Args)
}
