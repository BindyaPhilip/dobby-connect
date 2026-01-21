package breach

import (
	_ "github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"
	_ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"
)

// ───────────────────────────────────────────────
// Create or update initial breach notification
// ───────────────────────────────────────────────

// @Summary      Create or update initial breach notification
// @Description  Creates a new breach notification (or updates draft if trackingNumber is provided).
// @Description  If registry ID is available → organization is autofilled. Otherwise fill manually.
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        request  body      CreateBreachRequest  true  "Initial breach data"
// @Success      200      {object}  BreachResponse       "Tracking number (and basic info)"
// @Failure      400      {object}  map[string]string        "Validation error"
// @Failure      401      {object}  map[string]string        "Unauthorized"
// @Failure      500      {object}  map[string]string        "Server error"
// @Router       /breaches [post]
func _() {}

// ───────────────────────────────────────────────
// Get single breach (basic info)
// ───────────────────────────────────────────────

// @Summary      Get breach by tracking number
// @Description  Returns basic breach information + notifier details + status
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        trackingNumber  query     string         true   "Tracking number"
// @Success      200              {object}  BreachResponse           "Breach details"
// @Failure      400              {object}  map[string]string            "Bad request"
// @Failure      401              {object}  map[string]string            "Unauthorized"
// @Failure      404              {object}  map[string]string            "Not found"
// @Failure      500              {object}  map[string]string            "Server error"
// @Router       /breaches [get]
func _() {}

// ───────────────────────────────────────────────
// List all breaches (admin / supervisor view)
// ───────────────────────────────────────────────

// @Summary      List breaches (paginated, filtered)
// @Description  Returns paginated list of breaches (admin view) — supports search, status, date range
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        page         query     int     false  "Page number (default 1)"
// @Param        limit        query     int     false  "Items per page (default 10)"
// @Param        search       query     string  false  "Search in tracking number / name / email"
// @Param        status       query     string  false  "Filter by application status"
// @Param        startDate    query     string  false  "Start date (YYYY-MM-DD)"
// @Param        endDate      query     string  false  "End date (YYYY-MM-DD)"
// @Success      200          {object}  httpRequests.Pagination  "Paginated breaches"
// @Failure      400          {object}  map[string]string            "Invalid parameters"
// @Failure      401          {object}  map[string]string            "Unauthorized"
// @Failure      500          {object}  map[string]string            "Server error"
// @Router       /breaches/list [get]
func _() {}

// ───────────────────────────────────────────────
// List my breaches (for the authenticated notifier)
// ───────────────────────────────────────────────

// @Summary      Get my breach notifications
// @Description  Returns paginated list of breaches created by the current user
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        page    query     int     false  "Page"
// @Param        limit   query     int     false  "Page size"
// @Success      200     {object}  httpRequests.Pagination  "Paginated list of user's breaches"
// @Failure      401     {object}  map[string]string            "Unauthorized"
// @Failure      500     {object}  map[string]string            "Server error"
// @Router       /breaches/user [get]
func _() {}

// ───────────────────────────────────────────────
// Breach details + personal data affected
// ───────────────────────────────────────────────

// @Summary      Save breach details & affected personal data
// @Description  Saves description, date, awareness, complaints + list of affected personal data categories
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        request  body      BreachDetailsAndSubjectsRequest  true  "Details + subjects"
// @Success      200      {object}  string           "Tracking number"
// @Failure      400      {object}  map[string]string                    "Validation error"
// @Failure      401      {object}  map[string]string                    "Unauthorized"
// @Failure      404      {object}  map[string]string                    "Breach not found / not editable"
// @Failure      500      {object}  map[string]string                    "Server error"
// @Router       /breaches/details [post]
func _() {}

// @Summary      Get breach details & affected personal data
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        trackingNumber  query     string                            true   "Tracking number"
// @Success      200              {object}  GetBreachDetailsAndSubjectsResponse  "Full details"
// @Failure      400              {object}  map[string]string                         "Bad request"
// @Failure      401              {object}  map[string]string                         "Unauthorized"
// @Failure      404              {object}  map[string]string                         "Not found"
// @Failure      500              {object}  map[string]string                         "Server error"
// @Router       /breaches/details [get]
func _() {}

// ───────────────────────────────────────────────
// Containment & recovery measures
// ───────────────────────────────────────────────

// @Summary      Save containment and recovery measures
// @Description  Records measures taken before/during/after breach + recovery actions
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        request  body      ContainmentRecoveryRequest  true  "Containment & recovery data"
// @Success      200      {object}  string      "Tracking number"
// @Failure      400      {object}  map[string]string               "Validation"
// @Failure      401      {object}  map[string]string               "Unauthorized"
// @Failure      404      {object}  map[string]string               "Not found"
// @Failure      500      {object}  map[string]string               "Server error"
// @Router       /breaches/recovery [post]
func _() {}

// @Summary      Get containment and recovery measures
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        trackingNumber  query     string                   true  "Tracking number"
// @Success      200              {object}  ContainmentRecoveryResponse  "Recovery information"
// @Failure      400              {object}  map[string]string                "Bad request"
// @Failure      401              {object}  map[string]string                "Unauthorized"
// @Failure      404              {object}  map[string]string                "Not found"
// @Failure      500              {object}  map[string]string                "Server error"
// @Router       /breaches/recovery [get]
func _() {}

// ───────────────────────────────────────────────
// Consequences & gravity
// ───────────────────────────────────────────────

// @Summary      Save breach consequences
// @Description  Selects one or more consequence types (replaces previous ones)
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        payload  body      BreachConsequenceRequest  true  "Consequence type IDs + optional note"
// @Success      200      {object}  string    "Tracking number"
// @Failure      400      {object}  map[string]string             "Validation"
// @Failure      401      {object}  map[string]string             "Unauthorized"
// @Failure      404      {object}  map[string]string             "Not found"
// @Failure      500      {object}  map[string]string             "Server error"
// @Router       /breaches/consequences [post]
func _() {}

// @Summary      Get recorded consequences for a breach
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        trackingNumber  query     string                      true  "Tracking number"
// @Success      200              {array}   []BreachConsequenceResponse  "List of consequences"
// @Failure      400              {object}  map[string]string               "Bad request"
// @Failure      401              {object}  map[string]string               "Unauthorized"
// @Failure      404              {object}  map[string]string               "Not found"
// @Failure      500              {object}  map[string]string               "Server error"
// @Router       /breaches/consequences [get]
func _() {}

// @Summary      List all available consequence types
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Success      200    {array}   []BreachConsequenceTypeResponse  "All consequence types"
// @Failure      401    {object}  map[string]string                    "Unauthorized"
// @Failure      500    {object}  map[string]string                    "Server error"
// @Router       /breaches/consequences-type-list [get]
func _() {}

// ───────────────────────────────────────────────
// Potential harms
// ───────────────────────────────────────────────

// @Summary      Save selected potential harms
// @Description  Replaces previous harms with new selection + records submitter name
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        payload  body      BreachPotentialHarmsRequest  true  "Harm IDs + first/last name"
// @Success      200      {object}  string       "Tracking number"
// @Failure      400      {object}  map[string]string                "Validation"
// @Failure      401      {object}  map[string]string                "Unauthorized"
// @Failure      404      {object}  map[string]string                "Not found"
// @Failure      500      {object}  map[string]string                "Server error"
// @Router       /breaches/harm [post]
func _() {}

// @Summary      Get selected potential harms for a breach
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        trackingNumber  query     string                        true  "Tracking number"
// @Success      200              {array}   []BreachPotentialHarmResponse  "Selected harms"
// @Failure      400              {object}  map[string]string                 "Bad request"
// @Failure      401              {object}  map[string]string                 "Unauthorized"
// @Failure      404              {object}  map[string]string                 "Not found"
// @Failure      500              {object}  map[string]string                 "Server error"
// @Router       /breaches/harm [get]
func _() {}

// @Summary      List all predefined potential harms
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Success      200    {array}   []PotentialHarmResponse  "All possible harms"
// @Failure      401    {object}  map[string]string            "Unauthorized"
// @Failure      500    {object}  map[string]string            "Server error"
// @Router       /breaches/harms [get]
func _() {}

// ───────────────────────────────────────────────
// Attachments
// ───────────────────────────────────────────────

// @Summary      Upload / update breach attachment
// @Description  Uploads a file (or updates if key already exists)
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        payload  body      attachments.AttachmentRequest   true  "File metadata + tracking number"
// @Success      200      {object}  attachments.AttachmentResponse  "Attachment info"
// @Failure      400      {object}  map[string]string                   "Validation"
// @Failure      401      {object}  map[string]string                   "Unauthorized"
// @Failure      404      {object}  map[string]string                   "Breach not found"
// @Failure      500      {object}  map[string]string                   "Server error"
// @Router       /breaches/attachments [post]
func _() {}

// @Summary      List all attachments for a breach
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        trackingNumber  query     string                           true  "Tracking number"
// @Success      200              {array}   []attachments.AttachmentResponse  "List of attachments"
// @Failure      400              {object}  map[string]string                    "Bad request"
// @Failure      401              {object}  map[string]string                    "Unauthorized"
// @Failure      404              {object}  map[string]string                    "Not found"
// @Failure      500              {object}  map[string]string                    "Server error"
// @Router       /breaches/attachments [get]
func _() {}

// ───────────────────────────────────────────────
// Final submission
// ───────────────────────────────────────────────

// @Summary      Submit breach notification for review
// @Description  Changes status to SUBMITTED and creates pending approval tasks
// @Description  Only allowed when status is DRAFT or QUERIED
// @Tags         Breaches
// @Accept       json
// @Produce      json
// @Param        request  body      SubmitBreachRequest  true  "Just needs trackingNumber"
// @Success      200      {object}  string  "Tracking number"
// @Failure      400      {object}  map[string]string           "Cannot submit (wrong status / missing data)"
// @Failure      401      {object}  map[string]string           "Unauthorized"
// @Failure      404      {object}  map[string]string           "Not found"
// @Failure      500      {object}  map[string]string           "Server error"
// @Router       /breaches/submit [post]
func _() {}
