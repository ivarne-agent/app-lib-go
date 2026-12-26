package ssb

// Classification is the id of an SSB classification
// (https://data.ssb.no/api/klass/v1/classifications?size=150). The constants are the ones .NET's Classification
// enum names; any other id works too, as Classification(id).
type Classification int

const (
	Sex                         Classification = 2   // Standard for kjønn
	IndustryGrouping            Classification = 6   // Standard for næringsgruppering
	Occupations                 Classification = 7   // Standard for yrkesklassifisering
	MaritalStatus               Classification = 19  // Standard for sivilstand
	BaseAmountNationalInsurance Classification = 20  // Standard for grunnbeløpet i folketrygden (beløp pr. 1.5)
	Counties                    Classification = 104 // Standard for fylker
	Municipalities              Classification = 131 // Standard for kommuner
	Countries                   Classification = 552 // Standard for landkoder (alfa-3)
)
