package main

import (
	"regexp"

	"github.com/koron/go-arch"
	"github.com/todashuta/netupviai/netup"
)

// vimSource は -s オプションで選ぶ更新元ひとつ分の定義。
type vimSource struct {
	// Pack はダウンロード元と展開方法。
	Pack netup.SourcePack

	// Hint は CPU の種類を判定するために存在を調べる実行ファイル名。
	// 配布元によって名前が違うので、ソースごとに持たせている。
	Hint string
}

var vimSet = map[string]vimSource{
	"kaoriya_release": {
		Hint: "vim.exe",
		Pack: netup.SourcePack{
			arch.X86: &netup.GithubSource{
				Name:    "vim",
				User:    "koron",
				Project: "vim-kaoriya",
				NamePat: regexp.MustCompile(`^vim\d+-kaoriya-win32-[\d.]+-\d+\.zip$`),
				Strip:   1,
			},
			arch.AMD64: &netup.GithubSource{
				Name:    "vim",
				User:    "koron",
				Project: "vim-kaoriya",
				NamePat: regexp.MustCompile(`^vim\d+-kaoriya-win64-[\d.]+-\d+\.zip$`),
				Strip:   1,
			},
		},
	},
	"kaoriya_develop": {
		Hint: "vim.exe",
		Pack: netup.SourcePack{
			arch.X86: &netup.DirectSource{
				Name:  "vim",
				URL:   "https://files.kaoriya.net/vim/vim-kaoriya-win32-develop.zip",
				Strip: 1,
			},
			arch.AMD64: &netup.DirectSource{
				Name:  "vim",
				URL:   "https://files.kaoriya.net/vim/vim-kaoriya-win64-develop.zip",
				Strip: 1,
			},
		},
	},
	"kaoriya_canary": {
		Hint: "vim.exe",
		Pack: netup.SourcePack{
			arch.X86: &netup.DirectSource{
				Name:  "vim",
				URL:   "https://files.kaoriya.net/vim/vim-kaoriya-win32-canary.zip",
				Strip: 1,
			},
			arch.AMD64: &netup.DirectSource{
				Name:  "vim",
				URL:   "https://files.kaoriya.net/vim/vim-kaoriya-win64-canary.zip",
				Strip: 1,
			},
		},
	},
	"vim.org": {
		Hint: "vim.exe",
		Pack: netup.SourcePack{
			arch.X86: &netup.GithubSource{
				Name:    "vim",
				User:    "vim",
				Project: "vim-win32-installer",
				NamePat: regexp.MustCompile(`_x86\.zip$`),
				Strip:   2,
			},
			arch.AMD64: &netup.GithubSource{
				Name:    "vim",
				User:    "vim",
				Project: "vim-win32-installer",
				NamePat: regexp.MustCompile(`_x64\.zip$`),
				Strip:   2,
			},
		},
	},
	"viai": {
		Hint: "viai.exe",
		Pack: netup.SourcePack{
			arch.X86: &netup.GithubSource{
				Name:    "viai",
				User:    "viai-editor",
				Project: "viai-win32-installer",
				NamePat: regexp.MustCompile(`_x86\.zip$`),
				Strip:   2,
			},
			arch.AMD64: &netup.GithubSource{
				Name:    "viai",
				User:    "viai-editor",
				Project: "viai-win32-installer",
				NamePat: regexp.MustCompile(`_x64\.zip$`),
				Strip:   2,
			},
		},
	},
}

// netupPack は netupviai 自身を更新するための定義。
// 本家 koron/netupvim のままだとフォークの netupviai.exe が上書きされるため、
// リポジトリはフォーク元ではなくこのフォークを指す。
var netupPack = netup.SourcePack{
	arch.X86: &netup.GithubSource{
		Name:    "netup",
		User:    "todashuta",
		Project: "netupviai",
		NamePat: regexp.MustCompile(`^netupviai-.*\.zip$`),
	},
}
