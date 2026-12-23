WITH global_units AS (
    SELECT
        jm.Id AS jm_id,
        COALESCE(p.JednostkaPodstawowaPrzelicznika_Id, jm.Id) AS root_jm_id,
        CAST(CASE WHEN p.Id IS NOT NULL THEN p.LiczbaJednostkiPodstawowej ELSE 1 END AS decimal(38,10)) AS to_root_num,
        CAST(CASE WHEN p.Id IS NOT NULL THEN p.LiczbaJednostkiWyliczanej ELSE 1 END AS decimal(38,10)) AS to_root_den
    FROM ModelDanychContainer.JednostkiMiar jm
    LEFT JOIN ModelDanychContainer.PrzelicznikiJednostekMiar p
        ON p.Id = jm.PrzelicznikWKtorymWyliczana_Id
       AND p.LiczbaJednostkiPodstawowej > 0
       AND p.LiczbaJednostkiWyliczanej > 0
),
item_jma AS (
    SELECT
        a.Id AS item_id,
        a.Symbol AS item_code,
        a.Nazwa AS item_name,
        jma.Id AS jma_id,
        jma.JednostkaMiary_Id AS jm_id,
        jm.Symbol AS unit,
        jm.Nazwa AS unit_name,
        COALESCE(jma.Precyzja, jm.Precyzja) AS precision,
        NULLIF(LTRIM(RTRIM(jma.KodKreskowyOpakowania)), N'') AS barcode,
        CAST(CASE WHEN jma.AsortymentPodstawowej_Id = a.Id THEN 1 ELSE 0 END AS bit) AS is_base,
        CAST(CASE WHEN jma.AsortymentZakupu_Id = a.Id THEN 1 ELSE 0 END AS bit) AS is_purchase_default,
        CAST(CASE WHEN jma.AsortymentSprzedazy_Id = a.Id THEN 1 ELSE 0 END AS bit) AS is_sales_default,
        CAST(CASE WHEN jma.AsortymentMagazynowy_Id = a.Id THEN 1 ELSE 0 END AS bit) AS is_warehouse_default
    FROM ModelDanychContainer.Asortymenty a
    JOIN ModelDanychContainer.RodzajeAsortymentu ra ON ra.Id = a.Rodzaj_Id
    JOIN ModelDanychContainer.JednostkiMiarAsortymentow jma ON jma.Asortyment_Id = a.Id
    JOIN ModelDanychContainer.JednostkiMiar jm ON jm.Id = jma.JednostkaMiary_Id
    WHERE a.IsInRecycleBin = 0
      AND ra.StanyMagazynowe = 1
),
unit_edges AS (
    SELECT
        u_from.item_id,
        p.JednostkaPodrzedna_Id AS from_jma_id,
        p.JednostkaNadrzedna_Id AS to_jma_id,
        CAST(p.LiczbaJednostkiPodrzednej AS decimal(38,10)) AS num,
        CAST(p.LiczbaJednostkiNadrzednej AS decimal(38,10)) AS den,
        1 AS priority,
        CAST(N'item' AS nvarchar(16)) AS edge_source
    FROM ModelDanychContainer.PrzelicznikiJednostekMiarAsortymentu p
    JOIN item_jma u_from ON u_from.jma_id = p.JednostkaPodrzedna_Id
    JOIN item_jma u_to ON u_to.jma_id = p.JednostkaNadrzedna_Id AND u_to.item_id = u_from.item_id
    WHERE p.LiczbaJednostkiNadrzednej > 0 AND p.LiczbaJednostkiPodrzednej > 0
    UNION ALL
    SELECT
        u_from.item_id,
        p.JednostkaNadrzedna_Id AS from_jma_id,
        p.JednostkaPodrzedna_Id AS to_jma_id,
        CAST(p.LiczbaJednostkiNadrzednej AS decimal(38,10)) AS num,
        CAST(p.LiczbaJednostkiPodrzednej AS decimal(38,10)) AS den,
        1 AS priority,
        CAST(N'item' AS nvarchar(16)) AS edge_source
    FROM ModelDanychContainer.PrzelicznikiJednostekMiarAsortymentu p
    JOIN item_jma u_from ON u_from.jma_id = p.JednostkaNadrzedna_Id
    JOIN item_jma u_to ON u_to.jma_id = p.JednostkaPodrzedna_Id AND u_to.item_id = u_from.item_id
    WHERE p.LiczbaJednostkiNadrzednej > 0 AND p.LiczbaJednostkiPodrzednej > 0
    UNION ALL
    SELECT
        u1.item_id,
        u1.jma_id AS from_jma_id,
        u2.jma_id AS to_jma_id,
        CAST(g2.to_root_num * g1.to_root_den AS decimal(38,10)) AS num,
        CAST(g2.to_root_den * g1.to_root_num AS decimal(38,10)) AS den,
        2 AS priority,
        CAST(N'global' AS nvarchar(16)) AS edge_source
    FROM item_jma u1
    JOIN item_jma u2 ON u2.item_id = u1.item_id AND u2.jma_id <> u1.jma_id
    JOIN global_units g1 ON g1.jm_id = u1.jm_id
    JOIN global_units g2 ON g2.jm_id = u2.jm_id AND g2.root_jm_id = g1.root_jm_id
),
conversion_walk AS (
    SELECT
        b.item_id,
        b.jma_id,
        CAST(1 AS decimal(38,10)) AS unit_qty,
        CAST(1 AS decimal(38,10)) AS base_qty,
        0 AS depth,
        0 AS max_priority,
        CAST(N'base' AS nvarchar(16)) AS conversion_source,
        CAST(CONCAT(N',', b.jma_id, N',') AS nvarchar(max)) AS visited
    FROM item_jma b
    WHERE b.is_base = 1
    UNION ALL
    SELECT
        w.item_id,
        e.to_jma_id AS jma_id,
        CAST(w.unit_qty * e.den AS decimal(38,10)) AS unit_qty,
        CAST(w.base_qty * e.num AS decimal(38,10)) AS base_qty,
        w.depth + 1 AS depth,
        CASE WHEN e.priority > w.max_priority THEN e.priority ELSE w.max_priority END AS max_priority,
        CAST(CASE WHEN e.edge_source = N'item' OR w.conversion_source = N'item' THEN N'item' ELSE N'global' END AS nvarchar(16)) AS conversion_source,
        CAST(CONCAT(w.visited, e.to_jma_id, N',') AS nvarchar(max)) AS visited
    FROM conversion_walk w
    JOIN unit_edges e
        ON e.item_id = w.item_id
       AND e.from_jma_id = w.jma_id
    WHERE w.depth < 6
      AND CHARINDEX(CONCAT(N',', e.to_jma_id, N','), w.visited) = 0
),
best_conversion AS (
    SELECT
        item_id,
        jma_id,
        unit_qty,
        base_qty,
        conversion_source,
        ROW_NUMBER() OVER (PARTITION BY item_id, jma_id ORDER BY max_priority ASC, depth ASC) AS rn
    FROM conversion_walk
)
SELECT
    u.item_code,
    u.item_name,
    u.unit,
    u.unit_name,
    b.unit AS base_unit,
    u.is_base,
    u.is_purchase_default,
    u.is_sales_default,
    u.is_warehouse_default,
    u.precision,
    u.barcode,
    CAST(bc.unit_qty AS decimal(28,10)) AS unit_qty,
    CAST(bc.base_qty AS decimal(28,10)) AS base_qty,
    CASE
        WHEN bc.unit_qty > 0 THEN CAST(bc.base_qty / bc.unit_qty AS decimal(28,10))
    END AS to_base_factor,
    ISNULL(bc.conversion_source, N'none') AS conversion_source
FROM item_jma u
LEFT JOIN item_jma b ON b.item_id = u.item_id AND b.is_base = 1
LEFT JOIN best_conversion bc ON bc.item_id = u.item_id AND bc.jma_id = u.jma_id AND bc.rn = 1
ORDER BY u.item_code, u.is_base DESC, u.unit;
