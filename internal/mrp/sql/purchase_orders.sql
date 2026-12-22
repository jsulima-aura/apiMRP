WITH pz_links AS (
    SELECT
        rp.PozycjaRealizowanaId AS zd_line_id,
        rp.Ilosc AS realized_qty,
        p_pz.Id AS pz_line_id,
        p_pz.Ilosc AS pz_qty,
        d_pz.Id AS pz_id,
        d_pz.NumerWewnetrzny_PelnaSygnatura AS pz_no,
        d_pz.DataWydaniaWystawienia AS pz_date
    FROM ModelDanychContainer.RealizacjePozycji rp
    JOIN ModelDanychContainer.PozycjeDokumentu p_pz ON p_pz.Id = rp.PozycjaRealizujacaId
    JOIN ModelDanychContainer.Dokumenty d_pz ON d_pz.Id = p_pz.Dokument_Id AND d_pz.__MdmDiscriminator__ = N'DokumentPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_pz ON n_pz.Id = d_pz.Dokument_Naglowek_Id
    WHERE rp.Istnieje = 1
      AND n_pz.Usunieto IS NULL
),
pz_summary AS (
    SELECT
        zd_line_id,
        SUM(realized_qty) AS realized_qty,
        SUM(pz_qty) AS pz_qty,
        COUNT(DISTINCT pz_id) AS pz_count,
        MAX(pz_date) AS last_receipt_date
    FROM pz_links
    GROUP BY zd_line_id
),
pz_docs AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(pz_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY pz_date, pz_no) AS pz_numbers
    FROM (
        SELECT DISTINCT zd_line_id, pz_no, pz_date
        FROM pz_links
    ) d
    GROUP BY zd_line_id
),
fz_lines AS (
    SELECT DISTINCT
        pl.zd_line_id,
        p_fz.Id AS fz_line_id,
        p_fz.Ilosc AS fz_qty,
        p_fz.Wartosc_NettoPoRabacie AS fz_net_amount,
        p_fz.Wartosc_BruttoPoRabacie AS fz_gross_amount,
        CASE
            WHEN w_fz.Symbol = N'PLN' THEN p_fz.Wartosc_NettoPoRabacie
            WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
                 THEN CAST(p_fz.Wartosc_NettoPoRabacie * kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,2))
        END AS fz_net_amount_pln,
        CASE
            WHEN w_fz.Symbol = N'PLN' THEN p_fz.Wartosc_BruttoPoRabacie
            WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
                 THEN CAST(p_fz.Wartosc_BruttoPoRabacie * kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,2))
        END AS fz_gross_amount_pln,
        d_fz.Id AS fz_id,
        d_fz.NumerWewnetrzny_PelnaSygnatura AS fz_no,
        NULLIF(LTRIM(RTRIM(d_fz.NumerZewnetrzny)), N'') AS fz_external_no,
        d_fz.DataWydaniaWystawienia AS fz_date,
        w_fz.Symbol AS fz_currency
    FROM pz_links pl
    JOIN ModelDanychContainer.RealizacjePozycji rp_fz ON rp_fz.PozycjaRealizowanaId = pl.pz_line_id AND rp_fz.Istnieje = 1
    JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = rp_fz.PozycjaRealizujacaId
    JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id AND d_fz.__MdmDiscriminator__ = N'DokumentDZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_fz ON n_fz.Id = d_fz.Dokument_Naglowek_Id
    LEFT JOIN ModelDanychContainer.Waluty w_fz ON w_fz.Id = d_fz.Dokument_Waluta_Id
    LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw_fz ON kw_fz.Id = d_fz.Dokument_KursWalutyDokumentu_Id
    WHERE n_fz.Usunieto IS NULL
),
fz_summary AS (
    SELECT
        zd_line_id,
        SUM(fz_qty) AS invoiced_qty,
        SUM(fz_net_amount) AS invoiced_net_amount,
        SUM(fz_gross_amount) AS invoiced_gross_amount,
        SUM(fz_net_amount_pln) AS invoiced_net_amount_pln,
        SUM(fz_gross_amount_pln) AS invoiced_gross_amount_pln,
        COUNT(DISTINCT fz_id) AS fz_count
    FROM fz_lines
    GROUP BY zd_line_id
),
fz_docs AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(fz_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY fz_date, fz_no) AS fz_numbers
    FROM (
        SELECT DISTINCT zd_line_id, fz_no, fz_date
        FROM fz_lines
    ) d
    GROUP BY zd_line_id
),
fz_ext_docs AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(fz_external_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY fz_date, fz_external_no) AS fz_external_numbers
    FROM (
        SELECT DISTINCT zd_line_id, fz_external_no, fz_date
        FROM fz_lines
        WHERE fz_external_no IS NOT NULL
    ) d
    GROUP BY zd_line_id
),
fz_currencies AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(fz_currency AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY fz_currency) AS invoiced_currency
    FROM (
        SELECT DISTINCT zd_line_id, fz_currency
        FROM fz_lines
        WHERE fz_currency IS NOT NULL
    ) c
    GROUP BY zd_line_id
)
SELECT
    d.NumerWewnetrzny_PelnaSygnatura AS order_no,
    s.Nazwa AS status,
    fw.Nazwa AS flag,
    CASE
        WHEN s.Nazwa = N'Anulowane' THEN N'cancelled'
        WHEN ISNULL(ps.realized_qty, 0) >= p.Ilosc AND p.Ilosc > 0 THEN N'received'
        WHEN s.Nazwa = N'Zrealizowane' THEN N'closed'
        WHEN ISNULL(ps.realized_qty, 0) > 0 THEN N'partial'
        ELSE N'open'
    END AS delivery_status,
    ISNULL(f.Nazwa, pd.NazwaSkrocona) AS supplier,
    pd.NIP AS supplier_nip,
    CAST(d.DataWydaniaWystawienia AS date) AS order_date,
    CAST(d.TerminRealizacji AS date) AS order_due_date,
    CAST(ISNULL(p.Termin, d.TerminRealizacji) AS date) AS expected_delivery_date,
    mg.Symbol AS warehouse_code,
    p.LP AS line_no,
    a.Symbol AS item_code,
    a.Nazwa AS item_name,
    jm.Symbol AS unit,
    p.Ilosc AS qty,
    p.IloscWJednostceBazowej AS base_qty,
    ISNULL(ps.realized_qty, CAST(0 AS decimal(19,6))) AS received_qty,
    p.Ilosc - ISNULL(ps.realized_qty, CAST(0 AS decimal(19,6))) AS remaining_qty,
    p.Cena_NettoPoRabacie AS net_price,
    p.Wartosc_NettoPoRabacie AS net_amount,
    p.Wartosc_BruttoPoRabacie AS gross_amount,
    w.Symbol AS currency,
    d.Uwagi AS notes,
    ISNULL(ps.pz_qty, CAST(0 AS decimal(19,6))) AS pz_qty,
    ISNULL(ps.pz_count, 0) AS pz_count,
    pd_docs.pz_numbers,
    CAST(ps.last_receipt_date AS date) AS last_receipt_date,
    ISNULL(fs.invoiced_qty, CAST(0 AS decimal(19,6))) AS invoiced_qty,
    fs.invoiced_net_amount,
    fs.invoiced_gross_amount,
    fc.invoiced_currency,
    fs.invoiced_net_amount_pln,
    fs.invoiced_gross_amount_pln,
    ISNULL(fs.fz_count, 0) AS fz_count,
    fd.fz_numbers,
    fed.fz_external_numbers
FROM ModelDanychContainer.Dokumenty d
JOIN ModelDanychContainer.PozycjeDokumentu p ON p.Dokument_Id = d.Id
JOIN ModelDanychContainer.Asortymenty a ON a.Id = p.AsortymentAktualnyId
LEFT JOIN ModelDanychContainer.NaglowkiEncji n ON n.Id = d.Dokument_Naglowek_Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s ON s.Id = d.StatusDokumentuId
LEFT JOIN ModelDanychContainer.FlagiWlasne fw ON fw.Id = d.Dokument_FlagaWlasna_Id
LEFT JOIN ModelDanychContainer.Podmioty pd ON pd.Id = d.PodmiotId
LEFT JOIN ModelDanychContainer.Firmy f ON f.Firma_Podmiot_Id = d.PodmiotId
LEFT JOIN ModelDanychContainer.Magazyny mg ON mg.Id = ISNULL(p.MagazynId, d.MagazynId)
LEFT JOIN ModelDanychContainer.JednostkiMiarAsortymentow jma ON jma.Id = p.JednostkaMiaryAsId
LEFT JOIN ModelDanychContainer.JednostkiMiar jm ON jm.Id = jma.JednostkaMiary_Id
LEFT JOIN ModelDanychContainer.Waluty w ON w.Id = d.Dokument_Waluta_Id
LEFT JOIN pz_summary ps ON ps.zd_line_id = p.Id
LEFT JOIN pz_docs pd_docs ON pd_docs.zd_line_id = p.Id
LEFT JOIN fz_summary fs ON fs.zd_line_id = p.Id
LEFT JOIN fz_docs fd ON fd.zd_line_id = p.Id
LEFT JOIN fz_ext_docs fed ON fed.zd_line_id = p.Id
LEFT JOIN fz_currencies fc ON fc.zd_line_id = p.Id
WHERE d.__MdmDiscriminator__ = N'DokumentZD'
  AND n.Usunieto IS NULL
ORDER BY d.DataWydaniaWystawienia DESC, d.NumerWewnetrzny_PelnaSygnatura, p.LP;
