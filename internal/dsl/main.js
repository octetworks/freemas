import log from "log";
import postgres from "postgres";
import http from "http";

log.setLevel(log.LevelTrace);
log.setFormat(log.FormatText);
log.setTimeFormat(log.TimeFormatRFC3339Nano);

const db1 = postgres.connect("postgres://freemas:freemas@localhost:5432/freemas?sslmode=disable");
db1.ping();

let result = db1.query("SELECT 1;");

log.infof("query ok %d", result.length);

const db2 = postgres.connect("postgres://freemas:freemas@localhost:5432/freemas?sslmode=disable");
db2.ping();

result = db2.query("SELECT 1;");

log.infof("query ok %d", result.length);

const api = http.createServer();

api.post("/messages", function (request, response) {
    log.infof("request ok %d", request.body.length);
    response.json(http.StatusCreated, {ok: true, path: request.path, body: request.body});
});

api.get("/messages/{id}", function (request, response) {
    response.json(http.StatusOK, {id: request.params.id});
});

api.listen("127.0.0.1:8080");

log.infof("listening on localhost:8080");