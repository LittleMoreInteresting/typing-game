package data

import (
	"reflect"
	"testing"
)

func TestStringArrayScan(t *testing.T) {
	cases := []struct {
		name    string
		input   any
		want    []string
		wantErr bool
	}{
		{"nil", nil, nil, false},
		{"empty array bytes", []byte("{}"), []string{}, false},
		{"simple bytes", []byte("{a,b,c}"), []string{"a", "b", "c"}, false},
		{"simple string", "{x,y}", []string{"x", "y"}, false},
		{"quoted comma inside value", []byte(`{"a,b",c}`), []string{"a,b", "c"}, false},
		{"escaped quote inside value", []byte(`{"say \"hi\"",x}`), []string{`say "hi"`, "x"}, false},
		{"single value", "{solo}", []string{"solo"}, false},
		{"unsupported type", 42, nil, true},
		{"not an array literal", "notanarray", nil, true},
		{"unterminated quote", `{"abc}`, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var a StringArray
			err := a.Scan(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %v)", []string(a))
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual([]string(a), tc.want) {
				t.Errorf("expected %v, got %v", tc.want, []string(a))
			}
		})
	}
}

func TestStringArrayValue(t *testing.T) {
	cases := []struct {
		name  string
		input StringArray
		want  string
	}{
		{"nil", nil, "{}"},
		{"empty", StringArray{}, "{}"},
		{"simple", StringArray{"a", "b"}, `{"a","b"}`},
		{"value with comma", StringArray{"a,b"}, `{"a,b"}`},
		{"value with quote", StringArray{`say "hi"`}, `{"say \"hi\""}`},
		{"value with backslash", StringArray{`a\b`}, `{"a\\b"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := tc.input.Value()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if v.(string) != tc.want {
				t.Errorf("expected %q, got %q", tc.want, v.(string))
			}
		})
	}
}

func TestStringArrayRoundTrip(t *testing.T) {
	original := StringArray{"classic", "a,b", `quote "inside"`, `back\slash`, "日本語"}
	v, err := original.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	var scanned StringArray
	if err := scanned.Scan([]byte(v.(string))); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if !reflect.DeepEqual(original, scanned) {
		t.Errorf("round trip mismatch: %v != %v", original, scanned)
	}
}
