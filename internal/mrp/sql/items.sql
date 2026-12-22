WITH Klucze AS (
    SELECT Asortyment_Id AS AsortymentId, Magazyn_Id AS MagazynId FROM ModelDanychContainer.StanyMagazynowe
    UNION
    SELECT Asortyment_Id, Magazyn_Id FROM ModelDanychContainer.StanWMagazynieZakresy
)
SELECT
    a.Symbol AS item_code,
    a.Nazwa AS item_name,
    g.Nazwa AS material_group,
    ra.Nazwa AS item_type,
    jm.Symbol AS unit,
    NULLIF(LTRIM(RTRIM(kupiec.Wartosc)), N'') AS buyer,
    dost.Dostawca AS default_supplier,
    a.LiczbaDniDoRealizacjiDostawcy AS lead_time_days,
    dost.SredniCzasDostawy AS supplier_avg_lead_time_days,
    dost.CenaDeklarowana AS supplier_price,
    cena.CenaNetto AS net_price,
    cena.CenaBrutto AS gross_price,
    m.Symbol AS warehouse_code,
    z.StanMinimalny AS min_qty,
    z.StanOptymalny AS max_qty,
    CASE WHEN sm.Id IS NOT NULL THEN sm.IloscDostepna + sm.IloscZadysponowana END AS qty,
    CASE WHEN sm.Id IS NOT NULL THEN sm.IloscZarezerwowanaIlosciowo + sm.IloscZarezerwowanaDostawowo END AS reserved_qty,
    CASE WHEN sm.Id IS NOT NULL THEN
        CASE WHEN sm.IloscDostepna - sm.IloscZarezerwowanaDostawowo - sm.IloscZarezerwowanaIlosciowo > 0
             THEN sm.IloscDostepna - sm.IloscZarezerwowanaDostawowo - sm.IloscZarezerwowanaIlosciowo
             ELSE CAST(0 AS decimal(19,6))
        END
    END AS available_qty
FROM ModelDanychContainer.Asortymenty a
JOIN ModelDanychContainer.RodzajeAsortymentu ra ON ra.Id = a.Rodzaj_Id
LEFT JOIN ModelDanychContainer.GrupyAsortymentu g ON g.Id = a.Grupa_Id
LEFT JOIN ModelDanychContainer.Asortymenty_PolaWlasneAsortyment_Adv2 adv ON adv.Id = a.Id
LEFT JOIN ModelDanychContainer.PozycjeSlownikowWlasnych kupiec ON kupiec.Id = adv.I6 AND kupiec.SlownikWlasnyId = 100033
LEFT JOIN ModelDanychContainer.JednostkiMiarAsortymentow jma ON jma.AsortymentPodstawowej_Id = a.Id
LEFT JOIN ModelDanychContainer.JednostkiMiar jm ON jm.Id = jma.JednostkaMiary_Id
LEFT JOIN Klucze k ON k.AsortymentId = a.Id
LEFT JOIN ModelDanychContainer.Magazyny m ON m.Id = k.MagazynId
LEFT JOIN ModelDanychContainer.StanyMagazynowe sm ON sm.Asortyment_Id = a.Id AND sm.Magazyn_Id = k.MagazynId
LEFT JOIN ModelDanychContainer.StanWMagazynieZakresy z ON z.Asortyment_Id = a.Id AND z.Magazyn_Id = k.MagazynId
OUTER APPLY (
    SELECT TOP 1 ISNULL(f.Nazwa, p.NazwaSkrocona) AS Dostawca, d.SredniCzasDostawy, d.CenaDeklarowana
    FROM ModelDanychContainer.DaneAsortymentuDlaPodmiotow d
    JOIN ModelDanychContainer.Podmioty p ON p.Id = d.Podmiot_Id
    LEFT JOIN ModelDanychContainer.Firmy f ON f.Firma_Podmiot_Id = d.Podmiot_Id
    WHERE d.AsortymentDlaKtoregoDostawcaPodstawowy_Id = a.Id
) dost
OUTER APPLY (
    SELECT TOP 1 pc.CenaNetto, pc.CenaBrutto
    FROM ModelDanychContainer.PozycjeCennika pc
    JOIN ModelDanychContainer.Cenniki c ON c.Id = pc.Cennik_Id AND c.Bazowy = 1
    WHERE pc.Asortyment_Id = a.Id
    ORDER BY CASE WHEN pc.JednostkaMiaryAsortymentu_Id = jma.Id THEN 0 ELSE 1 END, pc.Glowna DESC
) cena
WHERE a.IsInRecycleBin = 0
  AND ra.StanyMagazynowe = 1
ORDER BY a.Symbol, m.Symbol;
