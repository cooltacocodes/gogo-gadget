package gogoGadget

import (
	"context"
	"strings"
	"testing"
)

func Test_DownloadYouTubeAudio(t *testing.T) {
	type args struct {
		url string
	}
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"The Best Video",
			"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "#Rick Astley"},
		{"Crazy Frog",
			"https://www.youtube.com/watch?v=k85mRPqvMbE", "#Crazy Frog"},
	}

	PreinstallYTDLP() // Check/install dependencies for YTDLP first

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := DownloadYouTubeAudio(context.Background(), tt.url); !strings.Contains(got, tt.want) {
				if err != nil {
					t.Errorf("Error occured while processing %v - %v", tt.name, err)
				}
				t.Errorf("Title of YouTube download '%v' doesn't include target name: %v", got, tt.want)
			}
		})
	}
}
