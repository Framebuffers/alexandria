package feature_test

import (
	"encoding/json"
	"encoding/xml"
	"testing"

	"github.com/framebuffers/alexandria/bcn"
)

func TestDateReadsEveryFormatBCNSends(t *testing.T) {
	for in, want := range map[string]string{
		"2023-12-09":           "2023-12-09",
		"09-DIC-2023":          "2023-12-09",
		"01-AGO-1850":          "1850-08-01",
		"27-11-2026":           "2026-11-27",
		"2005-09-17T00:00:00Z": "2005-09-17",
	} {
		var d bcn.Date
		if err := d.UnmarshalText([]byte(in)); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if got := d.Format("2006-01-02"); got != want {
			t.Errorf("%q: got %s, want %s", in, got, want)
		}
	}
}

func TestDateWorksInJSONAndXML(t *testing.T) {
	var j struct {
		D bcn.Date `json:"d"`
	}
	if err := json.Unmarshal([]byte(`{"d":"2025-05-29"}`), &j); err != nil {
		t.Fatalf("json: %v", err)
	}
	var x struct {
		D bcn.Date `xml:"d,attr"`
	}
	if err := xml.Unmarshal([]byte(`<r d="29-MAY-2025"/>`), &x); err != nil {
		t.Fatalf("xml: %v", err)
	}
	if j.D != x.D {
		t.Errorf("json %v and xml %v differ", j.D, x.D)
	}
	out, _ := json.Marshal(x)
	if string(out) != `{"D":"2025-05-29"}` {
		t.Errorf("marshal: %s", out)
	}
}

func TestDateEmptyIsZeroAndJunkIsAnError(t *testing.T) {
	var d bcn.Date
	if err := d.UnmarshalText([]byte("")); err != nil || !d.IsZero() {
		t.Errorf("empty: err=%v zero=%v", err, d.IsZero())
	}
	if err := d.UnmarshalText([]byte("junk")); err == nil {
		t.Error("junk: want an error")
	}
}
