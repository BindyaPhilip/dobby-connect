package db

import (
	"database/sql"
	"github.com/google/uuid"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type searchBookingsParam struct {
	CountArg        CountBookingsWithFilterParams
	CountInvoiceArg CountBookingInvoicesWithFilterParams
}

func SearchBookingsParam(reference, status, siteID, activityID, startDate, endDate any) *searchBookingsParam {
	var ref, stats string
	var siteId, activityId uuid.NullUUID
	var startDate_, endDate_ sql.NullTime

	if reference != nil {
		ref = reference.(string)
	}
	if status != nil {
		stats = status.(string)
	}

	if siteID != nil {
		if id, err := uuid.Parse(siteID.(string)); err == nil {
			siteId = uuid.NullUUID{Valid: true, UUID: id}
		}
	}

	if activityID != nil {
		if id, err := uuid.Parse(activityID.(string)); err == nil {
			activityId = uuid.NullUUID{Valid: true, UUID: id}
		}
	}

	if startDate != nil {
		startDate_ = utils.StringToNullTime(startDate.(string))
	}

	if endDate != nil {
		endDate_ = utils.StringToNullTime(endDate.(string))
	}

	return &searchBookingsParam{
		CountArg: CountBookingsWithFilterParams{
			Reference:  ref,
			SiteID:     siteId,
			ActivityID: activityId,
			Status:     stats,
			StartDate:  startDate_,
			EndDate:    endDate_,
		},
	}
}

func (p CountBookingsWithFilterParams) FilterParams(limit, page int32) (out ListBookingsWithFilterParams) {
	out = ListBookingsWithFilterParams{
		Limit:      limit,
		Reference:  p.Reference,
		SiteID:     p.SiteID,
		ActivityID: p.ActivityID,
		Status:     p.Status,
		StartDate:  p.StartDate,
		EndDate:    p.EndDate,
	}
	if limit < 0 || limit > 100 {
		out.Limit = 15
	}
	out.Offset = (page - 1) * limit
	return
}

func SearchBookingInvoicesParam(reference, status, startDate, endDate any) *searchBookingsParam {
	var ref, stats string
	var startDate_, endDate_ sql.NullTime

	if reference != nil {
		ref = reference.(string)
	}
	if status != nil {
		stats = status.(string)
	}

	if startDate != nil {
		startDate_ = utils.StringToNullTime(startDate.(string))
	}

	if endDate != nil {
		endDate_ = utils.StringToNullTime(endDate.(string))
	}

	return &searchBookingsParam{
		CountInvoiceArg: CountBookingInvoicesWithFilterParams{
			Reference: ref,
			Status:    stats,
			StartDate: startDate_,
			EndDate:   endDate_,
		},
	}
}

func (p CountBookingInvoicesWithFilterParams) FilterParams(limit, page int32) (out ListBookingInvoicesWithFilterParams) {
	out = ListBookingInvoicesWithFilterParams{
		Limit:     limit,
		Reference: p.Reference,
		Status:    p.Status,
		StartDate: p.StartDate,
		EndDate:   p.EndDate,
	}
	if limit < 0 || limit > 100 {
		out.Limit = 15
	}
	out.Offset = (page - 1) * limit
	return
}
