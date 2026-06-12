package gogoGadget

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/bwmarrin/discordgo"
)

const TestAudioFile = "./testdata/TestAudio.mp3"

func GetUserVoiceChannelID(session *discordgo.Session, guildID, userID string) (string, error) {
	guild, err := session.Guild(guildID)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve guild: %w", err)
	}

	for _, state := range guild.VoiceStates {
		if state.UserID == userID && state.ChannelID != "" {
			return state.ChannelID, nil
		}
	}

	return "", fmt.Errorf("user is not in a voice channel")
}

func JoinVoiceChannel(session *discordgo.Session, guildID, channelID string) (*discordgo.VoiceConnection, error) {
	vc, err := session.ChannelVoiceJoin(guildID, channelID, false, true)
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(10 * time.Second)
	for !vc.Ready {
		if time.Now().After(deadline) {
			vc.Disconnect()
			return nil, fmt.Errorf("voice connection timed out")
		}
		time.Sleep(100 * time.Millisecond)
	}

	if err := vc.Speaking(true); err != nil {
		vc.Disconnect()

		return nil, fmt.Errorf("Error while attempting to create speaking notifcation")
	}

	return vc, nil
}

func PlayTestAudio(session *discordgo.Session, guildID, channelID string) error {
	audioPath, filePathErr := filepath.Abs(TestAudioFile)
	if filePathErr != nil {
		return filePathErr
	}

	vc, err := JoinVoiceChannel(session, guildID, channelID)
	if err != nil {
		return err
	}
	defer func() {
		_ = vc.Speaking(false)
		vc.Disconnect()
	}()

	return StreamAudioFileToVoice(vc, audioPath)
}

func PlayYouTubeAudio(session *discordgo.Session, guildID, channelID, youtubeURL string) error {
	vc, err := JoinVoiceChannel(session, guildID, channelID)
	if err != nil {
		return err
	}
	defer func() {
		_ = vc.Speaking(false)
		vc.Disconnect()
	}()

	audioPath, err := DownloadYouTubeAudio(context.Background(), youtubeURL)
	if err != nil {
		return err
	}
	defer os.Remove(audioPath)

	return StreamAudioFileToVoice(vc, audioPath)
}

func StreamAudioFileToVoice(vc *discordgo.VoiceConnection, inputPath string) error {
	ffmpegCmd := exec.Command("ffmpeg",
		"-hide_banner",
		"-loglevel", "error",
		"-i", inputPath,
		"-ac", "2",
		"-ar", "48000",
		"-c:a", "libopus",
		"-b:a", "128k",
		"-vbr", "on",
		"-compression_level", "10",
		"-frame_duration", "20",
		"-application", "audio",
		"-f", "ogg",
		"pipe:1",
	)

	stdout, err := ffmpegCmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to open ffmpeg stdout: %w", err)
	}

	stderr := &bytes.Buffer{}
	ffmpegCmd.Stderr = stderr

	if err := ffmpegCmd.Start(); err != nil {
		return fmt.Errorf("failed to start ffmpeg: %w: %s", err, stderr.String())
	}

	r := bufio.NewReader(stdout)
	var packetBuffer []byte
	packetCount := 0

	for {
		header := make([]byte, 27)
		if _, err := io.ReadFull(r, header); err != nil {
			if err == io.EOF {
				break
			}
			_ = ffmpegCmd.Process.Kill()
			return fmt.Errorf("failed to read ogg page header: %w", err)
		}
		if string(header[0:4]) != "OggS" {
			_ = ffmpegCmd.Process.Kill()
			return fmt.Errorf("invalid ogg capture pattern")
		}

		segmentCount := int(header[26])
		segmentTable := make([]byte, segmentCount)
		if _, err := io.ReadFull(r, segmentTable); err != nil {
			_ = ffmpegCmd.Process.Kill()
			return fmt.Errorf("failed to read ogg segment table: %w", err)
		}

		bodyLen := 0
		for _, seg := range segmentTable {
			bodyLen += int(seg)
		}

		body := make([]byte, bodyLen)
		if _, err := io.ReadFull(r, body); err != nil {
			_ = ffmpegCmd.Process.Kill()
			return fmt.Errorf("failed to read ogg page body: %w", err)
		}

		bodyOffset := 0
		for _, seg := range segmentTable {
			packetBuffer = append(packetBuffer, body[bodyOffset:bodyOffset+int(seg)]...)
			bodyOffset += int(seg)
			if seg < 255 {
				if packetCount >= 2 {
					packet := append([]byte(nil), packetBuffer...)
					select {
					case vc.OpusSend <- packet:
					case <-time.After(5 * time.Second):
						_ = ffmpegCmd.Process.Kill()
						return fmt.Errorf("timeout sending audio packet")
					}
					time.Sleep(20 * time.Millisecond)
				}
				packetCount++
				packetBuffer = packetBuffer[:0]
			}
		}
	}

	if err := ffmpegCmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg exited with error: %w: %s", err, stderr.String())
	}

	return nil
}
