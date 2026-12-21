# Import ERP w aplikacji MRP — kontrakt API v1

Cel: zaimplementować w MRP ręczny i cykliczny odczyt siedmiu zbiorów z InsERT nexo
i Asiston. API jest bezstanowe i tylko do odczytu. Nie zapisuje danych do MRP,
nie uruchamia harmonogramu i nie wymaga od klienta dostępu do MSSQL.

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
| `/api/v1/nexo/lots` | `nexo` | Otwarta partia magazynowa (`qty > 0`) z terminem ważności i statusem QC |
| `/api/v1/nexo/purchase-orders` | `nexo` | Pozycja zamówienia do dostawcy (ZD) |
| `/api/v1/nexo/suppliers` | `nexo` | Dostawca z kontaktami, adresem i segmentacją |
| `/api/v1/bom` | `wms` | Składnik nieusuniętej receptury; `?default=true` ogranicza wynik do domyślnych |
| `/api/v1/production-orders/statuses` | `wms` | Nagłówek nieusuniętego zlecenia, również zakończonego |
| `/api/v1/production-orders` | `wms` | Zapotrzebowanie materiałowe otwartej pozycji planu lub zlecenia produkcyjnego |

`GET /health` bez tokenu zwraca `200 {"status":"ok"}`. Sprawdza proces, nie bazy ani autoryzację.
**Pomiń `/api/v1/wms/stock`**: to niegotowa trasa zwracająca pustą tablicę.
Źródłem stanów i partii magazynowych są trasy nexo (`/api/v1/nexo/items` i `/api/v1/nexo/lots`),
których magazyny odpowiadają 1:1 magazynom Asiston WMS.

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

`qty` to stan fizyczny w magazynie (`IloscDostepna + IloscZadysponowana` z `StanyMagazynowe`),
`reserved_qty` to suma rezerwacji ilościowych i dostawowych, a `available_qty` to ilość
dostępna po odjęciu rezerwacji (nie mniejsza niż `"0"`). Nie odejmuj rezerwacji drugi raz
od `available_qty`. `max_qty` to stan optymalny nexo.
`lead_time_days` pochodzi z kartoteki, a `supplier_avg_lead_time_days` od dostawcy
podstawowego. `supplier_price` jest ceną deklarowaną przez dostawcę, `net_price`
i `gross_price` pochodzą z cennika bazowego z preferencją jednostki podstawowej.
API nie zwraca waluty.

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

## 2. Zamówienia do dostawców — `/api/v1/nexo/purchase-orders`

```ts
interface PurchaseOrderLine {
  order_no: string
  status: string | null
  supplier: string | null
  supplier_nip: string | null
  order_date: CalendarDate | null
  order_due_date: CalendarDate | null
  expected_delivery_date: CalendarDate | null
  warehouse_code: string | null
  line_no: Int64
  item_code: string
  item_name: string
  qty: Decimal
  base_qty: Decimal | null
  received_qty: Decimal
  remaining_qty: Decimal
  net_price: Decimal | null
  notes: string | null
}
```

Wszystkie nieusunięte ZD, bez filtra statusu. `supplier` to dostawca z dokumentu
(nazwa firmy lub nazwa skrócona), a nie domyślny dostawca kartoteki. `order_date`
może być `null`. `expected_delivery_date` zawiera już termin pozycji lub, gdy go
brak, termin dokumentu (`order_due_date`); brak obu oznacza `null`.

`qty` to ilość zamówiona, `received_qty` zrealizowana, `remaining_qty` ich różnica
w jednostce pozycji. `base_qty` to zamówiona ilość w jednostce podstawowej.
`net_price` jest ceną netto po rabacie. API nie podaje symbolu jednostki pozycji ZD.
Nie sumuj `remaining_qty` ze stanami bez potwierdzenia zgodności jednostek.
Do prognozy dostaw uzgodnij statusy otwartych ZD; sam dodatni bilans nie dowodzi,
że dostawa nadal jest oczekiwana. Przy imporcie sprawdzaj kolizje `(order_no, line_no)`.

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

## Błędy

API odpowiada np. `{"error":"database_error"}`. Pośrednik HTTP może zwrócić
inny format, np. HTML. Sprawdź status i typ odpowiedzi przed parsowaniem.

| HTTP | `error` | Reakcja klienta |
|---|---|---|
| 400 | `invalid_parameter` | Podaj `default` tylko raz jako `true` lub `false`, albo pomiń parametr. |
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
