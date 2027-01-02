package client

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"golang.org/x/image/riff"
	"golang.org/x/image/webp"
	"google.golang.org/protobuf/proto"
)

const (
	stickerSize             = 512
	maxStickerBytes         = 100 << 10
	maxAnimatedStickerBytes = 500 << 10
	// WhatsApp's published limits for animated stickers, in milliseconds.
	minStickerFrameMS     = 8
	maxStickerAnimationMS = 10_000
)

func (c *Client) uploadSticker(ctx context.Context, path string, upload func(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)) (*waProto.StickerMessage, error) {
	safePath, err := c.ValidateMediaPath(path)
	if err != nil {
		return nil, fmt.Errorf("media_path rejected: %w", err)
	}
	if !strings.EqualFold(filepath.Ext(safePath), ".webp") {
		return nil, errors.New("as_sticker requires a .webp file")
	}
	file, err := os.Open(safePath)
	if err != nil {
		return nil, fmt.Errorf("open sticker: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxAnimatedStickerBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read sticker: %w", err)
	}
	if len(data) > maxAnimatedStickerBytes {
		return nil, errors.New("sticker exceeds the limit of 100 KiB, or 500 KiB if animated")
	}
	animated, err := validateSticker(data)
	if err != nil {
		return nil, err
	}
	if !animated && len(data) > maxStickerBytes {
		return nil, errors.New("static sticker exceeds the 100 KiB limit")
	}
	resp, err := upload(ctx, data, whatsmeow.MediaImage)
	if err != nil {
		return nil, fmt.Errorf("error uploading sticker: %w", err)
	}
	return &waProto.StickerMessage{
		Mimetype:      proto.String("image/webp"),
		Width:         proto.Uint32(stickerSize),
		Height:        proto.Uint32(stickerSize),
		IsAnimated:    proto.Bool(animated),
		URL:           &resp.URL,
		DirectPath:    &resp.DirectPath,
		MediaKey:      resp.MediaKey,
		FileEncSHA256: resp.FileEncSHA256,
		FileSHA256:    resp.FileSHA256,
		FileLength:    &resp.FileLength,
	}, nil
}

// validateSticker checks a static or animated WebP sticker and reports whether
// it is animated. Static images are fully decoded; for animations the container,
// frame bounds and timing are checked, because x/image/webp cannot decode them.
func validateSticker(data []byte) (bool, error) {
	invalid := errors.New("invalid sticker: expected a valid WebP file")
	dimensions := errors.New("sticker must be 512 × 512 pixels")
	if len(data) < 12 || binary.LittleEndian.Uint32(data[4:8]) != uint32(len(data)-8) {
		return false, invalid
	}
	form, chunks, err := riff.NewReader(bytes.NewReader(data))
	if err != nil || string(form[:]) != "WEBP" {
		return false, invalid
	}
	// Decode stops at the first image. Check every chunk for animation and
	// malformed lengths, including chunks after the image.
	seenImage, animated, seenAnim := false, false, false
	frames, totalMS := 0, uint32(0)
	for first := true; ; first = false {
		id, length, chunk, err := chunks.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false, invalid
		}
		switch string(id[:]) {
		case "ANIM":
			if !animated || seenAnim || frames > 0 || length != 6 {
				return false, invalid
			}
			seenAnim = true
		case "ANMF":
			if !seenAnim {
				return false, invalid
			}
			ms, err := stickerFrame(chunk, length)
			if err != nil {
				return false, err
			}
			frames++
			if totalMS += ms; totalMS > maxStickerAnimationMS {
				return false, errors.New("animated sticker must last at most 10 seconds")
			}
		case "VP8X":
			var header [10]byte
			if !first || length != uint32(len(header)) {
				return false, invalid
			}
			if _, err := io.ReadFull(chunk, header[:]); err != nil {
				return false, invalid
			}
			animated = header[0]&0x02 != 0
			// Bound the canvas before the decoder can allocate its alpha plane.
			if binary.LittleEndian.Uint32(header[4:8])&0xffffff != stickerSize-1 ||
				binary.LittleEndian.Uint32(header[6:10])>>8 != stickerSize-1 {
				return false, dimensions
			}
		case "VP8 ", "VP8L":
			if seenImage {
				return false, invalid
			}
			seenImage = true
		}
	}
	if animated {
		if frames == 0 || seenImage {
			return false, invalid
		}
		return true, nil
	}
	config, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil || !seenImage {
		return false, invalid
	}
	if config.Width != stickerSize || config.Height != stickerSize {
		return false, dimensions
	}
	if _, err := webp.Decode(bytes.NewReader(data)); err != nil {
		return false, invalid
	}
	return false, nil
}

// stickerFrame checks one ANMF chunk and returns its duration in milliseconds.
func stickerFrame(r io.Reader, length uint32) (uint32, error) {
	invalid := errors.New("invalid sticker: malformed animation frame")
	// 16 bytes of frame header, then at least one image chunk header.
	var b [16]byte
	if length < uint32(len(b))+8 {
		return 0, invalid
	}
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, invalid
	}
	u24 := func(i int) uint32 { return uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 }
	if u24(0)*2+u24(6)+1 > stickerSize || u24(3)*2+u24(9)+1 > stickerSize {
		return 0, invalid
	}
	left := int64(length) - int64(len(b))
	for seenImage := false; left > 0; {
		var h [8]byte
		if left < int64(len(h)) {
			return 0, invalid
		}
		if _, err := io.ReadFull(r, h[:]); err != nil {
			return 0, invalid
		}
		size := int64(binary.LittleEndian.Uint32(h[4:]))
		size += size & 1
		if left -= int64(len(h)) + size; left < 0 {
			return 0, invalid
		}
		switch string(h[:4]) {
		case "VP8 ", "VP8L":
			if seenImage || size == 0 {
				return 0, invalid
			}
			seenImage = true
		}
		if _, err := io.CopyN(io.Discard, r, size); err != nil {
			return 0, invalid
		}
		if left == 0 && !seenImage {
			return 0, invalid
		}
	}
	ms := u24(12)
	if ms < minStickerFrameMS {
		return 0, errors.New("animated sticker frames must last at least 8 ms")
	}
	return ms, nil
}
