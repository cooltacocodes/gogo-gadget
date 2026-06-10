package gogoGadget

import "testing"

func TestCreateYTDLInstance(t *testing.T) {
	tests := []struct {
		name string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			PreinstallYTDLP()
		})
	}
}

func Test_fetchYTAudio(t *testing.T) {
	type args struct {
		url string
	}
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"Sample1", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "test"},
	}
	
	PreinstallYTDLP() // Get YTDLP running first

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fetchYTAudio(tt.url); got != tt.want {
				t.Errorf("fetchYTAudio() = %v, want %v", got, tt.want)
			}
		})
	}
}
