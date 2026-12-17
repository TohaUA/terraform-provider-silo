package silo

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestNotifyReadCommonFields_EnableSpellings(t *testing.T) {
	cases := map[string]bool{
		"true":     true,
		"1":        true,
		"enabled":  true,
		"on":       true,
		"false":    false,
		"0":        false,
		"disabled": false,
		"off":      false,
	}
	for raw, want := range cases {
		r := &schema.Resource{Schema: map[string]*schema.Schema{"enable": {Type: schema.TypeBool, Optional: true}}}
		d := r.TestResourceData()
		if diags := notifyReadCommonFields(map[string]string{"enable": raw}, d); diags.HasError() {
			t.Fatalf("enable=%q: unexpected error: %v", raw, diags)
		}
		if got := d.Get("enable").(bool); got != want {
			t.Errorf("enable=%q: got %v, want %v", raw, got, want)
		}
	}
}

func TestNotifyReadCommonFields_UnknownEnableIsAnError(t *testing.T) {
	r := &schema.Resource{Schema: map[string]*schema.Schema{"enable": {Type: schema.TypeBool, Optional: true}}}
	d := r.TestResourceData()
	if diags := notifyReadCommonFields(map[string]string{"enable": "yes"}, d); !diags.HasError() {
		t.Fatal(`enable="yes": expected an error diagnostic`)
	}
}

// A target whose enable key carries no value read as off before the reads
// moved to parseMinioBool; it must not start failing the refresh.
func TestNotifyReadCommonFields_EmptyEnableIsOff(t *testing.T) {
	r := &schema.Resource{Schema: map[string]*schema.Schema{"enable": {Type: schema.TypeBool, Optional: true}}}
	d := r.TestResourceData()
	if diags := notifyReadCommonFields(map[string]string{"enable": ""}, d); diags.HasError() {
		t.Fatalf(`enable="": unexpected error: %v`, diags)
	}
	if d.Get("enable").(bool) {
		t.Error(`enable="": got true, want false`)
	}
}
