# Import ERP w aplikacji MRP — kontrakt API v1

Cel: zaimplementować w MRP ręczny i cykliczny odczyt trzynastu zbiorów z InsERT nexo
i Asiston oraz tworzenie dokumentów przesunięcia międzymagazynowego (`MP` + powiązane `MM`)
w InsERT nexo przez bramę Sfery. API jest bezstanowe, nie zapisuje danych do MRP,
nie uruchamia harmonogramu i nie wymaga od klienta dostępu do MSSQL ani sieci LAN nexo.

## Połączenie

Adres bazowy: `https://mrpapi.auraherbals.pl` (bez `/api/v1` na końcu).
Proponowane nazwy zmiennych **backendu MRP**: `ERP_API_BASE_URL` i `ERP_API_TOKEN`.
Token dostarcza administrator poza kodem. Przeglądarka ma wywoływać backend MRP,
nie mostek ERP. Nie przekazuj tokenu do frontendu, parametrów URL, logów ani modelu AI.

```http
GET /api/v1/bom HTTP/1.1
Host: mrpapi.auraherbals.pl
Authorization: Bearer <ERP_API_TOKEN>
Accept: application/json
```

| GET | `source` | Jeden element `data` |
|---|---|---|
| `/api/v1/nexo/items` | `nexo` | Kartoteka w magazynie lub bez magazynu |
| `/api/v1/nexo/items/units` | `nexo` | Jednostka miary przypisana do kartoteki wraz z przelicznikiem na jednostkę podstawową |
| `/api/v1/nexo/lots` | `nexo` | Otwarta partia magazynowa (`qty > 0`) z terminem ważności, statusem QC oraz kosztem przyjęcia i wyceną magazynową |
| `/api/v1/nexo/purchase-orders` | `nexo` | Pozycja zamówienia do dostawcy (ZD) ze statusem dostawy oraz podsumowaniem PZ, FZ, KPZ i KFZ |
| `/api/v1/nexo/purchase-orders/realizations` | `nexo` | Granularne powiązanie pozycji ZD → PZ (→ KPZ) → FZ z podsumowaniem korekt KPZ i KFZ |
| `/api/v1/nexo/purchase-orders/corrections` | `nexo` | Granularne pozycje korekt KPZ i KFZ z powiązaniami do ZD, PZ i FZ |
| `/api/v1/nexo/suppliers` | `nexo` | Dostawca z kontaktami, adresem i segmentacją |
| `/api/v1/wms/lots` | `wms` | Otwarty stan partii magazynowej w Asiston WMS (`qty > 0`) per `(item_code, warehouse_code, batch_id)` do kontroli rozjazdów WMS ↔ ERP |
| `/api/v1/wms/movements` | `wms` | Zakończony ruch magazynowy partii w Asiston WMS (przyjęcia, wydania, przesunięcia, produkcja, zwroty); opcjonalne `?from=YYYY-MM-DD&to=YYYY-MM-DD&include_staging=true\|false` |
| `/api/v1/bom` | `wms` | Składnik nieusuniętej receptury; `?default=true` ogranicza wynik do domyślnych |
| `/api/v1/production-orders/statuses` | `wms` | Nagłówek nieusuniętego zlecenia, również zakończonego |
| `/api/v1/production-orders/traceability` | `wms` | Zużycie partii surowców/półproduktów (`input`) oraz wyprodukowane partie wyjść (`output`) w operacjach ZLP do traceability |
| `/api/v1/production-orders` | `wms` | Zapotrzebowanie materiałowe otwartej pozycji planu lub zlecenia produkcyjnego |

Operacje zapisu i sprawdzania statusu w InsERT nexo (przez wewnętrzną bramę Sfery,
wymagają tego samego nagłówka `Authorization: Bearer <ERP_API_TOKEN>`):

| Metoda i trasa | Opis |
|---|---|
| `POST /api/v1/nexo/inter-warehouse-receipts` | Utworzenie jednokrokowego dokumentu `MP` (+ powiązanego `MM`) w Subiekt nexo PRO (wymaga nagłówka `Idempotency-Key`) |
| `GET /api/v1/nexo/inter-warehouse-receipts/operations/{idempotencyKey}` | Sprawdzenie statusu operacji utworzenia `MP` po `Idempotency-Key` (m.in. po timeoutcie / `503` / `409`) |

`GET /health` bez tokenu zwraca `200 {"status":"ok"}`. Sprawdza proces, nie bazy ani autoryzację.
**Pomiń `/api/v1/wms/stock`**: to niegotowa trasa zwracająca pustą tablicę.
Źródłem stanów i partii magazynowych z ERP są trasy nexo (`/api/v1/nexo/items` i `/api/v1/nexo/lots`),
a z Asiston WMS — trasa `/api/v1/wms/lots` (magazyny obu systemów odpowiadają sobie 1:1 po `warehouse_code`).

## Odpowiedź i typy

Każdy GET danych zwraca cały bieżący wynik, bez paginacji, filtrów dat i synchronizacji
przyrostowej. HTTP 200, `Content-Type: application/json`. Przykład z fikcyjnymi danymi:

```json
{
  "source": "wms",
  "fetched_at": "2026-12-19T15:23:41.048868008Z",
  "count": 1,
  "data": [
    {
      "source_type": "order",
      "order_no": "230/26/ZP",
      "order_public_id": "730ef253-8ce8-42df-b477-1af690bfb68a",
      "plan_no": null,
      "order_type": "Kontrakt",
      "plan_public_id": "730ef253-8ce8-42df-b477-1af690bfb68a",
      "position_id": 230,
      "status": "inproduction",
      "planned_start_date": "2026-12-19T00:00:00Z",
      "planned_end_date": "2026-12-21T00:00:00Z",
      "deadline_date": "2026-12-21T00:00:00Z",
      "product_code": "FG-01",
      "product_name": "Wyrób gotowy A",
      "product_qty": "100",
      "product_unit": "szt",
      "batch_no": "/28112026331",
      "item_code": "MAT-01",
      "item_name": "Surowiec A",
      "unit": "kg",
      "bom_type": "Material",
      "qty": "12.375",
      "issued_qty": "4.375",
      "remaining_qty": "8"
    }
  ]
}
```

- `count` jest liczbą wierszy `data`, nie liczbą dokumentów, receptur ani indeksów.
  Pusty wynik: `count: 0`, `data: []`. `fetched_at` to czas przygotowania odpowiedzi
  w UTC, nie czas ostatniej zmiany danych. Odczyty nie tworzą jednej transakcji.
- Poniżej schematy elementów `data` w notacji TypeScript. Wszystkie klucze są obecne.
  `T | null` oznacza brak wartości lub wartość typu `T`. Nie zastępuj `null` zerem.
- `Decimal` = **string JSON** z kropką dziesiętną, np. `"0"`, `"12.345"`.
  Do obliczeń i zapisu użyj dokładnego typu dziesiętnego, nie `float`/`Number`.
- `Int64` = liczba całkowita JSON. Dla identyfikatorów użyj parsera zachowującego
  precyzję 64 bitów. Symbole, NIP i publiczne ID to tekst; zachowaj zera wiodące.
- `Timestamp` = tekst RFC 3339 z opcjonalnym ułamkiem sekundy do 9 cyfr.
  `CalendarDate` = data SQL przesyłana jako RFC 3339, np. `"2026-12-19T00:00:00Z"`.
  Dla dat ZD zachowaj część `YYYY-MM-DD` bez przeliczania na strefę użytkownika.

## 1. Kartoteki i stany — `/api/v1/nexo/items`

```ts
interface Item {
  item_code: string
  item_name: string
  material_group: string | null
  item_type: string
  unit: string | null
  buyer: string | null
  default_supplier: string | null
  lead_time_days: Int64 | null
  supplier_avg_lead_time_days: Decimal | null
  supplier_price: Decimal | null
  net_price: Decimal | null
  gross_price: Decimal | null
  warehouse_code: string | null
  min_qty: Decimal | null
  max_qty: Decimal | null
  qty: Decimal | null
  reserved_qty: Decimal | null
  available_qty: Decimal | null
}
```

Tylko asortyment magazynowy spoza kosza. Rozdziel kartotekę (`item_code`) od stanów
(`item_code`, `warehouse_code`). Ten sam symbol może wystąpić w wielu magazynach.
`warehouse_code: null` oznacza brak przypisanego magazynu w wyniku, nie magazyn domyślny.

`buyer` to zakupowiec (opiekun towaru) z zaawansowanego pola własnego kartoteki
`Kupiec` (słownik własny `Opiekun towaru`, `null` gdy nieprzypisany).
`qty` to stan fizyczny w magazynie (`IloscDostepna + IloscZadysponowana` z `StanyMagazynowe`),
`reserved_qty` to suma rezerwacji ilościowych i dostawowych, a `available_qty` to ilość
dostępna po odjęciu rezerwacji (nie mniejsza niż `"0"`). Nie odejmuj rezerwacji drugi raz
od `available_qty`. `max_qty` to stan optymalny nexo.
`lead_time_days` pochodzi z kartoteki, a `supplier_avg_lead_time_days` od dostawcy
podstawowego. `supplier_price` jest ceną deklarowaną przez dostawcę, `net_price`
i `gross_price` pochodzą z cennika bazowego z preferencją jednostki podstawowej.
API nie zwraca waluty.

## 1a. Jednostki miar i przeliczniki — `/api/v1/nexo/items/units`

```ts
interface ItemUnit {
  item_code: string
  item_name: string
  unit: string
  unit_name: string | null
  base_unit: string | null
  is_base: boolean
  is_purchase_default: boolean
  is_sales_default: boolean
  is_warehouse_default: boolean
  precision: Int64 | null
  barcode: string | null
  unit_qty: Decimal | null
  base_qty: Decimal | null
  to_base_factor: Decimal | null
  conversion_source: "base" | "item" | "global" | "none"
}
```

Wszystkie jednostki miar przypisane w nexo (`JednostkiMiarAsortymentow`) do aktywnego
asortymentu magazynowego spoza kosza — ten sam zakres kartotek co `/api/v1/nexo/items`.
Kluczem wiersza jest `(item_code, unit)`. Każda kartoteka ma wiersz dla swojej jednostki
podstawowej (`is_base: true`) oraz po jednym wierszu dla każdej jednostki dodatkowej
(np. `szt`, `op`, `g`, `t`) zdefiniowanej na zakładce „Miary” w nexo.

Flagi `is_purchase_default`, `is_sales_default` i `is_warehouse_default` wskazują
domyślne jednostki odpowiednio dla zakupu (ZD), sprzedaży i magazynu.

Przeliczanie ilości z jednostki `unit` na jednostkę podstawową `base_unit` (np. gdy ZD
jest wystawione w `szt`, a jednostką podstawową kartoteki jest `kg`):
- Relacja przelicznika ma postać `unit_qty` jednostek `unit` = `base_qty` jednostek `base_unit`
  (np. `1 szt = 25 kg` → `unit_qty: "1"`, `base_qty: "25"`, `to_base_factor: "25"`;
  `1000 g = 1 kg` → `unit_qty: "1000"`, `base_qty: "1"`, `to_base_factor: "0.001"`).
- `qty_w_jednostce_podstawowej = qty_w_unit * to_base_factor` (dla dokładności ułamków
  okresowych preferuj `qty_w_unit * base_qty / unit_qty`).
- `conversion_source` określa źródło przelicznika:
  - `base` — jednostka podstawowa kartoteki (`1:1`),
  - `item` — przelicznik zdefiniowany na kartotece (`PrzelicznikiJednostekMiarAsortymentu`,
    w tym wielopoziomowe łańcuchy np. `karton → szt → kg` oraz łańcuchy hybrydowe),
  - `global` — przelicznik ze słownika jednostek miar nexo (`PrzelicznikiJednostekMiar`,
    np. `g ↔ kg`, `t ↔ kg`),
  - `none` — jednostka przypisana do kartoteki bez zdefiniowanego przelicznika do jednostki
    podstawowej (`unit_qty`, `base_qty`, `to_base_factor` mają wartość `null`).

## 1b. Partie magazynowe — `/api/v1/nexo/lots`

```ts
interface MaterialLot {
  lot_id: Int64
  item_code: string
  item_name: string
  material_group: string | null
  item_type: string
  unit: string | null
  warehouse_code: string
  warehouse_name: string
  lot_number: string | null
  expiry_date: CalendarDate | null
  receipt_date: CalendarDate | null
  qc_status: "released" | "pending_qc" | "quarantine" | "rejected" | "receiving" | "lab" | "retention"
  qty: Decimal
  reserved_qty: Decimal
  available_qty: Decimal
  receipt_doc_type: "PZ" | "PW" | "KPZ" | "KWZ" | string | null
  receipt_doc_no: string | null
  receipt_qty: Decimal | null
  receipt_currency: string | null
  receipt_fx_rate: Decimal | null
  unit_cost: Decimal | null
  unit_cost_pln: Decimal | null
  additional_cost_pln: Decimal
  stock_value_pln: Decimal | null
  cost_corrected: boolean
  cost_doc_no: string | null
}
```

Wyłącznie otwarte partie (`qty > 0`) asortymentu magazynowego spoza kosza, liczone jako
bilans `Przychody - Rozchody` dla pary `(lot_id, warehouse_code)`. Ta sama partia
(`lot_id`) może występować w więcej niż jednym magazynie — kluczem wiersza jest
`(lot_id, warehouse_code)`.

`lot_number` to numer partii z nexo (`null`, gdy brak numeru). `expiry_date` to termin
ważności (`null`, gdy brak). `receipt_date` to najwcześniejsza data przyjęcia tej partii
na dany magazyn. `qty` to stan fizyczny partii, `reserved_qty` rezerwacje dostawowe na
partii, a `available_qty` ilość dostępna po rezerwacjach. `qc_status` wynika z magazynu:
`MKJ` -> `pending_qc`, `KWR` -> `quarantine`, `MGO` -> `rejected`, `MP` -> `receiving`,
`MLB` -> `lab`, `MPRZ` -> `retention`, pozostałe magazyny (m.in. `MGS`, `MGP`, `MWG`,
`ECOM`) -> `released`.

Pola kosztowe pochodzą z powiązanego z partią przyjęcia (`Partie.Przyjecie_Id` →
`Przyjecia` → aktualny wpis `KosztyZakupu` o najwyższym `Lp` + suma `KosztyDodatkowe`):
- `receipt_doc_type` i `receipt_doc_no` wskazują dokument pierwotnego przyjęcia partii
  (np. `PZ`, `PW`, `KPZ`, `KWZ`), a `receipt_qty` pierwotną ilość tego przyjęcia w jednostce
  podstawowej (`unit`).
- `receipt_currency` i `receipt_fx_rate` to waluta i kurs aktualnego kosztu zakupu partii
  (`"1"` dla `PLN`).
- `unit_cost` to jednostkowy koszt zakupu w walucie `receipt_currency`, `additional_cost_pln`
  suma kosztów dodatkowych KKD w PLN dla przyjęcia (`"0"`, gdy brak), a `unit_cost_pln`
  jednostkowy koszt magazynowy partii w PLN (z uwzględnieniem kursu i kosztów dodatkowych).
- `stock_value_pln` to bieżąca wycena magazynowa otwartego stanu partii w danym magazynie
  w PLN (`qty * unit_cost_pln`, zaokrąglona do 2 miejsc po przecinku).
- `cost_corrected` wynosi `true`, gdy pierwotny koszt przyjęcia został zaktualizowany
  późniejszym dokumentem (`FZ`, `KPZ` lub `KFZ`), a `cost_doc_no` zawiera numer tego
  ostatniego dokumentu korygującego koszt (`null`, gdy obowiązuje koszt pierwotny).

## 1c. Partie i stany magazynowe WMS — `/api/v1/wms/lots`

```ts
interface WMSLot {
  batch_id: Int64
  item_code: string
  item_name: string
  material_group: string | null
  item_type: string | null
  unit: string | null
  warehouse_code: string
  warehouse_name: string
  lot_number: string | null
  expiry_date: CalendarDate | null
  qc_status: "released" | "pending_qc" | "quarantine" | "rejected" | "receiving" | "lab" | "retention"
  qty: Decimal
  reserved_qty: Decimal
  available_qty: Decimal
  location_count: Int64
  locations: string | null
  has_blocked_location: boolean
}
```

Wyłącznie dodatnie stany (`qty > 0`) nieusuniętych kartotek (`products_products.IsDeleted = 0`)
w przypisanych magazynach Asiston WMS (`products_localizations` z wykluczeniem stref
wyłączonych `warehouse_zones.IsExcluded = 1`, m.in. mobilnych lokalizacji użytkowników bez
magazynu). Wiersze są zagregowane do poziomu `(item_code, warehouse_code, batch_id)` —
symetrycznie do `/api/v1/nexo/lots` — dzięki czemu MRP może bezpośrednio porównywać stany
i wykrywać rozjazdy WMS ↔ ERP po kluczu `(item_code, warehouse_code, lot_number)`.

- `batch_id` to wewnętrzne ID partii w Asiston (`warehouse_batches.Id`, niezależne od
  `lot_id` z nexo). `lot_number` zwraca rzeczywisty numer partii z `warehouse_batches.Number`
  (po przycięciu spacji; w tym partie domyślne takie jak `GUSVNMW`, które w ten sam sposób
  występują w Informatorze WMS i w nexo; `null` wyłącznie gdy numer jest pusty).
- `unit` to jednostka podstawowa produktu w Asiston (`products_measure_units.IsBase = 1`).
- `qc_status` jest wyznaczany z `warehouse_code` według identycznego mapowania jak
  w `/api/v1/nexo/lots`.
- `qty` to suma stanu fizycznego partii ze wszystkich lokalizacji w danym magazynie,
  `reserved_qty` to suma rezerwacji (`products_localizations_reservations`), a
  `available_qty` to ilość dostępna po odjęciu rezerwacji (nie mniejsza niż `"0"`).
- `location_count` oznacza liczbę różnych lokalizacji magazynowych z tą partią,
  `locations` zawiera posortowaną listę kodów lokalizacji rozdzieloną przecinkiem
  i spacją (np. `"A00-01-0-01, C01-00-2-01"`, lub `null` przy braku kodów), a
  `has_blocked_location` wynosi `true`, gdy co najmniej jedna z tych lokalizacji ma flagę
  blokady (`IsBlocked` lub `IsBlockedByInventory`).

## 1d. Ruchy magazynowe WMS — `/api/v1/wms/movements`

Pełna historia zakończonych ruchów magazynowych partii z Asiston WMS
(`documents_packed_positions` dla dokumentów o statusie `end`), posortowana malejąco po
`(movement_date_utc, movement_id)`. Kluczem unikalnym wiersza jest `movement_id`
(`documents_packed_positions.Id`).

```ts
interface WMSMovement {
  movement_id: Int64
  movement_date_utc: Timestamp
  direction: "in" | "out" | "transfer"
  movement_type:
    | "receipt"
    | "direct_receipt"
    | "internal_receipt"
    | "return"
    | "issue"
    | "direct_issue"
    | "internal_issue"
    | "production_issue"
    | "production_receipt"
    | "transfer"
    | "transfer_order"
    | "staging_collect"
    | "staging_putaway"
    | string
  wms_module: string
  document_id: Int64
  wms_doc_no: string
  base_doc_no: string | null
  reference_no: string | null
  erp_doc_no: string | null
  production_order_no: string | null
  item_code: string
  item_name: string
  material_group: string | null
  item_type: string | null
  unit: string
  batch_id: Int64
  lot_number: string | null
  expiry_date: CalendarDate | null
  qty: Decimal
  from_warehouse_code: string | null
  from_warehouse_name: string | null
  from_location: string | null
  from_qc_status: "released" | "pending_qc" | "quarantine" | "rejected" | "receiving" | "lab" | "retention" | null
  to_warehouse_code: string | null
  to_warehouse_name: string | null
  to_location: string | null
  to_qc_status: "released" | "pending_qc" | "quarantine" | "rejected" | "receiving" | "lab" | "retention" | null
  is_cross_warehouse: boolean
  contractor_code: string | null
  contractor_name: string | null
  contractor_nip: string | null
}
```

Opcjonalne parametry zapytania (wszystkie można łączyć; przy ich braku zwracany jest cały zbiór):
- `from=YYYY-MM-DD` — dolna granica daty ruchu w UTC (włącznie: `movement_date_utc >= YYYY-MM-DDT00:00:00Z`),
- `to=YYYY-MM-DD` — górna granica daty ruchu w UTC (włącznie: cały dzień `YYYY-MM-DD`),
- `include_staging=true|false` — domyślnie `false`; pomija pośrednie kroki kompletacji przez mobilny
  koszyk operatora (`collecting` → `staging_collect`, `internal_transfer` → `staging_putaway`),
  które poprzedzają finalne wydanie `packing` (`issue`). Ustawienie `include_staging=true` dołącza również te kroki.
- Niepoprawny format daty, `to < from`, powtórzony parametr lub wartość spoza `true|false` zwraca HTTP `400 {"error":"invalid_parameter"}`.

Znaczenie pól i powiązania w traceability:
- `direction` i `movement_type`:
  - `in`: `receipt` (przyjęcie zewnętrzne `ZD → PZ`, dostawca w `contractor_*`), `direct_receipt` (`PWW → PW`), `internal_receipt` (`INT_R`, m.in. inwentaryzacje `INV` w `reference_no`), `return` (zwrot `ZW`, klient w `contractor_*`), `production_receipt` (przyjęcie z produkcji MES `PW`),
  - `out`: `issue` (wysyłka `W_P`, bazowe `ZK` w `base_doc_no`, `WZ`/`FS`/`PA` w `erp_doc_no`, klient w `contractor_*`), `direct_issue` (`RWW → RW`/`WZ`), `internal_issue` (`INT_I`), `production_issue` (wydanie na produkcję MES `RW`),
  - `transfer`: `transfer` (`QZZL`), `transfer_order` (`ZZL`) — z `is_cross_warehouse: true`, gdy zmienia się magazyn (np. zwolnienie QC `MP → MKJ → MGS`, transfer na produkcję `MGS → MGP`, przekazanie wyrobów `MGP → MWG`/`ECOM`, wraz z `MW`/`MP` w `erp_doc_no`), oraz `staging_collect` / `staging_putaway` przy `?include_staging=true`.
- `production_order_no` wskazuje numer zlecenia produkcyjnego dla ruchów MES (`production_issue`, `production_receipt`) i pozwala łączyć je z `/api/v1/production-orders/traceability`.
- `from_qc_status` i `to_qc_status` wyznaczane są z kodów magazynów według tego samego mapowania co w `/api/v1/wms/lots` (`null`, gdy brak magazynu po danej stronie ruchu).

## 2. Zamówienia do dostawców — `/api/v1/nexo/purchase-orders`

```ts
interface PurchaseOrderLine {
  order_no: string
  status: string | null
  flag: string | null
  delivery_status: "open" | "partial" | "received" | "closed" | "cancelled"
  supplier: string | null
  supplier_nip: string | null
  order_date: CalendarDate | null
  order_due_date: CalendarDate | null
  expected_delivery_date: CalendarDate | null
  warehouse_code: string | null
  line_no: Int64
  item_code: string
  item_name: string
  unit: string | null
  qty: Decimal
  base_qty: Decimal | null
  received_qty: Decimal
  remaining_qty: Decimal
  net_price: Decimal | null
  net_amount: Decimal | null
  gross_amount: Decimal | null
  currency: string | null
  notes: string | null
  pz_qty: Decimal
  pz_count: Int64
  pz_numbers: string | null
  last_receipt_date: CalendarDate | null
  invoiced_qty: Decimal
  invoiced_net_amount: Decimal | null
  invoiced_gross_amount: Decimal | null
  invoiced_currency: string | null
  invoiced_net_amount_pln: Decimal | null
  invoiced_gross_amount_pln: Decimal | null
  fz_count: Int64
  fz_numbers: string | null
  fz_external_numbers: string | null
  kpz_count: Int64
  kpz_numbers: string | null
  kpz_qty_diff: Decimal
  last_kpz_date: CalendarDate | null
  kfz_count: Int64
  kfz_numbers: string | null
  kfz_external_numbers: string | null
  last_kfz_date: CalendarDate | null
  kfz_qty_diff: Decimal
  kfz_net_amount_diff: Decimal | null
  kfz_gross_amount_diff: Decimal | null
  kfz_net_amount_pln_diff: Decimal | null
  kfz_gross_amount_pln_diff: Decimal | null
}
```

Wszystkie nieusunięte ZD, bez filtra statusu (jeden wiersz na pozycję ZD).
`supplier` to dostawca z dokumentu (nazwa firmy lub nazwa skrócona), a nie domyślny
dostawca kartoteki. `order_date` może być `null`. `expected_delivery_date` zawiera
już termin pozycji lub, gdy go brak, termin dokumentu (`order_due_date`); brak obu
oznacza `null`.

`status` to status dokumentu w nexo (`Do realizacji`, `Zrealizowane`, `Anulowane`),
a `flag` to flaga własna dokumentu (m.in. statusy WMS: `Przyjecie ZD (WMS)`,
`W trakcie przyjmowania (WMS)`, `Zakonczone (WMS)`, `Przerwane (WMS)`).
`delivery_status` wyznacza jednoznaczny status dostawy dla pozycji:
- `cancelled` — ZD ma status `Anulowane`,
- `received` — pozycja została w całości przyjęta na PZ (`received_qty >= qty` przy `qty > 0`), nawet jeśli cały dokument ZD nadal ma nagłówkowy status `Do realizacji`,
- `closed` — ZD ma status `Zrealizowane` bez pełnego pokrycia na PZ (zamknięte),
- `partial` — pozycja otwartego ZD ma częściowe przyjęcie PZ (`0 < received_qty < qty`),
- `open` — pozycja otwartego ZD bez przyjęcia PZ (`received_qty = 0`; flaga WMS jest wystawiana niezależnie w polu `flag`).

Do prognozy dostaw w drodze wliczaj wyłącznie pozycje o `delivery_status` równym
`open` lub `partial` (z uwzględnieniem `flag` wg polityki MRP) i ilością `remaining_qty`.

`qty` to ilość zamówiona, `received_qty` ilość zrealizowana na nieusuniętych PZ
(ograniczana przez nexo do ilości z ZD przy nadwyżkach), `remaining_qty` ich różnica
w jednostce pozycji (`unit`), a `base_qty` zamówiona ilość w jednostce podstawowej.
`pz_qty` to suma rzeczywistych ilości przyjętych na powiązanych PZ (uwzględnia nadwyżki
ponad `qty`), `pz_count` liczba powiązanych dokumentów PZ, `pz_numbers` ich numery
(separator `; `), a `last_receipt_date` data ostatniego PZ.
`net_price`, `net_amount` i `gross_amount` pochodzą z pozycji ZD w walucie `currency`.

Dane faktur zakupu (FZ) są agregowane przez łańcuch `ZD → PZ (→ KPZ*) → FZ`
(uwzględniając faktury wystawione zarówno bezpośrednio do PZ, jak i po wcześniejszej
korekcie KPZ):
`invoiced_qty` to suma ilości z powiązanych pozycji FZ, `invoiced_net_amount`
i `invoiced_gross_amount` to sumy w walucie faktury (`invoiced_currency`),
`invoiced_net_amount_pln` i `invoiced_gross_amount_pln` to kwoty przeliczone na PLN
według kursu dokumentu FZ, `fz_count` liczba powiązanych dokumentów FZ, `fz_numbers`
ich numery wewnętrzne, a `fz_external_numbers` numery obce (dostawcy).
Gdy pozycja nie ma powiązanej FZ, pola kwot i numerów FZ są `null`, a `invoiced_qty: "0"`
i `fz_count: 0`.

Pola `kpz_*` i `kfz_*` podsumowują nieusunięte korekty powiązane z pozycją:
- `kpz_count`, `kpz_numbers`, `kpz_qty_diff`, `last_kpz_date` obejmują korekty KPZ
  wystawione zarówno do PZ (`PZ → KPZ*`), jak i wygenerowane automatycznie z FZ lub KFZ;
- `kfz_count`, `kfz_numbers`, `kfz_external_numbers`, `last_kfz_date`, `kfz_qty_diff`
  oraz delty kwot (`kfz_net_amount_diff`, `kfz_gross_amount_diff`,
  `kfz_net_amount_pln_diff`, `kfz_gross_amount_pln_diff`) obejmują łańcuch korekt
  `FZ → KFZ*`. Gdy brak korekt, liczniki wynoszą `0`, delty ilości `"0"`, a numery,
  daty i delty kwot `null`. Przy imporcie sprawdzaj kolizje `(order_no, line_no)`.

## 2a. Realizacje ZD → PZ → FZ — `/api/v1/nexo/purchase-orders/realizations`

```ts
interface PurchaseOrderRealization {
  order_no: string
  order_status: string | null
  order_flag: string | null
  order_date: CalendarDate | null
  supplier: string | null
  supplier_nip: string | null
  order_line_no: Int64
  item_code: string
  item_name: string
  unit: string | null
  order_qty: Decimal
  order_net_price: Decimal | null
  order_net_amount: Decimal | null
  order_currency: string | null
  pz_no: string
  pz_status: string | null
  pz_date: CalendarDate | null
  pz_warehouse_code: string | null
  pz_line_no: Int64
  realized_qty: Decimal
  pz_qty: Decimal
  pz_base_qty: Decimal | null
  fz_no: string | null
  fz_external_no: string | null
  fz_status: string | null
  fz_date: CalendarDate | null
  fz_line_no: Int64 | null
  fz_qty: Decimal | null
  fz_base_qty: Decimal | null
  fz_net_price: Decimal | null
  fz_net_amount: Decimal | null
  fz_gross_amount: Decimal | null
  fz_currency: string | null
  fz_fx_rate: Decimal | null
  fz_net_amount_pln: Decimal | null
  fz_gross_amount_pln: Decimal | null
  kpz_count: Int64
  kpz_numbers: string | null
  last_kpz_date: CalendarDate | null
  kpz_qty_diff: Decimal
  effective_pz_qty: Decimal
  kfz_count: Int64
  kfz_numbers: string | null
  kfz_external_numbers: string | null
  last_kfz_date: CalendarDate | null
  kfz_qty_diff: Decimal
  kfz_net_amount_diff: Decimal | null
  kfz_gross_amount_diff: Decimal | null
  kfz_net_amount_pln_diff: Decimal | null
  kfz_gross_amount_pln_diff: Decimal | null
  effective_fz_qty: Decimal | null
  effective_fz_net_amount: Decimal | null
  effective_fz_gross_amount: Decimal | null
  effective_fz_net_amount_pln: Decimal | null
  effective_fz_gross_amount_pln: Decimal | null
}
```

Jeden wiersz na powiązanie `pozycja ZD → pozycja PZ (→ opcjonalna pozycja FZ, również
przez pośrednią korektę KPZ)` dla nieusuniętych dokumentów. Używaj tego zbioru, gdy
potrzebujesz rozbicia na poszczególne dokumenty PZ i FZ (np. wiele dostaw częściowych
dla jednej pozycji ZD, różne daty przyjęć, różne ceny lub numery obce faktur dostawcy).
Klucz wiersza to `(order_no, order_line_no, pz_no, pz_line_no, fz_no, fz_line_no)`.

`realized_qty` to ilość z `RealizacjePozycji` zaliczona na realizację ZD (przy nadwyżce
ograniczona do salda ZD), natomiast `pz_qty` to faktyczna ilość z pozycji dokumentu PZ.
Gdy PZ nie zostało jeszcze zafakturowane, wszystkie pola `fz_*` oraz `effective_fz_*`
mają wartość `null`. Dla waluty `PLN` pole `fz_fx_rate` wynosi `"1"`; dla walut obcych
jest to kurs z dokumentu FZ (`Kurs / LiczbaJednostek`), użyty również do wyliczenia
`fz_net_amount_pln` i `fz_gross_amount_pln`.

Pola `kpz_*` i `kfz_*` pokazują korekty przypisane do danego wiersza realizacji:
`effective_pz_qty = pz_qty + kpz_qty_diff`, a dla wierszy z fakturą pola
`effective_fz_*` zawierają ilość i kwoty faktury skorygowane o sumę powiązanych `KFZ`.

## 2a-bis. Korekty KPZ i KFZ — `/api/v1/nexo/purchase-orders/corrections`

```ts
interface PurchaseOrderCorrection {
  correction_type: "KPZ" | "KFZ"
  correction_no: string
  correction_external_no: string | null
  correction_status: string | null
  correction_date: CalendarDate | null
  supplier: string | null
  supplier_nip: string | null
  warehouse_code: string | null
  generated_from_trade_doc: boolean
  corrected_doc_type: "PZ" | "KPZ" | "FZ" | "KFZ" | null
  corrected_doc_no: string | null
  order_no: string | null
  order_line_no: Int64 | null
  pz_no: string | null
  pz_line_no: Int64 | null
  fz_no: string | null
  fz_external_no: string | null
  fz_line_no: Int64 | null
  line_no: Int64
  item_code: string | null
  item_name: string | null
  unit: string | null
  reason: string | null
  qty_before: Decimal | null
  qty_after: Decimal
  qty_diff: Decimal | null
  base_qty_after: Decimal | null
  base_qty_diff: Decimal | null
  net_price_before: Decimal | null
  net_price_after: Decimal | null
  net_price_diff: Decimal | null
  net_amount_before: Decimal | null
  net_amount_after: Decimal | null
  net_amount_diff: Decimal | null
  gross_amount_before: Decimal | null
  gross_amount_after: Decimal | null
  gross_amount_diff: Decimal | null
  currency: string | null
  fx_rate: Decimal | null
  net_amount_after_pln: Decimal | null
  net_amount_diff_pln: Decimal | null
  gross_amount_after_pln: Decimal | null
  gross_amount_diff_pln: Decimal | null
  notes: string | null
}
```

Wszystkie pozycje nieusuniętych korekt przyjęcia zewnętrznego (`KPZ`, `DokumentKPZ`)
oraz korekt faktur zakupu (`KFZ`, `DokumentKDZ`), niezależnie od tego, czy dokument
źródłowy był powiązany z ZD (obejmuje m.in. pozycje dodane na KPZ, KPZ wygenerowane
automatycznie z FZ/KFZ — `generated_from_trade_doc: true`, oraz korekty faktur
kosztowych bez kartoteki, gdzie `item_code` może być `null`). Klucz wiersza to
`(correction_type, correction_no, line_no)`.

`qty_before` / `net_amount_before` / `gross_amount_before` to wartości sprzed korekty,
`*_after` to wartości po korekcie, a `*_diff` to różnica (korekta na minus ma znak `-`).
Gdy dokument można powiązać z łańcuchem dostawy, pola `order_no`, `pz_no` i `fz_no`
wskazują odpowiednie dokumenty ZD, PZ i FZ.

## 2b. Dostawcy — `/api/v1/nexo/suppliers`

Jeden wiersz na nieusunięty podmiot z grupy Dostawcy (100000), dokumentów ZD
lub danych asortymentu dla podmiotów. Zbiór obejmuje także podmioty nieaktywne.

```ts
interface Supplier {
  supplier_id: Int64
  short_name: string
  name: string | null
  nip: string | null
  nip_eu: string | null
  eu_taxpayer: boolean
  regon: string | null
  krs: string | null
  active: boolean
  notes: string | null
  email: string | null
  emails: string | null
  phone: string | null
  phones: string | null
  website: string | null
  street: string | null
  postal_code: string | null
  city: string | null
  country: string | null
  country_code: string | null
  address_full: string | null
  groups: string | null
  tags: string | null
  flag: string | null
  delivery_quality: string | null
  avg_lead_time_days: Decimal | null
  supplied_items_count: Int64
  payment_terms_days: Int64 | null
}
```

API preferuje podstawowy kontakt i adres. Przy braku telefonu kontaktowego `phone`
pochodzi z kartoteki. `emails`, `phones`, `groups` i `tags` to teksty z separatorem `; `.
`delivery_quality` to najczęstsza ocena (przy remisie wyższa waga, potem nazwa).
`avg_lead_time_days` to średni czas dostawy, `supplied_items_count` liczy różne indeksy,
a `payment_terms_days` określa termin płatności za zakup.

## 3. Receptury — `/api/v1/bom`

```ts
interface BOMLine {
  recipe_id: Int64
  recipe_name: string | null
  revision: number
  is_last_revision: boolean
  is_default: boolean
  status: string
  approved: boolean
  archived: boolean
  deleted_at_utc: Timestamp | null
  item_code: string | null
  item_name: string | null
  base_qty: Decimal | null
  base_unit: string | null
  bom_line_id: Int64
  operation_id: Int64
  output_bom_line_id: Int64 | null
  component_type: "Material" | "SemiFinishedProduct"
  component_code: string | null
  component_name: string | null
  qty: Decimal
  unit: string | null
  qty_type: string
}
```

Grupuj po `recipe_id`, zachowując `bom_line_id` każdej pozycji. `item_code` to produkt
receptury, `component_code` to składnik. Powtórzony składnik może dotyczyć innej
operacji. `output_bom_line_id` może wskazywać wyjście nieobecne w wyniku.
`base_qty` i `base_unit` opisują recepturę, `qty`, `unit`, `qty_type` opisują składnik.

Bez parametru lub z `?default=false` API zwraca wszystkie nieusunięte rewizje mające
linie `Material` lub `SemiFinishedProduct`. `is_last_revision` nie jest filtrem.
`?default=true` zachowuje wszystkie linie receptur z `is_default: true`.
`approved` i `archived` wynikają z kodu `status` (`Approved`, `Archived`; dla `Draft`
obie flagi są fałszywe). Nie dziel przez zerowe lub brakujące `base_qty`.

## 4. Otwarte zapotrzebowanie produkcyjne — `/api/v1/production-orders`

```ts
interface ProductionDemand {
  source_type: "plan" | "order"
  order_no: string
  order_public_id: string | null
  plan_no: string | null
  order_type: string | null
  plan_public_id: string
  position_id: Int64
  status: string
  planned_start_date: CalendarDate | null
  planned_end_date: CalendarDate | null
  deadline_date: CalendarDate | null
  product_code: string | null
  product_name: string | null
  product_qty: Decimal | null
  product_unit: string | null
  batch_no: string | null
  item_code: string
  item_name: string
  unit: string
  bom_type: string
  qty: Decimal
  issued_qty: Decimal
  remaining_qty: Decimal
}
```

Endpoint łączy dwa rozłączne źródła otwartego zapotrzebowania materiałowego z Asistona:
- `source_type: "plan"` — otwarte pozycje planów produkcyjnych (`production_plans` +
  `production_plan_positions`), wykluczając plany usunięte i `Completed`, pozycje
  usunięte, `cancelled`, `completed` oraz pozycje już zamienione na zlecenie
  (`OrderId IS NOT NULL`), aby uniknąć podwójnego liczenia.
- `source_type: "order"` — otwarte zlecenia produkcyjne (`production_orders`),
  wykluczając zlecenia usunięte oraz statusy `finished`, `cancelled` i
  `finished_incompatible` (obejmuje m.in. `inproduction`, `new`, `draft`).

Klucz wiersza to `(source_type, position_id, item_code, unit, bom_type)`.
`order_no` to numer planu lub zlecenia produkcyjnego Asiston, niezwiązany z numerem ZD.
`plan_public_id` to publiczne ID planu lub, gdy zlecenie nie ma planu, jego `order_public_id`.
Wtedy `plan_no` jest `null`. Dla pozycji planu `order_public_id` jest `null`.
`order_type` to nazwa typu z pozycji planu lub zlecenia.
`product_code`, `product_name`, `product_qty`, `product_unit` i `batch_no` opisują
wyrób gotowy (nagłówek pozycji planu / zlecenia; `batch_no` dotyczy zleceń z przypisaną
partią końcową).

`planned_start_date` i `planned_end_date` pochodzą z planu lub zlecenia, a `deadline_date`
zawiera termin pozycji/zlecenia lub, gdy go brak, `planned_end_date`.
`item_code` to surowiec (typy `OutputProduct` i `SemiFinishedProduct` są wykluczone).
`qty` to całkowite zaplanowane zapotrzebowanie surowca (dla planów: `ilość składnika ×
ilość pozycji planu / ilość bazowa receptury`; dla zleceń: suma z `production_order_boms`).
`issued_qty` to ilość wydana/zużyta (`production_order_operation_transactions` o typie
`Materials`; `"0"` dla planów). `remaining_qty` to otwarte saldo do wydania
(`max(0, qty - issued_qty)`). **Do obliczeń MRP używaj `remaining_qty` i nie rozwijaj
tego zapotrzebowania ponownie przez BOM.** Decyzję, czy wliczać zlecenia `draft`
lub wybrane plany (np. plany horyzontalne 3-miesięczne), podejmuje aplikacja MRP na
podstawie `source_type`, `status` i `order_no`.

## 5. Statusy ZLP — `/api/v1/production-orders/statuses`

Pełna lista nieusuniętych zleceń, również anulowanych i zakończonych, malejąco po
`order_id`. Łącz z zapotrzebowaniem po `order_public_id` dla `source_type: "order"`.
Bez planu oba pola planu mają wartość `null`. Wyrób i partia dotyczą pierwszej
nieusuniętej pozycji wyrobu według ID. `updated_at_utc` to czas modyfikacji lub utworzenia zlecenia.

```ts
interface ProductionOrderStatus {
  order_id: Int64
  order_public_id: string
  order_no: string
  plan_no: string | null
  plan_public_id: string | null
  order_type: string | null
  status: string
  planned_start_date: CalendarDate | null
  planned_end_date: CalendarDate | null
  deadline_date: CalendarDate | null
  actual_start_date: Timestamp | null
  actual_end_date: Timestamp | null
  product_code: string | null
  product_name: string | null
  product_qty: Decimal | null
  product_unit: string | null
  batch_no: string | null
  updated_at_utc: Timestamp
}
```

## 5a. Traceability produkcji (WMS/MES) — `/api/v1/production-orders/traceability`

Pełna genealogia partii w produkcji z Asiston WMS/MES: łączy zużycie partii surowców
i półproduktów (`direction: "input"`) oraz wyprodukowane partie półproduktów i wyrobów
gotowych (`direction: "output"`) w poszczególnych operacjach zleceń produkcyjnych.
Kluczem wiersza jest `(transaction_id, batch_id)` (pozycje tej samej partii z wielu
nośników w obrębie jednej transakcji są zsumowane w `qty`; w rzadkich przypadkach braku
zapisanej partii na transakcji `batch_id` ma wartość `null`).

```ts
interface ProductionOrderTraceability {
  order_id: Int64
  order_public_id: string
  order_no: string
  plan_no: string | null
  order_type: string | null
  order_status: string
  order_start_date: Timestamp | null
  order_end_date: Timestamp | null
  final_product_code: string | null
  final_product_name: string | null
  final_product_qty: Decimal | null
  final_product_unit: string | null
  final_batch_id: Int64 | null
  final_batch_no: string | null
  order_operation_id: Int64
  operation_sequence: string
  operation_code: string
  operation_name: string
  operation_status: string
  operation_start_date: Timestamp | null
  operation_end_date: Timestamp | null
  transaction_id: Int64
  transaction_date_utc: Timestamp
  direction: "input" | "output"
  movement_type: "material" | "semi_finished" | "product"
  is_final_product: boolean
  bom_id: Int64 | null
  output_bom_id: Int64 | null
  planned_qty: Decimal | null
  item_code: string
  item_name: string
  material_group: string | null
  item_type: string | null
  unit: string
  batch_id: Int64 | null
  lot_number: string | null
  expiry_date: CalendarDate | null
  qty: Decimal
  warehouse_code: string | null
  warehouse_name: string | null
  settlement_sequence: Int64 | null
  is_settled: boolean
  without_document: boolean
  wms_doc_no: string | null
  erp_doc_no: string | null
  output_item_code: string | null
  output_item_name: string | null
  output_batch_id: Int64 | null
  output_lot_number: string | null
  output_expiry_date: CalendarDate | null
}
```

Zakres danych i reguły filtrowania:
- Obejmuje nieusunięte zlecenia (`production_orders.DateDeletedUtc IS NULL`) i wyłącznie
  rzeczywiste transakcje produkcyjne (`Materials` → `direction: "input"`, `movement_type: "material"`;
  `SemiFinishedProducts` → `direction: "input"`, `movement_type: "semi_finished"`;
  `Products` → `direction: "output"`, `movement_type: "product"`). Wewnętrzne transfery
  magazynowe (`MaterialsTransfer`, `SemiFinishedProductsTransfer` — dokumenty `ZZL`/`QZZL`)
  są wykluczone, aby nie dublować wydań.
- Zwracane są zlecenia `finished`, `inproduction` oraz zlecenia `cancelled` **wyłącznie**
  dla transakcji mających zakończony dokument rozliczeniowy WMS (`is_settled: true`,
  `wms_doc_no != null`). Anulowane skany bez dokumentu WMS są odfiltrowane, ponieważ
  te partie wracają na stan i mogą zostać zużyte na kolejnym zleceniu.
- Dla zleceń `inproduction` w toku operacji (`operation_status: "ongoing"`) skany
  niezamkniętej jeszcze operacji mają `is_settled: false`, `wms_doc_no: null`, `erp_doc_no: null`.

Budowanie łańcucha traceability w MRP:
- **1-hop (bez self-joinu)**: dla każdego wiersza `direction: "input"` pola
  `output_item_code`, `output_item_name`, `output_batch_id`, `output_lot_number` i
  `output_expiry_date` wskazują produkt i partię wyprodukowaną przez tę samą operację
  (`output_bom_id` → wyjście `Products` o tym samym `bom_id`), a `final_product_*`
  i `final_batch_*` wskazują wyrób gotowy i partię końcową całego zlecenia
  (z uzupełnieniem z rzeczywistego wyjścia `Products`, gdy nagłówek zlecenia nie miał
  przypisanej partii końcowej).
- **Wieloetapowe (graf partii między operacjami i zleceniami)**: łącz wiersze
  `direction: "output"` (`batch_id` lub `(item_code, lot_number)`) z wierszami
  `direction: "input"` o `movement_type: "semi_finished"` (półprodukt wyprodukowany
  w operacji `0010` lub na wcześniejszym zleceniu może zostać zużyty w operacji `0030`
  tego samego lub późniejszego zlecenia).
- `is_final_product` wynosi `true` dla wierszy `direction: "output"`, których produkt
  jest wyrobem gotowym zlecenia, oraz `false` dla wyjść półproduktowych i wszystkich wejść.
- `erp_doc_no` zawiera powiązany numer dokumentu z nexo (z `documents_realizing_documents`):
  `RW ...` dla wierszy `direction: "input"` i `PW ...` dla wierszy `direction: "output"`
  (przy wielu dokumentach rozdzielone `; `, lub `null` gdy brak powiązanego dokumentu ERP).
- `planned_qty` to planowana ilość z linii BOM zlecenia (`production_order_boms.Quantity`)
  dla całej linii `bom_id` — przy zużyciu wielu partii dla jednego `bom_id` nie sumuj
  `planned_qty` wielokrotnie.

## 6. Tworzenie dokumentu MP (+ powiązanego MM) — `POST /api/v1/nexo/inter-warehouse-receipts`

Mostek udostępnia bezpieczny zapis dokumentów **Przyjęcia międzymagazynowego (`MP`)**
wraz ze sparowanym **Wydaniem międzymagazynowym (`MM`)** w Subiekt nexo PRO poprzez
wewnętrzną bramę Sfery. Klient MRP używa tego samego adresu bazowego i tokenu
`Authorization: Bearer <ERP_API_TOKEN>` — mostek po stronie serwera dodaje klucz
`X-Api-Key` i przekazuje wywołanie do bramy Sfery.

W przeciwieństwie do tras odczytowych `GET`, trasy operacyjne MP zwracają pojedynczy
obiekt zasobu (bez koperty `{source, fetched_at, count, data}`), zachowując konwencję
`snake_case`, `Decimal` jako string w odpowiedzi oraz `null` dla brakujących wartości.

### Nagłówki HTTP

- `Authorization: Bearer <ERP_API_TOKEN>` — **wymagany**.
- `Content-Type: application/json` — **wymagany** dla `POST`.
- `Idempotency-Key: <klucz>` — **wymagany** dla `POST`, format `^[A-Za-z0-9_.:-]{1,128}$`
  (z wyłączeniem `"."` i `".."`), np. `mrp-mp-12345`. Przy ponowieniach dla tej samej
  operacji w MRP **musi** pozostać identyczny.
- `X-Correlation-Id: <id>` — opcjonalny, zalecany (format `^[A-Za-z0-9_.:-]{1,128}$`);
  przekazywany do bramy Sfery i zwracany w nagłówku odpowiedzi.

> **Ważne:** nieznane pola JSON są odrzucane kodem `400 Bad Request`.
> Rekomendowany timeout klienta HTTP: `60–180 s` (zapisy w Sferze nexo są kolejkowane jednowątkowo).

### Żądanie (`POST /api/v1/nexo/inter-warehouse-receipts`)

```ts
interface CreateInterWarehouseReceiptRequest {
  source_warehouse_symbol: string
  destination_warehouse_symbol: string
  items: InterWarehouseReceiptItemRequest[] // 1..500 pozycji
  document_date?: string | null             // YYYY-MM-DD
  external_reference?: string | null        // max 100 znaków
  notes?: string | null                     // max 2000 znaków
  category_name?: string | null             // max 100 znaków
  status?: "received" | "issued" | "reserved" | "partially_reserved" | "deferred" | null
  subtitle?: string | null                  // max 200 znaków
}

interface InterWarehouseReceiptItemRequest {
  symbol?: string | null                    // kod kartoteki (item_code z /api/v1/nexo/items)
  asortyment_id?: Int64 | null              // > 0; dokładnie jedno z symbol albo asortyment_id
  quantity: Decimal | number                // > 0 (akceptuje string Decimal, np. "10.5", lub liczbę JSON)
  unit_symbol?: string | null
  description?: string | null
  batches?: InterWarehouseReceiptBatchRequest[] | null
}

interface InterWarehouseReceiptBatchRequest {
  delivery_code: string
  quantity: Decimal | number                // > 0
  expiration_date?: string | null           // YYYY-MM-DD
}
```

Zasady walidacji pól:
- `source_warehouse_symbol` i `destination_warehouse_symbol` — wymagane, niepuste; muszą być różne (ten sam magazyn daje `422` `same_warehouse`).
- `items` — wymagane, od `1` do `500` pozycji:
  - dokładnie **jedno** z `symbol` albo `asortyment_id` (`> 0`), nigdy oba naraz ani żadne,
  - `quantity` > `0` (wysyłane do Sfery z pełną precyzją dziesiętną bez konwersji `float`),
  - `batches` — opcjonalne; pominięcie lub `null` oznacza automatyczny dobór partii FIFO/FEFO w nexo; jeśli podane jako tablica, musi być niepusta, bez duplikatów `(delivery_code, expiration_date)` na danej pozycji, a **dokładna suma `batches[].quantity` musi równać się `quantity` pozycji**.
- `status` — opcjonalny (`received` = przyjęcie na docelowym + wydanie na źródłowym; `issued` = tylko wydanie na źródłowym; `reserved` = rezerwacja dostaw na źródłowym; `partially_reserved` = częściowa rezerwacja dostaw na źródłowym; `deferred` = odłożony, bez skutku magazynowego; pominięcie/`null` = domyślny status `MP` z konfiguracji nexo).

### Odpowiedź `201 Created`

```ts
interface InterWarehouseReceipt {
  nexo_id: Int64
  document_number: string
  linked_mm_nexo_id: Int64 | null
  linked_mm_document_number: string | null
  source_warehouse_symbol: string
  destination_warehouse_symbol: string
  status: string
  net_total: Decimal | null
  gross_total: Decimal | null
  currency: string | null
  document_date: string | null              // YYYY-MM-DD
}
```

### Status operacji — `GET /api/v1/nexo/inter-warehouse-receipts/operations/{idempotencyKey}`

Służy do bezpiecznej weryfikacji wyniku operacji po timeoutcie (`504`), błędzie `503`
lub konflikcie `409` (`pending` / `uncertain`).

Odpowiedź `200 OK`:

```ts
interface InterWarehouseReceiptOperation {
  status: "pending" | "created" | "not_created" | "uncertain"
  nexo_id: Int64 | null
  document_number: string | null
  linked_mm_nexo_id: Int64 | null
  linked_mm_document_number: string | null
  error: string | Record<string, unknown> | null
  errors: unknown[]
}
```

Jeśli operacja dla podanego klucza nie została zarejestrowana, API zwraca `404 Not Found`.

### Błędy i zasady ponawiania (trasy MP)

Wszystkie odpowiedzi błędów zawierają pole `error` (string) oraz — jeśli brama Sfery
zwróciła dodatkowe metadane (np. `retryable`, `errors`, `message`) — przekazują je
w pełnym zakresie po konwersji kluczy na `snake_case`.

| HTTP | `error` / znaczenie | Reakcja klienta MRP |
|---|---|---|
| `201` | Utworzono dokument (lub wynik z cache idempotencji) | Zapisz `nexo_id`, `document_number`, `linked_mm_nexo_id`, `linked_mm_document_number`. |
| `400` | `invalid_idempotency_key`, `invalid_correlation_id`, `invalid_request`, `validation_error` (nieznane pole JSON lub błąd walidacji payloadu) | Nie ponawiaj automatycznie — popraw żądanie na podstawie `errors[]` / `message`. |
| `401` | `unauthorized` | Błędny `ERP_API_TOKEN` po stronie klienta MRP. |
| `404` | `not_found` / `operation_not_found` (na `GET .../operations/{key}`) | Operacja nie została zarejestrowana w bramie Sfery — można bezpiecznie ponowić `POST` z tym samym `Idempotency-Key`. |
| `409` | `payload_mismatch` / `pending` / `uncertain` | Dla `pending` odpytaj `GET .../operations/{key}`; dla `uncertain` **nie wysyłaj nowego klucza** bez ręcznej weryfikacji w nexo. |
| `413` | `request_too_large` | Payload przekroczył limit 2 MiB — podziel dokument na mniejsze partie. |
| `422` (`retryable: true`) | `insufficient_stock` lub `batch_not_found` | Klucz idempotencji został zwolniony — można ponowić z tym samym `Idempotency-Key` po uzupełnieniu stanu/partii. |
| `422` (`retryable: false`) | `unknown_warehouse`, `same_warehouse`, `unknown_category`, `unknown_assortment`, `unknown_unit`, `batch_allocation_not_allowed`, `validation` | Błąd trwały — wyświetl `errors[]` użytkownikowi i popraw dane. |
| `429` | `rate_limited` / przekroczono limit zapytań/min | Odczekaj liczbę sekund z nagłówka `Retry-After` i ponów z tym samym `Idempotency-Key`. |
| `502` | `nexo_writer_auth_error` / `nexo_writer_invalid_response` | Błąd konfiguracji klucza `NEXO_WRITER_API_KEY`, allowlisty IP lub odpowiedzi bramy Sfery po stronie serwera mostka. |
| `503` | `nexo_writer_not_configured` (brak `NEXO_WRITER_*` w `.env`) lub błąd techniczny `NexoWriter`/Sfery (`nexo_writer_unavailable` itp.) | Dla `nexo_writer_not_configured` skonfiguruj `.env` na serwerze; w pozostałych przypadkach sprawdź `GET .../operations/{key}`. |
| `504` | `nexo_writer_timeout` | Przekroczony timeout zapisu — **zawsze** sprawdź `GET .../operations/{key}` przed ewentualnym ponowieniem (`404` → ponów, `created` → zapisz wynik, `uncertain` → weryfikacja ręczna w nexo). |

## Błędy (trasy odczytowe GET)

API odpowiada np. `{"error":"database_error"}`. Pośrednik HTTP może zwrócić
inny format, np. HTML. Sprawdź status i typ odpowiedzi przed parsowaniem.

| HTTP | `error` | Reakcja klienta |
|---|---|---|
| 400 | `invalid_parameter` | Sprawdź parametry zapytania: dla `/api/v1/bom` podaj `default` raz jako `true`/`false`; dla `/api/v1/wms/movements` podaj `from`/`to` w formacie `YYYY-MM-DD` (`from <= to`) oraz `include_staging` jako `true`/`false`. |
| 401 | `unauthorized` | Sprawdź sekret i nagłówek Bearer. Nie ponawiaj automatycznie. |
| 404 / 405 | `not_found` / `method_not_allowed` | Sprawdź trasę i metodę GET. |
| 500 | `internal_error` | Zgłoś błąd odpowiedzi API. |
| 502 / 504 | `database_error` / `query_timeout` | Przerwij import; dopuszczalne ograniczone ponowienia z opóźnieniem. |

Domyślny limit zapytania w API to 180 s. Ustaw konfigurowalny limit klienta
z zapasem na transfer i uwzględnij niezależny limit pośrednika HTTP.

## Zalecenia dla implementacji „Import ERP” w MRP

1. Użyj tego samego zadania backendowego dla przycisku i harmonogramu. Zablokuj
   równoległe uruchomienie tego samego importu. Ogranicz ręczne uruchamianie
   do uprawnionych użytkowników MRP.
2. Pobierz wymagane zbiory do obszaru tymczasowego. Dla każdego sprawdź HTTP 200,
   właściwe `source`, poprawność `fetched_at`, tablicę `data`, `count === data.length`
   i wymagane typy. Dopuszczaj dodatkowe pola. Nie zamieniaj błędu na pusty zbiór.
3. Powiąż symbol surowca Asiston z `item_code` nexo tylko przy jednoznacznym
   dopasowaniu i zgodnych jednostkach. Raportuj brakujące symbole, konflikty
   i nieznane przeliczniki. Nie dopasowuj automatycznie po nazwie.
4. Publikuj kompletny import atomowo. Przy błędzie zachowaj ostatni poprawny
   zestaw. Nie kasuj danych na podstawie nieoczekiwanie pustej odpowiedzi bez
   potwierdzenia. Ponowny import ma zastępować poprzednie dane ERP bez duplikatów
   i bez nadpisywania ręcznych ustawień MRP.
5. W UI pokaż wynik każdego zbioru, liczbę wierszy, czas pobrania, ostatni udany
   import i błędy. Loguj metadane, nie nagłówki ani pełne odpowiedzi.

**Testy odbiorowe:** ten sam import dwukrotnie bez duplikatów; jeden symbol
w dwóch magazynach; brak magazynu; `"0"` kontra `null`; ZD bez daty i z częściową
dostawą; niezatwierdzony BOM; poprawna precyzja dziesiętna; błąd 401/502/504,
niezgodny `count` lub HTML zamiast JSON bez utraty poprzednich danych.
