WITH tx_positions AS (
    SELECT
        tp.OperationTransactionId,
        tp.BatchId,
        SUM(tp.Quantity) AS pos_qty
    FROM production_order_operation_transaction_positions AS tp
    GROUP BY tp.OperationTransactionId, tp.BatchId
),
stage_output AS (
    SELECT
        output_bom_id,
        item_code,
        item_name,
        batch_id,
        lot_number,
        expiry_date
    FROM (
        SELECT
            t.BomId AS output_bom_id,
            p.Symbol AS item_code,
            p.Name AS item_name,
            tp.BatchId AS batch_id,
            NULLIF(LTRIM(RTRIM(wb.Number)), N'') AS lot_number,
            CAST(wb.ExpirationDateUtc AS date) AS expiry_date,
            ROW_NUMBER() OVER (PARTITION BY t.BomId ORDER BY t.Id DESC, tp.Id DESC) AS rn
        FROM production_order_operation_transactions AS t
        JOIN products_products AS p ON p.Id = t.ProductId
        LEFT JOIN production_order_operation_transaction_positions AS tp
            ON tp.OperationTransactionId = t.Id
        LEFT JOIN warehouse_batches AS wb ON wb.Id = tp.BatchId
        WHERE t.Type = N'Products'
          AND t.BomId IS NOT NULL
    ) AS ranked
    WHERE rn = 1
),
realizing_docs AS (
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
            END AS doc_kind,
            NULLIF(LTRIM(RTRIM(rd.RealizingDocumentExternalNumber)), N'') AS doc_no
        FROM documents_realizing_documents AS rd
        WHERE rd.RealizingDocumentExternalNumber LIKE N'RW %'
           OR rd.RealizingDocumentExternalNumber LIKE N'PW %'
    ) AS d
    WHERE doc_no IS NOT NULL
    GROUP BY DocumentId, doc_kind
)
SELECT
    ord.Id AS order_id,
    ord.PublicId AS order_public_id,
    ord.Number AS order_no,
    pl.Number AS plan_no,
    ot.Name AS order_type,
    os.Code AS order_status,
    ord.StartDate AS order_start_date,
    ord.EndDate AS order_end_date,
    fg.Symbol AS final_product_code,
    fg.Name AS final_product_name,
    op.Quantity AS final_product_qty,
    fg_unit.MeasureUnit AS final_product_unit,
    COALESCE(op.FinalProductBatchId, final_out.batch_id) AS final_batch_id,
    COALESCE(NULLIF(LTRIM(RTRIM(fg_wb.Number)), N''), final_out.lot_number) AS final_batch_no,
    oo.Id AS order_operation_id,
    oo.Sequence AS operation_sequence,
    po.Code AS operation_code,
    po.Name AS operation_name,
    oos.Code AS operation_status,
    oo.StartDate AS operation_start_date,
    oo.EndDate AS operation_end_date,
    t.Id AS transaction_id,
    t.DateCreatedUtc AS transaction_date_utc,
    CASE WHEN t.Type = N'Products' THEN N'output' ELSE N'input' END AS direction,
    CASE t.Type
        WHEN N'Materials' THEN N'material'
        WHEN N'SemiFinishedProducts' THEN N'semi_finished'
        ELSE N'product'
    END AS movement_type,
    CAST(CASE WHEN t.Type = N'Products' AND op.ProductId = t.ProductId THEN 1 ELSE 0 END AS bit) AS is_final_product,
    t.BomId AS bom_id,
    b.OutputProductBomId AS output_bom_id,
    b.Quantity AS planned_qty,
    p.Symbol AS item_code,
    p.Name AS item_name,
    pg.Name AS material_group,
    NULLIF(LTRIM(RTRIM(REPLACE(REPLACE(pt.Name, N'[[[', N''), N']]]', N''))), N'') AS item_type,
    t.MeasureUnit AS unit,
    tp.BatchId AS batch_id,
    NULLIF(LTRIM(RTRIM(wb.Number)), N'') AS lot_number,
    CAST(wb.ExpirationDateUtc AS date) AS expiry_date,
    COALESCE(tp.pos_qty, t.Quantity) AS qty,
    w.Symbol AS warehouse_code,
    w.Name AS warehouse_name,
    s.Sequence AS settlement_sequence,
    CAST(CASE WHEN d.Id IS NOT NULL AND ds.Code = N'end' THEN 1 ELSE 0 END AS bit) AS is_settled,
    CAST(ISNULL(sd.WithoutDocument, 0) AS bit) AS without_document,
    d.Number AS wms_doc_no,
    rd.erp_doc_no,
    CASE WHEN t.Type <> N'Products' THEN COALESCE(so.item_code, out_p.Symbol) END AS output_item_code,
    CASE WHEN t.Type <> N'Products' THEN COALESCE(so.item_name, out_p.Name) END AS output_item_name,
    CASE WHEN t.Type <> N'Products' THEN so.batch_id END AS output_batch_id,
    CASE WHEN t.Type <> N'Products' THEN so.lot_number END AS output_lot_number,
    CASE WHEN t.Type <> N'Products' THEN so.expiry_date END AS output_expiry_date
FROM production_order_operation_transactions AS t
JOIN production_order_operations AS oo ON oo.Id = t.OrderOperationId
JOIN production_operations AS po ON po.Id = oo.OperationId
JOIN production_order_operation_statuses AS oos ON oos.Id = oo.StatusId
JOIN production_orders AS ord ON ord.Id = oo.OrderId
JOIN production_order_statuses AS os ON os.Id = ord.StatusId
LEFT JOIN production_order_types AS ot ON ot.Id = ord.OrderTypeId
LEFT JOIN production_plans AS pl ON pl.Id = ord.PlanId
OUTER APPLY (
    SELECT TOP 1 ProductId, RecipeId, Quantity, FinalProductBatchId
    FROM production_order_products
    WHERE OrderId = ord.Id AND DateDeletedUtc IS NULL
    ORDER BY Id
) AS op
LEFT JOIN products_products AS fg ON fg.Id = op.ProductId
LEFT JOIN production_recipes AS r ON r.Id = op.RecipeId
LEFT JOIN products_measure_units AS fg_unit ON fg_unit.Id = r.UnitOfMeasureId
LEFT JOIN warehouse_batches AS fg_wb ON fg_wb.Id = op.FinalProductBatchId
OUTER APPLY (
    SELECT TOP 1
        ftp.BatchId AS batch_id,
        NULLIF(LTRIM(RTRIM(fwb.Number)), N'') AS lot_number
    FROM production_order_operations AS foo
    JOIN production_order_operation_transactions AS ft
        ON ft.OrderOperationId = foo.Id
       AND ft.Type = N'Products'
       AND ft.ProductId = op.ProductId
    JOIN production_order_operation_transaction_positions AS ftp
        ON ftp.OperationTransactionId = ft.Id
    JOIN warehouse_batches AS fwb ON fwb.Id = ftp.BatchId
    WHERE foo.OrderId = ord.Id
      AND op.FinalProductBatchId IS NULL
    ORDER BY ft.Id DESC, ftp.Id DESC
) AS final_out
LEFT JOIN production_order_boms AS b ON b.Id = t.BomId
LEFT JOIN production_order_boms AS out_b ON out_b.Id = b.OutputProductBomId
LEFT JOIN products_products AS out_p ON out_p.Id = out_b.ProductId
LEFT JOIN stage_output AS so ON so.output_bom_id = b.OutputProductBomId
JOIN products_products AS p ON p.Id = t.ProductId
LEFT JOIN products_groups AS pg ON pg.Id = p.GroupId
LEFT JOIN products_products_types AS pt ON pt.Id = p.ProductTypeId
LEFT JOIN tx_positions AS tp ON tp.OperationTransactionId = t.Id
LEFT JOIN warehouse_batches AS wb ON wb.Id = tp.BatchId
LEFT JOIN production_settlement_documents AS sd ON sd.Id = t.SettlementDocumentId
LEFT JOIN production_settlements AS s ON s.Id = sd.SettlementId
LEFT JOIN warehouse_warehouses AS w ON w.Id = sd.WarehouseId
LEFT JOIN documents_documents AS d ON d.Id = sd.DocumentId
LEFT JOIN documents_statuses AS ds ON ds.Id = d.StatusId
LEFT JOIN realizing_docs AS rd
    ON rd.DocumentId = d.Id
   AND rd.doc_kind = CASE WHEN t.Type = N'Products' THEN N'PW' ELSE N'RW' END
WHERE ord.DateDeletedUtc IS NULL
  AND t.Type IN (N'Materials', N'SemiFinishedProducts', N'Products')
  AND (os.Code <> N'cancelled' OR (d.Id IS NOT NULL AND ds.Code = N'end'))
ORDER BY
    ord.Id DESC,
    oo.Sequence,
    oo.Id,
    CASE WHEN t.Type = N'Products' THEN 1 ELSE 0 END,
    t.Id,
    tp.BatchId;
