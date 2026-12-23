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
    CASE WHEN lb.qty - lb.reserved_qty > 0 THEN lb.qty - lb.reserved_qty ELSE CAST(0 AS decimal(19,6)) END AS available_qty,
    rec.receipt_doc_type,
    rec.receipt_doc_no,
    prz.Ilosc AS receipt_qty,
    w_cost.Symbol AS receipt_currency,
    CAST(kz.Kurs AS decimal(19,6)) AS receipt_fx_rate,
    CASE
        WHEN prz.Ilosc > 0 AND kz.Id IS NOT NULL
        THEN CAST(CAST(kz.Wartosc AS decimal(38,10)) / CAST(prz.Ilosc AS decimal(38,10)) AS decimal(19,6))
    END AS unit_cost,
    CASE
        WHEN prz.Ilosc > 0 AND kz.Id IS NOT NULL
        THEN CAST((CAST(kz.Wartosc AS decimal(38,10)) * CAST(kz.Kurs AS decimal(38,10)) + ISNULL(kd.additional_cost_pln, CAST(0 AS decimal(38,10)))) / CAST(prz.Ilosc AS decimal(38,10)) AS decimal(19,6))
    END AS unit_cost_pln,
    ISNULL(CAST(kd.additional_cost_pln AS decimal(19,2)), CAST(0 AS decimal(19,2))) AS additional_cost_pln,
    CASE
        WHEN prz.Ilosc > 0 AND kz.Id IS NOT NULL
        THEN CAST(CAST(lb.qty AS decimal(38,10)) * ((CAST(kz.Wartosc AS decimal(38,10)) * CAST(kz.Kurs AS decimal(38,10)) + ISNULL(kd.additional_cost_pln, CAST(0 AS decimal(38,10)))) / CAST(prz.Ilosc AS decimal(38,10))) AS decimal(19,2))
    END AS stock_value_pln,
    CAST(CASE WHEN kz.PrzyjecieDlaKtoregoKorekta_Id IS NOT NULL THEN 1 ELSE 0 END AS bit) AS cost_corrected,
    d_cost.NumerWewnetrzny_PelnaSygnatura AS cost_doc_no
FROM lot_balances lb
JOIN ModelDanychContainer.Partie pa ON pa.Id = lb.Partia_Id
LEFT JOIN ModelDanychContainer.Przyjecia prz ON prz.Id = pa.Przyjecie_Id
OUTER APPLY (
    SELECT TOP 1
        CASE d_rec.__MdmDiscriminator__
            WHEN N'DokumentPZ' THEN N'PZ'
            WHEN N'DokumentPW' THEN N'PW'
            WHEN N'DokumentKPZ' THEN N'KPZ'
            WHEN N'DokumentKWZ' THEN N'KWZ'
            ELSE d_rec.__MdmDiscriminator__
        END AS receipt_doc_type,
        d_rec.NumerWewnetrzny_PelnaSygnatura AS receipt_doc_no
    FROM ModelDanychContainer.PozycjeDokumentu pd_rec
    JOIN ModelDanychContainer.Dokumenty d_rec ON d_rec.Id = pd_rec.Dokument_Id
    WHERE pd_rec.Przyjecie_Id = prz.Id
    ORDER BY pd_rec.Id
) rec
OUTER APPLY (
    SELECT TOP 1 kz.*
    FROM ModelDanychContainer.KosztyZakupu kz
    WHERE kz.Id = prz.KosztPierwotny_Id OR kz.PrzyjecieDlaKtoregoKorekta_Id = prz.Id
    ORDER BY kz.Lp DESC, kz.Id DESC
) kz
LEFT JOIN ModelDanychContainer.Waluty w_cost ON w_cost.Id = kz.Waluta_Id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu pd_cost ON pd_cost.Id = kz.PozycjaDokumentuId
LEFT JOIN ModelDanychContainer.Dokumenty d_cost ON d_cost.Id = pd_cost.Dokument_Id
OUTER APPLY (
    SELECT SUM(CAST(kd.Wartosc AS decimal(38,10)) * CAST(kd.Kurs AS decimal(38,10))) AS additional_cost_pln
    FROM ModelDanychContainer.KosztyDodatkowe kd
    WHERE kd.Przyjecie_Id = prz.Id
) kd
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
