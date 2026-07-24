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
)

var FFmPeg FfmpegUtility

func init() {
	FFmPeg = FfmpegUtility{}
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

func (ffmpegUtility FfmpegUtility) TranscodeVideo(parentCtx context.Context, filePath, transcoded_folder string) ([]string, error) {
	_, err := os.Stat(filePath)

	// Checking if the filePath is valid or not.
	if os.IsNotExist(err) {
		log.Printf("File %s doesn't exist.", filePath)
		return nil, err
	}

	// creating the transcoded folder path if it does not exist
	// transcoded folder is for the folder where we have the downloaded video and we want to create the
	// transcoded video inside the same folder.
	os.MkdirAll(transcoded_folder, 0755)

	// getting the file name
	originalFileName := filepath.Base(filePath)
	fileName := originalFileName
	file_extension := filepath.Ext(originalFileName)
	fileName = strings.TrimSuffix(fileName, file_extension)

	//creating directory with that file name inside the transcoded folder
	folder_path := filepath.Join(transcoded_folder, fileName)
	os.MkdirAll(folder_path, 0755)
	final_file_path := filepath.Join(folder_path, fileName+".m3u8")

	// args_arr := []string{"-i", filePath, "-c:v", "libx264", "-c:a", "aac", "-hls_time", "30", "-hls_list_size", "0", "-f", "hls", final_file_path}

	// this is a generic version which ignores the subtitles from the video
	args_arr := []string{
		"-i", filePath,
		"-map", "0:v:0",
		"-map", "0:a:0?",
		"-c:v", "libx264",
		"-preset", "faster",
		"-c:a", "aac",
		"-ac", "2",
		"-b:a", "160k",
		"-sn",
		"-hls_segment_type", "fmp4",
		"-hls_time", "30",
		"-hls_list_size", "0",
		"-f", "hls",
		final_file_path,
	}

	ctx, cancel := context.WithTimeout(parentCtx, time.Second*1000)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg", args_arr...)

	// Avoiding the buffer overflow bug by attaching the stderr and stdout of the executing command to the os.stdout and os.stderr

	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err != nil {
		log.Println(err)
		return nil, err
	}

	// executing the command and waiting for it to finish
	cmd.Start()

	// checking for the errors in the transcoding process
	err = cmd.Wait()

	if err != nil {
		return nil, err
	}

	// list of the file chunks produced after encoding the original file in the directory...
	chunkFilePathList := make([]string, 0)

	filesList, err := os.ReadDir(folder_path)
	for _, file_name := range filesList {
		if !file_name.IsDir() && file_name.Name() != originalFileName {
			chunkFilePathList = append(chunkFilePathList, filepath.Join(folder_path, file_name.Name()))
		}
	}

	return chunkFilePathList, err
}
