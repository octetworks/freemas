# FreeMAS

Free Messaging Application Server.

FreeMAS is an experimental SMS-oriented server whose behavior is defined by a
[Particle](https://github.com/octetworks/particle) configuration. The Go host
provides modules for logging, PostgreSQL, JSON, and HTTP; the configuration
connects them and registers callbacks.

The project is in an active experimental stage. Module APIs and the example
configuration may change without backward compatibility.

## Modules

| Module     | API                                                                            |
|------------|--------------------------------------------------------------------------------|
| `log`      | `SetLevel`, `Trace`, `Debug`, `Info`, `Warn`, `Error`                          |
| `json`     | `Decode`, `Encode`                                                             |
| `postgres` | `Connect` → object with `Ping`, `Exec`, `Query`                                |
| `http`     | `Server` → object with `Get`, `Post`, `Put`, `Patch`, `Delete`, `On`, `Listen` |

Status constants are exposed as `http.StatusOK`, `http.StatusCreated`,
`http.StatusBadRequest`, `http.StatusNotFound`,
`http.StatusInternalServerError`, and others.

## Configuration

The default configuration is [`config/main.ptc`](config/main.ptc):

```ptc
log      = module("log");
postgres = module("postgres");
http     = module("http");
json     = module("json");

db, err = postgres.Connect("postgres://freemas:freemas@localhost:5432/freemas?sslmode=disable");
if err {
    log.Error(err);
    return err;
}

server = http.Server();

server.Get("/health", func(request, response) {
    response.Json({"status": true});
});

server.Post("/echo", func(request, response) {
    message, err = json.Decode(request.Body);
    if err {
        response.Status = http.StatusBadRequest;
        response.Json({"error": "invalid JSON body"});
        return;
    }

    response.Status = http.StatusCreated;
    response.Json(message);
});

err = server.Listen("127.0.0.1:8080");
if err {
    log.Error(err);
    return err;
}
```

## Run

Start PostgreSQL:

```sh
docker compose up -d
```

Run FreeMAS:

```sh
go run . -config config/main.ptc
```

Try the API:

```sh
curl http://127.0.0.1:8080/health

curl -X POST http://127.0.0.1:8080/echo \
  -H 'Content-Type: application/json' \
  -d '{"text":"hello"}'

curl http://127.0.0.1:8080/db/42
```

## Tests

```sh
go test ./...
go vet ./...
go test -race ./...
```
