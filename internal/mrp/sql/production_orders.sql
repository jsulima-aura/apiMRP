WITH plan_demand AS (
    SELECT
        N'plan' AS source_type,
        [plan].Number AS order_no,
        CAST(NULL AS char(36)) AS order_public_id,
        [plan].Number AS plan_no,
        order_type.Name AS order_type,
        [plan].PublicId AS plan_public_id,
        position.Id AS position_id,
        position_status.Code AS status,
        CAST([plan].PlannedStart AS date) AS planned_start_date,
        CAST([plan].PlannedEnd AS date) AS planned_end_date,
        CAST(COALESCE(position.DeadlineDateUtc, [plan].PlannedEnd) AS date) AS deadline_date,
        fg.Symbol AS product_code,
        fg.Name AS product_name,
        position.Quantity AS product_qty,
        fg_unit.MeasureUnit AS product_unit,
        CAST(NULL AS nvarchar(255)) AS batch_no,
        material.Symbol AS item_code,
        material.Name AS item_name,
        unit.MeasureUnit AS unit,
        bom.Type AS bom_type,
        SUM(
            bom.Quantity * position.Quantity
            / CASE WHEN recipe.Quantity > 0 THEN recipe.Quantity ELSE 1 END
        ) AS qty,
        CAST(0 AS decimal(19,6)) AS issued_qty
    FROM production_plans AS [plan]
    JOIN production_plans_statuses AS plan_status ON plan_status.Id = [plan].StatusId
    JOIN production_plan_positions AS position ON position.PlanId = [plan].Id
    LEFT JOIN production_order_types AS order_type ON order_type.Id = position.OrderTypeId
    JOIN production_plan_position_statuses AS position_status ON position_status.Id = position.StatusId
    JOIN production_recipes AS recipe ON recipe.Id = position.RecipeId
    LEFT JOIN products_products AS fg ON fg.Id = recipe.ProductId
    LEFT JOIN products_measure_units AS fg_unit ON fg_unit.Id = recipe.UnitOfMeasureId
    JOIN production_recipe_boms AS bom
        ON bom.RecipeId = recipe.Id AND bom.Type NOT IN (N'OutputProduct', N'SemiFinishedProduct')
    JOIN products_products AS material ON material.Id = bom.ProductId
    JOIN products_measure_units AS unit ON unit.Id = bom.UnitOfMeasureId
    WHERE [plan].DateDeletedUtc IS NULL
      AND plan_status.Code <> N'Completed'
      AND position.DateDeletedUtc IS NULL
      AND position_status.Code NOT IN (N'cancelled', N'completed')
      AND position.OrderId IS NULL
    GROUP BY
        [plan].Id, [plan].Number, [plan].PublicId, position.Id, position_status.Code, order_type.Name,
        [plan].PlannedStart, [plan].PlannedEnd, position.DeadlineDateUtc,
        fg.Symbol, fg.Name, position.Quantity, fg_unit.MeasureUnit,
        material.Symbol, material.Name, unit.MeasureUnit, bom.Type
),
order_demand AS (
    SELECT
        N'order' AS source_type,
        ord.Number AS order_no,
        ord.PublicId AS order_public_id,
        [plan].Number AS plan_no,
        order_type.Name AS order_type,
        ISNULL([plan].PublicId, ord.PublicId) AS plan_public_id,
        ord.Id AS position_id,
        order_status.Code AS status,
        CAST(ord.PlannedStartDateUtc AS date) AS planned_start_date,
        CAST(ord.PlannedEndDateUtc AS date) AS planned_end_date,
        CAST(COALESCE(ord.DeadlineDateUtc, ord.PlannedEndDateUtc) AS date) AS deadline_date,
        fg_info.product_code,
        fg_info.product_name,
        fg_info.product_qty,
        fg_info.product_unit,
        fg_info.batch_no,
        material.Symbol AS item_code,
        material.Name AS item_name,
        unit.MeasureUnit AS unit,
        bom.Type AS bom_type,
        SUM(bom.Quantity) AS qty,
        SUM(ISNULL(tx.issued_qty, 0)) AS issued_qty
    FROM production_orders AS ord
    LEFT JOIN production_order_types AS order_type ON order_type.Id = ord.OrderTypeId
    JOIN production_order_statuses AS order_status ON order_status.Id = ord.StatusId
    LEFT JOIN production_plans AS [plan] ON [plan].Id = ord.PlanId
    OUTER APPLY (
        SELECT TOP 1
            fg.Symbol AS product_code,
            fg.Name AS product_name,
            op.Quantity AS product_qty,
            fg_unit.MeasureUnit AS product_unit,
            wb.Number AS batch_no
        FROM production_order_products AS op
        LEFT JOIN products_products AS fg ON fg.Id = op.ProductId
        LEFT JOIN production_recipes AS r ON r.Id = op.RecipeId
        LEFT JOIN products_measure_units AS fg_unit ON fg_unit.Id = r.UnitOfMeasureId
        LEFT JOIN warehouse_batches AS wb ON wb.Id = op.FinalProductBatchId
        WHERE op.OrderId = ord.Id AND op.DateDeletedUtc IS NULL
        ORDER BY op.Id
    ) AS fg_info
    JOIN production_order_boms AS bom
        ON bom.OrderId = ord.Id AND bom.Type NOT IN (N'OutputProduct', N'SemiFinishedProduct')
    JOIN products_products AS material ON material.Id = bom.ProductId
    JOIN products_measure_units AS unit ON unit.Id = bom.UnitOfMeasureId
    OUTER APPLY (
        SELECT SUM(t.Quantity) AS issued_qty
        FROM production_order_operation_transactions AS t
        WHERE t.BomId = bom.Id AND t.Type = N'Materials'
    ) AS tx
    WHERE ord.DateDeletedUtc IS NULL
      AND order_status.Code NOT IN (N'finished', N'cancelled', N'finished_incompatible')
    GROUP BY
        ord.Id, ord.Number, ord.PublicId, [plan].Number, [plan].PublicId, order_status.Code, order_type.Name,
        ord.PlannedStartDateUtc, ord.PlannedEndDateUtc, ord.DeadlineDateUtc,
        fg_info.product_code, fg_info.product_name, fg_info.product_qty, fg_info.product_unit, fg_info.batch_no,
        material.Symbol, material.Name, unit.MeasureUnit, bom.Type
),
combined AS (
    SELECT * FROM plan_demand
    UNION ALL
    SELECT * FROM order_demand
)
SELECT
    source_type,
    order_no,
    order_public_id,
    plan_no,
    order_type,
    plan_public_id,
    position_id,
    status,
    planned_start_date,
    planned_end_date,
    deadline_date,
    product_code,
    product_name,
    product_qty,
    product_unit,
    batch_no,
    item_code,
    item_name,
    unit,
    bom_type,
    qty,
    issued_qty,
    CASE WHEN qty - issued_qty > 0 THEN qty - issued_qty ELSE CAST(0 AS decimal(19,6)) END AS remaining_qty
FROM combined
ORDER BY source_type, planned_start_date, order_no, position_id, bom_type, item_code;
