package ffmpeg_utility

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

var transcoded_folder string

func init() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	transcoded_folder = os.Getenv("TRANSCODED_FOLDER_PATH")
}

type FfmpegUtility struct {
}

// Get video quality for a given video file path.
func (ffmpegUtility FfmpegUtility) getVideoQuality(parentCtx context.Context, filePath string) (int, int, error) {
	_, err := os.Stat(filePath)

	if os.IsNotExist(err) {
		log.Printf("File %s doesn't exist.", filePath)
		return 0, 0, err
	}

	ctx, cancel := context.WithTimeout(parentCtx, time.Second*1000)
	defer cancel()

	// ffmpeg command to get the video quality
	cmd_text := strings.Split("-v quiet -print_format json -show_format -show_streams", " ")

	// appendint the file path
	cmd_text = append(cmd_text, filePath)

	cmd := exec.CommandContext(ctx, "ffprobe", cmd_text...)
	stdout, err := cmd.StdoutPipe()

	if err != nil {
		log.Println(err)
		return 0, 0, err
	}

	cmd.Start()

	var result map[string]any
	if err := json.NewDecoder(stdout).Decode(&result); err != nil {
		log.Println(err)
		return 0, 0, err
	}

	cmd.Wait()

	res, _ := result["streams"]
	var video_quality, video_width int
	for _, stream_map_interface := range res.([]any) {
		stream_map := stream_map_interface.(map[string]any)
		if codec_type, ok := stream_map["codec_type"]; ok && codec_type == "video" {
			v_quality, ok := stream_map["coded_height"]
			if ok {
				video_quality = int(v_quality.(float64))
			}

			v_width, ok := stream_map["coded_width"]
			if ok {
				video_width = int(v_width.(float64))
			}
		}

	}
	return video_quality, video_width, nil
}

// Set the quality of the video stream.

func (ffmpegUtility FfmpegUtility) TranscodeVideo(parentCtx context.Context, filePath string) error {
	_, err := os.Stat(filePath)

	if os.IsNotExist(err) {
		log.Printf("File %s doesn't exist.", filePath)
		return err
	}
	// creating the transcoded folder path if it does not exist
	os.MkdirAll(transcoded_folder, 0755)
	log.Println("here is the transcoded folder path: ", transcoded_folder)
	// getting the file name
	fileName := filepath.Base(filePath)
	file_extension := filepath.Ext(fileName)
	fileName = strings.TrimSuffix(fileName, file_extension)

	//creating directory with that file name inside the transcoded folder
	folder_path := filepath.Join(transcoded_folder, fileName)
	os.MkdirAll(folder_path, 0755)
	final_file_path := filepath.Join(folder_path, fileName+".m3u8")

	args_arr := []string{"-i", filePath, "-c:v", "libx264", "-c:a", "aac", "-hls_time", "10", "-hls_list_size", "0", "-f", "hls", final_file_path}
	ctx, cancel := context.WithTimeout(parentCtx, time.Second*1000)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg", args_arr...)

	if err != nil {
		log.Println(err)
		return err
	}
	cmd.Start()
	err = cmd.Wait()
	return err
}
