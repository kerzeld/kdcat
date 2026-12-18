package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
)

type firefoxColor struct {
	Key   string
	Color string
}

var firefoxColors = []firefoxColor{
	{"toolbar", "base"},
	{"toolbar_text", "text"},
	{"frame", "mantle"},
	{"tab_background_text", "text"},
	{"toolbar_field", "base"},
	{"toolbar_field_text", "text"},
	{"tab_line", "accent"},
	{"popup", "mantle"},
	{"popup_text", "text"},
	{"button_background_active", "surface0"},
	{"frame_inactive", "mantle"},
	{"icons_attention", "accent"},
	{"icons", "accent"},
	{"ntp_background", "mantle"},
	{"ntp_text", "text"},
	{"popup_border", "accent"},
	{"popup_highlight_text", "text"},
	{"popup_highlight", "surface2"},
	{"sidebar_border", "accent"},
	{"sidebar_highlight_text", "overlay1"},
	{"sidebar_highlight", "accent"},
	{"sidebar_text", "text"},
	{"sidebar", "mantle"},
	{"tab_background_separator", "accent"},
	{"tab_loading", "accent"},
	{"tab_selected", "crust"},
	{"tab_text", "text"},
	{"toolbar_bottom_separator", "mantle"},
	{"toolbar_field_border_focus", "accent"},
	{"toolbar_field_border", "mantle"},
	{"toolbar_field_focus", "mantle"},
	{"toolbar_field_highlight_text", "mantle"},
	{"toolbar_field_highlight", "accent"},
	{"toolbar_field_separator", "accent"},
	{"toolbar_vertical_separator", "accent"},
}

func writeMsgpackMapHeader(buf *bytes.Buffer, n int) {
	switch {
	case n < 16:
		buf.WriteByte(0x80 | byte(n))
	case n <= 0xffff:
		buf.WriteByte(0xde)
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], uint16(n))
		buf.Write(b[:])
	default:
		buf.WriteByte(0xdf)
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(n))
		buf.Write(b[:])
	}
}

func writeMsgpackString(buf *bytes.Buffer, s string) {
	n := len(s)
	switch {
	case n < 32:
		buf.WriteByte(0xa0 | byte(n))
	case n <= 0xff:
		buf.WriteByte(0xd9)
		buf.WriteByte(byte(n))
	case n <= 0xffff:
		buf.WriteByte(0xda)
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], uint16(n))
		buf.Write(b[:])
	default:
		buf.WriteByte(0xdb)
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(n))
		buf.Write(b[:])
	}
	buf.WriteString(s)
}

func writeMsgpackInt(buf *bytes.Buffer, v int) {
	switch {
	case v >= 0 && v < 0x80:
		buf.WriteByte(byte(v))
	case v >= 0 && v <= 0xff:
		buf.WriteByte(0xcc)
		buf.WriteByte(byte(v))
	case v >= 0 && v <= 0xffff:
		buf.WriteByte(0xcd)
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], uint16(v))
		buf.Write(b[:])
	default:
		buf.WriteByte(0xce)
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(v))
		buf.Write(b[:])
	}
}

func firefoxMsgpack(view themeView) []byte {
	var buf bytes.Buffer
	writeMsgpackMapHeader(&buf, 2)
	writeMsgpackString(&buf, "name")
	writeMsgpackString(&buf, view.Name)
	writeMsgpackString(&buf, "colors")
	writeMsgpackMapHeader(&buf, len(firefoxColors))
	for _, entry := range firefoxColors {
		color := view.Colors[entry.Color].Color
		writeMsgpackString(&buf, entry.Key)
		writeMsgpackMapHeader(&buf, 3)
		writeMsgpackString(&buf, "r")
		writeMsgpackInt(&buf, int(math.Round(color.Red())))
		writeMsgpackString(&buf, "g")
		writeMsgpackInt(&buf, int(math.Round(color.Green())))
		writeMsgpackString(&buf, "b")
		writeMsgpackInt(&buf, int(math.Round(color.Blue())))
	}
	return buf.Bytes()
}

func lzmaCompress(data []byte) ([]byte, error) {
	cmd := exec.Command("xz", "--format=lzma", "-c")
	cmd.Stdin = bytes.NewReader(data)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("xz --format=lzma: %w: %s", err, stderr.String())
	}
	return stdout.Bytes(), nil
}

func generateFirefoxLink(t theme, outRoot string) (string, error) {
	view, err := buildThemeView(t)
	if err != nil {
		return "", err
	}
	compressed, err := lzmaCompress(firefoxMsgpack(view))
	if err != nil {
		return "", err
	}
	url := "https://color.firefox.com/?theme=" + base64.RawURLEncoding.EncodeToString(compressed)

	linkFile := filepath.Join(outRoot, t.Name, "firefox", "colors-link.txt")
	if err := os.MkdirAll(filepath.Dir(linkFile), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(linkFile, []byte(url), 0o644); err != nil {
		return "", err
	}

	fmt.Println("Firefox Colors Link:")
	fmt.Println("#########################################")
	fmt.Println(url)
	fmt.Println("#########################################")
	return url, nil
}

func generateFirefoxManifest(t theme, outRoot string) error {
	view, err := buildThemeView(t)
	if err != nil {
		return err
	}
	colors := make(map[string]string, len(firefoxColors))
	for _, entry := range firefoxColors {
		colors[entry.Key] = view.Colors[entry.Color].Color.RGBFunc()
	}
	manifest := map[string]any{
		"name":             view.Name,
		"version":          "1.0",
		"manifest_version": 2,
		"theme":            map[string]any{"colors": colors},
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	path := filepath.Join(outRoot, t.Name, "firefox", "manifest.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
