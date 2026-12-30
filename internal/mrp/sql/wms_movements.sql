WITH realizing_docs AS (
    SELECT
        DocumentId,
        doc_kind,
        STRING_AGG(CAST(doc_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY doc_no) AS erp_doc_no
    FROM (
        SELECT DISTINCT
            rd.DocumentId,
            CASE
                WHEN rd.RealizingDocumentExternalNumber LIKE N'RW %' THEN N'RW'
                WHEN rd.RealizingDocumentExternalNumber LIKE N'PW %' THEN N'PW'
                ELSE N'OTHER'
            END AS doc_kind,
            NULLIF(LTRIM(RTRIM(rd.RealizingDocumentExternalNumber)), N'') AS doc_no
        FROM documents_realizing_documents AS rd
    ) AS r
    WHERE doc_no IS NOT NULL
    GROUP BY DocumentId, doc_kind
),
realizing_docs_all AS (
    SELECT
        DocumentId,
        STRING_AGG(CAST(doc_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY doc_no) AS erp_doc_no
    FROM (
        SELECT DISTINCT
            rd.DocumentId,
            NULLIF(LTRIM(RTRIM(rd.RealizingDocumentExternalNumber)), N'') AS doc_no
        FROM documents_realizing_documents AS rd
    ) AS r
    WHERE doc_no IS NOT NULL
    GROUP BY DocumentId
),
picking_orders AS (
    SELECT
        sd.DocumentId,
        MAX(ord.Number) AS production_order_no
    FROM production_settlement_documents AS sd
    JOIN production_settlements AS s ON s.Id = sd.SettlementId
    JOIN production_order_operations AS oo ON oo.Id = s.OperationId
    JOIN production_orders AS ord ON ord.Id = oo.OrderId
    WHERE sd.DocumentId IS NOT NULL
    GROUP BY sd.DocumentId
)
SELECT
    dpp.Id AS movement_id,
    dpp.DateCreatedUtc AS movement_date_utc,
    CASE
        WHEN dpp.FromProductLocalizationId IS NOT NULL AND dpp.ToProductLocalizationId IS NOT NULL THEN N'transfer'
        WHEN dpp.ToProductLocalizationId IS NOT NULL THEN N'in'
        ELSE N'out'
    END AS direction,
    CASE d.Module
        WHEN N'receipt' THEN N'receipt'
        WHEN N'direct_receipt' THEN N'direct_receipt'
        WHEN N'internal_receipt' THEN N'internal_receipt'
        WHEN N'giveback' THEN N'return'
        WHEN N'packing' THEN N'issue'
        WHEN N'direct_issue' THEN N'direct_issue'
        WHEN N'internal_issue' THEN N'internal_issue'
        WHEN N'picking' THEN CASE WHEN dpp.ToProductLocalizationId IS NOT NULL THEN N'production_receipt' ELSE N'production_issue' END
        WHEN N'quick_transfers' THEN N'transfer'
        WHEN N'zzl' THEN N'transfer_order'
        WHEN N'collecting' THEN N'staging_collect'
        WHEN N'internal_transfer' THEN N'staging_putaway'
        ELSE d.Module
    END AS movement_type,
    d.Module AS wms_module,
    d.Id AS document_id,
    d.Number AS wms_doc_no,
    COALESCE(
        NULLIF(LTRIM(RTRIM(bd.Number)), N''),
        NULLIF(LTRIM(RTRIM(d.ExternalNumber)), N'')
    ) AS base_doc_no,
    COALESCE(
        NULLIF(LTRIM(RTRIM(d.OriginalNumber)), N''),
        NULLIF(LTRIM(RTRIM(bd.OriginalNumber)), N'')
    ) AS reference_no,
    CASE
        WHEN d.Module = N'picking' THEN rd_pick.erp_doc_no
        ELSE rd_all.erp_doc_no
    END AS erp_doc_no,
    po.production_order_no,
    p.Symbol AS item_code,
    p.Name AS item_name,
    pg.Name AS material_group,
    NULLIF(LTRIM(RTRIM(REPLACE(REPLACE(pt.Name, N'[[[', N''), N']]]', N''))), N'') AS item_type,
    dp.MeasureUnit AS unit,
    COALESCE(fpl.BatchId, tpl.BatchId) AS batch_id,
    NULLIF(LTRIM(RTRIM(wb.Number)), N'') AS lot_number,
    CAST(wb.ExpirationDateUtc AS date) AS expiry_date,
    dpp.Quantity AS qty,
    fw.Symbol AS from_warehouse_code,
    fw.Name AS from_warehouse_name,
    NULLIF(LTRIM(RTRIM(fl.Code)), N'') AS from_location,
    CASE fw.Symbol
        WHEN N'MKJ' THEN N'pending_qc'
        WHEN N'KWR' THEN N'quarantine'
        WHEN N'MGO' THEN N'rejected'
        WHEN N'MP' THEN N'receiving'
        WHEN N'MLB' THEN N'lab'
        WHEN N'MPRZ' THEN N'retention'
        ELSE CASE WHEN fw.Symbol IS NOT NULL THEN N'released' END
    END AS from_qc_status,
    tw.Symbol AS to_warehouse_code,
    tw.Name AS to_warehouse_name,
    NULLIF(LTRIM(RTRIM(tl.Code)), N'') AS to_location,
    CASE tw.Symbol
        WHEN N'MKJ' THEN N'pending_qc'
        WHEN N'KWR' THEN N'quarantine'
        WHEN N'MGO' THEN N'rejected'
        WHEN N'MP' THEN N'receiving'
        WHEN N'MLB' THEN N'lab'
        WHEN N'MPRZ' THEN N'retention'
        ELSE CASE WHEN tw.Symbol IS NOT NULL THEN N'released' END
    END AS to_qc_status,
    CAST(CASE WHEN fw.Id IS NOT NULL AND tw.Id IS NOT NULL AND fw.Id <> tw.Id THEN 1 ELSE 0 END AS bit) AS is_cross_warehouse,
    NULLIF(LTRIM(RTRIM(c.Symbol)), N'') AS contractor_code,
    NULLIF(LTRIM(RTRIM(c.Name)), N'') AS contractor_name,
    NULLIF(LTRIM(RTRIM(c.Nip)), N'') AS contractor_nip
FROM documents_packed_positions AS dpp
JOIN documents_positions AS dp ON dp.Id = dpp.DocumentPositionId
JOIN documents_documents AS d ON d.Id = dp.DocumentId
JOIN documents_statuses AS ds ON ds.Id = d.StatusId
LEFT JOIN documents_documents AS bd ON bd.Id = d.BaseDocumentId
JOIN products_products AS p ON p.Id = dpp.ProductId
LEFT JOIN products_groups AS pg ON pg.Id = p.GroupId
LEFT JOIN products_products_types AS pt ON pt.Id = p.ProductTypeId
LEFT JOIN products_localizations AS fpl ON fpl.Id = dpp.FromProductLocalizationId
LEFT JOIN warehouse_localizations AS fl ON fl.Id = fpl.LocalizationId
LEFT JOIN warehouse_localizations_rows AS fr ON fr.Id = fl.RowId
LEFT JOIN warehouse_zones AS fz ON fz.Id = fr.ZoneId
LEFT JOIN warehouse_warehouses AS fw ON fw.Id = fz.WarehouseId
LEFT JOIN products_localizations AS tpl ON tpl.Id = dpp.ToProductLocalizationId
LEFT JOIN warehouse_localizations AS tl ON tl.Id = tpl.LocalizationId
LEFT JOIN warehouse_localizations_rows AS tr ON tr.Id = tl.RowId
LEFT JOIN warehouse_zones AS tz ON tz.Id = tr.ZoneId
LEFT JOIN warehouse_warehouses AS tw ON tw.Id = tz.WarehouseId
JOIN warehouse_batches AS wb ON wb.Id = COALESCE(fpl.BatchId, tpl.BatchId)
LEFT JOIN contractors_contractors AS c ON c.Id = COALESCE(d.ContractorId, bd.ContractorId)
LEFT JOIN picking_orders AS po ON po.DocumentId = d.Id AND d.Module = N'picking'
LEFT JOIN realizing_docs AS rd_pick
    ON d.Module = N'picking'
   AND rd_pick.DocumentId = d.Id
   AND rd_pick.doc_kind = CASE WHEN dpp.ToProductLocalizationId IS NOT NULL THEN N'PW' ELSE N'RW' END
LEFT JOIN realizing_docs_all AS rd_all
    ON d.Module <> N'picking'
   AND rd_all.DocumentId = COALESCE(d.BaseDocumentId, d.Id)
WHERE ds.Code = N'end'
  AND (@include_staging = 1 OR d.Module NOT IN (N'collecting', N'internal_transfer'))
  AND (@from IS NULL OR dpp.DateCreatedUtc >= @from)
  AND (@to IS NULL OR dpp.DateCreatedUtc < @to)
ORDER BY dpp.DateCreatedUtc DESC, dpp.Id DESC;
