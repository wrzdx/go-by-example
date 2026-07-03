package url

import "testing"

var parseTests = []struct {
	name string
	uri  string
	want *URL
}{
	{
		name: "full",
		uri:  "https://github.com/wrzdx",
		want: &URL{
			Scheme: "https", Host: "github.com",
			Path: "wrzdx",
		},
	},
	{
		name: "without_path",
		uri:  "https://github.com",
		want: &URL{
			Scheme: "https",
			Host:   "github.com",
			Path:   "",
		},
	},
	{
		name: "with_data_scheme",
		uri:  "data:text/plain;base64,R28gYnkgRXhhbXBsZQ==",
		want: &URL{Scheme: "data"},
	},
}

func TestParse(t *testing.T) {
	for _, tt := range parseTests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.uri)
			if err != nil {
				t.Fatalf(
					"Parse(%q) err = %v, want <nil>",
					tt.uri, err,
				)
			}
			if *got != *tt.want {
				t.Errorf(
					"Parse(%q)\ngot %#v\nwant %#v",
					tt.uri, got, tt.want,
				)
			}
		})
	}
}

func TestURLString(t *testing.T) {
	u := &URL{
		Scheme: "https",
		Host:   "github.com",
		Path:   "inancgumus",
	}
	got := u.String()
	want := "https://github.com/inancgumus"
	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestParseWithoutScheme(t *testing.T) {
	const uri = "github.com"
	_, err := Parse(uri)
	if err == nil {
		t.Fatalf("Parse(%q), expected err", uri)
	}
}
