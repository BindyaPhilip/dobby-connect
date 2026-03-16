package utils

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/auth"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4"
)

type NotificationTemplate string

const (
	StatusActive   string = "ACTIVE"
	StatusInActive string = "INACTIVE"

	SettingsStamp string = "stamp"
	SettingsSeal  string = "seal"

	ApplicationStatusDraft              string = "DRAFT"
	ApplicationStatusSubmitted          string = "SUBMITTED"
	ApplicationStatusSentToOrganization string = "SENT_TO_ORGANIZATION"
	ApplicationStatusApproved           string = "APPROVED"
	ApplicationStatusUnderReview        string = "UNDER_REVIEW"
	ApplicationStatusReviewed           string = "REVIEWED"
	ApplicationStatusEscalatedToDpp     string = "ESCALATED_TO_DPP"
	ApplicationStatusEscalatedToCID     string = "ESCALATED_TO_CID"
	ApplicationStatusQueried            string = "QUERIED"
	ApplicationStatusPaymentPending     string = "PAYMENT_PENDING"
	ApplicationStatusPaymentFailed      string = "PAYMENT_FAILED"
)

func NumericToFloat(num pgtype.Numeric) float64 {
	var floatVal float64
	err := num.AssignTo(&floatVal)
	if err != nil {
		return 0
	}
	return floatVal
}

func FloatToNumeric(value float64) pgtype.Numeric {
	var num pgtype.Numeric
	err := num.Set(value)
	if err != nil {
		return pgtype.Numeric{}
	}
	return num
}

func SQLNullStringToString(value sql.NullString) string {
	var s string
	if value.Valid {
		s = value.String
	} else {
		s = "" // or some default
	}
	return s
}

func StringToNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "", // Valid is true only if string is non-empty
	}
}

func FloatToNullInt32(f float64) sql.NullInt32 {
	return sql.NullInt32{
		Int32: int32(f),
		Valid: f != 0, // You can adjust this condition as needed
	}
}

func NullInt32ToFloat(n sql.NullInt32) float64 {
	if n.Valid {
		return float64(n.Int32)
	}
	return 0.0 // or another default/null indicator value
}

func SQLNullTimeToTime(value sql.NullTime) time.Time {
	var t time.Time
	if value.Valid {
		t = value.Time
	} else {
		// Handle NULL case
		t = time.Time{} // or some default time
	}
	return t
}

func StringToUUID(value string) uuid.UUID {
	_uuid, err := uuid.Parse(value)
	if err != nil {
		return _uuid
	}
	return _uuid
}

func NullUUID(value uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: value, Valid: value != uuid.Nil}
}

func NullUUIDToString(value uuid.NullUUID) string {
	if value.Valid {
		return value.UUID.String()
	}
	return ""
}

func StringToTime(value string) time.Time {
	layout1 := "2006-01-02" // Matches YYYY-MM-DD
	visitDate, err := time.Parse(layout1, value)
	if err != nil {
		fmt.Println("Error parsing date string:", value)
		fmt.Println(err)
		return time.Time{}
	}
	return visitDate
}

func StringToNullTime(dateString string) sql.NullTime {
	layout := "2006-01-02" // Matches YYYY-MM-DD
	if dateString == "" {
		return sql.NullTime{Valid: false} // Return an invalid NullTime for empty string
	}

	t, err := time.Parse(layout, dateString)
	if err != nil {
		fmt.Printf("Warning: Could not parse date string '%s' with layout '%s'. Error: %v\n", dateString, layout, err)
		return sql.NullTime{Valid: false} // Return an invalid NullTime on parse error
	}

	return sql.NullTime{Time: t, Valid: true} // Return a valid NullTime
}
func ToTitle(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	// Optional: start from lowercase to get consistent behavior
	s = strings.ToLower(s)

	caser := cases.Title(language.English)
	return caser.String(s)
}

func toTitle(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	// Optional: start from lowercase to get consistent behavior
	s = strings.ToLower(s)

	caser := cases.Title(language.English) // or language.Und, language.AmericanEnglish, etc.
	return caser.String(s)
}

func NumericToFloat64(n pgtype.Numeric) float64 {
	if n.Status != pgtype.Present {
		return 0
	}
	text, err := n.Value()
	if err != nil {
		return 0
	}
	strVal, ok := text.(string)
	if !ok {
		return 0
	}

	f64, err := strconv.ParseFloat(strVal, 64)
	if err != nil {
		return 0
	}
	return f64
}

func FormatDate(t time.Time) string {

	day := t.Day()

	return fmt.Sprintf(
		"%d%s %s %d",
		day,
		ordinalSuffix(day),
		t.Format("January"),
		t.Year(),
	)
}

func ordinalSuffix(day int) string {

	if day >= 11 && day <= 13 {
		return "th"
	}

	switch day % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}
func ArrayContainsString(slice []string, str string) bool {
	return slices.Contains(slice, str)
}

func MapValues[K comparable, T any](_map map[K]T) []T {
	if len(_map) == 0 {
		return []T{}
	}
	values := make([]T, 0, len(_map))
	for _, value := range _map {
		values = append(values, value)
	}
	return values
}

func CleanEmail(email string) string {
	parts := strings.Split(email, "@")
	return fmt.Sprintf("%s@%s", strings.Split(parts[0], "+")[0], parts[1])
}

const (
	DataCollectionScopeBreaches                 string = "BREACHES"
	DataCollectionScopePersonalData             string = "PERSONAL"
	DataCollectionScopeChildren                 string = "CHILDREN"
	DataCollectionScopeSecurityMeasures         string = "SECURITY_MEASURES"
	DataCollectionScopeDpiaProcessingActivities string = "DPIA_PROCESSING_ACTIVITIES"
)

func TxOptions() pgx.TxOptions {
	return pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadWrite,
	}
}

type SingleDataCategoryRequest struct {
	ItemId            string   `json:"itemId" validate:"required"`
	Options           []string `json:"options" validate:"required"`
	OtherDataCategory string   `json:"otherDataCategory"`
}

type SingleDataCategoryResponse struct {
	ItemId            uuid.UUID `json:"itemId"`
	ItemName          string    `json:"itemName"`
	Options           []string  `json:"options" validate:"required"`
	OtherDataCategory string    `json:"otherDataCategory"`
}

func ByteArrayToJsonB(ba []byte) pgtype.JSONB {
	var otherTitles pgtype.JSONB
	err := otherTitles.Set(ba)
	if err != nil {
		log.Fatal(err)
	}

	return otherTitles
}

func StringSliceToJsonB(slices []string) pgtype.JSONB {
	bytes, err := json.Marshal(slices)
	if err != nil {
		log.Fatal(err)
	}

	var jsonb pgtype.JSONB
	err = jsonb.Set(bytes)
	if err != nil {
		log.Fatal(err)
	}

	return jsonb
}

func JSONBToStringSlice(jsonb pgtype.JSONB) ([]string, error) {
	var arr []string

	// jsonb might hold data in multiple ways depending on decoding
	raw, err := jsonb.MarshalJSON()
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, err
	}

	return arr, nil
}
func CompareJsonStringSlices(a, b pgtype.JSONB) bool {
	aa, errA := JSONBToStringSlice(a)
	if errA != nil {
		return false
	}
	bb, errB := JSONBToStringSlice(b)
	if errB != nil {
		return false
	}
	return CompareStringSlices(aa, bb)
}

func CompareStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	count := make(map[string]int, len(a))

	for _, v := range a {
		count[v]++
	}
	for _, v := range b {
		if count[v] == 0 {
			return false
		}
		count[v]--
	}

	return true
}

func FormatUgandanNumber(phone string) string {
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

func GetDayOrdinal(day int) string {
	switch day {
	case 1, 21, 31:
		return "st"
	case 2, 22:
		return "nd"
	case 3, 23:
		return "rd"
	default:
		return "th"
	}
}

func CheckIfElementsExists(optionsA []string, data pgtype.JSONB) (allExist bool, missing []string) {

	optionsB, err := JSONBToStringSlice(data)
	if err != nil {

		return false, optionsA
	}

	bSet := make(map[string]struct{}, len(optionsB))
	for _, v := range optionsB {
		bSet[v] = struct{}{}
	}

	for _, v := range optionsA {
		if _, ok := bSet[v]; !ok {
			missing = append(missing, v)
		}
	}

	return len(missing) == 0, missing
}

type SectionChangeMade struct {
	Section string       `json:"section"`
	Changes []ChangeMade `json:"changes"`
}

type ChangeMade struct {
	OldValue interface{} `json:"oldValue"`
	NewValue interface{} `json:"newValue"`
}

type SectionsChangesMade struct {
	Sections []SectionChangeMade `json:"sections"`
}

func ResolveUser(ctx context.Context) (auth.User, error) {
	var user = auth.User{}
	if err := user.ContextLoad(ctx); err != nil || user.ID() == uuid.Nil {
		fmt.Println(fmt.Sprintf("Context user not found:\n %v", err))
		return user, errors.New("context user not found")
	}

	return user, nil
}
