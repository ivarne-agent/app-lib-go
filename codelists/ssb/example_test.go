package ssb_test

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/codelists/ssb"
)

// An app registers the SSB code lists of AddAltinnCodelists in main.go, and further classifications under ids of
// its own. Without WithBaseURL the client calls data.ssb.no; this example uses a stand-in.
func ExampleAddClassifications() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"codes":[{"code":"A","level":"1","name":"Jordbruk, skogbruk og fiske","notes":"Omfatter ..."}]}`)
	}))
	defer fake.Close()

	a, err := app.New(app.WithFiles(os.DirFS("../../internal/testdata"), "App"),
		app.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))))
	if err != nil {
		log.Fatal(err)
	}
	codes := ssb.NewClient(ssb.WithBaseURL(fake.URL))
	ssb.AddClassifications(a, codes) // kjønn, kommuner, land, ...
	a.OptionsProvider("næringer", codes.Provider(ssb.IndustryGrouping,
		ssb.WithDefaults(map[string]string{"level": "1"}), ssb.WithHelpText(nil)))

	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/ttd/testapp/api/options/n%C3%A6ringer?language=nb&date=2026-01-01", nil))
	fmt.Println(w.Code, w.Body.String())
	fmt.Println(w.Header().Get("Altinn-DownstreamParameters"))
	// Output:
	// 200 [{"value":"A","label":"Jordbruk, skogbruk og fiske"}]
	// date=2026-01-01,id=6,language=nb,level=1,parentCode=,variant=
}
