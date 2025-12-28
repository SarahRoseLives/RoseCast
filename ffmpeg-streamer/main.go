package main

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const (
	streamDir  = "./stream"
	streamPort = "8080"
)

func main() {
	// Create stream directory
	if err := os.MkdirAll(streamDir, 0755); err != nil {
		log.Fatalf("Failed to create stream directory: %v", err)
	}

	// Clean up old stream files
	cleanupStreamDir()

	// Start FFmpeg capture and HLS encoding
	ffmpegCmd := startFFmpeg()
	
	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start HTTP server in a goroutine
	go startHTTPServer()

	log.Println("RoseCast Streamer started successfully!")
	log.Printf("Stream URL: http://192.168.1.240:%s/stream.m3u8\n", streamPort)
	log.Println("Press Ctrl+C to stop...")

	// Wait for shutdown signal
	<-sigChan
	log.Println("\nShutting down...")

	// Kill FFmpeg process
	if ffmpegCmd.Process != nil {
		ffmpegCmd.Process.Kill()
	}

	// Cleanup
	cleanupStreamDir()
	log.Println("Shutdown complete")
}

func startFFmpeg() *exec.Cmd {
	// FFmpeg command to capture screen and audio, encode to HLS with low latency
	args := []string{
		"-f", "x11grab",
		"-video_size", "1920x1080",
		"-framerate", "30",
		"-i", ":0.0",
		"-f", "pulse",
		"-i", "default",
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-tune", "zerolatency",
		"-b:v", "3000k",
		"-maxrate", "3500k",
		"-bufsize", "1500k",
		"-pix_fmt", "yuv420p",
		"-g", "30",
		"-keyint_min", "30",
		"-sc_threshold", "0",
		"-probesize", "32",
		"-analyzeduration", "0",
		"-fflags", "nobuffer",
		"-flags", "low_delay",
		"-c:a", "aac",
		"-b:a", "128k",
		"-ar", "44100",
		"-f", "hls",
		"-hls_time", "1",
		"-hls_list_size", "3",
		"-hls_flags", "delete_segments+omit_endlist",
		"-start_number", "1",
		"-hls_segment_filename", filepath.Join(streamDir, "segment%03d.ts"),
		filepath.Join(streamDir, "stream.m3u8"),
	}

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Println("Starting FFmpeg screen capture...")
	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start FFmpeg: %v", err)
	}

	// Give FFmpeg a moment to create initial files
	time.Sleep(3 * time.Second)

	return cmd
}

func startHTTPServer() {
	// Serve the stream directory
	fs := http.FileServer(http.Dir(streamDir))
	
	// Add CORS headers for cross-origin access
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		
		// Set appropriate content types
		if filepath.Ext(r.URL.Path) == ".m3u8" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		} else if filepath.Ext(r.URL.Path) == ".ts" {
			w.Header().Set("Content-Type", "video/MP2T")
		}
		
		fs.ServeHTTP(w, r)
	})

	log.Printf("HTTP server listening on port %s\n", streamPort)
	if err := http.ListenAndServe(":"+streamPort, nil); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}

func cleanupStreamDir() {
	files, err := filepath.Glob(filepath.Join(streamDir, "*"))
	if err != nil {
		return
	}
	for _, file := range files {
		os.Remove(file)
	}
}
