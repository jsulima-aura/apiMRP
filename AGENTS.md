# AGENTS.md

## Kompatybilność wsteczna endpointów

Kontrakt API v1 definiuje [`API-MRP.md`](./API-MRP.md) — przeczytaj odpowiednią sekcję przed zmianą tras HTTP, modeli JSON, parametrów zapytań, kodów błędów lub zapytań SQL.

Każda zmiana w endpointach musi być **kompatybilna wstecznie** i zachowywać pełne dotychczasowe działanie obecnych funkcji:

- **Rozwój addytywny**: rozszerzaj API przez nowe trasy, nowe opcjonalne parametry zapytań (z dotychczasowym domyślnym działaniem przy ich braku) lub nowe pola w obiektach odpowiedzi.
- **Stały kontrakt odpowiedzi**: zachowuj istniejące ścieżki, strukturę koperty (`source`, `fetched_at`, `count`, `data`), kody statusu i błędów oraz nazwy, obecność i typy dotychczasowych pól JSON (w tym `Decimal` jako string, brak wartości jako `null` i formaty dat).
- **Stała semantyka zapytań i filtrów**: zachowuj obecny zakres zwracanych wierszy oraz obsługę istniejących parametrów (np. `GET /api/v1/bom?default=true|false`). Zmianę wymagającą odejścia od obecnego kontraktu wprowadzaj pod nową trasą lub za jawnym parametrem opt-in, pozostawiając dotychczasowe wywołania bez zmian.
- **Aktualizacja kontraktu**: po dodaniu nowych tras, parametrów lub pól zaktualizuj [`API-MRP.md`](./API-MRP.md).
- **Weryfikacja**: przed zakończeniem uruchom `go test ./...` — wszystkie dotychczasowe testy muszą przechodzić z zachowaniem istniejących asercji, a nowe zachowanie pokryj testami dla ścieżki domyślnej (kompatybilnej wstecznie) i nowej.
