package main

import (
	"context"
	"log"
	"os"

	"github.com/octetworks/freemas/app"
	_ "github.com/octetworks/freemas/examples/echo"
)

func main() {
	scriptPath := "examples/custom/main.js"
	if len(os.Args) > 1 {
		scriptPath = os.Args[1]
	}

	script, err := os.ReadFile(scriptPath)
	if err != nil {
		log.Fatal(err)
	}

	err = app.Run(context.Background(), app.Config{
		Modules: []string{"echo", "log"},
		Script:  string(script),
	})
	if err != nil {
		log.Fatal(err)
	}
}
