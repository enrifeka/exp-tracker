# Shpenzimet

Aplikacion i vogël në Go për mbajtjen e shpenzimeve, me databazë SQLite (pa CGO, `modernc.org/sqlite`).

## Nisja

Ndërfaqja është një aplikacion React (SPA) në `frontend/`, që ndërtohet dhe futet brenda binarit të Go.
Duhet Node.js (`brew install node`).

```sh
cd frontend && npm install && npm run build && cd ..   # një herë, dhe pas çdo ndryshimi te frontend/src
go run .                          # http://127.0.0.1:8080, databaza: expenses.db
go run . -addr :9000 -db data.db  # port / skedar tjetër
go run . -ui classic              # ndërfaqja e vjetër me faqe HTML
go test ./...
```

Për zhvillim të frontend-it me rifreskim të menjëhershëm: `go run .` në një terminal dhe
`cd frontend && npm run dev` në një tjetër, pastaj hap http://localhost:5173.

## Docker

```sh
docker compose up -d --build      # http://127.0.0.1:8080, databaza te ./data/expenses.db
docker compose logs -f
docker compose exec app exp-tracker user -db /data/expenses.db list
docker compose exec app exp-tracker user -db /data/expenses.db add emri@example.com
```

Imazhi ndërtohet në tre hapa (Node → Go → Alpine), punon si përdorues jo-root dhe e mban
databazën te volumi `/data`. Për të përdorur databazën ekzistuese, ndalo aplikacionin dhe kopjo
`expenses.db` (bashkë me `expenses.db-wal` dhe `expenses.db-shm`, nëse ekzistojnë) te `./data/`.
Në Linux, dosja `data/` duhet t'i përkasë përdoruesit 10001: `sudo chown -R 10001 data`.

## API (`/api/v1`)

Frontend-i flet me serverin vetëm përmes API-t JSON `/api/v1`, i projektuar që ta përdorë më vonë
edhe një klient mobile. Shfletuesi përdor cookie HttpOnly. Aplikacioni mobile dërgon `"issueToken": true`
te `/api/v1/login` dhe pastaj `Authorization: Bearer <token>`. Detajet janë te `AGENTS.md`.

## Llogaritë

Çdo përdorues hyn me email dhe fjalëkalim dhe sheh vetëm kategoritë dhe shpenzimet e veta.
Monedhat dhe kurset janë të përbashkëta.

```sh
go run . user list                          # llogaritë
go run . user add emri@example.com          # llogari e re (pyet për fjalëkalimin)
go run . user passwd emri@example.com       # fjalëkalim i ri, nxjerr nga llogaria të gjitha pajisjet
go run . user email i-vjetri@x.com i-ri@x.com
go run . -signup=false                      # mbyll regjistrimin nga faqja /register
```

Fjalëkalimet ruhen me bcrypt. Sesionet zgjasin 30 ditë, cookie-t janë HttpOnly + SameSite=Lax,
dhe në databazë ruhet vetëm hash-i i token-it.

## Faqet

| Faqja | Çfarë bën |
|---|---|
| `/` Paneli | Totali, mesatarja, grafik në kohë (ditë/muaj/vit), grafik dhe tabelë sipas kategorive. Klikimi i një shtylle hap listën e filtruar. |
| `/expenses` Lista | Kërkim (përshkrim + kategori), filtra sipas kategorisë, monedhës, datave, faqosje. |
| `/expenses/new` | Shto shpenzim. Pas ruajtjes forma mban datën, monedhën dhe kategorinë për hyrje të shpejtë. |
| `/categories` | Shto, riemërto, fshi (vetëm nëse s'ka shpenzime). |
| `/currencies` | Monedhat dhe kursi ndaj ALL. ALL është bazë dhe default. |
| `/import` | Ngarko CSV historike (me opsion "vetëm kontrollo"). |
| `/login`, `/register`, `/account` | Hyrja, regjistrimi, ndryshimi i fjalëkalimit. |

## Databaza

- `currencies(code, name, symbol, rate_to_all)` me ALL, EUR, USD, GBP të paracaktuara (kurset janë të përafërta, ndryshoji te Monedhat).
- `users(id, email, password_hash)` dhe `sessions(token_hash, user_id, expires_at)`.
- `categories(id, user_id, name)`, emri unik për çdo përdorues, pa dallim shkronjash të mëdha/vogla. Nuk ka kategori të paracaktuara: krijohen nga importi ose te faqja Kategoritë.
- `expenses(id, user_id, date, amount_cents, currency, rate_to_all, category_id, description)`.

Shumat ruhen si numra të plotë në qindarka. Çdo shpenzim ruan kursin e ditës kur u regjistrua, kështu që raportet në ALL nuk ndryshojnë kur përditëson kursin.
Skema migrohet automatikisht (`PRAGMA user_version`). Ndryshime të reja shtohen si element i ri te `migrations` në `internal/store/db.go`.

## Importi i skedarëve historikë

```sh
go run . import -dry historik.csv                        # vetëm kontrollo
go run . import -user emri@example.com historik.csv      # -user s'duhet nëse ka vetëm një llogari
```

Kolonat (shqip ose anglisht, çdo renditje, ndarës `,` `;` ose tab): `data`, `shuma` (të detyrueshme), `monedha`, `kategoria`, `pershkrimi`, `kursi`.
Datat lexohen si dita/muaji/viti (31/03/2024, 31.03.2024) ose 2024-03-31. Kategoritë që mungojnë krijohen vetë.
Eksportet e Monefy (`date,account,category,amount,...`) lexohen drejtpërdrejt: shumat negative janë shpenzime, ato pozitive janë të ardhura dhe kapërcehen.
Importi është "gjithçka ose asgjë": nëse ka qoftë edhe një rresht të gabuar, nuk shtohet asgjë dhe shfaqen të gjitha gabimet.

Shënim: importimi i të njëjtit skedar dy herë i dyfishon shpenzimet.
