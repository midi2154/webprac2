package main

import (
"os"
"reflect"
"strings"
"testing"
)

func mockBanner() map[rune][]string {
banner := make(map[rune][]string)

for ch := ' '; ch <= '~'; ch++ {
banner[ch] = []string{
string(ch),
string(ch),
string(ch),
string(ch),
string(ch),
string(ch),
string(ch),
string(ch),
}
}

return banner
}

func TestSplitInput(t *testing.T) {
tests := []struct {
name     string
input    string
expected []string
}{
{"single line", "Hello", []string{"Hello"}},
{"two lines", "Hello\\nWorld", []string{"Hello", "World"}},
{"empty middle line", "Hello\\n\\nWorld", []string{"Hello", "", "World"}},
{"only newline", "\\n", []string{"", ""}},
{"empty string", "", []string{""}},
}

for _, tt := range tests {
t.Run(tt.name, func(t *testing.T) {
got := SplitInput(tt.input)

if !reflect.DeepEqual(got, tt.expected) {
t.Errorf("expected %v got %v", tt.expected, got)
}
})
}
}

func TestValidateInput(t *testing.T) {
tests := []struct {
name      string
input     string
shouldErr bool
}{
{"letters", "Hello", false},
{"uppercase", "HELLO", false},
{"numbers", "123456", false},
{"special chars", "!@#$%^&*()", false},
{"spaces", "Hello There", false},
{"mixed", "{Hello 123}", false},
{"tab", "Hello\tWorld", true},
{"real newline", "Hello\nWorld", true},
{"unicode", "你好", true},
}

for _, tt := range tests {
t.Run(tt.name, func(t *testing.T) {
_, err := ValidateInput(tt.input)

if tt.shouldErr && err == nil {
t.Errorf("expected error")
}

if !tt.shouldErr && err != nil {
t.Errorf("unexpected error %v", err)
}
})
}
}

func TestRenderLine(t *testing.T) {
banner := mockBanner()

got := RenderLine("A", banner)

if len(got) != 8 {
t.Fatalf("expected 8 rows got %d", len(got))
}

for _, row := range got {
if row != "A" {
t.Errorf("expected A got %s", row)
}
}
}

func TestRenderLineWord(t *testing.T) {
banner := mockBanner()

got := RenderLine("Hi", banner)

if len(got) != 8 {
t.Fatalf("expected 8 rows")
}

for _, row := range got {
if row != "Hi" {
t.Errorf("expected Hi got %s", row)
}
}
}

func TestRenderLineInvalidCharacter(t *testing.T) {
got := RenderLine("A", map[rune][]string{})

if got != nil {
t.Errorf("expected nil")
}
}

func TestGenerateArtEmptyString(t *testing.T) {
got := GenerateArt("", mockBanner())

if got != "\n" {
t.Errorf("expected newline got %q", got)
}
}

func TestGenerateArtSingleWord(t *testing.T) {
got := GenerateArt("Hi", mockBanner())

if got == "" {
t.Errorf("expected output")
}
}

func TestGenerateArtWithSpace(t *testing.T) {
got := GenerateArt("Hello There", mockBanner())

if got == "" {
t.Errorf("expected output")
}
}

func TestGenerateArtWithNumbers(t *testing.T) {
got := GenerateArt("123", mockBanner())

if got == "" {
t.Errorf("expected output")
}
}

func TestGenerateArtWithSpecialCharacters(t *testing.T) {
got := GenerateArt("{Hello}", mockBanner())

if got == "" {
t.Errorf("expected output")
}
}

func TestGenerateArtMultiLine(t *testing.T) {
got := GenerateArt("Hello\\nThere", mockBanner())

lines := strings.Split(got, "\n")

if len(lines) < 16 {
t.Errorf("expected multiline output")
}
}

func TestGenerateArtDoubleNewLine(t *testing.T) {
got := GenerateArt("Hello\\n\\nThere", mockBanner())

if got == "" {
t.Errorf("expected output")
}
}

func TestGenerateArtInvalidCharacter(t *testing.T) {
banner := map[rune][]string{
'A': {"A", "A", "A", "A", "A", "A", "A", "A"},
}

got := GenerateArt("AB", banner)

if got != "" {
t.Errorf("expected empty string")
}
}

func TestLoadBannerFileNotFound(t *testing.T) {
_, err := LoadBanner("missing.txt")

if err == nil {
t.Errorf("expected error")
}
}

func TestLoadBannerEmptyFile(t *testing.T) {
file, _ := os.CreateTemp("", "*.txt")
defer os.Remove(file.Name())

_, err := LoadBanner(file.Name())

if err == nil {
t.Errorf("expected error")
}
}

func TestLoadBannerIncompleteFile(t *testing.T) {
file, _ := os.CreateTemp("", "*.txt")
defer os.Remove(file.Name())

file.WriteString(strings.Repeat("A\n", 100))
file.Close()

_, err := LoadBanner(file.Name())

if err == nil {
t.Errorf("expected error")
}
}

func TestLoadBannerValidFile(t *testing.T) {
file, _ := os.CreateTemp("", "*.txt")
defer os.Remove(file.Name())

content := strings.Repeat("\n", 856)

file.WriteString(content)
file.Close()

banner, err := LoadBanner(file.Name())

if err != nil {
t.Fatalf("unexpected error: %v", err)
}

if len(banner) != 95 {
t.Errorf("expected 95 printable ASCII characters got %d", len(banner))
}
}
