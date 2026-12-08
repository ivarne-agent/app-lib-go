package authorization

import "testing"

func TestUnparsableLevelObligationDeniesLevelZeroUser(t *testing.T) {
	level0 := []Claim{{Type: claimAuthLevel, Value: "0"}}
	for _, val := range []string{"abc", "", "3.0", "-1", "+3", " "} {
		t.Run("minimum "+val, func(t *testing.T) {
			r := Result{Decision: decisionPermit, Obligations: []Obligation{{AttributeAssignment: []AttributeAssignment{
				{Category: obligationMinLevel, Value: val}}}}}
			if d := Evaluate([]Result{r}, level0); d.Authorized {
				t.Fatalf("obligation %q permitted a level 0 user", val)
			}
			if d := EvaluateMulti(map[string]bool{}, []Result{r}, level0); len(d) != 0 {
				t.Fatalf("multi decision permitted for obligation %q: %v", val, d)
			}
		})
	}
}

func TestUnparsableOrgOrSystemUserObligationDenies(t *testing.T) {
	for _, cat := range []string{obligationMinLevelOrg, obligationMinLevelSys} {
		r := Result{Decision: decisionPermit, Obligations: []Obligation{{AttributeAssignment: []AttributeAssignment{
			{Category: obligationMinLevel, Value: "4"}, {Category: cat, Value: "abc"}}}}}
		claims := []Claim{{Type: claimAuthLevel, Value: "3"}, {Type: claimOrg, Value: "ttd"}}
		if d := Evaluate([]Result{r}, claims); d.Authorized {
			t.Fatalf("%s=abc permitted", cat)
		}
	}
}

func TestPlainLevelObligationStillWorks(t *testing.T) {
	r := Result{Decision: decisionPermit, Obligations: []Obligation{{AttributeAssignment: []AttributeAssignment{
		{Category: obligationMinLevel, Value: "3"}}}}}
	if d := Evaluate([]Result{r}, []Claim{{Type: claimAuthLevel, Value: "3"}}); !d.Authorized {
		t.Fatal("level 3 denied for obligation 3")
	}
	d := Evaluate([]Result{r}, []Claim{{Type: claimAuthLevel, Value: "2"}})
	if d.Authorized || d.RequiredAuthenticationLevel != "3" {
		t.Fatalf("decision = %+v", d)
	}
}
