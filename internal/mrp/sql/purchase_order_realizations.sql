WITH pz_base AS (
    SELECT DISTINCT
        p_pz.Id AS pz_line_id
    FROM ModelDanychContainer.Dokumenty d_zd
    JOIN ModelDanychContainer.PozycjeDokumentu p_zd ON p_zd.Dokument_Id = d_zd.Id
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_zd ON n_zd.Id = d_zd.Dokument_Naglowek_Id
    JOIN ModelDanychContainer.RealizacjePozycji rp_pz ON rp_pz.PozycjaRealizowanaId = p_zd.Id AND rp_pz.Istnieje = 1
    JOIN ModelDanychContainer.PozycjeDokumentu p_pz ON p_pz.Id = rp_pz.PozycjaRealizujacaId
    JOIN ModelDanychContainer.Dokumenty d_pz ON d_pz.Id = p_pz.Dokument_Id AND d_pz.__MdmDiscriminator__ = N'DokumentPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_pz ON n_pz.Id = d_pz.Dokument_Naglowek_Id
    WHERE d_zd.__MdmDiscriminator__ = N'DokumentZD'
      AND n_zd.Usunieto IS NULL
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
        pb.pz_line_id,
        pb.pz_line_id AS line_id,
        0 AS is_kpz
    FROM pz_base pb
    UNION ALL
    SELECT
        pc.pz_line_id,
        ks.kpz_line_id AS line_id,
        1 AS is_kpz
    FROM pz_chain pc
    JOIN kpz_steps ks ON ks.orig_line_id = pc.line_id
),
fz_link AS (
    SELECT DISTINCT
        pc.pz_line_id,
        p_fz.Id AS fz_line_id
    FROM pz_chain pc
    JOIN ModelDanychContainer.RealizacjePozycji rp_fz ON rp_fz.PozycjaRealizowanaId = pc.line_id AND rp_fz.Istnieje = 1
    JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = rp_fz.PozycjaRealizujacaId
    JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id AND d_fz.__MdmDiscriminator__ = N'DokumentDZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_fz ON n_fz.Id = d_fz.Dokument_Naglowek_Id
    WHERE n_fz.Usunieto IS NULL
),
fz_fx AS (
    SELECT
        fl.fz_line_id,
        kw_fz.Kurs AS fz_fx_kurs,
        kw_fz.LiczbaJednostek AS fz_fx_units
    FROM (SELECT DISTINCT fz_line_id FROM fz_link) fl
    JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = fl.fz_line_id
    JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id
    LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw_fz ON kw_fz.Id = d_fz.Dokument_KursWalutyDokumentu_Id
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
        fx.fz_line_id,
        fx.fz_fx_kurs,
        fx.fz_fx_units,
        ks.kfz_line_id
    FROM fz_fx fx
    JOIN kfz_steps ks ON ks.orig_line_id = fx.fz_line_id
    UNION ALL
    SELECT
        kc.fz_line_id,
        kc.fz_fx_kurs,
        kc.fz_fx_units,
        ks.kfz_line_id
    FROM kfz_chain kc
    JOIN kfz_steps ks ON ks.orig_line_id = kc.kfz_line_id
),
kfz_lines AS (
    SELECT DISTINCT
        kc.fz_line_id,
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
        fz_line_id,
        COUNT(DISTINCT kfz_id) AS kfz_count,
        MAX(kfz_date) AS last_kfz_date,
        SUM(kfz_qty_diff) AS kfz_qty_diff,
        SUM(kfz_net_amount_diff) AS kfz_net_amount_diff,
        SUM(kfz_gross_amount_diff) AS kfz_gross_amount_diff,
        SUM(kfz_net_amount_pln_diff) AS kfz_net_amount_pln_diff,
        SUM(kfz_gross_amount_pln_diff) AS kfz_gross_amount_pln_diff
    FROM kfz_lines
    GROUP BY fz_line_id
),
kfz_docs AS (
    SELECT
        fz_line_id,
        STRING_AGG(CAST(kfz_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY kfz_date, kfz_no) AS kfz_numbers
    FROM (
        SELECT DISTINCT fz_line_id, kfz_no, kfz_date
        FROM kfz_lines
    ) d
    GROUP BY fz_line_id
),
kfz_ext_docs AS (
    SELECT
        fz_line_id,
        STRING_AGG(CAST(kfz_external_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY kfz_date, kfz_external_no) AS kfz_external_numbers
    FROM (
        SELECT DISTINCT fz_line_id, kfz_external_no, kfz_date
        FROM kfz_lines
        WHERE kfz_external_no IS NOT NULL
    ) d
    GROUP BY fz_line_id
),
pz_fz_pairs AS (
    SELECT
        pb.pz_line_id,
        fl.fz_line_id
    FROM pz_base pb
    LEFT JOIN fz_link fl ON fl.pz_line_id = pb.pz_line_id
),
kpz_line_ids AS (
    SELECT
        pfp.pz_line_id,
        ISNULL(pfp.fz_line_id, 0) AS fz_key,
        pc.line_id AS kpz_line_id
    FROM pz_fz_pairs pfp
    JOIN pz_chain pc ON pc.pz_line_id = pfp.pz_line_id AND pc.is_kpz = 1
    UNION
    SELECT
        pfp.pz_line_id,
        ISNULL(pfp.fz_line_id, 0) AS fz_key,
        p_kpz.Id AS kpz_line_id
    FROM pz_fz_pairs pfp
    JOIN ModelDanychContainer.PozycjeDokumentu p_kpz ON p_kpz.PozycjaZrodlowa_Id = pfp.fz_line_id
    JOIN ModelDanychContainer.Dokumenty d_kpz ON d_kpz.Id = p_kpz.Dokument_Id AND d_kpz.__MdmDiscriminator__ = N'DokumentKPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_kpz ON n_kpz.Id = d_kpz.Dokument_Naglowek_Id
    WHERE pfp.fz_line_id IS NOT NULL
      AND n_kpz.Usunieto IS NULL
    UNION
    SELECT
        pfp.pz_line_id,
        ISNULL(pfp.fz_line_id, 0) AS fz_key,
        p_kpz.Id AS kpz_line_id
    FROM pz_fz_pairs pfp
    JOIN kfz_chain kc ON kc.fz_line_id = pfp.fz_line_id
    JOIN ModelDanychContainer.PozycjeDokumentu p_kpz ON p_kpz.PozycjaZrodlowa_Id = kc.kfz_line_id
    JOIN ModelDanychContainer.Dokumenty d_kpz ON d_kpz.Id = p_kpz.Dokument_Id AND d_kpz.__MdmDiscriminator__ = N'DokumentKPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_kpz ON n_kpz.Id = d_kpz.Dokument_Naglowek_Id
    WHERE pfp.fz_line_id IS NOT NULL
      AND n_kpz.Usunieto IS NULL
),
kpz_lines AS (
    SELECT
        kli.pz_line_id,
        kli.fz_key,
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
        pz_line_id,
        fz_key,
        COUNT(DISTINCT kpz_id) AS kpz_count,
        MAX(kpz_date) AS last_kpz_date,
        SUM(kpz_qty_diff) AS kpz_qty_diff
    FROM kpz_lines
    GROUP BY pz_line_id, fz_key
),
kpz_docs AS (
    SELECT
        pz_line_id,
        fz_key,
        STRING_AGG(CAST(kpz_no AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY kpz_date, kpz_no) AS kpz_numbers
    FROM (
        SELECT DISTINCT pz_line_id, fz_key, kpz_no, kpz_date
        FROM kpz_lines
    ) d
    GROUP BY pz_line_id, fz_key
)
SELECT
    d_zd.NumerWewnetrzny_PelnaSygnatura AS order_no,
    s_zd.Nazwa AS order_status,
    fw_zd.Nazwa AS order_flag,
    CAST(d_zd.DataWydaniaWystawienia AS date) AS order_date,
    ISNULL(f.Nazwa, pd.NazwaSkrocona) AS supplier,
    pd.NIP AS supplier_nip,
    p_zd.LP AS order_line_no,
    a.Symbol AS item_code,
    a.Nazwa AS item_name,
    jm.Symbol AS unit,
    p_zd.Ilosc AS order_qty,
    p_zd.Cena_NettoPoRabacie AS order_net_price,
    p_zd.Wartosc_NettoPoRabacie AS order_net_amount,
    w_zd.Symbol AS order_currency,
    d_pz.NumerWewnetrzny_PelnaSygnatura AS pz_no,
    s_pz.Nazwa AS pz_status,
    CAST(d_pz.DataWydaniaWystawienia AS date) AS pz_date,
    mg_pz.Symbol AS pz_warehouse_code,
    p_pz.LP AS pz_line_no,
    rp_pz.Ilosc AS realized_qty,
    p_pz.Ilosc AS pz_qty,
    p_pz.IloscWJednostceBazowej AS pz_base_qty,
    d_fz.NumerWewnetrzny_PelnaSygnatura AS fz_no,
    NULLIF(LTRIM(RTRIM(d_fz.NumerZewnetrzny)), N'') AS fz_external_no,
    s_fz.Nazwa AS fz_status,
    CAST(d_fz.DataWydaniaWystawienia AS date) AS fz_date,
    p_fz.LP AS fz_line_no,
    p_fz.Ilosc AS fz_qty,
    p_fz.IloscWJednostceBazowej AS fz_base_qty,
    p_fz.Cena_NettoPoRabacie AS fz_net_price,
    p_fz.Wartosc_NettoPoRabacie AS fz_net_amount,
    p_fz.Wartosc_BruttoPoRabacie AS fz_gross_amount,
    w_fz.Symbol AS fz_currency,
    CASE
        WHEN d_fz.Id IS NULL THEN NULL
        WHEN w_fz.Symbol = N'PLN' THEN CAST(1 AS decimal(19,6))
        WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
             THEN CAST(kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,6))
    END AS fz_fx_rate,
    CASE
        WHEN d_fz.Id IS NULL THEN NULL
        WHEN w_fz.Symbol = N'PLN' THEN p_fz.Wartosc_NettoPoRabacie
        WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
             THEN CAST(p_fz.Wartosc_NettoPoRabacie * kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,2))
    END AS fz_net_amount_pln,
    CASE
        WHEN d_fz.Id IS NULL THEN NULL
        WHEN w_fz.Symbol = N'PLN' THEN p_fz.Wartosc_BruttoPoRabacie
        WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
             THEN CAST(p_fz.Wartosc_BruttoPoRabacie * kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,2))
    END AS fz_gross_amount_pln,
    ISNULL(kpzs.kpz_count, 0) AS kpz_count,
    kpzd.kpz_numbers,
    CAST(kpzs.last_kpz_date AS date) AS last_kpz_date,
    ISNULL(kpzs.kpz_qty_diff, CAST(0 AS decimal(19,6))) AS kpz_qty_diff,
    p_pz.Ilosc + ISNULL(kpzs.kpz_qty_diff, CAST(0 AS decimal(19,6))) AS effective_pz_qty,
    ISNULL(kfzs.kfz_count, 0) AS kfz_count,
    kfzd.kfz_numbers,
    kfzed.kfz_external_numbers,
    CAST(kfzs.last_kfz_date AS date) AS last_kfz_date,
    ISNULL(kfzs.kfz_qty_diff, CAST(0 AS decimal(19,6))) AS kfz_qty_diff,
    kfzs.kfz_net_amount_diff,
    kfzs.kfz_gross_amount_diff,
    kfzs.kfz_net_amount_pln_diff,
    kfzs.kfz_gross_amount_pln_diff,
    CASE WHEN d_fz.Id IS NOT NULL THEN p_fz.Ilosc + ISNULL(kfzs.kfz_qty_diff, CAST(0 AS decimal(19,6))) END AS effective_fz_qty,
    CASE WHEN d_fz.Id IS NOT NULL THEN p_fz.Wartosc_NettoPoRabacie + ISNULL(kfzs.kfz_net_amount_diff, CAST(0 AS decimal(19,2))) END AS effective_fz_net_amount,
    CASE WHEN d_fz.Id IS NOT NULL THEN p_fz.Wartosc_BruttoPoRabacie + ISNULL(kfzs.kfz_gross_amount_diff, CAST(0 AS decimal(19,2))) END AS effective_fz_gross_amount,
    CASE
        WHEN d_fz.Id IS NULL THEN NULL
        WHEN w_fz.Symbol = N'PLN' THEN p_fz.Wartosc_NettoPoRabacie + ISNULL(kfzs.kfz_net_amount_pln_diff, CAST(0 AS decimal(19,2)))
        WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
             THEN CAST(p_fz.Wartosc_NettoPoRabacie * kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,2)) + ISNULL(kfzs.kfz_net_amount_pln_diff, CAST(0 AS decimal(19,2)))
    END AS effective_fz_net_amount_pln,
    CASE
        WHEN d_fz.Id IS NULL THEN NULL
        WHEN w_fz.Symbol = N'PLN' THEN p_fz.Wartosc_BruttoPoRabacie + ISNULL(kfzs.kfz_gross_amount_pln_diff, CAST(0 AS decimal(19,2)))
        WHEN kw_fz.Kurs IS NOT NULL AND ISNULL(kw_fz.LiczbaJednostek, 0) > 0
             THEN CAST(p_fz.Wartosc_BruttoPoRabacie * kw_fz.Kurs / kw_fz.LiczbaJednostek AS decimal(19,2)) + ISNULL(kfzs.kfz_gross_amount_pln_diff, CAST(0 AS decimal(19,2)))
    END AS effective_fz_gross_amount_pln
FROM ModelDanychContainer.Dokumenty d_zd
JOIN ModelDanychContainer.PozycjeDokumentu p_zd ON p_zd.Dokument_Id = d_zd.Id
JOIN ModelDanychContainer.Asortymenty a ON a.Id = p_zd.AsortymentAktualnyId
LEFT JOIN ModelDanychContainer.NaglowkiEncji n_zd ON n_zd.Id = d_zd.Dokument_Naglowek_Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s_zd ON s_zd.Id = d_zd.StatusDokumentuId
LEFT JOIN ModelDanychContainer.FlagiWlasne fw_zd ON fw_zd.Id = d_zd.Dokument_FlagaWlasna_Id
LEFT JOIN ModelDanychContainer.Podmioty pd ON pd.Id = d_zd.PodmiotId
LEFT JOIN ModelDanychContainer.Firmy f ON f.Firma_Podmiot_Id = d_zd.PodmiotId
LEFT JOIN ModelDanychContainer.JednostkiMiarAsortymentow jma ON jma.Id = p_zd.JednostkaMiaryAsId
LEFT JOIN ModelDanychContainer.JednostkiMiar jm ON jm.Id = jma.JednostkaMiary_Id
LEFT JOIN ModelDanychContainer.Waluty w_zd ON w_zd.Id = d_zd.Dokument_Waluta_Id
JOIN ModelDanychContainer.RealizacjePozycji rp_pz ON rp_pz.PozycjaRealizowanaId = p_zd.Id AND rp_pz.Istnieje = 1
JOIN ModelDanychContainer.PozycjeDokumentu p_pz ON p_pz.Id = rp_pz.PozycjaRealizujacaId
JOIN ModelDanychContainer.Dokumenty d_pz ON d_pz.Id = p_pz.Dokument_Id AND d_pz.__MdmDiscriminator__ = N'DokumentPZ'
LEFT JOIN ModelDanychContainer.NaglowkiEncji n_pz ON n_pz.Id = d_pz.Dokument_Naglowek_Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s_pz ON s_pz.Id = d_pz.StatusDokumentuId
LEFT JOIN ModelDanychContainer.Magazyny mg_pz ON mg_pz.Id = ISNULL(p_pz.MagazynId, d_pz.MagazynId)
LEFT JOIN fz_link ON fz_link.pz_line_id = p_pz.Id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = fz_link.fz_line_id
LEFT JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s_fz ON s_fz.Id = d_fz.StatusDokumentuId
LEFT JOIN ModelDanychContainer.Waluty w_fz ON w_fz.Id = d_fz.Dokument_Waluta_Id
LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw_fz ON kw_fz.Id = d_fz.Dokument_KursWalutyDokumentu_Id
LEFT JOIN kpz_summary kpzs ON kpzs.pz_line_id = p_pz.Id AND kpzs.fz_key = ISNULL(fz_link.fz_line_id, 0)
LEFT JOIN kpz_docs kpzd ON kpzd.pz_line_id = p_pz.Id AND kpzd.fz_key = ISNULL(fz_link.fz_line_id, 0)
LEFT JOIN kfz_summary kfzs ON kfzs.fz_line_id = fz_link.fz_line_id
LEFT JOIN kfz_docs kfzd ON kfzd.fz_line_id = fz_link.fz_line_id
LEFT JOIN kfz_ext_docs kfzed ON kfzed.fz_line_id = fz_link.fz_line_id
WHERE d_zd.__MdmDiscriminator__ = N'DokumentZD'
  AND n_zd.Usunieto IS NULL
  AND n_pz.Usunieto IS NULL
ORDER BY d_zd.DataWydaniaWystawienia DESC, d_zd.NumerWewnetrzny_PelnaSygnatura, p_zd.LP, d_pz.DataWydaniaWystawienia, d_pz.NumerWewnetrzny_PelnaSygnatura, p_pz.LP, d_fz.NumerWewnetrzny_PelnaSygnatura, p_fz.LP;
