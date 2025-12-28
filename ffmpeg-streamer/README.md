# RoseCast FFmpeg Streamer

Captures desktop video and audio using FFmpeg and streams it as HLS to the Roku channel.

## Prerequisites

- FFmpeg installed with x11grab and pulse audio support
- Go 1.21 or later
- PulseAudio for audio capture

## Installation

```bash
# Install FFmpeg (if not already installed)
sudo apt-get install ffmpeg

# Build the streamer
go build -o rosecast-streamer
```

## Usage

```bash
# Run the streamer
./rosecast-streamer
```

The stream will be available at: `http://192.168.1.240:8080/stream.m3u8`

## Configuration

Edit `main.go` to adjust:
- Video resolution (default: 1920x1080)
- Frame rate (default: 30 fps)
- Video bitrate (default: 2500k)
- Audio bitrate (default: 128k)
- HLS segment duration (default: 2 seconds)

## Troubleshooting

### Audio Issues
List available PulseAudio sources:
```bash
pactl list sources short
```

Update the `-i` parameter in `main.go` to use the correct source.

### Display Issues
List X11 displays:
```bash
echo $DISPLAY
```

Update the `-i :0.0` parameter to match your display.
