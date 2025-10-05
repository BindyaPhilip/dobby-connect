-- name: SelectUpdateNextTrackingNumberInSequence :one
INSERT INTO tracking_numbers (seq_prefix, seq_infix, seq_number, generated_number, seq_usage)
SELECT 
    CAST($1 AS VARCHAR(10)) AS seq_prefix,
    CAST($2 AS VARCHAR(10)) AS seq_infix,
    COALESCE(MAX(seq_number), 0) + 1 AS seq_number,
    CONCAT($1, $2, LPAD(CAST(COALESCE(MAX(seq_number), 0) + 1 AS TEXT), $4, '0')) AS generated_number,
    $3 AS seq_usage
FROM tracking_numbers
WHERE seq_prefix = $1 AND seq_infix = $2
RETURNING generated_number;
