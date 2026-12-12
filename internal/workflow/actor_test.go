package workflow

import (
	"errors"
	"testing"

	"altinn.studio/app-lib-go/internal/auth"
)

func TestActorFrom(t *testing.T) {
	tests := []struct {
		name     string
		p        *auth.Principal
		language string
		want     string
		wantErr  error
	}{
		{name: "user", p: &auth.Principal{Kind: auth.KindUser, UserID: 30001, PartyID: 530001, AuthLevel: 3}, language: "nn",
			want: `{"userId":30001,"authenticationLevel":3,"language":"nn"}`},
		{name: "user without language", p: &auth.Principal{Kind: auth.KindUser, UserID: 30001, AuthLevel: 2},
			want: `{"userId":30001,"authenticationLevel":2,"language":"nb"}`},
		{name: "service owner", p: &auth.Principal{Kind: auth.KindServiceOwner, Org: "ttd", OrgNumber: "991825827", AuthLevel: 3}, language: "en",
			want: `{"orgId":"ttd","authenticationLevel":3,"language":"en"}`},
		{name: "organisation", p: &auth.Principal{Kind: auth.KindOrganisation, OrgNumber: "991825827"}, wantErr: ErrActorForbidden},
		{name: "unknown", p: &auth.Principal{}, wantErr: errAnyActor},
		{name: "nil", wantErr: errAnyActor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ActorFrom(tt.p, tt.language)
			if tt.wantErr != nil {
				if err == nil || (tt.wantErr != errAnyActor && !errors.Is(err, tt.wantErr)) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if s := mustJSON(got); s != tt.want {
				t.Errorf("actor %s, want %s", s, tt.want)
			}
		})
	}
}

var errAnyActor = errors.New("any")

func TestActorPlatformUser(t *testing.T) {
	tests := []struct {
		name  string
		actor Actor
		want  string
	}{
		{"user", userActor(), `{"userId":30001,"nationalIdentityNumber":"01019050188","authenticationLevel":3}`},
		{"user without level", Actor{UserID: ptr(1), Language: "nb"}, `{"userId":1,"authenticationLevel":0}`},
		{"system user", Actor{SystemUserID: ptr("9c3e8f6a-0000-4000-8000-000000000000"), SystemUserOwnerOrgNo: ptr("991825827"), AuthenticationLevel: ptr(3)},
			`{"systemUserId":"9c3e8f6a-0000-4000-8000-000000000000","systemUserOwnerOrgNo":"991825827","authenticationLevel":3}`},
		{"service owner", Actor{OrgID: ptr("ttd"), AuthenticationLevel: ptr(3)}, `{"orgId":"ttd","authenticationLevel":3}`},
	}
	for _, tt := range tests {
		if got := mustJSON(tt.actor.PlatformUser()); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}
