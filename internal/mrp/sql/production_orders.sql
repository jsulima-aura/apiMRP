WITH demand AS (
    SELECT
        [plan].Id AS plan_id,
        [plan].Number AS order_no,
        [plan].PublicId AS plan_public_id,
        material.Symbol AS item_code,
        material.Name AS item_name,
        unit.MeasureUnit AS unit,
        bom.Type AS bom_type,
        bom.Quantity * position.Quantity
            / CASE WHEN recipe.Quantity > 0 THEN recipe.Quantity ELSE 1 END AS qty
    FROM production_plans AS [plan]
    JOIN production_plan_positions AS position ON position.PlanId = [plan].Id
    JOIN production_plan_position_statuses AS position_status ON position_status.Id = position.StatusId
    JOIN production_recipes AS recipe ON recipe.Id = position.RecipeId
    JOIN production_recipe_boms AS bom
        ON bom.RecipeId = recipe.Id AND bom.Type NOT IN ('OutputProduct', 'SemiFinishedProduct')
    JOIN products_products AS material ON material.Id = bom.ProductId
    JOIN products_measure_units AS unit ON unit.Id = bom.UnitOfMeasureId
    WHERE [plan].DateDeletedUtc IS NULL
      AND position.DateDeletedUtc IS NULL
      AND position_status.Code <> N'cancelled'
)
SELECT order_no, plan_public_id, item_code, item_name, unit, bom_type, SUM(qty) AS qty
FROM demand
GROUP BY plan_id, order_no, plan_public_id, item_code, item_name, unit, bom_type
ORDER BY order_no, plan_public_id, bom_type, item_code;
