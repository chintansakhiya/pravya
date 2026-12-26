# Pravya labor register

A small app for a workshop manager to log daily work, track stages, and pay wages.

| Screen | What it does |
|---|---|
| Work | Log full days, half days and piece work, with stage and status. Cards show total pay, what is due and what is paid. |
| Payouts | Add up finished work for each labor, cut advances, record the payment and print a wage slip. |
| Labor | Profiles with daily rate, unpaid salary, advance and total. |
| Rates | Piece rates by stage, name, quality grade and unit. |
| KYC | Aadhaar name, number and card. |

- `api` is the Go backend. It uses SQLite, so there is no database to install.
- `web` is the Nuxt frontend.

## What you need

- Go 1.27 or newer, and a C compiler such as `gcc` (SQLite needs it)
- Node.js 26, 24.15 or newer, or 22.22.3 or newer

## Start the app

Use two terminals, both starting in this folder.

**1. API**

```bash
cd api
cp .env.example .env
go run app.go migrate up
go run app.go api
```

The API runs on `http://127.0.0.1:8000`. The first start is slower, because Go has to compile SQLite.

**2. Screens**

```bash
cd web
npm install
npm run dev
```

Open `http://localhost:3000`.

The next time, you only need `go run app.go api` and `npm run dev`. After pulling new code, also run `go run app.go migrate up` and `npm install`.

## First steps in the app

1. **Labor:** add each person with a daily rate. Leave the rate empty for people who only do piece work.
2. **Rates:** add your piece rates.
3. **Work:** log work, and mark it Done when it is finished.
4. **Payouts:** pay for finished work.

## Settings

| Setting | Where | Default |
|---|---|---|
| `APP_PORT` | `api/.env` | `127.0.0.1:8000` |
| `SQLITE_FILEPATH` | `api/.env` | `database/golang-api.db` |
| `UPLOAD_DIR` | `api/.env` | `uploads` |
| `API_URL` | environment of `npm run dev` or `npm run build` | `http://127.0.0.1:8000` |

If you change `APP_PORT`, start the screens with a matching `API_URL`:

```bash
API_URL=http://127.0.0.1:9000 npm run dev
```

## Keep in mind

- **There is no login.** Anyone who can reach the API can see Aadhaar details and record payments, so keep it on `127.0.0.1`.
- **Aadhaar numbers are not encrypted.** Use made-up numbers until that is added.
- **Back up two things:** the file `api/database/golang-api.db` and the folder `api/uploads`. Git ignores both.
- `go run app.go migrate down` deletes every table and all data.

## More

- API routes: [api/routes/erp.go](api/routes/erp.go)
- Notes on the Go boilerplate: [api/README.md](api/README.md)
