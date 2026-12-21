SELECT
    ord.Id AS order_id,
    ord.PublicId AS order_public_id,
    ord.Number AS order_no,
    pl.Number AS plan_no,
    pl.PublicId AS plan_public_id,
    ot.Name AS order_type,
    os.Code AS status,
    CAST(ord.PlannedStartDateUtc AS date) AS planned_start_date,
    CAST(ord.PlannedEndDateUtc AS date) AS planned_end_date,
    CAST(COALESCE(ord.DeadlineDateUtc, ord.PlannedEndDateUtc) AS date) AS deadline_date,
    ord.StartDate AS actual_start_date,
    ord.EndDate AS actual_end_date,
    fg.Symbol AS product_code,
    fg.Name AS product_name,
    op.Quantity AS product_qty,
    fg_unit.MeasureUnit AS product_unit,
    wb.Number AS batch_no,
    COALESCE(ord.DateModifiedUtc, ord.DateCreatedUtc) AS updated_at_utc
FROM production_orders AS ord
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
LEFT JOIN warehouse_batches AS wb ON wb.Id = op.FinalProductBatchId
WHERE ord.DateDeletedUtc IS NULL
ORDER BY ord.Id DESC;
