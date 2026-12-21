SELECT
    recipe.Id AS recipe_id,
    recipe.Name AS recipe_name,
    recipe.Revision AS revision,
    recipe.IsLastRevision AS is_last_revision,
    recipe.IsDefault AS is_default,
    status.Code AS status,
    CAST(CASE WHEN status.Code = N'Approved' THEN 1 ELSE 0 END AS bit) AS approved,
    CAST(CASE WHEN status.Code = N'Archived' THEN 1 ELSE 0 END AS bit) AS archived,
    recipe.DateDeletedUtc AS deleted_at_utc,
    product.Symbol AS item_code,
    product.Name AS item_name,
    recipe.Quantity AS base_qty,
    recipeUnit.MeasureUnit AS base_unit,
    bom.Id AS bom_line_id,
    bom.RecipeOperationId AS operation_id,
    bom.OutputProductBomId AS output_bom_line_id,
    bom.Type AS component_type,
    material.Symbol AS component_code,
    material.Name AS component_name,
    bom.Quantity AS qty,
    unit.MeasureUnit AS unit,
    bom.QuantityType AS qty_type
FROM production_recipes AS recipe
JOIN production_recipes_statuses AS status ON status.Id = recipe.StatusId
JOIN production_recipe_boms AS bom ON bom.RecipeId = recipe.Id
LEFT JOIN products_products AS product ON product.Id = recipe.ProductId
LEFT JOIN products_measure_units AS recipeUnit ON recipeUnit.Id = recipe.UnitOfMeasureId
LEFT JOIN products_products AS material ON material.Id = bom.ProductId
LEFT JOIN products_measure_units AS unit ON unit.Id = bom.UnitOfMeasureId
WHERE bom.Type IN (N'Material', N'SemiFinishedProduct')
  AND recipe.DateDeletedUtc IS NULL
ORDER BY recipe.Id, bom.Id;
