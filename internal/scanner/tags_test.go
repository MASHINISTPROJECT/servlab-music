package scanner

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestReadID3AndFLACMetadata(t *testing.T) {
	root := t.TempDir()
	jpeg := []byte{0xff, 0xd8, 0xff, 0xd9}
	mp3Path := filepath.Join(root, "tagged.mp3")
	if err := os.WriteFile(mp3Path, makeID3(jpeg), 0o600); err != nil {
		t.Fatal(err)
	}
	mp3, err := readTrack(mp3Path)
	if err != nil {
		t.Fatal(err)
	}
	if mp3.Title != "MP3 title" || mp3.Artist != "MP3 artist" || mp3.Album != "MP3 album" || mp3.CoverMIME != "image/jpeg" || !bytes.Equal(mp3.CoverData, jpeg) {
		t.Fatalf("unexpected MP3 metadata: %+v", mp3)
	}

	png := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	flacPath := filepath.Join(root, "tagged.flac")
	if err := os.WriteFile(flacPath, makeFLAC(png), 0o600); err != nil {
		t.Fatal(err)
	}
	flac, err := readTrack(flacPath)
	if err != nil {
		t.Fatal(err)
	}
	if flac.Title != "FLAC title" || flac.Artist != "FLAC artist" || flac.Album != "FLAC album" || flac.CoverMIME != "image/png" || !bytes.Equal(flac.CoverData, png) {
		t.Fatalf("unexpected FLAC metadata: %+v", flac)
	}
}

func makeID3(cover []byte) []byte {
	frames := make([]byte, 0)
	for _, frame := range []struct {
		id    string
		value string
	}{
		{"TIT2", "MP3 title"},
		{"TPE1", "MP3 artist"},
		{"TALB", "MP3 album"},
	} {
		frames = append(frames, id3Frame(frame.id, append([]byte{0}, []byte(frame.value)...))...)
	}
	apic := []byte{0}
	apic = append(apic, []byte("image/jpeg")...)
	apic = append(apic, 0, 3, 0)
	apic = append(apic, cover...)
	frames = append(frames, id3Frame("APIC", apic)...)

	result := []byte{'I', 'D', '3', 3, 0, 0, 0, 0, 0, 0}
	size := len(frames)
	result[6] = byte(size >> 21 & 0x7f)
	result[7] = byte(size >> 14 & 0x7f)
	result[8] = byte(size >> 7 & 0x7f)
	result[9] = byte(size & 0x7f)
	return append(result, frames...)
}

func id3Frame(id string, payload []byte) []byte {
	result := []byte(id)
	size := make([]byte, 4)
	binary.BigEndian.PutUint32(size, uint32(len(payload)))
	result = append(result, size...)
	result = append(result, 0, 0)
	return append(result, payload...)
}

func makeFLAC(cover []byte) []byte {
	comments := bytes.NewBuffer(nil)
	writeLittleString(comments, "vendor")
	writeUint32Little(comments, 3)
	for _, comment := range []string{"TITLE=FLAC title", "ARTIST=FLAC artist", "ALBUM=FLAC album"} {
		writeLittleString(comments, comment)
	}

	picture := bytes.NewBuffer(nil)
	writeUint32Big(picture, 3)
	writeBigString(picture, "image/png")
	writeBigString(picture, "")
	writeUint32Big(picture, 1)
	writeUint32Big(picture, 1)
	writeUint32Big(picture, 24)
	writeUint32Big(picture, 0)
	writeUint32Big(picture, uint32(len(cover)))
	picture.Write(cover)

	result := []byte("fLaC")
	result = append(result, flacBlock(4, comments.Bytes(), false)...)
	result = append(result, flacBlock(6, picture.Bytes(), true)...)
	return result
}

func flacBlock(blockType byte, data []byte, last bool) []byte {
	header := []byte{blockType, byte(len(data) >> 16), byte(len(data) >> 8), byte(len(data))}
	if last {
		header[0] |= 0x80
	}
	return append(header, data...)
}

func writeLittleString(buffer *bytes.Buffer, value string) {
	writeUint32Little(buffer, uint32(len(value)))
	buffer.WriteString(value)
}

func writeBigString(buffer *bytes.Buffer, value string) {
	writeUint32Big(buffer, uint32(len(value)))
	buffer.WriteString(value)
}

func writeUint32Little(buffer *bytes.Buffer, value uint32) {
	var data [4]byte
	binary.LittleEndian.PutUint32(data[:], value)
	buffer.Write(data[:])
}

func writeUint32Big(buffer *bytes.Buffer, value uint32) {
	var data [4]byte
	binary.BigEndian.PutUint32(data[:], value)
	buffer.Write(data[:])
}
