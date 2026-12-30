# AGENTS.md

## Uruchamianie i testowanie (Go)

Do testowania, budowania i lokalnego uruchamiania projektu używaj lokalnego Go (zamiast przebudowywać kontener Docker do szybkiej weryfikacji):

- **Testy**: `go test ./...` (testy jednostkowe nie wymagają działającego MSSQL).
- **Kompilacja**: `go build ./...`.
- **Uruchomienie lokalne**: `go run ./cmd/api` (wymaga zmiennych środowiskowych z `.env` ustawionych w powłoce; serwer nasłuchuje na `:8000`).
- **Ścieżka `go` na Windows**: jeśli w bieżącej powłoce `go` nie jest w `PATH`, dodaj `C:\Program Files\Go\bin` do `$env:Path`.

## Kompatybilność wsteczna endpointów

Kontrakt API v1 definiuje [`API-MRP.md`](./API-MRP.md) — przeczytaj odpowiednią sekcję przed zmianą tras HTTP, modeli JSON, parametrów zapytań, kodów błędów lub zapytań SQL.

Każda zmiana w endpointach musi być **kompatybilna wstecznie** i zachowywać pełne dotychczasowe działanie obecnych funkcji:

- **Rozwój addytywny**: rozszerzaj API przez nowe trasy, nowe opcjonalne parametry zapytań (z dotychczasowym domyślnym działaniem przy ich braku) lub nowe pola w obiektach odpowiedzi.
- **Stały kontrakt odpowiedzi**: zachowuj istniejące ścieżki, strukturę koperty (`source`, `fetched_at`, `count`, `data`), kody statusu i błędów oraz nazwy, obecność i typy dotychczasowych pól JSON (w tym `Decimal` jako string, brak wartości jako `null` i formaty dat).
- **Stała semantyka zapytań i filtrów**: zachowuj obecny zakres zwracanych wierszy oraz obsługę istniejących parametrów (np. `GET /api/v1/bom?default=true|false`). Zmianę wymagającą odejścia od obecnego kontraktu wprowadzaj pod nową trasą lub za jawnym parametrem opt-in, pozostawiając dotychczasowe wywołania bez zmian.
- **Aktualizacja kontraktu**: po dodaniu nowych tras, parametrów lub pól zaktualizuj [`API-MRP.md`](./API-MRP.md).
- **Weryfikacja**: przed zakończeniem uruchom `go test ./...` — wszystkie dotychczasowe testy muszą przechodzić z zachowaniem istniejących asercji, a nowe zachowanie pokryj testami dla ścieżki domyślnej (kompatybilnej wstecznie) i nowej.

## Informacja dla aplikacji klienckiej

Po każdej zakończonej zmianie dołącz w końcowej odpowiedzi zwięzłą sekcję **„Co przekazać aplikacji korzystającej z API”** gotową do przekazania zespołowi/agentowi klienta:

- **Gdy zmiana wpływa na API**: napisz ogólnie, co zostało dodane lub zmienione, wymień konkretnie co zmieniło się w kontrakcie (nowe/zmienione trasy, parametry, pola i ich typy, kody błędów), wskaż najważniejsze szczegóły użycia i przypadki brzegowe (np. logikę przeliczania, wartości domyślne, obsługę `null`) oraz określ, czy zmiana po stronie klienta jest opcjonalna czy wymagana.
- **Gdy zmiana jest wyłącznie wewnętrzna** (np. refaktoryzacja, testy, dokumentacja bez wpływu na kontrakt): wprost napisz, że po stronie klienta nie są wymagane żadne zmiany.
