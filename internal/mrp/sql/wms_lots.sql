WITH lot_rows AS (
    SELECT
        pl.ProductId,
        z.WarehouseId,
        pl.BatchId,
        pl.LocalizationId,
        NULLIF(LTRIM(RTRIM(l.Code)), N'') AS location_code,
        CAST(CASE WHEN l.IsBlocked = 1 OR l.IsBlockedByInventory = 1 THEN 1 ELSE 0 END AS int) AS is_blocked,
        pl.Quantity AS qty,
        ISNULL(res.reserved_qty, CAST(0 AS decimal(19,6))) AS reserved_qty
    FROM products_localizations pl
    JOIN products_products p ON p.Id = pl.ProductId
    JOIN warehouse_localizations l ON l.Id = pl.LocalizationId
    JOIN warehouse_localizations_rows r ON r.Id = l.RowId
    JOIN warehouse_zones z ON z.Id = r.ZoneId
    OUTER APPLY (
        SELECT SUM(plr.Quantity) AS reserved_qty
        FROM products_localizations_reservations plr
        WHERE plr.ProductLocalizationId = pl.Id
    ) res
    WHERE pl.Quantity > 0
      AND p.IsDeleted = 0
      AND z.WarehouseId IS NOT NULL
      AND z.IsExcluded = 0
),
lot_balances AS (
    SELECT
        ProductId,
        WarehouseId,
        BatchId,
        SUM(qty) AS qty,
        SUM(reserved_qty) AS reserved_qty,
        COUNT(DISTINCT LocalizationId) AS location_count,
        MAX(is_blocked) AS has_blocked_location
    FROM lot_rows
    GROUP BY ProductId, WarehouseId, BatchId
),
lot_locations AS (
    SELECT
        ProductId,
        WarehouseId,
        BatchId,
        STRING_AGG(CAST(location_code AS nvarchar(max)), N', ') WITHIN GROUP (ORDER BY location_code) AS locations
    FROM (
        SELECT DISTINCT ProductId, WarehouseId, BatchId, location_code
        FROM lot_rows
        WHERE location_code IS NOT NULL
    ) d
    GROUP BY ProductId, WarehouseId, BatchId
)
SELECT
    lb.BatchId AS batch_id,
    p.Symbol AS item_code,
    p.Name AS item_name,
    pg.Name AS material_group,
    NULLIF(LTRIM(RTRIM(REPLACE(REPLACE(pt.Name, N'[[[', N''), N']]]', N''))), N'') AS item_type,
    u.MeasureUnit AS unit,
    w.Symbol AS warehouse_code,
    w.Name AS warehouse_name,
    CASE WHEN wb.IsMainWhenNoRecord = 1 THEN NULL ELSE NULLIF(LTRIM(RTRIM(wb.Number)), N'') END AS lot_number,
    CASE WHEN wb.IsMainWhenNoRecord = 1 THEN NULL ELSE CAST(wb.ExpirationDateUtc AS date) END AS expiry_date,
    CASE w.Symbol
        WHEN N'MKJ' THEN N'pending_qc'
        WHEN N'KWR' THEN N'quarantine'
        WHEN N'MGO' THEN N'rejected'
        WHEN N'MP' THEN N'receiving'
        WHEN N'MLB' THEN N'lab'
        WHEN N'MPRZ' THEN N'retention'
        ELSE N'released'
    END AS qc_status,
    lb.qty,
    lb.reserved_qty,
    CASE WHEN lb.qty - lb.reserved_qty > 0 THEN lb.qty - lb.reserved_qty ELSE CAST(0 AS decimal(19,6)) END AS available_qty,
    lb.location_count,
    ll.locations,
    CAST(lb.has_blocked_location AS bit) AS has_blocked_location
FROM lot_balances lb
JOIN products_products p ON p.Id = lb.ProductId
LEFT JOIN products_groups pg ON pg.Id = p.GroupId
LEFT JOIN products_products_types pt ON pt.Id = p.ProductTypeId
LEFT JOIN products_measure_units u ON u.ProductId = p.Id AND u.IsBase = 1
JOIN warehouse_warehouses w ON w.Id = lb.WarehouseId
JOIN warehouse_batches wb ON wb.Id = lb.BatchId
LEFT JOIN lot_locations ll
    ON ll.ProductId = lb.ProductId
   AND ll.WarehouseId = lb.WarehouseId
   AND ll.BatchId = lb.BatchId
ORDER BY
    p.Symbol,
    w.Symbol,
    CASE WHEN wb.IsMainWhenNoRecord = 1 OR wb.ExpirationDateUtc IS NULL THEN 1 ELSE 0 END,
    wb.ExpirationDateUtc,
    lb.BatchId;
