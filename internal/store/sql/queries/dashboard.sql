-- name: GetRevenueBySiteAndActivity :many
SELECT
    s.name AS site_name,
    a.name AS activity_name,
    SUM(bt.grand_total)::double precision AS total_revenue
FROM tour.bookings b
    JOIN tour.sites s ON b.site_id = s.id
    JOIN tour.activities a ON b.activity_id = a.id
    JOIN tour.bookings_transaction bt ON b.id = bt.booking_id
WHERE
    (cardinality($1::text[]) = 0 OR bt.status = ANY($1::text[]))
  AND ($2::timestamp = '0001-01-01 00:00:00' OR bt.updated_at >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR bt.updated_at <= $3::timestamp)
GROUP BY s.name, a.name
ORDER BY total_revenue DESC
    LIMIT $4;

-- name: GetNetRevenueTrendByMonth :many
SELECT
    TO_CHAR(bt.updated_at, 'FMMonth') AS month,
    SUM(bt.grand_total)::double precision AS net_revenue
FROM tour.bookings_transaction bt
    JOIN tour.bookings b ON b.id = bt.booking_id
WHERE
    (cardinality($1::text[]) = 0 OR bt.status = ANY($1::text[]))
  AND ($2::timestamp = '0001-01-01 00:00:00' OR bt.updated_at >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR bt.updated_at <= $3::timestamp)
  AND ($4::uuid = '00000000-0000-0000-0000-000000000000' OR b.site_id = $4)
  AND ($5::uuid = '00000000-0000-0000-0000-000000000000' OR b.activity_id = $5)
GROUP BY TO_CHAR(bt.updated_at, 'FMMonth'), DATE_PART('month', bt.updated_at)
ORDER BY DATE_PART('month', bt.updated_at)
    LIMIT $6;

-- name: GetVisitorOriginCounts :many
SELECT
    COALESCE(c.name, 'Ugandan') AS country,
    COUNT(DISTINCT p.id) AS visitorCount
FROM tour.bookings b
         JOIN tour.booking_tourists bt ON b.id = bt.booking_id
         JOIN demography.persons p ON bt.person_id = p.id
         LEFT JOIN geo.countries c ON p.nationality_id = c.id
WHERE
    (cardinality($1::text[]) = 0 OR b.status = ANY($1::text[]))
  AND ($2::timestamp = '0001-01-01 00:00:00' OR b.visit_date >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR b.visit_date <= $3::timestamp)
  AND ($4::uuid = '00000000-0000-0000-0000-000000000000' OR b.site_id = $4)
  AND ($5::uuid = '00000000-0000-0000-0000-000000000000' OR b.activity_id = $5)
GROUP BY COALESCE(c.name, 'Ugandan')
ORDER BY visitorCount DESC
    LIMIT $6;

-- name: GetVisitorsByCategory :many
SELECT
    c.name AS category,
    COUNT(DISTINCT bt.person_id) AS visitorCount
FROM tour.bookings b
         JOIN tour.booking_tourists bt ON b.id = bt.booking_id
         JOIN tour.categories c ON bt.visitor_category_id = c.id
WHERE
    (cardinality($1::text[]) = 0 OR b.status = ANY($1::text[]))
  AND ($2::timestamp = '0001-01-01 00:00:00' OR b.visit_date >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR b.visit_date <= $3::timestamp)
  AND ($4::uuid = '00000000-0000-0000-0000-000000000000' OR b.site_id = $4)
  AND ($5::uuid = '00000000-0000-0000-0000-000000000000' OR b.activity_id = $5)
GROUP BY c.name
ORDER BY visitorCount DESC
LIMIT $6;

-- name: GetNetRevenueBySite :many
SELECT
    s.name AS site_name,
    COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'COMPLETED'), 0)::double precision AS total_revenue,
    COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'CANCELLED'), 0)::double precision AS total_cancelled,
    (
        COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'COMPLETED'), 0)
        + COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'CANCELLED'), 0)
    )::double precision AS total_income
FROM tour.bookings b
    JOIN tour.sites s ON b.site_id = s.id
    JOIN tour.activities a ON b.activity_id = a.id
    JOIN tour.bookings_transaction bt ON b.id = bt.booking_id
WHERE
    ($1::timestamp = '0001-01-01 00:00:00' OR bt.updated_at >= $1::timestamp)
  AND ($2::timestamp = '0001-01-01 00:00:00' OR bt.updated_at <= $2::timestamp)
  AND ($3::uuid = '00000000-0000-0000-0000-000000000000' OR b.site_id = $3)
  AND ($4::uuid = '00000000-0000-0000-0000-000000000000' OR b.activity_id = $4)
GROUP BY s.name
ORDER BY total_revenue DESC
    LIMIT $5;

-- name: GetRevenueSummary :one
SELECT
    COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'COMPLETED'), 0)::double precision AS total_revenue,
    COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'CANCELLED'), 0)::double precision AS total_cancelled,
    (
        COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'COMPLETED'), 0)
        + COALESCE(SUM(bt.grand_total) FILTER (WHERE bt.status = 'CANCELLED'), 0)
    )::double precision AS total_income
FROM tour.bookings b
    JOIN tour.sites s ON b.site_id = s.id
    JOIN tour.activities a ON b.activity_id = a.id
    JOIN tour.bookings_transaction bt ON b.id = bt.booking_id
WHERE
    ($1::timestamp = '0001-01-01 00:00:00' OR bt.updated_at >= $1::timestamp)
  AND ($2::timestamp = '0001-01-01 00:00:00' OR bt.updated_at <= $2::timestamp)
  AND ($3::uuid = '00000000-0000-0000-0000-000000000000' OR b.site_id = $3)
  AND ($4::uuid = '00000000-0000-0000-0000-000000000000' OR b.activity_id = $4)
ORDER BY total_revenue DESC LIMIT 1;

-- name: GetVisitorsCount :one
SELECT
    COUNT(DISTINCT bt.person_id) AS visitorCount
FROM tour.bookings b
         JOIN tour.booking_tourists bt ON b.id = bt.booking_id
         JOIN tour.categories c ON bt.visitor_category_id = c.id
WHERE
    (cardinality($1::text[]) = 0 OR b.status = ANY($1::text[]))
  AND ($2::timestamp = '0001-01-01 00:00:00' OR b.visit_date >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR b.visit_date <= $3::timestamp)
  AND ($4::uuid = '00000000-0000-0000-0000-000000000000' OR b.site_id = $4)
  AND ($5::uuid = '00000000-0000-0000-0000-000000000000' OR b.activity_id = $5)
ORDER BY visitorCount DESC LIMIT 1;