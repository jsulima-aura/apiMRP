# Automatyczne wdrażanie na Windows Server (GitHub Actions Self-Hosted Runner)

Instrukcja konfiguracji prostego pipeline'u CI/CD dla `apiMRP`: po każdym pushu na `main` (lub ręcznym uruchomieniu) self-hosted runner na serwerze Windows pobiera zmiany, buduje nowy obraz (wraz z uruchomieniem `go test ./...` w [Dockerfile](./Dockerfile)) i podmienia kontener z weryfikacją `/health`.

Plik `.env` z hasłami do baz MSSQL pozostaje wyłącznie na serwerze, poza repozytorium.

## Wymagania wstępne

- Repozytorium na GitHubie jest **prywatne** (nie podpinaj self-hosted runnera z sieci firmowej do publicznego repo).
- Na serwerze Windows działa **Docker z Docker Compose v2** (`docker compose version`) obsługujący kontenery Linux (`alpine:3.22`).
- Serwer ma dostęp wychodzący po HTTPS (`443`) do `github.com` (nie trzeba otwierać żadnych portów przychodzących ani SSH).
- Jeśli używasz **Docker Desktop**, pamiętaj, że domyślnie uruchamia się dopiero po zalogowaniu użytkownika do pulpitu (RDP). Na serwerze produkcyjnym bezpieczniej uruchamiać Docker Engine w WSL2 (ze startem przy rozruchu systemu) lub na dedykowanej VM z Linuxem.

---

## Krok 1: Przygotuj stały katalog wdrożeniowy na serwerze

Wybierz jeden stały katalog na serwerze, np. `C:\deploy\apiMRP`.

> **Ważne:** jeśli kontener `mrp_erp_api` działa już dziś na tym serwerze z innego katalogu, użyj tego samego katalogu jako `DEPLOY_DIR` albo najpierw zatrzymaj i usuń stary kontener (`docker compose down` w starym katalogu). Inaczej nowy start dostanie konflikt portu `8002` lub sieci `mrp_api_network`.

W PowerShell na serwerze:

```powershell
New-Item -ItemType Directory -Path C:\deploy\apiMRP -Force
```

Skopiuj plik [.env.example](./.env.example) jako `C:\deploy\apiMRP\.env` i uzupełnij dane dostępowe (patrz sekcja *Konfiguracja i start* w [README.md](./README.md)).

Sprawdź, że plik istnieje:

```powershell
Test-Path C:\deploy\apiMRP\.env
```

---

## Krok 2: Zainstaluj GitHub Actions Self-Hosted Runner jako usługę Windows

1. Na GitHubie wejdź w repozytorium:
   **Settings → Actions → Runners → New self-hosted runner**.
2. Wybierz **Windows** i architekturę **x64**.
3. Uruchom **PowerShell jako Administrator** na serwerze Windows, utwórz katalog dla runnera (poza `C:\deploy\apiMRP`) i wykonaj polecenia pobrania oraz rozpakowania pokazane na stronie GitHuba, np.:

```powershell
New-Item -ItemType Directory -Path C:\actions-runner -Force
Set-Location C:\actions-runner
# Wklej polecenia Invoke-WebRequest oraz Expand-Archive ze strony GitHuba
```

4. Uruchom polecenie `./config.cmd --url ... --token ...` ze strony GitHuba. Podczas konfiguracji odpowiedz na pytania:
   - **Runner group**: zatwierdź domyślną (`Enter`).
   - **Name of runner**: np. `apimrp-win-prod`.
   - **Additional labels**: dodaj np. `prod-win` (użyjesz jej potem w workflow).
   - **Work folder**: zatwierdź domyślny `_work` (`Enter`).
   - **Run runner as service?**: wpisz `Y`.
   - **User account to use for the service**: **podaj konto Windows, które ma dostęp do Dockera** (np. `.\uzytkownik` lub `DOMENA\uzytkownik` należący do grupy `docker-users` / mający dostęp do instancji WSL2 z Dockerem).
     > Domyślne konto `NT AUTHORITY\NETWORK SERVICE` zazwyczaj nie ma uprawnień do potoku `docker_engine` i powoduje błędy podczas `docker compose`.

5. Zweryfikuj, że usługa działa:

```powershell
Get-Service actions.runner.*
```

6. Na GitHubie w **Settings → Actions → Runners** runner powinien pojawić się ze statusem **Idle** (zielona kropka).

---

## Krok 3: Zweryfikuj dostęp do Dockera

Zaloguj się jako konto, na którym działa usługa runnera (lub przetestuj w tym samym kontekście) i sprawdź:

```powershell
docker version
docker compose version
docker ps
```

Jeśli `docker version` zgłasza brak uprawnień (`Access is denied` na `//./pipe/docker_engine`), dodaj konto usługi runnera do grupy `docker-users` i zrestartuj usługę runnera:

```powershell
Add-LocalGroupMember -Group "docker-users" -Member "<KONTO_RUNNERA>"
Restart-Service actions.runner.*
```

---

## Krok 4: Dodaj workflow `.github/workflows/deploy.yml` do repozytorium

Dopiero gdy runner ma status **Idle** na GitHubie, dodaj w repozytorium plik `.github/workflows/deploy.yml` o poniższej treści (dostosuj `DEPLOY_DIR`, jeśli wybrałeś inną ścieżkę niż `C:\deploy\apiMRP`):

```yaml
name: Deploy apiMRP

on:
  push:
    branches: [main]
  workflow_dispatch:

concurrency:
  group: deploy-apimrp
  cancel-in-progress: false

env:
  DEPLOY_DIR: C:\deploy\apiMRP

jobs:
  deploy:
    runs-on: [self-hosted, windows, prod-win]
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Sync files to deploy directory
        shell: powershell
        run: |
          if (-not (Test-Path "$env:DEPLOY_DIR\.env")) {
            Write-Error "Brak pliku $env:DEPLOY_DIR\.env na serwerze."
            exit 1
          }

          # /MIR synchronizuje kod, /XF chroni produkcyjny .env, /XD pomija .git
          robocopy . "$env:DEPLOY_DIR" /MIR /XD .git /XF .env /NFL /NDL /NJH /NJS
          if ($LASTEXITCODE -ge 8) {
            exit $LASTEXITCODE
          }
          $global:LASTEXITCODE = 0

      - name: Build image and run unit tests
        shell: powershell
        run: |
          Set-Location $env:DEPLOY_DIR
          docker compose build
          if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

      - name: Restart container and wait for healthcheck
        shell: powershell
        run: |
          Set-Location $env:DEPLOY_DIR
          docker compose up -d --wait
          if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

      - name: Cleanup old images and build cache
        shell: powershell
        run: |
          docker image prune -f
          docker builder prune -f --keep-storage=2GB
```

### Dlaczego workflow jest podzielony w ten sposób?

- **`shell: powershell`** — działa na każdym Windows Server od razu, bez konieczności doinstalowywania PowerShell 7 (`pwsh`).
- **`concurrency` z `cancel-in-progress: false`** — przy dwóch szybkich pushach pod rząd drugie wdrożenie czeka w kolejce, zamiast przerywać działający `docker compose up`.
- **Osobny krok `docker compose build` przed `up -d --wait`** — [Dockerfile](./Dockerfile) uruchamia `go test ./... && go build ...`. Jeśli testy lub kompilacja nie przejdą, **dotychczasowy kontener nadal działa bez przestoju**.
- **`docker compose up -d --wait`** — czeka, aż wbudowany w [docker-compose.yml](./docker-compose.yml) `healthcheck` (`http://localhost:8000/health`) potwierdzi stan `healthy`. Nie usuwa sieci `mrp_api_network`, więc podpięty tunel `cloudflared` (jeśli jest używany) nadal łączy się z `http://mrp_erp_api:8000`.
- **Sprzątanie na końcu** — `docker image prune` i `docker builder prune` zapobiegają stopniowemu zapełnianiu dysku serwera starymi warstwami buildowymi.

---

## Krok 5: Pierwsze wdrożenie i weryfikacja

1. Zrób commit i push pliku `.github/workflows/deploy.yml` na gałąź `main` (albo uruchom ręcznie w zakładce **Actions → Deploy apiMRP → Run workflow**).
2. Obserwuj przebieg kroków w zakładce **Actions** na GitHubie.
3. Po zakończeniu możesz dodatkowo sprawdzić działanie na serwerze:

```powershell
Set-Location C:\deploy\apiMRP
docker compose ps
docker compose logs --tail 50 mrp_erp_api
Invoke-RestMethod http://localhost:8002/health
```

Oczekiwana odpowiedź `/health`: `status : ok`.

---

## Codzienna obsługa i rollback

- **Zwykłe wdrożenie**: push lub merge do `main` automatycznie uruchamia testy, przebudowę i podmianę kontenera.
- **Zmiana samego `.env`**: edytuj `C:\deploy\apiMRP\.env` na serwerze, a następnie uruchom w `C:\deploy\apiMRP` polecenie `docker compose up -d --wait` (albo kliknij **Run workflow** w GitHub Actions).
- **Rollback do poprzedniej wersji**: cofnij wadliwy commit przez `git revert <sha>` i wypchnij na `main` — pipeline automatycznie przebuduje i wdroży poprzedni stan.

## Najczęstsze problemy

| Objaw | Przyczyna | Rozwiązanie |
| :--- | :--- | :--- |
| Job wisi ze statusem *Waiting for a runner* | Usługa runnera nie działa lub brakuje etykiety `prod-win` | Sprawdź `Get-Service actions.runner.*` i etykiety runnera w **Settings → Actions → Runners**. |
| `error during connect ... docker_engine: Access is denied` | Konto usługi runnera nie ma dostępu do Dockera | Dodaj konto do grupy `docker-users` (lub zmień konto usługi runnera) i zrestartuj usługę. |
| `Bind for 0.0.0.0:8002 failed: port is already allocated` | Działa jeszcze stary kontener uruchomiony z innego katalogu | Zatrzymaj i usuń stary kontener (`docker ps` → `docker rm -f <id>`), następnie ponów job. |
| `Brak pliku C:\deploy\apiMRP\.env` | Nie utworzono pliku `.env` w `DEPLOY_DIR` | Utwórz `C:\deploy\apiMRP\.env` na podstawie [.env.example](./.env.example). |
| Kontener nie wstaje po restarcie Windows Server | Docker Desktop nie startuje bez zalogowanej sesji GUI | Przenieś Docker Engine do WSL2 z autostartem usługi lub na VM z Linuxem. |
