package gogoGadget

import "testing"

func Test_fetchYTAudio(t *testing.T) {
	type args struct {
		url string
	}
	tests := []struct {
		name string
		url  string
		want string
	}{
		//TODO: Write proper test wants
		{"The Best Video", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "test"},
		{"Crazy Frog", "https://www.youtube.com/watch?v=k85mRPqvMbE", "test"},
	}
	
	PreinstallYTDLP() // Check/install dependencies for YTDLP first

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fetchYTAudio(tt.url); got != tt.want {
				t.Errorf("fetchYTAudio() = %v, want %v", got, tt.want)
			}
		})
	}
}
