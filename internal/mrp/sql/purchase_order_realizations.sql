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
    END AS fz_gross_amount_pln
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
LEFT JOIN (
    SELECT
        rp_fz.PozycjaRealizowanaId AS pz_line_id,
        p_fz.Id AS fz_line_id
    FROM ModelDanychContainer.RealizacjePozycji rp_fz
    JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = rp_fz.PozycjaRealizujacaId
    JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id AND d_fz.__MdmDiscriminator__ = N'DokumentDZ'
    LEFT JOIN ModelDanychContainer.NaglowkiEncji n_fz ON n_fz.Id = d_fz.Dokument_Naglowek_Id
    WHERE rp_fz.Istnieje = 1
      AND n_fz.Usunieto IS NULL
) fz_link ON fz_link.pz_line_id = p_pz.Id
LEFT JOIN ModelDanychContainer.PozycjeDokumentu p_fz ON p_fz.Id = fz_link.fz_line_id
LEFT JOIN ModelDanychContainer.Dokumenty d_fz ON d_fz.Id = p_fz.Dokument_Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s_fz ON s_fz.Id = d_fz.StatusDokumentuId
LEFT JOIN ModelDanychContainer.Waluty w_fz ON w_fz.Id = d_fz.Dokument_Waluta_Id
LEFT JOIN ModelDanychContainer.KursyWalutyDokumentu kw_fz ON kw_fz.Id = d_fz.Dokument_KursWalutyDokumentu_Id
WHERE d_zd.__MdmDiscriminator__ = N'DokumentZD'
  AND n_zd.Usunieto IS NULL
  AND n_pz.Usunieto IS NULL
ORDER BY d_zd.DataWydaniaWystawienia DESC, d_zd.NumerWewnetrzny_PelnaSygnatura, p_zd.LP, d_pz.DataWydaniaWystawienia, d_pz.NumerWewnetrzny_PelnaSygnatura, p_pz.LP, d_fz.NumerWewnetrzny_PelnaSygnatura, p_fz.LP;
