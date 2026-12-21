WITH supplier_ids AS (
    SELECT Podmioty_Id AS id FROM ModelDanychContainer.PodmiotGrupa WHERE Grupy_Id = 100000
    UNION
    SELECT PodmiotId FROM ModelDanychContainer.Dokumenty WHERE __MdmDiscriminator__ = N'DokumentZD'
    UNION
    SELECT Podmiot_Id FROM ModelDanychContainer.DaneAsortymentuDlaPodmiotow
),
contacts AS (
    SELECT k.Podmiot_Id, k.Rodzaj_Id, k.Wartosc,
        ROW_NUMBER() OVER (PARTITION BY k.Podmiot_Id, k.Rodzaj_Id ORDER BY k.Podstawowy DESC, k.Id) AS priority
    FROM ModelDanychContainer.Kontakty k
    JOIN supplier_ids s ON s.id = k.Podmiot_Id
    WHERE k.Rodzaj_Id IN (1, 3, 4) AND NULLIF(k.Wartosc, N'') IS NOT NULL
)
SELECT
    p.Id AS supplier_id,
    p.NazwaSkrocona AS short_name,
    f.Nazwa AS name,
    p.NIP AS nip,
    p.NIPUE AS nip_eu,
    p.PodatnikUE AS eu_taxpayer,
    f.REGON AS regon,
    f.KRS AS krs,
    p.Aktywny AS active,
    p.Uwagi AS notes,
    contact.email,
    contact.emails,
    COALESCE(contact.phone, NULLIF(p.Telefon, N'')) AS phone,
    contact.phones,
    contact.website,
    addr.street,
    addr.postal_code,
    addr.city,
    addr.country,
    addr.country_code,
    addr.address_full,
    membership.[groups],
    features.tags,
    fw.Nazwa AS flag,
    quality.delivery_quality,
    delivery.avg_lead_time_days,
    delivery.supplied_items_count,
    p.TerminPlatnosciZakup AS payment_terms_days
FROM supplier_ids s
JOIN ModelDanychContainer.Podmioty p ON p.Id = s.id
LEFT JOIN ModelDanychContainer.NaglowkiEncji n ON n.Id = p.Podmiot_Naglowek_Id
LEFT JOIN ModelDanychContainer.Firmy f ON f.Firma_Podmiot_Id = p.Id
LEFT JOIN ModelDanychContainer.FlagiWlasne fw ON fw.Id = p.Podmiot_FlagaWlasna_Id
OUTER APPLY (
    SELECT
        MAX(CASE WHEN Rodzaj_Id = 3 AND priority = 1 THEN Wartosc END) AS email,
        STRING_AGG(CASE WHEN Rodzaj_Id = 3 THEN CAST(Wartosc AS nvarchar(max)) END, N'; ') WITHIN GROUP (ORDER BY priority) AS emails,
        MAX(CASE WHEN Rodzaj_Id = 1 AND priority = 1 THEN Wartosc END) AS phone,
        STRING_AGG(CASE WHEN Rodzaj_Id = 1 THEN CAST(Wartosc AS nvarchar(max)) END, N'; ') WITHIN GROUP (ORDER BY priority) AS phones,
        MAX(CASE WHEN Rodzaj_Id = 4 AND priority = 1 THEN Wartosc END) AS website
    FROM contacts
    WHERE Podmiot_Id = p.Id
) contact
OUTER APPLY (
    SELECT TOP 1
        NULLIF(LTRIM(RTRIM(CONCAT(asz.Ulica, N' ', asz.NrDomu,
            CASE WHEN NULLIF(asz.NrLokalu, N'') IS NOT NULL THEN N'/' + asz.NrLokalu END))), N'') AS street,
        asz.KodPocztowy AS postal_code,
        asz.Miejscowosc AS city,
        pan.Nazwa AS country,
        pan.KodPanstwaUE AS country_code,
        a.LiniaCalosc AS address_full
    FROM ModelDanychContainer.Adresy_AdresPodmiotu ap
    JOIN ModelDanychContainer.Adresy a ON a.Id = ap.Id
    LEFT JOIN ModelDanychContainer.AdresySzczegoly asz ON asz.Adres_Id = a.Id
    LEFT JOIN ModelDanychContainer.Panstwa pan ON pan.Id = a.Panstwo_Id
    WHERE ap.Podmiot_Id = p.Id
    ORDER BY CASE WHEN ap.PodmiotAdresuPodstawowego_Id = p.Id THEN 0 ELSE 1 END, ap.Id, asz.Id
) addr
OUTER APPLY (
    SELECT STRING_AGG(CAST(g.Nazwa AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY g.Nazwa) AS [groups]
    FROM ModelDanychContainer.PodmiotGrupa pg
    JOIN ModelDanychContainer.Grupy g ON g.Id = pg.Grupy_Id
    WHERE pg.Podmioty_Id = p.Id
) membership
OUTER APPLY (
    SELECT STRING_AGG(CAST(c.Nazwa AS nvarchar(max)), N'; ') WITHIN GROUP (ORDER BY c.Nazwa) AS tags
    FROM ModelDanychContainer.CechaPodmiot cp
    JOIN ModelDanychContainer.Cechy c ON c.Id = cp.Cechy_Id
    WHERE cp.Podmioty_Id = p.Id
) features
OUTER APPLY (
    SELECT TOP 1 j.Nazwa AS delivery_quality
    FROM ModelDanychContainer.DaneAsortymentuDlaPodmiotow d
    JOIN ModelDanychContainer.JakosciDostaw j ON j.Id = d.JakoscDostawy_Id
    WHERE d.Podmiot_Id = p.Id
    GROUP BY j.Nazwa
    ORDER BY COUNT(*) DESC, MAX(j.Waga) DESC, j.Nazwa
) quality
OUTER APPLY (
    SELECT AVG(CAST(d.SredniCzasDostawy AS decimal(19,6))) AS avg_lead_time_days,
        COUNT(DISTINCT d.Asortyment_Id) AS supplied_items_count
    FROM ModelDanychContainer.DaneAsortymentuDlaPodmiotow d
    WHERE d.Podmiot_Id = p.Id
) delivery
WHERE n.Usunieto IS NULL
ORDER BY p.Id;
