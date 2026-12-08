// Command form-app runs the example Altinn app on the Go runtime. Start it with the working directory set to
// examples/form-app/App (as a .NET app is started in its own directory); scripts/run-example.sh does that.
package main

import (
	"context"
	"log"
	"os"

	"altinn.studio/app-lib-go/app"
)

func main() {
	a, err := app.New(app.WithFiles(os.DirFS("."), "."))
	if err != nil {
		log.Fatal(err)
	}
	if err := a.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
