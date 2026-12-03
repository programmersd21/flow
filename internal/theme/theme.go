package theme

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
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
	LogoStops           [4][3]uint8
	// ANSIDownload, ANSIUpload and ANSILogo hold terminal palette indices
	// ("0"-"15") instead of RGB triples. When they are set the theme steps
	// through them rather than interpolating, so the colors the user's
	// terminal already defines come through untouched.
	ANSIDownload [5]string
	ANSIUpload   [5]string
	ANSILogo     [4]string
	// Semantic color tokens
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
		LogoStops: [4][3]uint8{
			{0x69, 0xc4, 0x9b},
			{0x91, 0xd5, 0x88},
			{0x5e, 0xbf, 0xd1},
			{0xa8, 0xeb, 0xe0},
		},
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
			{0x63, 0x66, 0xf1},
			{0x81, 0x8c, 0xf8},
			{0x60, 0xa5, 0xfa},
			{0x38, 0xbd, 0xf8},
			{0xa5, 0xf3, 0xfc},
		},
		UploadStops: [5][3]uint8{
			{0x14, 0xb8, 0xa6},
			{0x2d, 0xd4, 0xbf},
			{0x34, 0xd3, 0x99},
			{0x6e, 0xe7, 0xb7},
			{0xd9, 0xf9, 0x9a},
		},
		DownloadBorderStart: [3]uint8{0x63, 0x66, 0xf1},
		DownloadBorderEnd:   [3]uint8{0x38, 0xbd, 0xf8},
		UploadBorderStart:   [3]uint8{0x14, 0xb8, 0xa6},
		UploadBorderEnd:     [3]uint8{0x6e, 0xe7, 0xb7},
		LogoStops: [4][3]uint8{
			{0x63, 0x66, 0xf1},
			{0x81, 0x8c, 0xf8},
			{0x2d, 0xd4, 0xbf},
			{0x6e, 0xe7, 0xb7},
		},
	},
	{
		Name:       "nord",
		TextDim:    "#9fb3cc", // Polar Sky Gray
		TextMuted:  "#c6d3e2", // Light Frost Gray
		TextSoft:   "#d8dee9", // Snow Storm Soft
		TextBase:   "#e5e9f0", // Snow Storm Base
		TextBright: "#eceff4", // Snow Storm Bright
		TextPure:   "#ffffff",
		Border:     "#3b4252", // Neutral Polar Night gray
		Accent:     "#88c0d0", // Frost Cyan
		DownloadStops: [5][3]uint8{
			{0x5e, 0x81, 0xac}, // Frost Blue (Dark)
			{0x81, 0xa1, 0xc1}, // Frost Blue (Medium)
			{0x88, 0xc0, 0xd0}, // Frost Cyan
			{0x8f, 0xbc, 0xbb}, // Frost Teal
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0xa3, 0xbe, 0x8c}, // Aurora Green
			{0xeb, 0xcb, 0x8b}, // Aurora Yellow
			{0xd0, 0x87, 0x70}, // Aurora Orange
			{0xbf, 0x61, 0x6a}, // Aurora Red
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x5e, 0x81, 0xac},
		DownloadBorderEnd:   [3]uint8{0x88, 0xc0, 0xd0},
		UploadBorderStart:   [3]uint8{0xa3, 0xbe, 0x8c},
		UploadBorderEnd:     [3]uint8{0xeb, 0xcb, 0x8b},
		LogoStops: [4][3]uint8{
			{0xb4, 0x8e, 0xad}, // Aurora Purple
			{0x88, 0xc0, 0xd0}, // Frost Cyan
			{0x81, 0xa1, 0xc1}, // Frost Blue
			{0xa3, 0xbe, 0x8c}, // Aurora Green
		},
	},
	{
		Name:       "dracula",
		TextDim:    "#8be9fd", // Cyan
		TextMuted:  "#bd93f9", // Purple
		TextSoft:   "#f8f8f2", // Foreground
		TextBase:   "#f8f8f2",
		TextBright: "#f1fa8c", // Yellow Accent
		TextPure:   "#ffffff",
		Border:     "#44475a", // Neutral comment gray
		Accent:     "#ff79c6", // Pink Accent
		DownloadStops: [5][3]uint8{
			{0xbd, 0x93, 0xf9}, // Purple
			{0x8b, 0xe9, 0xfd}, // Cyan
			{0x50, 0xfa, 0x7b}, // Green
			{0xf1, 0xfa, 0x8c}, // Yellow
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0xff, 0x79, 0xc6}, // Pink
			{0xff, 0xb8, 0x6c}, // Orange
			{0xff, 0x55, 0x55}, // Red
			{0xbd, 0x93, 0xf9}, // Purple
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0xbd, 0x93, 0xf9},
		DownloadBorderEnd:   [3]uint8{0x8b, 0xe9, 0xfd},
		UploadBorderStart:   [3]uint8{0xff, 0x79, 0xc6},
		UploadBorderEnd:     [3]uint8{0xff, 0xb8, 0x6c},
		LogoStops: [4][3]uint8{
			{0xbd, 0x93, 0xf9},
			{0xff, 0x79, 0xc6},
			{0x8b, 0xe9, 0xfd},
			{0x50, 0xfa, 0x7b},
		},
	},
	{
		Name:       "gruvbox",
		TextDim:    "#b5a28c", // Soft Gray-Brown
		TextMuted:  "#d4c5a8", // Light Sand
		TextSoft:   "#ebdbb2", // Cream
		TextBase:   "#ebdbb2",
		TextBright: "#fabd2f", // Yellow
		TextPure:   "#ffffff",
		Border:     "#3c3836", // Neutral dark gray
		Accent:     "#fe8019", // Orange Accent
		DownloadStops: [5][3]uint8{
			{0x45, 0x85, 0x88}, // Blue
			{0x83, 0xa5, 0x98}, // Light Blue
			{0x8e, 0xc0, 0x7c}, // Aqua
			{0xeb, 0xdb, 0xb2}, // Cream
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x98, 0x97, 0x1a}, // Green
			{0xb8, 0xbb, 0x26}, // Light Green
			{0xd7, 0x99, 0x21}, // Yellow
			{0xfe, 0x80, 0x19}, // Orange
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x45, 0x85, 0x88},
		DownloadBorderEnd:   [3]uint8{0x83, 0xa5, 0x98},
		UploadBorderStart:   [3]uint8{0x98, 0x97, 0x1a},
		UploadBorderEnd:     [3]uint8{0xb8, 0xbb, 0x26},
		LogoStops: [4][3]uint8{
			{0xd9, 0x46, 0xef},
			{0xfe, 0x80, 0x19},
			{0xb8, 0xbb, 0x26},
			{0x8c, 0xc0, 0x7c},
		},
	},
	{
		Name:       "forest",
		TextDim:    "#6ee7b7", // Soft Emerald
		TextMuted:  "#a7f3d0", // Light Mint
		TextSoft:   "#bbf7d0", // Soft Leaf
		TextBase:   "#ecfdf5", // Pale Mint
		TextBright: "#f0fdf4", // Bright leaf
		TextPure:   "#ffffff",
		Border:     "#3f3f46", // Lighter neutral gray
		Accent:     "#86efac", // Light Highlight Green
		DownloadStops: [5][3]uint8{
			{0x14, 0xb8, 0xa6}, // Teal
			{0x2d, 0xd4, 0xbf}, // Light Teal
			{0x5e, 0xea, 0xd4}, // Bright Teal
			{0xa7, 0xf3, 0xd0}, // Emerald Soft
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x22, 0xc5, 0x5e}, // Leaf Green
			{0x4a, 0xde, 0x80}, // Light Green
			{0x86, 0xef, 0xac}, // Soft Green
			{0xbb, 0xf7, 0xd0}, // Pale Leaf
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x14, 0xb8, 0xa6},
		DownloadBorderEnd:   [3]uint8{0x5e, 0xea, 0xd4},
		UploadBorderStart:   [3]uint8{0x22, 0xc5, 0x5e},
		UploadBorderEnd:     [3]uint8{0x86, 0xef, 0xac},
		LogoStops: [4][3]uint8{
			{0x22, 0xc5, 0x5e},
			{0x4a, 0xde, 0x80},
			{0x5e, 0xea, 0xd4},
			{0xbb, 0xf7, 0xd0},
		},
	},
	{
		Name:       "monochrome",
		TextDim:    "#808080", // Neutral Gray
		TextMuted:  "#989898", // Light Gray
		TextSoft:   "#a3a3a3", // Soft Gray
		TextBase:   "#e5e5e5", // Off-white
		TextBright: "#ffffff", // Pure White
		TextPure:   "#ffffff",
		Border:     "#404040", // Neutral gray border
		Accent:     "#a3a3a3", // Neutral Accent
		DownloadStops: [5][3]uint8{
			{0xff, 0xff, 0xff},
			{0xe5, 0xe5, 0xe5},
			{0xd4, 0xd4, 0xd4},
			{0xa3, 0xa3, 0xa3},
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x73, 0x73, 0x73},
			{0x8a, 0x8a, 0x8a},
			{0xa3, 0xa3, 0xa3},
			{0xd4, 0xd4, 0xd4},
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0xff, 0xff, 0xff},
		DownloadBorderEnd:   [3]uint8{0xa3, 0xa3, 0xa3},
		UploadBorderStart:   [3]uint8{0x73, 0x73, 0x73},
		UploadBorderEnd:     [3]uint8{0xd4, 0xd4, 0xd4},
		LogoStops: [4][3]uint8{
			{0xff, 0xff, 0xff},
			{0xe5, 0xe5, 0xe5},
			{0xa3, 0xa3, 0xa3},
			{0x73, 0x73, 0x73},
		},
	},
	{
		Name:       "catppuccin",
		TextDim:    "#8b93ad",
		TextMuted:  "#a5aec7",
		TextSoft:   "#a6adc8",
		TextBase:   "#cdd6f4",
		TextBright: "#f5e0dc",
		TextPure:   "#ffffff",
		Border:     "#313244", // Neutral surface0
		Accent:     "#cba6f7", // Mauve
		DownloadStops: [5][3]uint8{
			{0x89, 0xb4, 0xfa}, // Blue
			{0x74, 0xc7, 0xec}, // Sapphire
			{0x89, 0xdc, 0xeb}, // Sky
			{0x94, 0xe2, 0xd5}, // Teal
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0xa6, 0xe3, 0xa1}, // Green
			{0x94, 0xe2, 0xd5}, // Teal
			{0xf9, 0xe2, 0xaf}, // Yellow
			{0xfa, 0xb3, 0x87}, // Peach
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x89, 0xb4, 0xfa},
		DownloadBorderEnd:   [3]uint8{0x89, 0xdc, 0xeb},
		UploadBorderStart:   [3]uint8{0xa6, 0xe3, 0xa1},
		UploadBorderEnd:     [3]uint8{0xf9, 0xe2, 0xaf},
		LogoStops: [4][3]uint8{
			{0xcb, 0xa6, 0xf7},
			{0xf5, 0xc2, 0xe7},
			{0x89, 0xb4, 0xfa},
			{0x89, 0xdc, 0xeb},
		},
	},
	{
		Name:       "tokyo-night",
		TextDim:    "#7f8bb8",
		TextMuted:  "#8f9dcd",
		TextSoft:   "#9aa5ce",
		TextBase:   "#a9b1d6",
		TextBright: "#c0caf5",
		TextPure:   "#ffffff",
		Border:     "#1f2335", // Neutral border/surface
		Accent:     "#bb9af7", // Purple
		DownloadStops: [5][3]uint8{
			{0x3b, 0x82, 0xf6},
			{0x7a, 0xa2, 0xf7},
			{0x7d, 0xcf, 0xff},
			{0xbb, 0x9a, 0xf7},
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x9e, 0xce, 0x6a},
			{0xe0, 0xaf, 0x68},
			{0xff, 0x9e, 0x64},
			{0xf7, 0x76, 0x8e},
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x3b, 0x82, 0xf6},
		DownloadBorderEnd:   [3]uint8{0x7d, 0xcf, 0xff},
		UploadBorderStart:   [3]uint8{0x9e, 0xce, 0x6a},
		UploadBorderEnd:     [3]uint8{0xe0, 0xaf, 0x68},
		LogoStops: [4][3]uint8{
			{0xbb, 0x9a, 0xf7},
			{0x7a, 0xa2, 0xf7},
			{0x7d, 0xcf, 0xff},
			{0xf7, 0x76, 0x8e},
		},
	},
	{
		Name:       "ansi",
		TextDim:    "8",  // Bright black
		TextMuted:  "7",  // Standard white
		TextSoft:   "7",  // Standard white
		TextBase:   "15", // Bright white
		TextBright: "15", // Bright white
		TextPure:   "15", // Bright white
		Border:     "8",  // Bright black border
		Accent:     "6",  // Cyan accent
		// Semantic tokens for ANSI theme. Down/Up and the Hi/Lo variants are
		// derived from the stops below by populateSemanticTokens.
		Fg:     "15",
		Muted:  "7",
		Subtle: "8",
		Good:   "10", // Bright green: readable on dark backgrounds
		Warn:   "11", // Bright yellow
		Bad:    "9",  // Bright red
		// Bright 16-color ramps, ending on the brightest stop so the crest of
		// the waveform is its highest-contrast point: blue -> cyan -> white
		// for download, green -> yellow -> white for upload.
		ANSIDownload: [5]string{"4", "12", "6", "14", "15"},
		ANSIUpload:   [5]string{"2", "10", "3", "11", "15"},
		ANSILogo:     [4]string{"5", "13", "12", "14"},
	},
	{
		Name:       "rose-pine",
		TextDim:    "#6e6a86", // Muted
		TextMuted:  "#908caa", // Subtle
		TextSoft:   "#e0def4", // Text
		TextBase:   "#e0def4",
		TextBright: "#f7f4ed", // Foam tint bright
		TextPure:   "#ffffff",
		Border:     "#26233a", // Overlay border
		Accent:     "#c4a7e7", // Iris
		DownloadStops: [5][3]uint8{
			{0x31, 0x74, 0x8f}, // Pine
			{0x9c, 0xcf, 0xd8}, // Foam
			{0xc4, 0xa7, 0xe7}, // Iris
			{0xeb, 0x6f, 0x92}, // Love
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x56, 0x95, 0x6f}, // Pine green tint
			{0xf6, 0xc1, 0x77}, // Gold
			{0xeb, 0xbc, 0xba}, // Rose
			{0xeb, 0x6f, 0x92}, // Love
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x31, 0x74, 0x8f},
		DownloadBorderEnd:   [3]uint8{0x9c, 0xcf, 0xd8},
		UploadBorderStart:   [3]uint8{0x56, 0x95, 0x6f},
		UploadBorderEnd:     [3]uint8{0xeb, 0xbc, 0xba},
		LogoStops: [4][3]uint8{
			{0xc4, 0xa7, 0xe7}, // Iris
			{0xeb, 0x6f, 0x92}, // Love
			{0x9c, 0xcf, 0xd8}, // Foam
			{0x31, 0x74, 0x8f}, // Pine
		},
	},
	{
		Name:       "kanagawa",
		TextDim:    "#727169", // Fuji gray
		TextMuted:  "#938aa9", // Spring violet2
		TextSoft:   "#dcd7ba", // Fuji white
		TextBase:   "#dcd7ba",
		TextBright: "#f2ecbc", // Bright fuji
		TextPure:   "#ffffff",
		Border:     "#2a2a37", // Wave blue border
		Accent:     "#957fb8", // Oni violet
		DownloadStops: [5][3]uint8{
			{0x2d, 0x4f, 0x67}, // Wave blue deep
			{0x22, 0x8b, 0x8d}, // Dragon aqua
			{0x7e, 0x9c, 0xd8}, // Crystal blue
			{0x95, 0x7f, 0xb8}, // Oni violet
			{0xff, 0xff, 0xff},
		},
		UploadStops: [5][3]uint8{
			{0x76, 0x94, 0x6a}, // Autumn green
			{0xc0, 0xa3, 0x6e}, // Carp yellow
			{0xff, 0x9e, 0x3b}, // Ronin yellow
			{0xc3, 0x42, 0x55}, // Samurai red
			{0xff, 0xff, 0xff},
		},
		DownloadBorderStart: [3]uint8{0x2d, 0x4f, 0x67},
		DownloadBorderEnd:   [3]uint8{0x7e, 0x9c, 0xd8},
		UploadBorderStart:   [3]uint8{0x76, 0x94, 0x6a},
		UploadBorderEnd:     [3]uint8{0xc0, 0xa3, 0x6e},
		LogoStops: [4][3]uint8{
			{0x95, 0x7f, 0xb8}, // Oni violet
			{0x7e, 0x9c, 0xd8}, // Crystal blue
			{0x22, 0x8b, 0x8d}, // Dragon aqua
			{0x76, 0x94, 0x6a}, // Autumn green
		},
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
			{0x61, 0xaf, 0xef},
			{0x56, 0xa5, 0x7f},
			{0x4b, 0x65, 0x84},
			{0x98, 0xc3, 0x79},
			{0xe4, 0xe7, 0xeb},
		},
		UploadStops: [5][3]uint8{
			{0x98, 0xc3, 0x79},
			{0x7f, 0xbb, 0x90},
			{0x61, 0xaf, 0xef},
			{0x56, 0xa5, 0x7f},
			{0xe6, 0xf0, 0xf9},
		},
		DownloadBorderStart: [3]uint8{0x61, 0xaf, 0xef},
		DownloadBorderEnd:   [3]uint8{0x56, 0xa5, 0x7f},
		UploadBorderStart:   [3]uint8{0x98, 0xc3, 0x79},
		UploadBorderEnd:     [3]uint8{0x7f, 0xbb, 0x90},
		LogoStops: [4][3]uint8{
			{0x61, 0xaf, 0xef},
			{0x98, 0xc3, 0x79},
			{0x56, 0xa5, 0x7f},
			{0x61, 0xaf, 0xef},
		},
		Down: "#61afef",
		Up:   "#98c379",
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
			{0x4a, 0x7a, 0x58},
			{0x7f, 0x9c, 0x77},
			{0xb7, 0xc4, 0xbc},
			{0x8f, 0x9c, 0x97},
			{0xe8, 0xe3, 0xdf},
		},
		UploadStops: [5][3]uint8{
			{0x8f, 0x9c, 0x97},
			{0xb7, 0xc4, 0xbc},
			{0x7f, 0x9c, 0x77},
			{0x4a, 0x7a, 0x58},
			{0xe5, 0xe0, 0xd8},
		},
		DownloadBorderStart: [3]uint8{0x4a, 0x7a, 0x58},
		DownloadBorderEnd:   [3]uint8{0x7f, 0x9c, 0x77},
		UploadBorderStart:   [3]uint8{0x8f, 0x9c, 0x97},
		UploadBorderEnd:     [3]uint8{0xb7, 0xc4, 0xbc},
		LogoStops: [4][3]uint8{
			{0x4a, 0x7a, 0x58},
			{0x7f, 0x9c, 0x77},
			{0x8f, 0x9c, 0x97},
			{0x4a, 0x7a, 0x58},
		},
		Down: "#4a7a58",
		Up:   "#8f9c97",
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
			{0x26, 0x8b, 0xd2}, // Blue
			{0x2a, 0xa1, 0x98}, // Cyan
			{0x58, 0xc4, 0xbc}, // Light Cyan
			{0x93, 0xe2, 0xdc}, // Pale Cyan
			{0xfd, 0xf6, 0xe3}, // Base3
		},
		UploadStops: [5][3]uint8{
			{0xb5, 0x89, 0x00}, // Yellow
			{0xcb, 0x4b, 0x16}, // Orange
			{0xe0, 0x7a, 0x3f}, // Light Orange
			{0xf0, 0xb3, 0x7e}, // Pale Orange
			{0xfd, 0xf6, 0xe3}, // Base3
		},
		DownloadBorderStart: [3]uint8{0x26, 0x8b, 0xd2},
		DownloadBorderEnd:   [3]uint8{0x2a, 0xa1, 0x98},
		UploadBorderStart:   [3]uint8{0xb5, 0x89, 0x00},
		UploadBorderEnd:     [3]uint8{0xcb, 0x4b, 0x16},
		LogoStops: [4][3]uint8{
			{0x26, 0x8b, 0xd2},
			{0x2a, 0xa1, 0x98},
			{0xb5, 0x89, 0x00},
			{0xcb, 0x4b, 0x16},
		},
		Down: "#268bd2",
		Up:   "#cb4b16",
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
			{0xa6, 0xe2, 0x2e},
			{0x66, 0xd9, 0x73},
			{0xfe, 0xe2, 0x66},
			{0xfd, 0xca, 0x21},
			{0xf8, 0xf8, 0xf2},
		},
		UploadStops: [5][3]uint8{
			{0xfe, 0xe2, 0x66},
			{0xfd, 0xca, 0x21},
			{0xa6, 0xe2, 0x2e},
			{0x66, 0xd9, 0x73},
			{0xf7, 0xf7, 0xee},
		},
		DownloadBorderStart: [3]uint8{0xa6, 0xe2, 0x2e},
		DownloadBorderEnd:   [3]uint8{0x66, 0xd9, 0x73},
		UploadBorderStart:   [3]uint8{0xfe, 0xe2, 0x66},
		UploadBorderEnd:     [3]uint8{0xfd, 0xca, 0x21},
		LogoStops: [4][3]uint8{
			{0xa6, 0xe2, 0x2e},
			{0xfe, 0xe2, 0x66},
			{0xfd, 0xca, 0x21},
			{0xa6, 0xe2, 0x2e},
		},
		Down: "#a6e22e",
		Up:   "#fe e268",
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
			{0xf6, 0xc1, 0x77},
			{0x9e, 0xd8, 0xf4},
			{0xa3, 0xc6, 0xf0},
			{0xc0, 0x8f, 0xda},
			{0xfe, 0xf4, 0xec},
		},
		UploadStops: [5][3]uint8{
			{0xc0, 0x8f, 0xda},
			{0xa3, 0xc6, 0xf0},
			{0x9e, 0xd8, 0xf4},
			{0xf6, 0xc1, 0x77},
			{0xfa, 0xf2, 0xe8},
		},
		DownloadBorderStart: [3]uint8{0xf6, 0xc1, 0x77},
		DownloadBorderEnd:   [3]uint8{0x9e, 0xd8, 0xf4},
		UploadBorderStart:   [3]uint8{0xc0, 0x8f, 0xda},
		UploadBorderEnd:     [3]uint8{0xa3, 0xc6, 0xf0},
		LogoStops: [4][3]uint8{
			{0xf6, 0xc1, 0x77},
			{0x9e, 0xd8, 0xf4},
			{0xa3, 0xc6, 0xf0},
			{0xf6, 0xc1, 0x77},
		},
		Down: "#f6c177",
		Up:   "#9ed8f4",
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
			{0x58, 0xa6, 0xff},
			{0x39, 0x9e, 0x63},
			{0xdb, 0x7c, 0x9c},
			{0xd4, 0xa6, 0x2a},
			{0xf6, 0xf8, 0xfa},
		},
		UploadStops: [5][3]uint8{
			{0x39, 0x9e, 0x63},
			{0xdb, 0x7c, 0x9c},
			{0x58, 0xa6, 0xff},
			{0xd4, 0xa6, 0x2a},
			{0xf5, 0xf8, 0xfb},
		},
		DownloadBorderStart: [3]uint8{0x58, 0xa6, 0xff},
		DownloadBorderEnd:   [3]uint8{0x39, 0x9e, 0x63},
		UploadBorderStart:   [3]uint8{0xdb, 0x7c, 0x9c},
		UploadBorderEnd:     [3]uint8{0xd4, 0xa6, 0x2a},
		LogoStops: [4][3]uint8{
			{0x58, 0xa6, 0xff},
			{0x39, 0x9e, 0x63},
			{0xdb, 0x7c, 0x9c},
			{0x58, 0xa6, 0xff},
		},
		Down: "#58a6ff",
		Up:   "#39a35f",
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
	// Accent tiers follow the gradient stops so hero digits, swatches, and
	// captions all agree. ANSI themes carry palette indices, RGB themes hex.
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
	customThemes = LoadCustomThemes()
	for i := range customThemes {
		populateSemanticTokens(&customThemes[i])
	}
}

func SetTheme(name string) {
	// Keep old config files working while exposing Atelier as the sole default.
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

// CrossfadeAt is a package-level crossfade token. It is only ever read/written
// on the UI goroutine (handleKey + View), so no mutex is needed.
var crossfadeActive bool

// SetCrossfade marks the next ~180ms as a theme crossfade window. The UI fades
// a full-screen wash over the frame during this window.
func SetCrossfade(on bool) { crossfadeActive = on }

// Crossfading reports whether a crossfade is in progress.
func Crossfading() bool { return crossfadeActive }

func ListThemes() []ThemeInfo {
	builtin := []ThemeInfo{
		{Name: "atelier", Group: "Flow", Description: "sea-glass sage download, vivid cyan upload"},
		{Name: "linear", Group: "Flow", Description: "indigo and mint with crisp gradients"},
		{Name: "nord", Group: "Cool", Description: "polar frost blues and quiet contrast"},
		{Name: "dracula", Group: "Cool", Description: "gothic lavender, pink, and cyan"},
		{Name: "catppuccin", Group: "Cool", Description: "soft pastel mauve, blue, and teal"},
		{Name: "tokyo-night", Group: "Cool", Description: "night blues, cyan, and violet"},
		{Name: "rose-pine", Group: "Cool", Description: "pine, foam, iris, and muted warmth"},
		{Name: "one-dark", Group: "Cool", Description: "classic one dark aesthetic"},
		{Name: "gruvbox", Group: "Earth", Description: "warm sand, rust, and moss"},
		{Name: "forest", Group: "Earth", Description: "moss greens and ocean teals"},
		{Name: "kanagawa", Group: "Earth", Description: "ink, mist, and watercolor tones"},
		{Name: "everforest", Group: "Earth", Description: "warm forest greens and cream"},
		{Name: "monochrome", Group: "Classic", Description: "neutral grays with clear contrast"},
		{Name: "ansi", Group: "Classic", Description: "use your terminal's own 16-color palette"},
		{Name: "solarized", Group: "Classic", Description: "muted blue cyan yellow orange"},
		{Name: "monokai", Group: "Classic", Description: "vibrant pink green yellow cyan"},
		{Name: "ayu", Group: "Classic", Description: "warm backgrounds and orange accents"},
		{Name: "github", Group: "Classic", Description: "balanced blues greens neutrals"},
	}
	for _, ct := range customThemes {
		builtin = append(builtin, ThemeInfo{Name: ct.Name, Group: "Custom", Description: "custom theme"})
	}
	return builtin
}

// ThemeSwatches returns the download and upload accent hex colors for the named
// theme, without switching the active theme. Used to render color dots in the
// theme picker. Returns empty strings for unknown theme names.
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

func GetTextMutedColor() string {
	return activeTheme.TextMuted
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

func LogoDotColor(pulse float64) lipgloss.Style {
	pulse = animate.Clamp01(pulse)
	if activeTheme.usesANSI() {
		// No blending available, so the dot flashes from accent to bright white.
		return lipgloss.NewStyle().Foreground(ansiStop([]string{activeTheme.Accent, activeTheme.TextBright}, pulse))
	}
	ra, ga, ba := hexToRGB(activeTheme.Accent)
	// Peak color: brighten the accent toward white so the dot flashes a neon glow on each sample.
	br := uint8(float64(ra)*0.30 + 255*0.70)
	bg := uint8(float64(ga)*0.30 + 255*0.70)
	bb := uint8(float64(ba)*0.30 + 255*0.70)
	r, g, b := animate.ColorLerp(ra, ga, ba, br, bg, bb, pulse)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

func Accent() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Accent))
}

// DownStyle renders in the vivid download accent hue at full saturation.
// Hero digits use this instead of a high gradient intensity, because gradient
// crests fade toward near-white pastels by design — sampling up there yields
// washed-out beige, while the accent token holds the theme's signature hue.
func DownStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Down)).Bold(true)
}

// UpStyle renders in the vivid upload accent hue at full saturation.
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
		return lipgloss.NewStyle().Foreground(ansiStop(activeTheme.ANSIDownload[:], intensity))
	}
	r, g, b := fiveStopGradient(activeTheme.DownloadStops, intensity)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

func UploadColor(intensity float64) lipgloss.Style {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return lipgloss.NewStyle().Foreground(ansiStop(activeTheme.ANSIUpload[:], intensity))
	}
	r, g, b := fiveStopGradient(activeTheme.UploadStops, intensity)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

func DownloadBorderColor(intensity float64) lipgloss.Color {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return ansiStop(activeTheme.ANSIDownload[:4], intensity)
	}
	r, g, b := animate.ColorLerp(
		activeTheme.DownloadBorderStart[0], activeTheme.DownloadBorderStart[1], activeTheme.DownloadBorderStart[2],
		activeTheme.DownloadBorderEnd[0], activeTheme.DownloadBorderEnd[1], activeTheme.DownloadBorderEnd[2],
		intensity,
	)
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
}

func UploadBorderColor(intensity float64) lipgloss.Color {
	intensity = animate.Clamp01(intensity)
	if activeTheme.usesANSI() {
		return ansiStop(activeTheme.ANSIUpload[:4], intensity)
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
		return lipgloss.NewStyle().Foreground(ansiStop([]string{activeTheme.TextMuted, activeTheme.Accent}, pulse))
	}
	r1, g1, b1 := hexToRGB(activeTheme.TextMuted)
	r2, g2, b2 := hexToRGB(activeTheme.Accent)
	r, g, b := animate.ColorLerp(r1, g1, b1, r2, g2, b2, pulse)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b)))
}

// usesANSI reports whether the active theme draws from the terminal palette
// instead of its own RGB gradients.
func (t *Theme) usesANSI() bool {
	return t.ANSIDownload[0] != ""
}

// ansiStop picks one palette entry for t, splitting 0..1 evenly across stops.
func ansiStop(stops []string, t float64) lipgloss.Color {
	t = animate.Clamp01(t)
	idx := int(t * float64(len(stops)))
	if idx >= len(stops) {
		idx = len(stops) - 1
	}
	return lipgloss.Color(stops[idx])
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

func SpeedRatio(current, rollingMax float64) float64 {
	if rollingMax <= 0 || math.IsNaN(rollingMax) || math.IsInf(rollingMax, 0) {
		return 0
	}
	return animate.Clamp01(current / rollingMax)
}

// GradientHex returns the color at position t in [0,1] along the download or
// upload gradient of the active theme.
//
// ANSI themes carry terminal palette *indices* in ANSIDownload/ANSIUpload and
// leave the RGB stops zeroed, so they must be read from the index arrays.
// Returning the zeroed stops here made every waveform cell #000000 — the whole
// graph rendered black on the `ansi` theme.
//
// The returned string is either "#rrggbb" or a bare palette index; the render
// engine's color emitter already handles both forms.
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

// SubtleHex returns the dim chrome color of the active theme.
func SubtleHex() string { return activeTheme.TextDim }

// MutedHex returns the mid-tier text color of the active theme.
func MutedHex() string { return activeTheme.TextMuted }

// FgHex returns the bright text color of the active theme.
func FgHex() string { return activeTheme.TextBright }

// DimColor scales a color toward black. Palette-index strings (ANSI themes)
// are returned unchanged, since there is no RGB to scale and parsing them as
// hex silently produced black. On those themes the caller's dimness comes
// from the surrounding style instead.
func DimColor(col string, factor float64) string {
	if col == "" || col[0] != '#' || len(col) != 7 {
		return col
	}
	r, g, b := hexToRGB(col)
	return fmt.Sprintf("#%02x%02x%02x",
		uint8(float64(r)*factor), uint8(float64(g)*factor), uint8(float64(b)*factor))
}

// UsesANSI reports whether the active theme uses terminal palette indices.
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

// GoodStyle returns a style for "all-clear" values (low latency, link up, etc.).
func GoodStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Good)).Bold(true)
}

// WarnStyle returns a style for elevated-but-not-critical values (medium latency, etc.).
func WarnStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Warn)).Bold(true)
}

// BadStyle returns a style for critical / error values (high latency, link down, etc.).
func BadStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(activeTheme.Bad)).Bold(true)
}

var logoSrc = []string{
	"███████╗██╗      ██████╗ ██╗    ██╗",
	"██╔════╝██║     ██╔═══██╗██║    ██║",
	"█████╗  ██║     ██║   ██║██║ █╗ ██║",
	"██╔══╝  ██║     ██║   ██║██║███╗██║",
	"██║     ███████╗╚██████╔╝╚███╔███╔╝",
	"╚═╝     ╚══════╝ ╚═════╝  ╚══╝╚══╝ ",
}

func LogoColored(width int) []string {
	const logoW = 38
	if width < logoW {
		return nil
	}

	pad := (width - logoW) / 2
	if pad < 0 {
		pad = 0
	}
	left := strings.Repeat(" ", pad)
	right := strings.Repeat(" ", width-logoW-pad)

	lines := make([]string, len(logoSrc))
	for i, line := range logoSrc {
		rowT := float64(i) / float64(len(logoSrc)-1)
		var color lipgloss.Color
		if activeTheme.usesANSI() {
			color = ansiStop(activeTheme.ANSILogo[:], rowT)
		} else {
			r, g, b := fourStopLogoGradient(rowT, 1.0)
			color = lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
		}
		lines[i] = left + lipgloss.NewStyle().Foreground(color).Bold(true).Render(line) + right
	}
	return lines
}

func fourStopLogoGradient(position, brightness float64) (uint8, uint8, uint8) {
	position = animate.Clamp01(position)
	brightness = animate.Clamp01(brightness)

	var r, g, b uint8
	segment := position * 3.0
	idx := int(segment)
	if idx >= 3 {
		idx = 2
		segment = 3.0
	}
	t := segment - float64(idx)

	r, g, b = animate.ColorLerp(
		activeTheme.LogoStops[idx][0], activeTheme.LogoStops[idx][1], activeTheme.LogoStops[idx][2],
		activeTheme.LogoStops[idx+1][0], activeTheme.LogoStops[idx+1][1], activeTheme.LogoStops[idx+1][2],
		t,
	)

	r = uint8(math.Min(255, float64(r)*brightness))
	g = uint8(math.Min(255, float64(g)*brightness))
	b = uint8(math.Min(255, float64(b)*brightness))

	return r, g, b
}

const logoSubtitle = "see ur network breathe"

func LogoSubtitle(width int) string {
	subtitleW := len(logoSubtitle)
	color := lipgloss.Color(activeTheme.TextMuted)
	styled := lipgloss.NewStyle().Foreground(color).Render(logoSubtitle)

	pad := (width - subtitleW) / 2
	if pad < 0 {
		pad = 0
	}
	rightPad := width - subtitleW - pad
	if rightPad < 0 {
		rightPad = 0
	}

	return strings.Repeat(" ", pad) + styled + strings.Repeat(" ", rightPad)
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
