-- TODO: latest BOMs including unapproved versions.
SELECT CAST(NULL AS nvarchar(100)) AS item_code,
       CAST(NULL AS nvarchar(100)) AS component_code,
       CAST(NULL AS decimal(19,6)) AS qty,
       CAST(NULL AS bit) AS approved
WHERE 1 = 0;
