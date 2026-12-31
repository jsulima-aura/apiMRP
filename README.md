# Mostek MRP — InsERT nexo i WMS/MES

Bezstanowe API (Go 1.23+) do odczytu danych ERP/WMS oraz opcjonalnego tworzenia
dokumentów `MP` (+ powiązanego `MM`) w InsERT nexo przez bramę Sfery. Import ręczny i harmonogram obsługuje MRP.
Nexo korzysta z docelowych zapytań dla [kartotek](./internal/mrp/sql/items.sql),
[jednostek miar i przeliczników](./internal/mrp/sql/item_units.sql),
[partii magazynowych](./internal/mrp/sql/lots.sql), [dostawców](./internal/mrp/sql/suppliers.sql),
[zamówień do dostawców](./internal/mrp/sql/purchase_orders.sql),
[realizacji ZD → PZ → FZ](./internal/mrp/sql/purchase_order_realizations.sql)
i [korekt KPZ/KFZ](./internal/mrp/sql/purchase_order_corrections.sql).
Asiston udostępnia [BOM](./internal/mrp/sql/bom.sql), [statusy ZLP](./internal/mrp/sql/production_order_statuses.sql), [traceability produkcji](./internal/mrp/sql/production_order_traceability.sql), [otwarte zapotrzebowanie produkcyjne](./internal/mrp/sql/production_orders.sql), [otwarte partie magazynowe WMS](./internal/mrp/sql/wms_lots.sql) i [ruchy magazynowe WMS](./internal/mrp/sql/wms_movements.sql).
Tylko `/api/v1/wms/stock` nadal zwraca zero wierszy po udanym połączeniu z MSSQL.
Nie uruchamiaj importu stanów WMS przed podmianą tego zapytania.

## Konfiguracja i start

Wymagane: Docker z Compose i dostęp sieciowy kontenera do obu serwerów SQL.
W PowerShell w katalogu projektu:

```powershell
Copy-Item .env.example .env
notepad .env
```

- Ustaw `API_TOKEN` na długi losowy sekret bez spacji. Pusty token blokuje start.
  Nie dodawaj `.env` do repozytorium. `API_PORT` to port hosta (domyślnie 8002);
  proces w kontenerze zawsze nasłuchuje na 8000.
- Dla obu prefiksów `NEXO_MSSQL_` i `WMS_MSSQL_` ustaw `HOST`, `DATABASE`, `USER`
  i `PASSWORD`. Puste `PASSWORD=` jest obsługiwane. Hasła zawierające `$` lub `#`
  ujmij w pojedyncze cudzysłowy. Użyj osobnych kont z prawem **wyłącznie SELECT**
  do potrzebnych danych. API nie przyjmuje SQL od klienta.
- Instancja nazwana: `NEXO_MSSQL_HOST='192.168.1.190\INSERTNEXO'` i pusty
  `NEXO_MSSQL_PORT=`. Udostępnij SQL Server Browser (UDP 1434) i port TCP instancji.
  Alternatywnie podaj sam host bez nazwy instancji i jej stały port TCP w `PORT`.
  Dla zwykłego hosta bez portu sterownik używa domyślnie 1433.
- `ENCRYPT=disable` wyłącza szyfrowanie połączenia SQL; tylko do izolowanego LAN.
  Dostępne też `false` (szyfrowanie niewymagane) i zalecane `true` z
  `TRUST_SERVER_CERTIFICATE=false` oraz zaufanym certyfikatem serwera.
  `TRUST_SERVER_CERTIFICATE=true` pomija weryfikację certyfikatu.
- `CONNECT_TIMEOUT_SECONDS` z prefiksem danej bazy ogranicza nawiązanie połączenia.
  `QUERY_TIMEOUT_SECONDS` obejmuje cały odczyt, w tym oczekiwanie na połączenie.
  Domyślnie wszystkie trzy limity wynoszą 180 s. `TIMEZONE` ustawia lokalną
  strefę procesu (domyślnie `Europe/Warsaw`); `fetched_at` jest zawsze w UTC.
- Opcjonalna brama zapisu Sfera nexo (dokumenty `MP`/`MM`): ustaw razem
  `NEXO_WRITER_BASE_URL` (np. `http://192.168.1.190:5004`) i `NEXO_WRITER_API_KEY`
  (sekret bez białych znaków) oraz opcjonalnie `NEXO_WRITER_TIMEOUT_SECONDS`
  (domyślnie `180`). Pozostawienie obu zmiennych pustych uruchamia API wyłącznie
  w trybie odczytowym `GET`, a trasy zapisu MP zwracają `503 nexo_writer_not_configured`.

```powershell
docker compose up --build -d
docker compose ps
docker compose logs -f mrp_erp_api
```

Compose przekazuje zmienne z `.env` do procesu. Przy uruchamianiu bez Dockera
ustaw je w środowisku powłoki. Połączenia są otwierane dopiero przy odczycie;
`/health` sprawdza proces, nie dostępność baz.

Automatyczne wdrażanie na serwerze Windows przez GitHub Actions (self-hosted runner)
opisuje [DEPLOY.md](./DEPLOY.md).

## Cloudflared

Po starcie usługi podłącz istniejący kontener (w razie potrzeby zmień jego nazwę):

```powershell
docker network connect mrp_api_network cloudflared
```

W tunelu ustaw adres usługi `http://mrp_erp_api:8000`. Jeśli kontener tunelu jest
odtwarzany przez Compose, zadeklaruj w jego projekcie sieć `mrp_api_network`
jako `external: true` i przypisz ją do usługi. Poza zaufaną siecią używaj HTTPS.
Mapowanie portu hosta publikuje API na wszystkich interfejsach; ogranicz dostęp zaporą.

## Wywołania

[Kontrakt API dla aplikacji MRP](./API-MRP.md) opisuje pola JSON, jednostki,
obsługę błędów i zasady importu ręcznego oraz cyklicznego.

Wszystkie trasy odczytowe używają `GET`, a tworzenie dokumentów `MP` używa `POST`
(z obowiązkowym nagłówkiem `Idempotency-Key`). Tylko `/health` nie wymaga nagłówka
`Authorization: Bearer <API_TOKEN>` i zwraca `{"status":"ok"}`.

| Trasa | Źródło | Docelowe dane |
| --- | --- | --- |
| `/api/v1/bom` | wms | Wszystkie nieusunięte rewizje z liniami BOM lub tylko domyślne (`?default=true`) |
| `/api/v1/production-orders/statuses` | wms | Statusy wszystkich nieusuniętych zleceń bez rozwijania materiałów |
| `/api/v1/production-orders/traceability` | wms | Traceability produkcji: zużycie partii surowców/półproduktów (`input`) i wyprodukowane partie (`output`) wraz z dokumentami WMS (`MES`) i ERP (`RW`/`PW`) |
| `/api/v1/nexo/suppliers` | nexo | Dostawcy z kontaktami, adresem, segmentacją i parametrami dostaw |
| `/api/v1/production-orders` | wms | Otwarte zapotrzebowanie materiałowe planów i zleceń z datami, statusem, wyrobem gotowym i saldem `remaining_qty` |
| `/api/v1/wms/lots` | wms | Otwarte partie i stany magazynowe w Asiston WMS z lokalizacjami i `qc_status` |
| `/api/v1/wms/movements` | wms | Zakończone ruchy magazynowe partii w Asiston WMS (przyjęcia, wydania, przesunięcia, produkcja, zwroty; opcjonalne `?from=&to=&include_staging=`) |
| `/api/v1/wms/stock` | wms | Indeksy, stany, minima i maksima (niegotowe — użyj `/api/v1/nexo/items` i `/api/v1/nexo/lots`) |
| `/api/v1/nexo/items` | nexo | Kartoteki towarowe, zakupowiec, lead time, domyślni dostawcy, ceny i stany według magazynu |
| `/api/v1/nexo/items/units` | nexo | Jednostki miar przypisane do kartotek i przeliczniki na jednostkę podstawową |
| `/api/v1/nexo/lots` | nexo | Otwarte partie magazynowe z numerem partii, terminem ważności, saldami i `qc_status` |
| `/api/v1/nexo/purchase-orders` | nexo | Pozycje wszystkich ZD, statusy dostaw, flagi WMS oraz podsumowanie powiązanych PZ, FZ, KPZ i KFZ |
| `/api/v1/nexo/purchase-orders/realizations` | nexo | Granularne powiązania pozycji ZD → PZ (→ KPZ) → FZ (ilości, daty, ceny, kwoty, waluty, kursy, korekty KPZ/KFZ) |
| `/api/v1/nexo/purchase-orders/corrections` | nexo | Pozycje wszystkich nieusuniętych korekt KPZ i KFZ z powiązaniami do ZD, PZ i FZ |
| `POST /api/v1/nexo/inter-warehouse-receipts` | nexo (Sfera) | Utworzenie jednokrokowego dokumentu `MP` (+ powiązanego `MM`) z obsługą idempotencji i partii |
| `GET /api/v1/nexo/inter-warehouse-receipts/operations/{idempotencyKey}` | nexo (Sfera) | Sprawdzenie statusu operacji utworzenia `MP` po kluczu idempotencji |

BOM: każdy wiersz to materiał lub półprodukt nieusuniętej receptury.
`status` określa `approved` i `archived`. `?default=true` wybiera `is_default: true`,
`?default=false` wyłącza filtr. Inna lub powtórzona wartość daje HTTP 400 `invalid_parameter`.
`base_qty` i `base_unit` dotyczą receptury, `qty` i `unit` dotyczą składnika.

Zlecenia i plany: trasa `/api/v1/production-orders` łączy otwarte pozycje planów
(`source_type: "plan"`, bez anulowanych, zakończonych i przekazanych już do zlecenia)
oraz otwarte zlecenia produkcyjne (`source_type: "order"`, bez `finished`, `cancelled`
i `finished_incompatible`). Zwraca status, daty (`planned_start_date`, `planned_end_date`,
`deadline_date`), nagłówek wyrobu gotowego (`product_code`, `product_name`, `product_qty`,
`product_unit`, `batch_no`) oraz ilości materiału: `qty`, `issued_qty` (wydane/zużyte)
i `remaining_qty` (`max(0, qty - issued_qty)`).
`order_type` pochodzi z pozycji planu lub zlecenia. `plan_public_id` zawsze jest tekstem:
dla zlecenia bez planu to `order_public_id` przy `plan_no: null`.

Statusy ZLP: jeden wiersz na `order_id`, z `order_public_id`, `order_no`, `order_type`,
`status`, datami planowanymi, `deadline_date`, `actual_start_date`, `actual_end_date`,
wyrobem, partią i `updated_at_utc`. Bez planu `plan_no` i `plan_public_id` są tutaj `null`.

Dostawcy: `supplier_id`, `short_name`, `name`, `nip`, `nip_eu`, `eu_taxpayer`, `regon`,
`krs`, `active`, `notes`, `email`, `emails`, `phone`, `phones`, `website`, `street`,
`postal_code`, `city`, `country`, `country_code`, `address_full`, `groups`, `tags`, `flag`,
`delivery_quality`, `avg_lead_time_days`, `supplied_items_count` i `payment_terms_days`.
Szczegóły typów i wartości opcjonalnych opisuje [kontrakt API](./API-MRP.md).

Kartoteki: jeden wiersz na parę `item_code` i `warehouse_code`. Towar bez stanów
i limitów ma `warehouse_code: null`. Brak wartości pozostaje `null`, a zero to `"0"`
dla cen i ilości. `min_qty` i `max_qty` to stan minimalny i optymalny nexo,
`qty` to stan fizyczny z `StanyMagazynowe`, `reserved_qty` to suma rezerwacji
ilościowych i dostawowych, a `available_qty` to ilość dostępna po rezerwacjach.
`lead_time_days` pochodzi z kartoteki, `buyer` z pola własnego `Kupiec` (słownik
`Opiekun towaru`), a `supplier_avg_lead_time_days` od domyślnego
dostawcy (`default_supplier`). `supplier_price` to cena deklarowana przez dostawcę,
a `net_price` i `gross_price` pochodzą z cennika bazowego z preferencją jednostki podstawowej.

Partie: `/api/v1/nexo/lots` zwraca otwarte partie (`qty > 0`) z `Partie` + `Przychody` − `Rozchody`
dla pary `(lot_id, warehouse_code)`, wraz z `material_group`, `item_type`, numerem partii (`lot_number`), terminem ważności
(`expiry_date`), datą przyjęcia (`receipt_date`), saldami (`qty`, `reserved_qty`, `available_qty`)
oraz `qc_status` mapowanym z kodu magazynu (`MKJ` -> `pending_qc`, `KWR` -> `quarantine`,
`MGO` -> `rejected`, `MP` -> `receiving`, `MLB` -> `lab`, `MPRZ` -> `retention`, pozostałe -> `released`).

ZD: `count` liczy pozycje, nie dokumenty. Zapytanie pomija usunięte ZD, bez filtrowania
po statusie. `supplier` pochodzi z dokumentu (nazwa firmy, a przy jej braku nazwa
skrócona podmiotu). `order_date` to data wystawienia lub `null`, jeśli jej brak. `expected_delivery_date` to
termin pozycji, w razie jego braku termin ZD (`order_due_date`), a przy braku obu `null`.
`status` pochodzi z nexo, `flag` to flaga własna (m.in. WMS), a `delivery_status` klasyfikuje
pozycję jako `open`, `partial`, `received`, `closed` lub `cancelled`.
`qty`, `received_qty` i `remaining_qty` oznaczają odpowiednio ilość zamówioną,
przyjętą i pozostałą w jednostce pozycji (`unit`). `base_qty` to ilość zamówiona w jednostce
podstawowej, a `net_price`, `net_amount`, `gross_amount` i `currency` opisują wartość pozycji ZD.
Dodatkowo zwracane jest podsumowanie powiązanych PZ (`pz_qty`, `pz_count`, `pz_numbers`,
`last_receipt_date`) oraz FZ (`invoiced_qty`, `invoiced_net_amount`, `invoiced_gross_amount`,
`invoiced_currency`, `invoiced_net_amount_pln`, `invoiced_gross_amount_pln`, `fz_count`,
`fz_numbers`, `fz_external_numbers`).

Realizacje ZD → PZ → FZ: `/api/v1/nexo/purchase-orders/realizations` zwraca jeden wiersz
na powiązanie pozycji ZD z pozycją PZ (i opcjonalnie pozycją FZ, w tym przez pośrednią
korektę KPZ), wraz z dokładnymi ilościami (`realized_qty`, `pz_qty`, `fz_qty`), datami,
cenami, kwotami netto/brutto, walutą, kursem, przeliczeniem kwot FZ na PLN oraz
podsumowaniem korekt KPZ/KFZ i wartościami efektywnymi (`effective_pz_qty`, `effective_fz_*`).

Korekty KPZ i KFZ: `/api/v1/nexo/purchase-orders/corrections` zwraca wszystkie nieusunięte
pozycje dokumentów `KPZ` i `KFZ` (również niepowiązanych z ZD lub dodanych na korekcie)
z wartościami przed/po/różnicą oraz powiązaniem do ZD, PZ i FZ.

PowerShell (wprowadź ten sam token co w `.env`):

```powershell
$base = 'http://localhost:8002'
$token = Read-Host 'API_TOKEN' -AsSecureString
$headers = @{ Authorization = "Bearer $([System.Net.NetworkCredential]::new('', $token).Password)" }
Invoke-RestMethod "$base/health"
Invoke-RestMethod "$base/api/v1/bom" -Headers $headers
Invoke-RestMethod "$base/api/v1/bom?default=true" -Headers $headers
Invoke-RestMethod "$base/api/v1/production-orders/statuses" -Headers $headers
Invoke-RestMethod "$base/api/v1/production-orders/traceability" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/suppliers" -Headers $headers
Invoke-RestMethod "$base/api/v1/production-orders" -Headers $headers
Invoke-RestMethod "$base/api/v1/wms/lots" -Headers $headers
Invoke-RestMethod "$base/api/v1/wms/movements?from=2026-12-01&to=2026-12-31" -Headers $headers
Invoke-RestMethod "$base/api/v1/wms/stock" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/items" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/items/units" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/lots" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/purchase-orders" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/purchase-orders/realizations" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/purchase-orders/corrections" -Headers $headers
```

curl (Bash, z ustawioną zmienną `API_TOKEN`):

```bash
curl -sS http://localhost:8002/health
curl -sS -H "Authorization: Bearer $API_TOKEN" http://localhost:8002/api/v1/bom
```

```json
{"source":"wms","fetched_at":"2026-12-19T12:00:00Z","count":0,"data":[]}
```

Błędy mają format `{"error":"database_error"}`: 401 `unauthorized`,
502 `database_error`, 504 `query_timeout`. Logi JSON na stdout zawierają
metodę, wzorzec trasy, status i czas w milisekundach.

## Podmiana SQL i testy

1. Zastąp odpowiedni `SELECT` w [internal/mrp/sql](./internal/mrp/sql).
   Filtrowanie wersji BOM i anulowanych pozycji odbywa się w SQL.
2. Dopasuj pola, typy i tagi JSON w [models.go](./internal/mrp/models.go)
   oraz kolejność argumentów `Scan` w [service.go](./internal/mrp/service.go).
   Wstępnie używamy angielskiego `snake_case`. `decimal.Decimal` trafia do JSON
   jako tekst, np. `"12.345"`, bez utraty precyzji. Uwzględnij kolumny nullable.
3. Uruchom testy i przebuduj obraz: `//go:embed` osadza SQL podczas kompilacji.

```powershell
go test ./...
go build ./...
docker compose up --build -d
```

Testy jednostkowe nie potrzebują działającego MSSQL.
