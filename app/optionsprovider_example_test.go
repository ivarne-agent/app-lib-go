package app_test

import (
	"context"
	"fmt"
	"log"
	"net/http/httptest"
	"os"

	"altinn.studio/app-lib-go/app"
)

// An options provider serves a code list from code: the frontend's api/options/{id} reaches it with the user's
// language and the component's queryParameters. A provider wins over a file options/<id>.json of the same id.
func ExampleApp_OptionsProvider() {
	a, err := app.New(app.WithFiles(os.DirFS("../internal/testdata"), "App"), quiet())
	if err != nil {
		log.Fatal(err)
	}
	a.OptionsProvider("frukt", func(ctx context.Context, r *app.OptionsRequest) (*app.OptionList, error) {
		label := map[string]string{"en": "Apple"}[r.Language]
		if label == "" {
			label = "Eple"
		}
		return &app.OptionList{
			Options:    []app.OptionItem{{Value: "eple", Label: label}},
			Parameters: map[string]string{"sesong": r.Query["sesong"]},
		}, nil
	})

	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/ttd/testapp/api/options/frukt?language=en&sesong=høst", nil))
	fmt.Println(w.Code, w.Body.String())
	fmt.Println(w.Header().Get("Altinn-DownstreamParameters"))
	// Output:
	// 200 [{"value":"eple","label":"Apple"}]
	// sesong=h%C3%B8st
}
