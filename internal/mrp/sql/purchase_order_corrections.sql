WITH corr_base AS (
    SELECT
        p.Id AS corr_line_id,
        d.Id AS corr_doc_id,
        d.__MdmDiscriminator__ AS corr_disc,
        pk.PozycjaOryginalnaId AS orig_line_id,
        p.PozycjaZrodlowa_Id AS src_line_id
    FROM ModelDanychContainer.Dokumenty d
    JOIN ModelDanychContainer.PozycjeDokumentu p ON p.Dokument_Id = d.Id
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n ON n.Id = d.Dokument_Naglowek_Id
    LEFT JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk ON pk.Id = p.Id
    WHERE d.__MdmDiscriminator__ IN (N'DokumentKPZ', N'DokumentKDZ')
      AND n.Usunieto IS NULL
),
line_origin AS (
    SELECT
        cb.corr_line_id,
        cb.orig_line_id AS ancestor_line_id
    FROM corr_base cb
    WHERE cb.orig_line_id IS NOT NULL
    UNION ALL
    SELECT
        lo.corr_line_id,
        pk.PozycjaOryginalnaId AS ancestor_line_id
    FROM line_origin lo
    JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk ON pk.Id = lo.ancestor_line_id
    WHERE pk.PozycjaOryginalnaId IS NOT NULL
),
root_origin AS (
    SELECT
        lo.corr_line_id,
        lo.ancestor_line_id AS root_line_id,
        d_root.__MdmDiscriminator__ AS root_disc
    FROM line_origin lo
    JOIN ModelDanychContainer.PozycjeDokumentu p_root ON p_root.Id = lo.ancestor_line_id
    JOIN ModelDanychContainer.Dokumenty d_root ON d_root.Id = p_root.Dokument_Id
    LEFT JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk_root ON pk_root.Id = p_root.Id
    WHERE pk_root.PozycjaOryginalnaId IS NULL
),
src_origin AS (
    SELECT
        cb.corr_line_id,
        cb.src_line_id AS ancestor_line_id
    FROM corr_base cb
    WHERE cb.src_line_id IS NOT NULL
    UNION ALL
    SELECT
        so.corr_line_id,
        pk.PozycjaOryginalnaId AS ancestor_line_id
    FROM src_origin so
    JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk ON pk.Id = so.ancestor_line_id
    WHERE pk.PozycjaOryginalnaId IS NOT NULL
),
root_src AS (
    SELECT
        so.corr_line_id,
        so.ancestor_line_id AS root_src_line_id,
        d_root.__MdmDiscriminator__ AS root_src_disc
    FROM src_origin so
    JOIN ModelDanychContainer.PozycjeDokumentu p_root ON p_root.Id = so.ancestor_line_id
    JOIN ModelDanychContainer.Dokumenty d_root ON d_root.Id = p_root.Dokument_Id
    LEFT JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk_root ON pk_root.Id = p_root.Id
    WHERE pk_root.PozycjaOryginalnaId IS NULL
),
kpz_steps AS (
    SELECT
        pk.PozycjaOryginalnaId AS orig_line_id,
        p_next.Id AS kpz_line_id
    FROM ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk
    JOIN ModelDanychContainer.PozycjeDokumentu p_next ON p_next.Id = pk.Id
    JOIN ModelDanychContainer.Dokumenty d_next ON d_next.Id = p_next.Dokument_Id AND d_next.__MdmDiscriminator__ = N'DokumentKPZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_next ON n_next.Id = d_next.Dokument_Naglowek_Id
    WHERE pk.PozycjaOryginalnaId IS NOT NULL
      AND n_next.Usunieto IS NULL
),
corr_forward AS (
    SELECT
        cb.corr_line_id,
        cb.corr_line_id AS fwd_line_id
    FROM corr_base cb
    WHERE cb.corr_disc = N'DokumentKPZ'
    UNION ALL
    SELECT
        cf.corr_line_id,
        ks.kpz_line_id AS fwd_line_id
    FROM corr_forward cf
    JOIN kpz_steps ks ON ks.orig_line_id = cf.fwd_line_id
),
resolved_fz AS (
    SELECT
        cb.corr_line_id,
        COALESCE(
            CASE WHEN ro.root_disc = N'DokumentDZ' THEN ro.root_line_id END,
            CASE WHEN rs.root_src_disc = N'DokumentDZ' THEN rs.root_src_line_id END,
            fz_fwd.fz_line_id
        ) AS fz_line_id
    FROM corr_base cb
    LEFT JOIN root_origin ro ON ro.corr_line_id = cb.corr_line_id
    LEFT JOIN root_src rs ON rs.corr_line_id = cb.corr_line_id
    OUTER APPLY (
        SELECT TOP 1 p_fz.Id AS fz_line_id
        FROM corr_forward cf
        JOIN ModelDanychContainer.RealizacjePozycji rp_fz ON rp_fz.PozycjaRealizowanaId = cf.fwd_line_id AND rp_fz.Istnieje = 1
        JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = rp_fz.PozycjaRealizujacaId
        JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id AND d_fz.__MdmDiscriminator__ = N'DokumentDZ'
        LEFT JOIN ModelDanychContainer.NaglowkiEncji n_fz ON n_fz.Id = d_fz.Dokument_Naglowek_Id
        WHERE cf.corr_line_id = cb.corr_line_id
          AND n_fz.Usunieto IS NULL
        ORDER BY d_fz.DataWydaniaWystawienia, d_fz.Id, p_fz.LP
    ) fz_fwd
),
resolved_pz AS (
    SELECT
        cb.corr_line_id,
        COALESCE(
            CASE WHEN ro.root_disc = N'DokumentPZ' THEN ro.root_line_id END,
            pz_via_fz.pz_line_id
        ) AS pz_line_id
    FROM corr_base cb
    LEFT JOIN root_origin ro ON ro.corr_line_id = cb.corr_line_id
    LEFT JOIN resolved_fz rf ON rf.corr_line_id = cb.corr_line_id
    OUTER APPLY (
        SELECT TOP 1 p_pz.Id AS pz_line_id
        FROM ModelDanychContainer.RealizacjePozycji rp_pz
        JOIN ModelDanychContainer.PozycjeDokumentu p_m ON p_m.Id = rp_pz.PozycjaRealizowanaId
        JOIN ModelDanychContainer.Dokumenty d_m ON d_m.Id = p_m.Dokument_Id
        LEFT JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk_m ON pk_m.Id = p_m.Id
        JOIN ModelDanychContainer.PozycjeDokumentu p_pz ON p_pz.Id = CASE WHEN d_m.__MdmDiscriminator__ = N'DokumentPZ' THEN p_m.Id ELSE pk_m.PozycjaOryginalnaId END
        JOIN ModelDanychContainer.Dokumenty d_pz ON d_pz.Id = p_pz.Dokument_Id AND d_pz.__MdmDiscriminator__ = N'DokumentPZ'
        LEFT JOIN ModelDanychContainer.NaglowkiEncji n_pz ON n_pz.Id = d_pz.Dokument_Naglowek_Id
        WHERE rf.fz_line_id IS NOT NULL
          AND rp_pz.PozycjaRealizujacaId = rf.fz_line_id
          AND rp_pz.Istnieje = 1
          AND n_pz.Usunieto IS NULL
        ORDER BY d_pz.DataWydaniaWystawienia, d_pz.Id, p_pz.LP
    ) pz_via_fz
),
resolved_zd AS (
    SELECT
        cb.corr_line_id,
        zd_line.zd_line_id,
        COALESCE(zd_line.zd_doc_id, zd_doc.zd_doc_id) AS zd_doc_id
    FROM corr_base cb
    JOIN ModelDanychContainer.Dokumenty d_corr ON d_corr.Id = cb.corr_doc_id
    LEFT JOIN resolved_pz rpz ON rpz.corr_line_id = cb.corr_line_id
    OUTER APPLY (
        SELECT TOP 1 p_zd.Id AS zd_line_id, d_zd.Id AS zd_doc_id
        FROM ModelDanychContainer.RealizacjePozycji rp_zd
        JOIN ModelDanychContainer.PozycjeDokumentu p_zd ON p_zd.Id = rp_zd.PozycjaRealizowanaId
        JOIN ModelDanychContainer.Dokumenty d_zd ON d_zd.Id = p_zd.Dokument_Id AND d_zd.__MdmDiscriminator__ = N'DokumentZD'
        LEFT JOIN ModelDanychContainer.NaglowkiEncji n_zd ON n_zd.Id = d_zd.Dokument_Naglowek_Id
        WHERE rpz.pz_line_id IS NOT NULL
          AND rp_zd.PozycjaRealizujacaId = rpz.pz_line_id
          AND rp_zd.Istnieje = 1
          AND n_zd.Usunieto IS NULL
        ORDER BY d_zd.Id, p_zd.LP
    ) zd_line
    OUTER APPLY (
        SELECT TOP 1 d_zd.Id AS zd_doc_id
        FROM ModelDanychContainer.DokumentDokument dd
        JOIN ModelDanychContainer.Dokumenty d_zd ON d_zd.Id = dd.DokumentyRealizowane_Id AND d_zd.__MdmDiscriminator__ = N'DokumentZD'
        LEFT JOIN ModelDanychContainer.NaglowkiEncji n_zd ON n_zd.Id = d_zd.Dokument_Naglowek_Id
        WHERE d_corr.DokumentKorygowanyId IS NOT NULL
          AND dd.DokumentyRealizujace_Id = d_corr.DokumentKorygowanyId
          AND n_zd.Usunieto IS NULL
        ORDER BY d_zd.Id
    ) zd_doc
)
SELECT
    CASE d.__MdmDiscriminator__
        WHEN N'DokumentKPZ' THEN N'KPZ'
        WHEN N'DokumentKDZ' THEN N'KFZ'
    END AS correction_type,
    d.NumerWewnetrzny_PelnaSygnatura AS correction_no,
    NULLIF(LTRIM(RTRIM(d.NumerZewnetrzny)), N'') AS correction_external_no,
    s.Nazwa AS correction_status,
    CAST(d.DataWydaniaWystawienia AS date) AS correction_date,
    ISNULL(f.Nazwa, pd.NazwaSkrocona) AS supplier,
    pd.NIP AS supplier_nip,
    mg.Symbol AS warehouse_code,
    CAST(ISNULL(d.DokumentMagazynowy_PowstalZHandlowego, 0) AS bit) AS generated_from_trade_doc,
    CASE COALESCE(d_kor.__MdmDiscriminator__, d_src.__MdmDiscriminator__)
        WHEN N'DokumentPZ' THEN N'PZ'
        WHEN N'DokumentKPZ' THEN N'KPZ'
        WHEN N'DokumentDZ' THEN N'FZ'
        WHEN N'DokumentKDZ' THEN N'KFZ'
    END AS corrected_doc_type,
    COALESCE(d_kor.NumerWewnetrzny_PelnaSygnatura, NULLIF(LTRIM(RTRIM(dk.NumerKorygowanego)), N''), d_src.NumerWewnetrzny_PelnaSygnatura) AS corrected_doc_no,
    d_zd.NumerWewnetrzny_PelnaSygnatura AS order_no,
    p_zd.LP AS order_line_no,
    COALESCE(d_pz.NumerWewnetrzny_PelnaSygnatura, CASE WHEN d_kor.__MdmDiscriminator__ = N'DokumentPZ' THEN d_kor.NumerWewnetrzny_PelnaSygnatura END) AS pz_no,
    p_pz.LP AS pz_line_no,
    d_fz.NumerWewnetrzny_PelnaSygnatura AS fz_no,
    NULLIF(LTRIM(RTRIM(d_fz.NumerZewnetrzny)), N'') AS fz_external_no,
    p_fz.LP AS fz_line_no,
    p.LP AS line_no,
    a.Symbol AS item_code,
    COALESCE(a.Nazwa, NULLIF(LTRIM(RTRIM(p.Opis)), N'')) AS item_name,
    jm.Symbol AS unit,
    pr.Nazwa AS reason,
    pk.IloscOryginalna AS qty_before,
    p.Ilosc AS qty_after,
    pk.IloscRoznica AS qty_diff,
    p.IloscWJednostceBazowej AS base_qty_after,
    pk.IloscRoznicaWJednostceBazowej AS base_qty_diff,
    pk.CenaOryginalna_NettoPoRabacie AS net_price_before,
    p.Cena_NettoPoRabacie AS net_price_after,
    pk.CenaRoznica_NettoPoRabacie AS net_price_diff,
    pk.WartoscOryginalna_NettoPoRabacie AS net_amount_before,
    p.Wartosc_NettoPoRabacie AS net_amount_after,
    pk.WartoscRoznica_NettoPoRabacie AS net_amount_diff,
    pk.WartoscOryginalna_BruttoPoRabacie AS gross_amount_before,
    p.Wartosc_BruttoPoRabacie AS gross_amount_after,
    pk.WartoscRoznica_BruttoPoRabacie AS gross_amount_diff,
    w.Symbol AS currency,
    CASE
        WHEN w.Symbol = N'PLN' THEN CAST(1 AS decimal(19,6))
        WHEN COALESCE(kw.Kurs, kw_fz.Kurs) IS NOT NULL AND ISNULL(COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek), 0) > 0
             THEN CAST(COALESCE(kw.Kurs, kw_fz.Kurs) / COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek) AS decimal(19,6))
    END AS fx_rate,
    CASE
        WHEN w.Symbol = N'PLN' THEN p.Wartosc_NettoPoRabacie
        WHEN COALESCE(kw.Kurs, kw_fz.Kurs) IS NOT NULL AND ISNULL(COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek), 0) > 0
             THEN CAST(p.Wartosc_NettoPoRabacie * COALESCE(kw.Kurs, kw_fz.Kurs) / COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek) AS decimal(19,2))
    END AS net_amount_after_pln,
    CASE
        WHEN w.Symbol = N'PLN' THEN pk.WartoscRoznica_NettoPoRabacie
        WHEN COALESCE(kw.Kurs, kw_fz.Kurs) IS NOT NULL AND ISNULL(COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek), 0) > 0
             THEN CAST(pk.WartoscRoznica_NettoPoRabacie * COALESCE(kw.Kurs, kw_fz.Kurs) / COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek) AS decimal(19,2))
    END AS net_amount_diff_pln,
    CASE
        WHEN w.Symbol = N'PLN' THEN p.Wartosc_BruttoPoRabacie
        WHEN COALESCE(kw.Kurs, kw_fz.Kurs) IS NOT NULL AND ISNULL(COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek), 0) > 0
             THEN CAST(p.Wartosc_BruttoPoRabacie * COALESCE(kw.Kurs, kw_fz.Kurs) / COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek) AS decimal(19,2))
    END AS gross_amount_after_pln,
    CASE
        WHEN w.Symbol = N'PLN' THEN pk.WartoscRoznica_BruttoPoRabacie
        WHEN COALESCE(kw.Kurs, kw_fz.Kurs) IS NOT NULL AND ISNULL(COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek), 0) > 0
             THEN CAST(pk.WartoscRoznica_BruttoPoRabacie * COALESCE(kw.Kurs, kw_fz.Kurs) / COALESCE(kw.LiczbaJednostek, kw_fz.LiczbaJednostek) AS decimal(19,2))
    END AS gross_amount_diff_pln,
    NULLIF(LTRIM(RTRIM(d.Uwagi)), N'') AS notes
FROM corr_base cb
JOIN ModelDanychContainer.Dokumenty d ON d.Id = cb.corr_doc_id
JOIN ModelDanychContainer.PozycjeDokumentu p ON p.Id = cb.corr_line_id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu_PozycjaKorekty pk ON pk.Id = p.Id
LEFT JOIN ModelDanychContainer.PrzyczynyKorekt pr ON pr.Id = pk.PrzyczynaKorekty_Id
LEFT JOIN ModelDanychContainer.DaneKorygowanychDokumentow dk ON dk.Id = d.Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s ON s.Id = d.StatusDokumentuId
LEFT JOIN ModelDanychContainer.Podmioty pd ON pd.Id = d.PodmiotId
LEFT JOIN ModelDanychContainer.Firmy f ON f.Firma_Podmiot_Id = d.PodmiotId
LEFT JOIN ModelDanychContainer.Magazyny mg ON mg.Id = ISNULL(p.MagazynId, d.MagazynId)
LEFT JOIN ModelDanychContainer.Asortymenty a ON a.Id = COALESCE(p.AsortymentAktualnyId, p.AsortymentWybranyId)
LEFT JOIN ModelDanychContainer.JednostkiMiarAsortymentow jma ON jma.Id = p.JednostkaMiaryAsId
LEFT JOIN ModelDanychContainer.JednostkiMiar jm ON jm.Id = jma.JednostkaMiary_Id
LEFT JOIN ModelDanychContainer.Waluty w ON w.Id = d.Dokument_Waluta_Id
LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw ON kw.Id = d.Dokument_KursWalutyDokumentu_Id
LEFT JOIN ModelDanychContainer.Dokumenty d_kor ON d_kor.Id = d.DokumentKorygowanyId
LEFT JOIN ModelDanychContainer.Dokumenty d_src ON d_src.Id = d.DokumentMagazynowy_DokumentZrodlowyId
LEFT JOIN resolved_fz rf ON rf.corr_line_id = cb.corr_line_id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = rf.fz_line_id
LEFT JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id
LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw_fz ON kw_fz.Id = d_fz.Dokument_KursWalutyDokumentu_Id
LEFT JOIN resolved_pz rpz ON rpz.corr_line_id = cb.corr_line_id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu p_pz ON p_pz.Id = rpz.pz_line_id
LEFT JOIN ModelDanychContainer.Dokumenty d_pz ON d_pz.Id = p_pz.Dokument_Id
LEFT JOIN resolved_zd rzd ON rzd.corr_line_id = cb.corr_line_id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu p_zd ON p_zd.Id = rzd.zd_line_id
LEFT JOIN ModelDanychContainer.Dokumenty d_zd ON d_zd.Id = rzd.zd_doc_id
ORDER BY d.DataWydaniaWystawienia DESC, d.NumerWewnetrzny_PelnaSygnatura, p.LP;
