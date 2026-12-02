import echo from "echo";
import log from "log";

log.setLevel(log.LevelInfo);

log.infof("echo: %s", echo.echo("hello from custom module"));
