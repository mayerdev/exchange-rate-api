# exchange-rate-api

Exchange rate service powered by [exchangerate-api.com](https://exchangerate-api.com). Rates are fetched against USD and cached to `src/cache.json` for 6 hours. All currency pairs are derived via cross-rate formula.

## Configuration

Copy `src/.env.example` to `src/.env` and fill in the values:

```env
APP_ERAPI_KEY=your_api_key
APP_MODE=HTTP
APP_LISTEN=0.0.0.0:8080
APP_NATS_URL=nats://localhost:4222
APP_NATS_SUBJECT=exchange.rates
```

`.env` is optional — all variables can be passed via environment.

## Run

```bash
cd src
go run ./cmd/main.go
```

## Build

```bash
./build_linux-x86_64.sh    # bin/exchange-rate-api
./build_windows-x86_64.sh  # bin/exchange-rate-api.exe
```

## HTTP

```
GET /{base}/{quote}
```

```bash
curl http://localhost:8080/USD/EUR
# {"base":"USD","quote":"EUR","rate":0.9013}
```

## NATS

Set `APP_MODE=NATS`. The service subscribes to `{APP_NATS_SUBJECT}.*.*` using a queue group — only one instance receives each request.

Currency pair is passed via the subject:

```
{APP_NATS_SUBJECT}.{BASE}.{QUOTE}
```

For example, with `APP_NATS_SUBJECT=exchange.rates`:

```
exchange.rates.USD.EUR
```

Response:

```json
{
  "base": "USD",
  "quote": "EUR",
  "rate": 0.9013
}
```

## Docs

```bash
./docs/generate.sh  # docs/index.html
```
