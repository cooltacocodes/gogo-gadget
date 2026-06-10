package gogoGadget

import (
	"context"
	"fmt"
	"time"

	"github.com/lrstanley/go-ytdlp"
)

func PreinstallYTDLP() {
	ytdlp.MustInstall(context.Background(), nil)

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Error while installing YTDLP dependencies - Error:\n", r)
		}
	}()
}

func fetchYTAudio(url string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dl := ytdlp.New().
		FormatSort("res,ext:mp4:m4a").
        ExtractAudio()          // Enable audio extraction
		//!AudioFormat("mp3").         // Convert audio to MP3 format
		//!AudioQuality("0").          // Best quality VBR (0 is highest, 9 is lowest)
		//!Output("%(title)s.%(ext)s")

	result, err := dl.Run(ctx, url)
	if err != nil {
		panic(err)
	}
    


    result.GetExtractedInfo()
	return url //TODO: nah bruh we don't want a string!
}
