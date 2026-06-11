package gogoGadget

import (
	"context"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strconv"

	"github.com/lrstanley/go-ytdlp"
)

func PreinstallYTDLP() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Error while installing YTDLP dependencies - Error:\n", r)
		}
	}()

	ytdlp.MustInstall(context.Background(), nil)
	ytdlp.MustInstallFFmpeg(context.Background(), nil)
}

func DownloadYouTubeAudio(ctx context.Context, youtubeURL string) (string, error) {
	ytProcessID := strconv.Itoa(rand.IntN(999))
	fmt.Println(ytProcessID + ` -> Beginning YouTube audio download operation...`)

	baseName := filepath.Join("../RetrievedMedia/*")
	outputTemplate := baseName + "%(title)s.%(ext)s"

	cmd := ytdlp.New().
		// Extract audio track only (equivalent to yt-dlp -x)
		ExtractAudio().
		// Specify target format (mp3, m4a, opus, flac, etc.)
		AudioFormat("opus").
		// Choose audio quality (0 is the best/highest VBR)
		AudioQuality("0").
		// Define download output template name
		Output(outputTemplate)

	result, commandErr := cmd.Run(ctx, youtubeURL)

	if commandErr != nil || result.ExitCode != 0 {
		return "", fmt.Errorf("yt-dlp failed: %w", commandErr)
	}

	var videoTitle string = ""
	extractedInfo, infoErr := result.GetExtractedInfo()
	if infoErr == nil && len(extractedInfo) > 0 {
		videoTitle = *extractedInfo[0].Title
	}

	matches, err := filepath.Glob(baseName + ".#" + videoTitle)
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("No matching audio file found after download.")
	}

	fmt.Println(ytProcessID + ` -> Finished download operation!`)
	return matches[0], nil
}
