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
kpz_steps AS (
    SELECT
        pk.PozycjaOryginalnaId AS orig_line_id,
        p_kpz.Id AS kpz_line_id
    FROM ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk
    JOIN ModelDanychContainer.PozycjeDokumentu p_kpz ON p_kpz.Id = pk.Id
    JOIN ModelDanychContainer.Dokumenty d_kpz ON d_kpz.Id = p_kpz.Dokument_Id AND d_kpz.__MdmDiscriminator__ = N'DokumentKPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_kpz ON n_kpz.Id = d_kpz.Dokument_Naglowek_Id
    WHERE pk.PozycjaOryginalnaId IS NOT NULL
      AND n_kpz.Usunieto IS NULL
),
pz_chain AS (
    SELECT
        pl.zd_line_id,
        pl.pz_line_id,
        pl.pz_line_id AS line_id,
        0 AS is_kpz
    FROM pz_links pl
    UNION ALL
    SELECT
        pc.zd_line_id,
        pc.pz_line_id,
        ks.kpz_line_id AS line_id,
        1 AS is_kpz
    FROM pz_chain pc
    JOIN kpz_steps ks ON ks.orig_line_id = pc.line_id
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
        pc.zd_line_id,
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
        w_fz.Symbol AS fz_currency,
        kw_fz.Kurs AS fz_fx_kurs,
        kw_fz.LiczbaJednostek AS fz_fx_units
    FROM pz_chain pc
    JOIN ModelDanychContainer.RealizacjePozycji rp_fz ON rp_fz.PozycjaRealizowanaId = pc.line_id AND rp_fz.Istnieje = 1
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
),
kfz_steps AS (
    SELECT
        pk.PozycjaOryginalnaId AS orig_line_id,
        p_kfz.Id AS kfz_line_id
    FROM ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk
    JOIN ModelDanychContainer.PozycjeDokumentu p_kfz ON p_kfz.Id = pk.Id
    JOIN ModelDanychContainer.Dokumenty d_kfz ON d_kfz.Id = p_kfz.Dokument_Id AND d_kfz.__MdmDiscriminator__ = N'DokumentKDZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_kfz ON n_kfz.Id = d_kfz.Dokument_Naglowek_Id
    WHERE pk.PozycjaOryginalnaId IS NOT NULL
      AND n_kfz.Usunieto IS NULL
),
kfz_chain AS (
    SELECT
        fl.zd_line_id,
        fl.fz_line_id,
        fl.fz_fx_kurs,
        fl.fz_fx_units,
        ks.kfz_line_id
    FROM fz_lines fl
    JOIN kfz_steps ks ON ks.orig_line_id = fl.fz_line_id
    UNION ALL
    SELECT
        kc.zd_line_id,
        kc.fz_line_id,
        kc.fz_fx_kurs,
        kc.fz_fx_units,
        ks.kfz_line_id
    FROM kfz_chain kc
    JOIN kfz_steps ks ON ks.orig_line_id = kc.kfz_line_id
),
kfz_lines AS (
    SELECT DISTINCT
        kc.zd_line_id,
        p_kfz.Id AS kfz_line_id,
        d_kfz.Id AS kfz_id,
        d_kfz.NumerWewnetrzny_PelnaSygnatura AS kfz_no,
        NULLIF(LTRIM(RTRIM(d_kfz.NumerZewnetrzny)), N'') AS kfz_external_no,
        d_kfz.DataWydaniaWystawienia AS kfz_date,
        ISNULL(pk.IloscRoznica, CAST(0 AS decimal(19,6))) AS kfz_qty_diff,
        pk.WartoscRoznica_NettoPoRabacie AS kfz_net_amount_diff,
        pk.WartoscRoznica_BruttoPoRabacie AS kfz_gross_amount_diff,
        CASE
            WHEN w_kfz.Symbol = N'PLN' THEN pk.WartoscRoznica_NettoPoRabacie
            WHEN COALESCE(kw_kfz.Kurs, kc.fz_fx_kurs) IS NOT NULL AND ISNULL(COALESCE(kw_kfz.LiczbaJednostek, kc.fz_fx_units), 0) > 0
                 THEN CAST(pk.WartoscRoznica_NettoPoRabacie * COALESCE(kw_kfz.Kurs, kc.fz_fx_kurs) / COALESCE(kw_kfz.LiczbaJednostek, kc.fz_fx_units) AS decimal(19,2))
        END AS kfz_net_amount_pln_diff,
        CASE
            WHEN w_kfz.Symbol = N'PLN' THEN pk.WartoscRoznica_BruttoPoRabacie
            WHEN COALESCE(kw_kfz.Kurs, kc.fz_fx_kurs) IS NOT NULL AND ISNULL(COALESCE(kw_kfz.LiczbaJednostek, kc.fz_fx_units), 0) > 0
                 THEN CAST(pk.WartoscRoznica_BruttoPoRabacie * COALESCE(kw_kfz.Kurs, kc.fz_fx_kurs) / COALESCE(kw_kfz.LiczbaJednostek, kc.fz_fx_units) AS decimal(19,2))
        END AS kfz_gross_amount_pln_diff
    FROM kfz_chain kc
    JOIN ModelDanychContainer.PozycjeDokumentu p_kfz ON p_kfz.Id = kc.kfz_line_id
    JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk ON pk.Id = p_kfz.Id
    JOIN ModelDanychContainer.Dokumenty d_kfz ON d_kfz.Id = p_kfz.Dokument_Id
    LEFT JOIN ModelDanychContainer.Waluty w_kfz ON w_kfz.Id = d_kfz.Dokument_Waluta_Id
    LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw_kfz ON kw_kfz.Id = d_kfz.Dokument_KursWalutyDokumentu_Id
),
kfz_summary AS (
    SELECT
        zd_line_id,
        COUNT(DISTINCT kfz_id) AS kfz_count,
        MAX(kfz_date) AS last_kfz_date,
        SUM(kfz_qty_diff) AS kfz_qty_diff,
        SUM(kfz_net_amount_diff) AS kfz_net_amount_diff,
        SUM(kfz_gross_amount_diff) AS kfz_gross_amount_diff,
        SUM(kfz_net_amount_pln_diff) AS kfz_net_amount_pln_diff,
        SUM(kfz_gross_amount_pln_diff) AS kfz_gross_amount_pln_diff
    FROM kfz_lines
    GROUP BY zd_line_id
),
kfz_docs AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(kfz_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY kfz_date, kfz_no) AS kfz_numbers
    FROM (
        SELECT DISTINCT zd_line_id, kfz_no, kfz_date
        FROM kfz_lines
    ) d
    GROUP BY zd_line_id
),
kfz_ext_docs AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(kfz_external_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY kfz_date, kfz_external_no) AS kfz_external_numbers
    FROM (
        SELECT DISTINCT zd_line_id, kfz_external_no, kfz_date
        FROM kfz_lines
        WHERE kfz_external_no IS NOT NULL
    ) d
    GROUP BY zd_line_id
),
kpz_line_ids AS (
    SELECT zd_line_id, line_id AS kpz_line_id
    FROM pz_chain
    WHERE is_kpz = 1
    UNION
    SELECT fl.zd_line_id, p_kpz.Id AS kpz_line_id
    FROM fz_lines fl
    JOIN ModelDanychContainer.PozycjeDokumentu p_kpz ON p_kpz.PozycjaZrodlowa_Id = fl.fz_line_id
    JOIN ModelDanychContainer.Dokumenty d_kpz ON d_kpz.Id = p_kpz.Dokument_Id AND d_kpz.__MdmDiscriminator__ = N'DokumentKPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_kpz ON n_kpz.Id = d_kpz.Dokument_Naglowek_Id
    WHERE n_kpz.Usunieto IS NULL
    UNION
    SELECT kc.zd_line_id, p_kpz.Id AS kpz_line_id
    FROM kfz_chain kc
    JOIN ModelDanychContainer.PozycjeDokumentu p_kpz ON p_kpz.PozycjaZrodlowa_Id = kc.kfz_line_id
    JOIN ModelDanychContainer.Dokumenty d_kpz ON d_kpz.Id = p_kpz.Dokument_Id AND d_kpz.__MdmDiscriminator__ = N'DokumentKPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_kpz ON n_kpz.Id = d_kpz.Dokument_Naglowek_Id
    WHERE n_kpz.Usunieto IS NULL
),
kpz_lines AS (
    SELECT
        kli.zd_line_id,
        p_kpz.Id AS kpz_line_id,
        d_kpz.Id AS kpz_id,
        d_kpz.NumerWewnetrzny_PelnaSygnatura AS kpz_no,
        d_kpz.DataWydaniaWystawienia AS kpz_date,
        ISNULL(pk.IloscRoznica, CAST(0 AS decimal(19,6))) AS kpz_qty_diff
    FROM kpz_line_ids kli
    JOIN ModelDanychContainer.PozycjeDokumentu p_kpz ON p_kpz.Id = kli.kpz_line_id
    JOIN ModelDanychContainer.Dokumenty d_kpz ON d_kpz.Id = p_kpz.Dokument_Id
    LEFT JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk ON pk.Id = p_kpz.Id
),
kpz_summary AS (
    SELECT
        zd_line_id,
        COUNT(DISTINCT kpz_id) AS kpz_count,
        MAX(kpz_date) AS last_kpz_date,
        SUM(kpz_qty_diff) AS kpz_qty_diff
    FROM kpz_lines
    GROUP BY zd_line_id
),
kpz_docs AS (
    SELECT
        zd_line_id,
        STRING_AGG(CAST(kpz_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY kpz_date, kpz_no) AS kpz_numbers
    FROM (
        SELECT DISTINCT zd_line_id, kpz_no, kpz_date
        FROM kpz_lines
    ) d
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
    fed.fz_external_numbers,
    ISNULL(kpzs.kpz_count, 0) AS kpz_count,
    kpzd.kpz_numbers,
    ISNULL(kpzs.kpz_qty_diff, CAST(0 AS decimal(19,6))) AS kpz_qty_diff,
    CAST(kpzs.last_kpz_date AS date) AS last_kpz_date,
    ISNULL(kfzs.kfz_count, 0) AS kfz_count,
    kfzd.kfz_numbers,
    kfzed.kfz_external_numbers,
    CAST(kfzs.last_kfz_date AS date) AS last_kfz_date,
    ISNULL(kfzs.kfz_qty_diff, CAST(0 AS decimal(19,6))) AS kfz_qty_diff,
    kfzs.kfz_net_amount_diff,
    kfzs.kfz_gross_amount_diff,
    kfzs.kfz_net_amount_pln_diff,
    kfzs.kfz_gross_amount_pln_diff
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
LEFT JOIN kpz_summary kpzs ON kpzs.zd_line_id = p.Id
LEFT JOIN kpz_docs kpzd ON kpzd.zd_line_id = p.Id
LEFT JOIN kfz_summary kfzs ON kfzs.zd_line_id = p.Id
LEFT JOIN kfz_docs kfzd ON kfzd.zd_line_id = p.Id
LEFT JOIN kfz_ext_docs kfzed ON kfzed.zd_line_id = p.Id
WHERE d.__MdmDiscriminator__ = N'DokumentZD'
  AND n.Usunieto IS NULL
ORDER BY d.DataWydaniaWystawienia DESC, d.NumerWewnetrzny_PelnaSygnatura, p.LP;
