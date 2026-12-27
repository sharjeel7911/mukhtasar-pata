<div align="center">

# مختصر پتا

A URL shortener written in Go using only the standard library. _Mukhtasar pata_ means "short address" in Urdu.

> Work in progress: links can be created and managed, but short URLs don't redirect yet.

## Run

Requires Go 1.27.5 or newer.

```sh
git clone https://github.com/sharjeel7911/mukhtasar-pata.git
cd mukhtasar-pata
go run .
```

The server starts on `http://localhost:8080`.

## API

| Method | Path                | Description         |
| ------ | ------------------- | ------------------- |
| GET    | `/healthz`          | Health check        |
| POST   | `/api/links`        | Create a short link |
| GET    | `/api/links`        | List all links      |
| GET    | `/api/links/{code}` | Get one link        |
| DELETE | `/api/links/{code}` | Delete a link       |

Create a link:

```sh
curl -X POST http://localhost:8080/api/links \
  -d '{"url": "https://go.dev", "alias": "golang", "expiry": 30}'
```

`alias` (3-30 letters, digits, `_` or `-`) and `expiry` (1-365 days) are optional.

Links are kept in memory and are lost when the server stops.

## Test

```sh
go test ./...
```

## License

[MIT](LICENSE)
