package gogoGadget_test

import (
	gogoGadget "joe/gogo_gadget/bot/abilities"
	gadgetConfig "joe/gogo_gadget/bot/config"
	"strings"
	"testing"
)

func TestSearchFirstGif(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		query   string
		want    string
		wantErr bool
	}{
		{"Finding a 'cat' gif", "Cat", ".giphy.com/", false},
		{"Finding a 'dog' gif", "Dog", ".giphy.com/", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := gogoGadget.SearchFirstGif(gadgetConfig.GiphyAPIKey, tt.query)
            
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("SearchFirstGif() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("SearchFirstGif() succeeded unexpectedly")
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("A giphy media URL wasn't returned - Error: %v", gotErr)
			}
		})
	}
}
