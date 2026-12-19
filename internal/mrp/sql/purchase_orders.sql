SELECT
    d.NumerWewnetrzny_PelnaSygnatura AS order_no,
    s.Nazwa AS status,
    ISNULL(f.Nazwa, pd.NazwaSkrocona) AS supplier,
    pd.NIP AS supplier_nip,
    CAST(d.DataWydaniaWystawienia AS date) AS order_date,
    CAST(d.TerminRealizacji AS date) AS order_due_date,
    CAST(ISNULL(p.Termin, d.TerminRealizacji) AS date) AS expected_delivery_date,
    mg.Symbol AS warehouse_code,
    p.LP AS line_no,
    a.Symbol AS item_code,
    a.Nazwa AS item_name,
    p.Ilosc AS qty,
    p.IloscWJednostceBazowej AS base_qty,
    ISNULL(r.Zrealizowano, 0) AS received_qty,
    p.Ilosc - ISNULL(r.Zrealizowano, 0) AS remaining_qty,
    p.Cena_NettoPoRabacie AS net_price,
    d.Uwagi AS notes
FROM ModelDanychContainer.Dokumenty d
JOIN ModelDanychContainer.PozycjeDokumentu p ON p.Dokument_Id = d.Id
JOIN ModelDanychContainer.Asortymenty a ON a.Id = p.AsortymentAktualnyId
LEFT JOIN ModelDanychContainer.NaglowkiEncji n ON n.Id = d.Dokument_Naglowek_Id
LEFT JOIN ModelDanychContainer.StatusyDokumentow s ON s.Id = d.StatusDokumentuId
LEFT JOIN ModelDanychContainer.Podmioty pd ON pd.Id = d.PodmiotId
LEFT JOIN ModelDanychContainer.Firmy f ON f.Firma_Podmiot_Id = d.PodmiotId
LEFT JOIN ModelDanychContainer.Magazyny mg ON mg.Id = ISNULL(p.MagazynId, d.MagazynId)
OUTER APPLY (
    SELECT SUM(rp.Ilosc) AS Zrealizowano
    FROM ModelDanychContainer.RealizacjePozycji rp
    WHERE rp.PozycjaRealizowanaId = p.Id AND rp.Istnieje = 1
) r
WHERE d.__MdmDiscriminator__ = 'DokumentZD'
  AND n.Usunieto IS NULL
ORDER BY d.DataWydaniaWystawienia DESC, d.NumerWewnetrzny_PelnaSygnatura, p.LP;
