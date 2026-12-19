# Mostek MRP — InsERT nexo i WMS/MES

Bezstanowe API tylko do odczytu (Go 1.23+). Import ręczny i harmonogram obsługuje MRP.
Nexo korzysta z docelowych zapytań dla [kartotek](./internal/mrp/sql/items.sql)
i [zamówień do dostawców](./internal/mrp/sql/purchase_orders.sql).
Asiston udostępnia [BOM](./internal/mrp/sql/bom.sql) i [zapotrzebowanie planów](./internal/mrp/sql/production_orders.sql).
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

```powershell
docker compose up --build -d
docker compose ps
docker compose logs -f mrp_erp_api
```

Compose przekazuje zmienne z `.env` do procesu. Przy uruchamianiu bez Dockera
ustaw je w środowisku powłoki. Połączenia są otwierane dopiero przy odczycie;
`/health` sprawdza proces, nie dostępność baz.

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

Wszystkie trasy używają GET. Tylko `/health` nie wymaga nagłówka
`Authorization: Bearer <API_TOKEN>` i zwraca `{"status":"ok"}`.

| Trasa | Źródło | Docelowe dane |
| --- | --- | --- |
| `/api/v1/bom` | wms | Najnowsze BOM, także niezatwierdzone |
| `/api/v1/production-orders` | wms | Zapotrzebowanie materiałowe planów bez anulowanych pozycji |
| `/api/v1/wms/stock` | wms | Indeksy, stany, minima i maksima |
| `/api/v1/nexo/items` | nexo | Kartoteki towarowe, domyślni dostawcy, ceny i stany według magazynu |
| `/api/v1/nexo/purchase-orders` | nexo | Pozycje wszystkich ZD, dostawcy, ilości i daty |

BOM: każdy wiersz to materiał lub półprodukt ostatniej wersji receptury.
Zapytanie nie odrzuca receptur niezatwierdzonych, archiwalnych ani oznaczonych jako usunięte.
`base_qty` i `base_unit` dotyczą receptury, `qty` i `unit` dotyczą składnika.

Zlecenia: `order_no` to numer planu, `plan_public_id` to jego publiczny identyfikator.
`qty` sumuje zapotrzebowanie według planu, symbolu i nazwy surowca, jednostki i typu BOM.
`count` liczy grupy, nie plany. Asiston oznacza anulowanie statusem `cancelled` na pozycji.
Zapytanie pomija takie pozycje przed sumowaniem, a także usunięte plany i pozycje,
produkty wyjściowe oraz półprodukty. Uwzględnia zakończone pozycje.

Kartoteki: jeden wiersz na parę `item_code` i `warehouse_code`. Towar bez stanów
i limitów ma `warehouse_code: null`. Brak wartości pozostaje `null`, a zero to `"0"`
dla cen i ilości. `min_qty` i `max_qty` to stan minimalny i optymalny nexo,
`qty` to stan aktualny, `reserved_qty` to rezerwacja, `available_qty` to ilość dostępna.
`lead_time_days` pochodzi z kartoteki, a `supplier_avg_lead_time_days` od domyślnego
dostawcy (`default_supplier`). `supplier_price` to cena deklarowana przez dostawcę,
a `net_price` i `gross_price` pochodzą z cennika bazowego z preferencją jednostki podstawowej.

ZD: `count` liczy pozycje, nie dokumenty. Zapytanie pomija usunięte ZD, bez filtrowania
po statusie. `supplier` pochodzi z dokumentu (nazwa firmy, a przy jej braku nazwa
skrócona podmiotu). `order_date` to data wystawienia lub `null`, jeśli jej brak. `expected_delivery_date` to
termin pozycji, w razie jego braku termin ZD (`order_due_date`), a przy braku obu `null`.
`qty`, `received_qty` i `remaining_qty` oznaczają odpowiednio ilość zamówioną,
przyjętą i pozostałą w jednostce pozycji. `base_qty` to ilość zamówiona w jednostce
podstawowej, a `net_price` to cena netto po rabacie.

PowerShell (wprowadź ten sam token co w `.env`):

```powershell
$base = 'http://localhost:8002'
$token = Read-Host 'API_TOKEN' -AsSecureString
$headers = @{ Authorization = "Bearer $([System.Net.NetworkCredential]::new('', $token).Password)" }
Invoke-RestMethod "$base/health"
Invoke-RestMethod "$base/api/v1/bom" -Headers $headers
Invoke-RestMethod "$base/api/v1/production-orders" -Headers $headers
Invoke-RestMethod "$base/api/v1/wms/stock" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/items" -Headers $headers
Invoke-RestMethod "$base/api/v1/nexo/purchase-orders" -Headers $headers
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
