-- name: GetApplicationKpi :many
SELECT
    a.type,
    COUNT(*) AS total
FROM applications a WHERE a.status != 'DRAFT'
GROUP BY a.type;

-- name: GetApplicationByStatus :many
SELECT
    COUNT(*)                                    AS cnt,
    status
FROM applications
group by status;

-- name: GetServiceTrends :many
SELECT
    TO_CHAR(created_at, 'Mon') AS month,
    type AS app_type,
    COUNT(*) AS total
FROM applications
WHERE EXTRACT(YEAR FROM created_at) = EXTRACT(YEAR FROM CURRENT_DATE) AND status != 'DRAFT'
GROUP BY month, app_type
ORDER BY app_type;

-- name: GetQueriedApplicationsByType :many
SELECT
    a.type,
    COUNT(*) AS total
FROM applications a WHERE a.status='QUERIED'
GROUP BY a.type
ORDER BY a.type;

-- name: GetRevenueTotals :one
SELECT
    CAST(COALESCE(SUM(CASE WHEN status = 'SUCCESS' THEN amount ELSE 0 END), 0) AS BIGINT) AS total_revenue_all_time,
    CAST(COALESCE(SUM(CASE
                     WHEN status = 'SUCCESS'
                         AND DATE_TRUNC('month', created_at) = DATE_TRUNC('month', CURRENT_DATE)
                         THEN amount ELSE 0
        END), 0) AS BIGINT) AS revenue_this_month,
    CAST(COALESCE(SUM(CASE
                     WHEN status = 'SUCCESS'
                         AND DATE_TRUNC('year', created_at) = DATE_TRUNC('year', CURRENT_DATE)
                         THEN amount ELSE 0
        END), 0) AS BIGINT) AS revenue_this_year
FROM payments;

-- name: GetCertificateStats :one
SELECT
    COUNT(*)                                    AS total,
    COUNT(*) FILTER (WHERE expiry_date >= CURRENT_DATE) AS active,
    COUNT(*) FILTER (WHERE expiry_date < CURRENT_DATE)  AS expired
FROM certificates;

-- name: GetRevenueByService :many
SELECT
    a.type,
    COUNT(p.id) AS cnt,
    SUM(p.amount) AS amount
FROM payments p
         JOIN applications a ON p.application_id = a.id
WHERE p.status = 'SUCCESS'
GROUP BY a.type
ORDER BY a.type;

-- name: GetReviewProgressBreakdown :many
SELECT atq.type as user_type,
    COUNT(atq.id) AS cnt
FROM application_task_queue atq
WHERE atq.status = 'APPROVED'
GROUP BY atq.type
ORDER BY atq.type;

-- name: GetApplicationAgeAnalysis :many
SELECT COUNT(*) AS cnt, '0-7 days' AS age_range
FROM applications
WHERE status <> 'DRAFT'
  AND created_at >= CURRENT_DATE - INTERVAL '7 days'

UNION ALL

SELECT COUNT(*), '8-30 days'
FROM applications
WHERE status <> 'DRAFT'
  AND created_at <  CURRENT_DATE - INTERVAL '7 days'
  AND created_at >= CURRENT_DATE - INTERVAL '30 days'

UNION ALL

SELECT COUNT(*), '1-2 months'
FROM applications
WHERE status <> 'DRAFT'
  AND created_at <  CURRENT_DATE - INTERVAL '30 days'
  AND created_at >= CURRENT_DATE - INTERVAL '60 days'

UNION ALL

SELECT COUNT(*), '2-3 months'
FROM applications
WHERE status <> 'DRAFT'
  AND created_at <  CURRENT_DATE - INTERVAL '60 days'
  AND created_at >= CURRENT_DATE - INTERVAL '90 days'

UNION ALL

SELECT COUNT(*), '3+ months'
FROM applications
WHERE status <> 'DRAFT'
  AND created_at < CURRENT_DATE - INTERVAL '90 days';

-- name: GetCertificatesExpiringSoon :many
SELECT COUNT(*) AS cnt, '1 Week' AS bucket
FROM certificates
WHERE certificates.expiry_date >= CURRENT_DATE
  AND certificates.expiry_date < CURRENT_DATE + INTERVAL '7 days'
UNION ALL
SELECT COUNT(*), '2 Weeks'
FROM certificates

WHERE certificates.expiry_date >= CURRENT_DATE + INTERVAL '7 days'
  AND certificates.expiry_date < CURRENT_DATE + INTERVAL '14 days'
UNION ALL
SELECT COUNT(*), '3 Weeks'
FROM certificates

WHERE certificates.expiry_date >= CURRENT_DATE + INTERVAL '14 days'
  AND certificates.expiry_date < CURRENT_DATE + INTERVAL '21 days'
UNION ALL
SELECT COUNT(*), 'Next 30 days'
FROM certificates

WHERE certificates.expiry_date >= CURRENT_DATE + INTERVAL '21 days'
  AND certificates.expiry_date < CURRENT_DATE + INTERVAL '30 days'
UNION ALL
SELECT COUNT(*), 'Next 60 days'
FROM certificates

WHERE certificates.expiry_date >= CURRENT_DATE + INTERVAL '30 days'
  AND certificates.expiry_date < CURRENT_DATE + INTERVAL '60 days'
UNION ALL

SELECT COUNT(*), 'Next 90 days'
FROM certificates
WHERE certificates.expiry_date >= CURRENT_DATE + INTERVAL '60 days'
  AND certificates.expiry_date < CURRENT_DATE + INTERVAL '90 days'

UNION ALL

SELECT COUNT(*), 'Overdue'
FROM certificates
WHERE certificates.expiry_date < CURRENT_DATE;