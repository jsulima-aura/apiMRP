WITH lot_balances AS (
    SELECT
        pr.Asortyment_Id,
        pr.Magazyn_Id,
        pr.Partia_Id,
        MIN(CAST(pr.Data AS date)) AS receipt_date,
        SUM(pr.Ilosc) - ISNULL(SUM(r.issued_qty), 0) AS qty,
        ISNULL(SUM(r.reserved_qty), 0) AS reserved_qty
    FROM ModelDanychContainer.Przychody pr
    OUTER APPLY (
        SELECT
            SUM(CASE WHEN rz.Wydanie_Id IS NOT NULL THEN rz.Ilosc ELSE 0 END) AS issued_qty,
            SUM(CASE WHEN rz.Wydanie_Id IS NULL AND rz.Rezerwacja_Id IS NOT NULL THEN rz.Ilosc ELSE 0 END) AS reserved_qty
        FROM ModelDanychContainer.Rozchody rz
        WHERE rz.PrzychodZrodlowy_Id = pr.Id
    ) r
    GROUP BY pr.Asortyment_Id, pr.Magazyn_Id, pr.Partia_Id
)
SELECT
    lb.Partia_Id AS lot_id,
    a.Symbol AS item_code,
    a.Nazwa AS item_name,
    g.Nazwa AS material_group,
    ra.Nazwa AS item_type,
    jm.Symbol AS unit,
    m.Symbol AS warehouse_code,
    m.Nazwa AS warehouse_name,
    NULLIF(LTRIM(RTRIM(pa.Numer)), N'') AS lot_number,
    CAST(pa.Termin AS date) AS expiry_date,
    lb.receipt_date,
    CASE m.Symbol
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
    CASE WHEN lb.qty - lb.reserved_qty > 0 THEN lb.qty - lb.reserved_qty ELSE CAST(0 AS decimal(19,6)) END AS available_qty
FROM lot_balances lb
JOIN ModelDanychContainer.Partie pa ON pa.Id = lb.Partia_Id
JOIN ModelDanychContainer.Asortymenty a ON a.Id = lb.Asortyment_Id
JOIN ModelDanychContainer.RodzajeAsortymentu ra ON ra.Id = a.Rodzaj_Id
LEFT JOIN ModelDanychContainer.GrupyAsortymentu g ON g.Id = a.Grupa_Id
JOIN ModelDanychContainer.Magazyny m ON m.Id = lb.Magazyn_Id
LEFT JOIN ModelDanychContainer.JednostkiMiarAsortymentow jma ON jma.AsortymentPodstawowej_Id = a.Id
LEFT JOIN ModelDanychContainer.JednostkiMiar jm ON jm.Id = jma.JednostkaMiary_Id
WHERE lb.qty > 0
  AND a.IsInRecycleBin = 0
  AND ra.StanyMagazynowe = 1
ORDER BY a.Symbol, m.Symbol, CASE WHEN pa.Termin IS NULL THEN 1 ELSE 0 END, pa.Termin, lb.Partia_Id;
