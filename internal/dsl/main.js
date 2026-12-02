import log from "log";
import postgres from "postgres";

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