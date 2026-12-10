package theme

import (
	"fmt"
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/programmersd21/flow/internal/animate"
)

type Theme struct {
	Name                string
	TextDim             string
	TextMuted           string
	TextSoft            string
	TextBase            string
	TextBright          string
	TextPure            string
	Border              string
	Accent              string
	DownloadStops       [5][3]uint8
	UploadStops         [5][3]uint8
	DownloadBorderStart [3]uint8
	DownloadBorderEnd   [3]uint8
	UploadBorderStart   [3]uint8
	UploadBorderEnd     [3]uint8

	ANSIDownload [5]string
	ANSIUpload   [5]string

	Fg     string
	Muted  string
	Subtle string
	Down   string
	Up     string
	DownHi string
	UpHi   string
	DownLo string
	UpLo   string
	Good   string
	Warn   string
	Bad    string
}

type ThemeInfo struct {
	Name        string
	Description string
	Group       string
}

var themes = []Theme{
	{
		Name:       "atelier",
		TextDim:    "#a5bbb7",
		TextMuted:  "#d0e0dc",
		TextSoft:   "#e2eeeb",
		TextBase:   "#e5f0ed",
		TextBright: "#f3fbf8",
		TextPure:   "#ffffff",
		Border:     "#405a56",
		Accent:     "#a6d189",
		DownloadStops: [5][3]uint8{
			{0x4f, 0xa9, 0x91},
			{0x69, 0xc4, 0x9b},
			{0x91, 0xd5, 0x88},
			{0xc0, 0xe7, 0x95},
			{0xf0, 0xf7, 0xb0},
		},
		UploadStops: [5][3]uint8{
			{0x48, 0x9f, 0xc0},
			{0x5e, 0xbf, 0xd1},
			{0x7f, 0xd8, 0xd8},
			{0xa8, 0xeb, 0xe0},
			{0xe0, 0xfc, 0xef},
		},
		DownloadBorderStart: [3]uint8{0x4f, 0xa9, 0x91},
		DownloadBorderEnd:   [3]uint8{0xc0, 0xe7, 0x95},
		UploadBorderStart:   [3]uint8{0x48, 0x9f, 0xc0},
		UploadBorderEnd:     [3]uint8{0xa8, 0xeb, 0xe0},
	},
	{
		Name:       "linear",
		TextDim:    "#7c8493",
		TextMuted:  "#aeb5c0",
		TextSoft:   "#d1d5db",
		TextBase:   "#e5e7eb",
		TextBright: "#fafafb",
		TextPure:   "#ffffff",
		Border:     "#303744",
		Accent:     "#818cf8",
		DownloadStops: [5][3]uint8{
			{0x5b, 0x63, 0xe8},
			{0x6e, 0x85, 0xf5},
			{0x60, 0xa5, 0xfa},
			{0x7d, 0xd3, 0xfc},
			{0xc4, 0xf1, 0xfe},
		},
		UploadStops: [5][3]uint8{
			{0x14, 0x9e, 0x90},
			{0x25, 0xbf, 0xac},
			{0x45, 0xd9, 0xb4},
			{0x80, 0xea, 0xc8},
			{0xc8, 0xf9, 0xe4},
		},
		DownloadBorderStart: [3]uint8{0x63, 0x66, 0xf1},
		DownloadBorderEnd:   [3]uint8{0x38, 0xbd, 0xf8},
		UploadBorderStart:   [3]uint8{0x14, 0xb8, 0xa6},
		UploadBorderEnd:     [3]uint8{0x6e, 0xe7, 0xb7},
	},
	{
		Name:       "nord",
		TextDim:    "#9fb3cc",
		TextMuted:  "#c6d3e2",
		TextSoft:   "#d8dee9",
		TextBase:   "#e5e9f0",
		TextBright: "#eceff4",
		TextPure:   "#ffffff",
		Border:     "#3b4252",
		Accent:     "#88c0d0",
		DownloadStops: [5][3]uint8{
			{0x5e, 0x81, 0xac},
			{0x6f, 0x9b, 0xc2},
			{0x81, 0xa1, 0xc1},
			{0x88, 0xc0, 0xd0},
			{0xc5, 0xe4, 0xed},
		},
		UploadStops: [5][3]uint8{
			{0x4c, 0x8c, 0x8a},
			{0x66, 0xa8, 0xa5},
			{0x8f, 0xbc, 0xbb},
			{0xa3, 0xbe, 0x8c},
			{0xd4, 0xe6, 0xc8},
		},
		DownloadBorderStart: [3]uint8{0x5e, 0x81, 0xac},
		DownloadBorderEnd:   [3]uint8{0x88, 0xc0, 0xd0},
		UploadBorderStart:   [3]uint8{0xa3, 0xbe, 0x8c},
		UploadBorderEnd:     [3]uint8{0xeb, 0xcb, 0x8b},
	},
	{
		Name:       "dracula",
		TextDim:    "#8be9fd",
		TextMuted:  "#bd93f9",
		TextSoft:   "#f8f8f2",
		TextBase:   "#f8f8f2",
		TextBright: "#f1fa8c",
		TextPure:   "#ffffff",
		Border:     "#44475a",
		Accent:     "#ff79c6",
		DownloadStops: [5][3]uint8{
			{0x7c, 0x68, 0xc8},
			{0x98, 0x7f, 0xe2},
			{0xbd, 0x93, 0xf9},
			{0xd6, 0xac, 0xff},
			{0xf0, 0xda, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x32, 0xa8, 0x68},
			{0x45, 0xc6, 0x7a},
			{0x50, 0xfa, 0x7b},
			{0x8a, 0xfb, 0xa8},
			{0xc9, 0xfd, 0xd7},
		},
		DownloadBorderStart: [3]uint8{0xbd, 0x93, 0xf9},
		DownloadBorderEnd:   [3]uint8{0x8b, 0xe9, 0xfd},
		UploadBorderStart:   [3]uint8{0xff, 0x79, 0xc6},
		UploadBorderEnd:     [3]uint8{0xff, 0xb8, 0x6c},
	},
	{
		Name:       "gruvbox",
		TextDim:    "#b5a28c",
		TextMuted:  "#d4c5a8",
		TextSoft:   "#ebdbb2",
		TextBase:   "#ebdbb2",
		TextBright: "#fabd2f",
		TextPure:   "#ffffff",
		Border:     "#3c3836",
		Accent:     "#fe8019",
		DownloadStops: [5][3]uint8{
			{0x68, 0x9d, 0x6a},
			{0x82, 0xb1, 0x64},
			{0x98, 0xbb, 0x5a},
			{0xb8, 0xbb, 0x26},
			{0xe2, 0xe0, 0x8c},
		},
		UploadStops: [5][3]uint8{
			{0x45, 0x85, 0x88},
			{0x64, 0xa3, 0x98},
			{0x83, 0xa5, 0x98},
			{0xa8, 0xc5, 0xb8},
			{0xd5, 0xe6, 0xdc},
		},
		DownloadBorderStart: [3]uint8{0x45, 0x85, 0x88},
		DownloadBorderEnd:   [3]uint8{0x83, 0xa5, 0x98},
		UploadBorderStart:   [3]uint8{0x98, 0x97, 0x1a},
		UploadBorderEnd:     [3]uint8{0xb8, 0xbb, 0x26},
	},
	{
		Name:       "forest",
		TextDim:    "#6ee7b7",
		TextMuted:  "#a7f3d0",
		TextSoft:   "#bbf7d0",
		TextBase:   "#ecfdf5",
		TextBright: "#f0fdf4",
		TextPure:   "#ffffff",
		Border:     "#3f3f46",
		Accent:     "#86efac",
		DownloadStops: [5][3]uint8{
			{0x4f, 0x9d, 0x69},
			{0x66, 0xb4, 0x7a},
			{0x84, 0xcc, 0x8c},
			{0xa8, 0xe0, 0xa4},
			{0xd4, 0xf2, 0xc8},
		},
		UploadStops: [5][3]uint8{
			{0x4a, 0x96, 0x8a},
			{0x60, 0xb0, 0xa0},
			{0x7e, 0xc8, 0xb6},
			{0xa2, 0xde, 0xcc},
			{0xcc, 0xf0, 0xe2},
		},
		DownloadBorderStart: [3]uint8{0x14, 0xb8, 0xa6},
		DownloadBorderEnd:   [3]uint8{0x5e, 0xea, 0xd4},
		UploadBorderStart:   [3]uint8{0x22, 0xc5, 0x5e},
		UploadBorderEnd:     [3]uint8{0x86, 0xef, 0xac},
	},
	{
		Name:       "monochrome",
		TextDim:    "#808080",
		TextMuted:  "#989898",
		TextSoft:   "#a3a3a3",
		TextBase:   "#e5e5e5",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#404040",
		Accent:     "#a3a3a3",
		DownloadStops: [5][3]uint8{
			{0x6e, 0x6e, 0x6e},
			{0x8e, 0x8e, 0x8e},
			{0xb0, 0xb0, 0xb0},
			{0xd2, 0xd2, 0xd2},
			{0xf2, 0xf2, 0xf2},
		},
		UploadStops: [5][3]uint8{
			{0x5a, 0x5a, 0x5a},
			{0x7a, 0x7a, 0x7a},
			{0x9c, 0x9c, 0x9c},
			{0xbe, 0xbe, 0xbe},
			{0xe2, 0xe2, 0xe2},
		},
		DownloadBorderStart: [3]uint8{0xff, 0xff, 0xff},
		DownloadBorderEnd:   [3]uint8{0xa3, 0xa3, 0xa3},
		UploadBorderStart:   [3]uint8{0x73, 0x73, 0x73},
		UploadBorderEnd:     [3]uint8{0xd4, 0xd4, 0xd4},
	},
	{
		Name:       "catppuccin",
		TextDim:    "#8b93ad",
		TextMuted:  "#a5aec7",
		TextSoft:   "#a6adc8",
		TextBase:   "#cdd6f4",
		TextBright: "#f5e0dc",
		TextPure:   "#ffffff",
		Border:     "#313244",
		Accent:     "#cba6f7",
		DownloadStops: [5][3]uint8{
			{0x72, 0x87, 0xfd},
			{0x89, 0xb4, 0xfa},
			{0x74, 0xc7, 0xec},
			{0x94, 0xe2, 0xd5},
			{0xc8, 0xf2, 0xeb},
		},
		UploadStops: [5][3]uint8{
			{0x74, 0xa8, 0x7e},
			{0x8c, 0xc4, 0x90},
			{0xa6, 0xe3, 0xa1},
			{0xc2, 0xee, 0xbd},
			{0xe2, 0xf8, 0xdf},
		},
		DownloadBorderStart: [3]uint8{0x89, 0xb4, 0xfa},
		DownloadBorderEnd:   [3]uint8{0x89, 0xdc, 0xeb},
		UploadBorderStart:   [3]uint8{0xa6, 0xe3, 0xa1},
		UploadBorderEnd:     [3]uint8{0xf9, 0xe2, 0xaf},
	},
	{
		Name:       "tokyo-night",
		TextDim:    "#7f8bb8",
		TextMuted:  "#8f9dcd",
		TextSoft:   "#9aa5ce",
		TextBase:   "#a9b1d6",
		TextBright: "#c0caf5",
		TextPure:   "#ffffff",
		Border:     "#1f2335",
		Accent:     "#bb9af7",
		DownloadStops: [5][3]uint8{
			{0x5a, 0x78, 0xc8},
			{0x6c, 0x92, 0xe4},
			{0x7a, 0xa2, 0xf7},
			{0x7d, 0xcf, 0xff},
			{0xc2, 0xe9, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x84, 0x68, 0xc4},
			{0x9d, 0x7c, 0xd8},
			{0xbb, 0x9a, 0xf7},
			{0xd0, 0xb8, 0xfc},
			{0xe8, 0xdc, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x3b, 0x82, 0xf6},
		DownloadBorderEnd:   [3]uint8{0x7d, 0xcf, 0xff},
		UploadBorderStart:   [3]uint8{0x9e, 0xce, 0x6a},
		UploadBorderEnd:     [3]uint8{0xe0, 0xaf, 0x68},
	},
	{
		Name:       "ansi",
		TextDim:    "8",
		TextMuted:  "7",
		TextSoft:   "7",
		TextBase:   "15",
		TextBright: "15",
		TextPure:   "15",
		Border:     "8",
		Accent:     "6",

		Fg:     "15",
		Muted:  "7",
		Subtle: "8",
		Good:   "10",
		Warn:   "11",
		Bad:    "9",

		ANSIDownload: [5]string{"4", "12", "12", "12", "12"},
		ANSIUpload:   [5]string{"2", "10", "10", "10", "10"},
	},
	{
		Name:       "rose-pine",
		TextDim:    "#6e6a86",
		TextMuted:  "#908caa",
		TextSoft:   "#e0def4",
		TextBase:   "#e0def4",
		TextBright: "#f7f4ed",
		TextPure:   "#ffffff",
		Border:     "#26233a",
		Accent:     "#c4a7e7",
		DownloadStops: [5][3]uint8{
			{0x31, 0x74, 0x8f},
			{0x52, 0x9c, 0xb0},
			{0x7a, 0xbc, 0xc9},
			{0x9c, 0xcf, 0xd8},
			{0xc8, 0xe8, 0xee},
		},
		UploadStops: [5][3]uint8{
			{0x90, 0x7a, 0xb8},
			{0xa8, 0x90, 0xd0},
			{0xc4, 0xa7, 0xe7},
			{0xeb, 0xbc, 0xba},
			{0xf6, 0xde, 0xdd},
		},
		DownloadBorderStart: [3]uint8{0x31, 0x74, 0x8f},
		DownloadBorderEnd:   [3]uint8{0x9c, 0xcf, 0xd8},
		UploadBorderStart:   [3]uint8{0x56, 0x95, 0x6f},
		UploadBorderEnd:     [3]uint8{0xeb, 0xbc, 0xba},
	},
	{
		Name:       "kanagawa",
		TextDim:    "#727169",
		TextMuted:  "#938aa9",
		TextSoft:   "#dcd7ba",
		TextBase:   "#dcd7ba",
		TextBright: "#f2ecbc",
		TextPure:   "#ffffff",
		Border:     "#2a2a37",
		Accent:     "#957fb8",
		DownloadStops: [5][3]uint8{
			{0x5e, 0x7a, 0xb0},
			{0x6e, 0x8c, 0xc6},
			{0x7e, 0x9c, 0xd8},
			{0x7f, 0xb4, 0xca},
			{0xb8, 0xd8, 0xe6},
		},
		UploadStops: [5][3]uint8{
			{0x6a, 0x95, 0x89},
			{0x7d, 0xad, 0x98},
			{0x98, 0xbb, 0x6c},
			{0xb8, 0xd1, 0x8e},
			{0xdc, 0xea, 0xbd},
		},
		DownloadBorderStart: [3]uint8{0x2d, 0x4f, 0x67},
		DownloadBorderEnd:   [3]uint8{0x7e, 0x9c, 0xd8},
		UploadBorderStart:   [3]uint8{0x76, 0x94, 0x6a},
		UploadBorderEnd:     [3]uint8{0xc0, 0xa3, 0x6e},
	},
	{
		Name:       "one-dark",
		TextDim:    "#4b6584",
		TextMuted:  "#abb2bf",
		TextSoft:   "#a6b0c2",
		TextBase:   "#e4e7eb",
		TextBright: "#f8f9fa",
		TextPure:   "#ffffff",
		Border:     "#3a3f4b",
		Accent:     "#61afef",
		DownloadStops: [5][3]uint8{
			{0x4b, 0x8b, 0xc8},
			{0x56, 0x9f, 0xde},
			{0x61, 0xaf, 0xef},
			{0x78, 0xc7, 0xd2},
			{0xa8, 0xdf, 0xe6},
		},
		UploadStops: [5][3]uint8{
			{0x6e, 0x9e, 0x58},
			{0x83, 0xb1, 0x68},
			{0x98, 0xc3, 0x79},
			{0xb4, 0xd6, 0x9a},
			{0xd7, 0xec, 0xc6},
		},
		DownloadBorderStart: [3]uint8{0x61, 0xaf, 0xef},
		DownloadBorderEnd:   [3]uint8{0x56, 0xa5, 0x7f},
		UploadBorderStart:   [3]uint8{0x98, 0xc3, 0x79},
		UploadBorderEnd:     [3]uint8{0x7f, 0xbb, 0x90},
		Down:                "#61afef",
		Up:                  "#98c379",
	},
	{
		Name:       "everforest",
		TextDim:    "#4a7a58",
		TextMuted:  "#8f9c97",
		TextSoft:   "#b7c4bc",
		TextBase:   "#e8e3df",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#3d4a43",
		Accent:     "#a7c080",
		DownloadStops: [5][3]uint8{
			{0x6c, 0x98, 0x6e},
			{0x82, 0xac, 0x78},
			{0xa7, 0xc0, 0x80},
			{0xc2, 0xd4, 0x99},
			{0xe2, 0xec, 0xc2},
		},
		UploadStops: [5][3]uint8{
			{0x5c, 0x98, 0x88},
			{0x6e, 0xad, 0x98},
			{0x83, 0xc0, 0x92},
			{0xa3, 0xd4, 0xb0},
			{0xcd, 0xec, 0xd5},
		},
		DownloadBorderStart: [3]uint8{0x4a, 0x7a, 0x58},
		DownloadBorderEnd:   [3]uint8{0x7f, 0x9c, 0x77},
		UploadBorderStart:   [3]uint8{0x8f, 0x9c, 0x97},
		UploadBorderEnd:     [3]uint8{0xb7, 0xc4, 0xbc},
		Down:                "#4a7a58",
		Up:                  "#8f9c97",
	},
	{
		Name:       "solarized",
		TextDim:    "#586e75",
		TextMuted:  "#657b83",
		TextSoft:   "#93a1a1",
		TextBase:   "#eee8d5",
		TextBright: "#fdf6e3",
		TextPure:   "#ffffff",
		Border:     "#073642",
		Accent:     "#268bd2",
		DownloadStops: [5][3]uint8{
			{0x26, 0x8b, 0xd2},
			{0x34, 0x9e, 0xd6},
			{0x45, 0xb8, 0xb8},
			{0x72, 0xcc, 0xc4},
			{0xb2, 0xe6, 0xe0},
		},
		UploadStops: [5][3]uint8{
			{0x6c, 0x99, 0x20},
			{0x85, 0x99, 0x00},
			{0x9c, 0xb8, 0x38},
			{0xb8, 0xd2, 0x6e},
			{0xdc, 0xeb, 0xaa},
		},
		DownloadBorderStart: [3]uint8{0x26, 0x8b, 0xd2},
		DownloadBorderEnd:   [3]uint8{0x2a, 0xa1, 0x98},
		UploadBorderStart:   [3]uint8{0xb5, 0x89, 0x00},
		UploadBorderEnd:     [3]uint8{0xcb, 0x4b, 0x16},
		Down:                "#268bd2",
		Up:                  "#9cb838",
	},
	{
		Name:       "monokai",
		TextDim:    "#75715e",
		TextMuted:  "#f8f8f2",
		TextSoft:   "#e6db74",
		TextBase:   "#f8f8f2",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#49483e",
		Accent:     "#a6e22e",
		DownloadStops: [5][3]uint8{
			{0x4c, 0xa8, 0x5e},
			{0x72, 0xc4, 0x48},
			{0xa6, 0xe2, 0x2e},
			{0xc2, 0xec, 0x6e},
			{0xe3, 0xf6, 0xb4},
		},
		UploadStops: [5][3]uint8{
			{0x48, 0xa4, 0xb8},
			{0x56, 0xbf, 0xd4},
			{0x66, 0xd9, 0xef},
			{0x96, 0xe6, 0xf5},
			{0xc8, 0xf3, 0xfb},
		},
		DownloadBorderStart: [3]uint8{0xa6, 0xe2, 0x2e},
		DownloadBorderEnd:   [3]uint8{0x66, 0xd9, 0x73},
		UploadBorderStart:   [3]uint8{0xfe, 0xe2, 0x66},
		UploadBorderEnd:     [3]uint8{0xfd, 0xca, 0x21},
		Down:                "#a6e22e",
		Up:                  "#fee268",
	},
	{
		Name:       "ayu",
		TextDim:    "#8b7ec8",
		TextMuted:  "#f6f4f0",
		TextSoft:   "#f0b8c6",
		TextBase:   "#fef3e6",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#4a3f5c",
		Accent:     "#f6c177",
		DownloadStops: [5][3]uint8{
			{0x39, 0x9e, 0xc8},
			{0x4a, 0xb4, 0xdc},
			{0x59, 0xc2, 0xff},
			{0x88, 0xd6, 0xff},
			{0xc2, 0xec, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x7a, 0xb2, 0x46},
			{0x92, 0xc6, 0x58},
			{0xaa, 0xd9, 0x4c},
			{0xc6, 0xe6, 0x82},
			{0xe4, 0xf4, 0xbe},
		},
		DownloadBorderStart: [3]uint8{0xf6, 0xc1, 0x77},
		DownloadBorderEnd:   [3]uint8{0x9e, 0xd8, 0xf4},
		UploadBorderStart:   [3]uint8{0xc0, 0x8f, 0xda},
		UploadBorderEnd:     [3]uint8{0xa3, 0xc6, 0xf0},
		Down:                "#f6c177",
		Up:                  "#9ed8f4",
	},
	{
		Name:       "vesper",
		TextDim:    "#7e7e7e",
		TextMuted:  "#a0a0a0",
		TextSoft:   "#d4d4d4",
		TextBase:   "#ffffff",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#282828",
		Accent:     "#ffc799",
		DownloadStops: [5][3]uint8{
			{0x6b, 0xa8, 0x98},
			{0x7f, 0xbe, 0xad},
			{0x99, 0xd4, 0xc2},
			{0xb6, 0xe6, 0xd8},
			{0xdc, 0xf6, 0xee},
		},
		UploadStops: [5][3]uint8{
			{0xc8, 0x8e, 0x62},
			{0xdc, 0xa4, 0x76},
			{0xee, 0xba, 0x8c},
			{0xff, 0xc7, 0x99},
			{0xff, 0xe4, 0xcc},
		},
		DownloadBorderStart: [3]uint8{0x6b, 0xa8, 0x98},
		DownloadBorderEnd:   [3]uint8{0xb6, 0xe6, 0xd8},
		UploadBorderStart:   [3]uint8{0xc8, 0x8e, 0x62},
		UploadBorderEnd:     [3]uint8{0xff, 0xc7, 0x99},
	},
	{
		Name:       "oxocarbon",
		TextDim:    "#6f6f6f",
		TextMuted:  "#a8a8a8",
		TextSoft:   "#d0d0d0",
		TextBase:   "#f2f4f8",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#262626",
		Accent:     "#3ddbd9",
		DownloadStops: [5][3]uint8{
			{0x24, 0xa1, 0xa0},
			{0x30, 0xb8, 0xb6},
			{0x3d, 0xdb, 0xd9},
			{0x78, 0xe8, 0xe6},
			{0xb8, 0xf5, 0xf4},
		},
		UploadStops: [5][3]uint8{
			{0xbe, 0x6b, 0x98},
			{0xd4, 0x7e, 0xad},
			{0xee, 0x93, 0xc4},
			{0xf6, 0xb2, 0xd8},
			{0xfc, 0xd6, 0xeb},
		},
		DownloadBorderStart: [3]uint8{0x24, 0xa1, 0xa0},
		DownloadBorderEnd:   [3]uint8{0x78, 0xe8, 0xe6},
		UploadBorderStart:   [3]uint8{0xbe, 0x6b, 0x98},
		UploadBorderEnd:     [3]uint8{0xf6, 0xb2, 0xd8},
	},
	{
		Name:       "rose-pine-moon",
		TextDim:    "#6e6a86",
		TextMuted:  "#908caa",
		TextSoft:   "#e0def4",
		TextBase:   "#e0def4",
		TextBright: "#f6f5fc",
		TextPure:   "#ffffff",
		Border:     "#2a273f",
		Accent:     "#c4a7e7",
		DownloadStops: [5][3]uint8{
			{0x3e, 0x8f, 0xb0},
			{0x5e, 0xab, 0xc4},
			{0x7d, 0xc3, 0xd4},
			{0x9c, 0xcf, 0xd8},
			{0xc8, 0xe8, 0xee},
		},
		UploadStops: [5][3]uint8{
			{0x98, 0x7e, 0xc2},
			{0xb0, 0x96, 0xd8},
			{0xc4, 0xa7, 0xe7},
			{0xea, 0x9a, 0x97},
			{0xf6, 0xcc, 0xca},
		},
		DownloadBorderStart: [3]uint8{0x3e, 0x8f, 0xb0},
		DownloadBorderEnd:   [3]uint8{0x9c, 0xcf, 0xd8},
		UploadBorderStart:   [3]uint8{0x98, 0x7e, 0xc2},
		UploadBorderEnd:     [3]uint8{0xea, 0x9a, 0x97},
	},
	{
		Name:       "flexoki",
		TextDim:    "#6f6e69",
		TextMuted:  "#878580",
		TextSoft:   "#cecdc3",
		TextBase:   "#e6e4d9",
		TextBright: "#fffcf0",
		TextPure:   "#ffffff",
		Border:     "#282726",
		Accent:     "#3aa99f",
		DownloadStops: [5][3]uint8{
			{0x24, 0x83, 0x7b},
			{0x3a, 0xa9, 0x9f},
			{0x5c, 0xc2, 0xb8},
			{0x87, 0xd8, 0xd0},
			{0xc2, 0xee, 0xea},
		},
		UploadStops: [5][3]uint8{
			{0xad, 0x83, 0x01},
			{0xc4, 0x96, 0x1a},
			{0xd0, 0xa2, 0x15},
			{0xe2, 0xbe, 0x56},
			{0xf4, 0xdf, 0xa2},
		},
		DownloadBorderStart: [3]uint8{0x24, 0x83, 0x7b},
		DownloadBorderEnd:   [3]uint8{0x87, 0xd8, 0xd0},
		UploadBorderStart:   [3]uint8{0xad, 0x83, 0x01},
		UploadBorderEnd:     [3]uint8{0xe2, 0xbe, 0x56},
	},
	{
		Name:       "github",
		TextDim:    "#57606a",
		TextMuted:  "#e6edf3",
		TextSoft:   "#8b949e",
		TextBase:   "#f6f8fa",
		TextBright: "#ffffff",
		TextPure:   "#ffffff",
		Border:     "#30363d",
		Accent:     "#58a6ff",
		DownloadStops: [5][3]uint8{
			{0x48, 0x8e, 0xd6},
			{0x5f, 0xa6, 0xea},
			{0x79, 0xc0, 0xff},
			{0xa5, 0xd6, 0xff},
			{0xd2, 0xec, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x3f, 0xa0, 0x52},
			{0x4c, 0xb2, 0x5e},
			{0x56, 0xd3, 0x64},
			{0x85, 0xe2, 0x90},
			{0xbe, 0xf2, 0xc4},
		},
		DownloadBorderStart: [3]uint8{0x58, 0xa6, 0xff},
		DownloadBorderEnd:   [3]uint8{0x39, 0x9e, 0x63},
		UploadBorderStart:   [3]uint8{0xdb, 0x7c, 0x9c},
		UploadBorderEnd:     [3]uint8{0xd4, 0xa6, 0x2a},
		Down:                "#58a6ff",
		Up:                  "#39a35f",
	},
}

var activeTheme = &themes[0]

var customThemes []Theme

func populateSemanticTokens(t *Theme) {
	if t.Fg == "" {
		t.Fg = t.TextBright
	}
	if t.Muted == "" {
		t.Muted = t.TextMuted
	}
	if t.Subtle == "" {
		t.Subtle = t.TextDim
	}

	if t.usesANSI() {
		if t.Down == "" {
			t.Down = t.ANSIDownload[1]
		}
		if t.Up == "" {
			t.Up = t.ANSIUpload[1]
		}
		if t.DownHi == "" {
			t.DownHi = t.ANSIDownload[4]
		}
		if t.UpHi == "" {
			t.UpHi = t.ANSIUpload[4]
		}
		if t.DownLo == "" {
			t.DownLo = t.ANSIDownload[0]
		}
		if t.UpLo == "" {
			t.UpLo = t.ANSIUpload[0]
		}
	} else {
		if t.Down == "" {
			t.Down = fmt.Sprintf("#%02x%02x%02x", t.DownloadStops[1][0], t.DownloadStops[1][1], t.DownloadStops[1][2])
		}
		if t.Up == "" {
			t.Up = fmt.Sprintf("#%02x%02x%02x", t.UploadStops[1][0], t.UploadStops[1][1], t.UploadStops[1][2])
		}
		if t.DownHi == "" {
			t.DownHi = fmt.Sprintf("#%02x%02x%02x", t.DownloadStops[4][0], t.DownloadStops[4][1], t.DownloadStops[4][2])
		}
		if t.UpHi == "" {
			t.UpHi = fmt.Sprintf("#%02x%02x%02x", t.UploadStops[4][0], t.UploadStops[4][1], t.UploadStops[4][2])
		}
		if t.DownLo == "" {
			t.DownLo = fmt.Sprintf("#%02x%02x%02x", t.DownloadStops[0][0], t.DownloadStops[0][1], t.DownloadStops[0][2])
		}
		if t.UpLo == "" {
			t.UpLo = fmt.Sprintf("#%02x%02x%02x", t.UploadStops[0][0], t.UploadStops[0][1], t.UploadStops[0][2])
		}
	}
	if t.Good == "" {
		t.Good = "#10b981"
	}
	if t.Warn == "" {
		t.Warn = "#f59e0b"
	}
	if t.Bad == "" {
		t.Bad = "#ef4444"
	}
}

func init() {
	for i := range themes {
		populateSemanticTokens(&themes[i])
	}
	customThemes = loadCustomThemes()
	for i := range customThemes {
		populateSemanticTokens(&customThemes[i])
	}
}

func ReloadCustomThemes() {
	activeName := ""
	if activeTheme != nil {
		activeName = activeTheme.Name
	}
	customThemes = loadCustomThemes()
	for i := range customThemes {
		populateSemanticTokens(&customThemes[i])
	}
	if activeName != "" {
		SetTheme(activeName)
	}
}

func IsKnownTheme(name string) bool {
	if name == "default" {
		return true
	}
	for i := range themes {
		if themes[i].Name == name {
			return true
		}
	}
	for i := range customThemes {
		if customThemes[i].Name == name {
			return true
		}
	}
	return false
}

func SetTheme(name string) {

	if name == "default" {
		name = "atelier"
	}
	for i := range themes {
		if themes[i].Name == name {
			activeTheme = &themes[i]
			return
		}
	}
	for i := range customThemes {
		if customThemes[i].Name == name {
			activeTheme = &customThemes[i]
			return
		}
	}
	activeTheme = &themes[0]
}

func ListThemes() []ThemeInfo {
	builtin := []ThemeInfo{
		{Name: "atelier", Group: "Flow", Description: "sea-glass sage download, vivid cyan upload"},
		{Name: "linear", Group: "Flow", Description: "indigo and mint with crisp gradients"},
		{Name: "nord", Group: "Cool", Description: "polar frost blues and quiet contrast"},
		{Name: "dracula", Group: "Cool", Description: "gothic lavender and vibrant green"},
		{Name: "catppuccin", Group: "Cool", Description: "soft pastel mauve, blue, and teal"},
		{Name: "tokyo-night", Group: "Cool", Description: "night blues, cyan, and violet"},
		{Name: "rose-pine", Group: "Cool", Description: "pine, foam, iris, and muted warmth"},
		{Name: "one-dark", Group: "Cool", Description: "classic one dark aesthetic"},
		{Name: "vesper", Group: "Cool", Description: "deep charcoal with mint and warm amber"},
		{Name: "oxocarbon", Group: "Cool", Description: "ibm carbon slate with electric cyan and pink"},
		{Name: "rose-pine-moon", Group: "Cool", Description: "twilight indigo with foam and soft iris"},
		{Name: "gruvbox", Group: "Earth", Description: "warm moss green and muted aqua"},
		{Name: "forest", Group: "Earth", Description: "moss greens and ocean teals"},
		{Name: "kanagawa", Group: "Earth", Description: "ink, mist, and watercolor tones"},
		{Name: "everforest", Group: "Earth", Description: "warm forest greens and cream"},
		{Name: "flexoki", Group: "Warm", Description: "inky warm paper with teal and ochre"},
		{Name: "monochrome", Group: "Classic", Description: "neutral grays with clear contrast"},
		{Name: "solarized", Group: "Classic", Description: "muted blue teal and olive green"},
		{Name: "monokai", Group: "Classic", Description: "vibrant lime green and electric cyan"},
		{Name: "ayu", Group: "Classic", Description: "crisp sky blue and warm lime"},
		{Name: "github", Group: "Classic", Description: "balanced blues greens neutrals"},
	}
	for _, ct := range customThemes {
		builtin = append(builtin, ThemeInfo{Name: ct.Name, Group: "Custom", Description: "custom theme"})
	}
	return builtin
}

func ThemeSwatches(name string) (downHex, upHex string) {
	if name == "default" {
		name = "atelier"
	}
	find := func(list []Theme) *Theme {
		for i := range list {
			if list[i].Name == name {
				return &list[i]
			}
		}
		return nil
	}
	t := find(themes)
	if t == nil {
		t = find(customThemes)
	}
	if t == nil {
		return "", ""
	}
	downHex = t.Down
	if downHex == "" {
		c := t.DownloadStops[2]
		downHex = fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
	}
	upHex = t.Up
	if upHex == "" {
		c := t.UploadStops[2]
		upHex = fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
	}
	return downHex, upHex
}

func GetBorderColor() string {
	return activeTheme.Border
}

func GetAccentColor() string {
	return activeTheme.Accent
}

func GetTextBrightColor() string {
	return activeTheme.TextBright
}

func GetTextSoftColor() string {
	return activeTheme.TextSoft
}

func GetTextDimColor() string {
	return activeTheme.TextDim
}

func Title() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(activeTheme.TextBright)).
		Bold(true)
}

func Muted() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.TextMuted))
}

func Soft() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.TextSoft))
}

func Dim() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.TextDim))
}

func Accent() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Accent))
}

func DownStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Down)).Bold(true)
}

func UpStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Up)).Bold(true)
}

func Label() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(activeTheme.TextSoft))
}

func TextDim() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.TextDim))
}

func DownloadColor(intensity float64) lipgloss.Style {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(ansiStop(activeTheme.ANSIDownload[:], intensity)))
	}
	r, g, b := fiveStopGradient(activeTheme.DownloadStops, intensity)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

func UploadColor(intensity float64) lipgloss.Style {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(ansiStop(activeTheme.ANSIUpload[:], intensity)))
	}
	r, g, b := fiveStopGradient(activeTheme.UploadStops, intensity)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

func DownloadBorderColor(intensity float64) color.Color {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return lipgloss.Color(ansiStop(activeTheme.ANSIDownload[:4], intensity))
	}
	r, g, b := animate.ColorLerp(
		activeTheme.DownloadBorderStart[0], activeTheme.DownloadBorderStart[1], activeTheme.DownloadBorderStart[2],
		activeTheme.DownloadBorderEnd[0], activeTheme.DownloadBorderEnd[1], activeTheme.DownloadBorderEnd[2],
		intensity,
	)
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
}

func UploadBorderColor(intensity float64) color.Color {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return lipgloss.Color(ansiStop(activeTheme.ANSIUpload[:4], intensity))
	}
	r, g, b := animate.ColorLerp(
		activeTheme.UploadBorderStart[0], activeTheme.UploadBorderStart[1], activeTheme.UploadBorderStart[2],
		activeTheme.UploadBorderEnd[0], activeTheme.UploadBorderEnd[1], activeTheme.UploadBorderEnd[2],
		intensity,
	)
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
}

func PeakColor(pulse float64) lipgloss.Style {
	pulse = animate.Clamp01(pulse)
	if activeTheme.usesANSI() {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(ansiStop([]string{activeTheme.TextMuted, activeTheme.Accent}, pulse)))
	}
	r1, g1, b1 := hexToRGB(activeTheme.TextMuted)
	r2, g2, b2 := hexToRGB(activeTheme.Accent)
	r, g, b := animate.ColorLerp(r1, g1, b1, r2, g2, b2, pulse)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

func (t *Theme) usesANSI() bool {
	return t.ANSIDownload[0] != ""
}

func ansiStop(stops []string, t float64) string {
	t = animate.Clamp01(t)
	idx := int(t * float64(len(stops)))
	if idx >= len(stops) {
		idx = len(stops) - 1
	}
	return stops[idx]
}

func fiveStopGradient(stops [5][3]uint8, t float64) (uint8, uint8, uint8) {
	t = animate.Clamp01(t)
	segment := t * 4.0
	idx := int(segment)
	if idx >= 4 || idx < 0 {
		idx = 3
		segment = 4.0
	}
	localT := segment - float64(idx)
	r1, g1, b1 := stops[idx][0], stops[idx][1], stops[idx][2]
	r2, g2, b2 := stops[idx+1][0], stops[idx+1][1], stops[idx+1][2]
	return animate.ColorLerp(r1, g1, b1, r2, g2, b2, localT)
}

func Gradient(download bool, n int) []string {
	if n < 1 {
		n = 1
	}
	if activeTheme.usesANSI() {
		stops := activeTheme.ANSIDownload
		if !download {
			stops = activeTheme.ANSIUpload
		}
		out := make([]string, n)
		for i := range out {
			idx := 0
			if n > 1 {
				idx = (i*(len(stops)-1) + (n-1)/2) / (n - 1)
			}
			out[i] = stops[idx]
		}
		return out
	}
	stops := activeTheme.DownloadStops
	if !download {
		stops = activeTheme.UploadStops
	}
	hexOf := func(c [3]uint8) string { return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]) }
	if n == 1 {
		return []string{hexOf(stops[2])}
	}
	out := make([]string, n)
	segs := len(stops) - 1
	rest := float64(n)/float64(segs) - float64(n/segs)
	restTotal := 0.0
	pos := 0
	for s := 0; s < segs && pos < n; s++ {
		size := n / segs
		if restTotal > 1.0 {
			size++
			restTotal--
		}
		if size < 1 {
			size = 1
		}
		for k := 0; k < size && pos < n; k++ {
			r, g, b := animate.ColorLerp(stops[s][0], stops[s][1], stops[s][2], stops[s+1][0], stops[s+1][1], stops[s+1][2], float64(k)/float64(size))
			out[pos] = fmt.Sprintf("#%02x%02x%02x", r, g, b)
			pos++
		}
		restTotal += rest
	}
	out[n-1] = hexOf(stops[segs])
	return out
}

func SpeedRatio(current, rollingMax float64) float64 {
	if rollingMax <= 0 || math.IsNaN(rollingMax) || math.IsInf(rollingMax, 0) {
		return 0
	}
	return animate.Clamp01(current / rollingMax)
}

func GradientHex(download bool, t float64) string {
	t = animate.Clamp01(t)
	if activeTheme.usesANSI() {
		idx := activeTheme.ANSIDownload
		if !download {
			idx = activeTheme.ANSIUpload
		}
		return string(ansiStop(idx[:], t))
	}
	var stops [5][3]uint8
	if download {
		stops = activeTheme.DownloadStops
	} else {
		stops = activeTheme.UploadStops
	}
	r, g, b := fiveStopGradient(stops, t)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func SubtleHex() string { return activeTheme.TextDim }

func MutedHex() string { return activeTheme.TextMuted }

func DimColor(col string, factor float64) string {
	if col == "" || col[0] != '#' || len(col) != 7 {
		return col
	}
	r, g, b := hexToRGB(col)
	return fmt.Sprintf("#%02x%02x%02x",
		uint8(float64(r)*factor), uint8(float64(g)*factor), uint8(float64(b)*factor))
}

func UsesANSI() bool { return activeTheme.usesANSI() }

func ValuePrimary(intensity float64, download bool) lipgloss.Style {
	st := DownloadColor(intensity)
	if !download {
		st = UploadColor(intensity)
	}
	return st.Bold(true)
}

func DirArrow(download bool) string {
	if download {
		return "↓"
	}
	return "↑"
}

func GoodStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Good)).Bold(true)
}

func WarnStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Warn)).Bold(true)
}

func BadStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Bad)).Bold(true)
}

func hexToRGB(hex string) (uint8, uint8, uint8) {
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}
	if len(hex) != 6 {
		return 128, 128, 128
	}
	var r, g, b uint8
	_, _ = fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	return r, g, b
}
