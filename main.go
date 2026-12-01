package main

import (
	"embed"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/InfSein/xiv-explorer/internal/uiapp"
	"github.com/InfSein/xiv-explorer/resources"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/ja"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// 将中/英/日三语更新日志内嵌进客户端二进制，供应用内「更新日志」页面离线展示。
//
//go:embed CHANGELOG.md docs/CHANGELOG.en.md docs/CHANGELOG.ja.md
var embeddedChangelogFS embed.FS

func getChangelogFS() fs.FS {
	return embeddedChangelogFS
}

// appVersion 默认版本号，正式构建时也可通过 -ldflags "-X main.appVersion=x.y.z" 覆盖。
var appVersion = "3.0.1"

const (
	// userDataDirName 是应用持久化用户数据（配置、版本快照、窗口状态等）的目录名。
	userDataDirName = "xiv-explorer"
	// legacyUserDataDirName 是软件更名前使用的旧版应用数据目录名。
	legacyUserDataDirName = "xiv-data-viewer"
)

// resolveUserDataDir 解析并确保用户数据目录存在。
// 固定使用系统应用数据目录下的 xiv-explorer，并同步覆盖 mygo.PathUserData，
// 若检测到旧版 xiv-data-viewer 目录且新目录尚未建立配置，则自动迁移旧数据。
func resolveUserDataDir() string {
	if appDataDir, err := mygo.App.Path(mygo.PathAppData); err == nil && appDataDir != "" {
		dir := filepath.Join(appDataDir, userDataDirName)
		legacyDir := filepath.Join(appDataDir, legacyUserDataDirName)
		migrateLegacyUserDataDir(legacyDir, dir)
		if err := os.MkdirAll(dir, 0o755); err == nil {
			mygo.App.SetPath(mygo.PathUserData, dir)
			return dir
		}
	}

	// 极端环境回退到当前工作目录下的 data 目录
	cwd, _ := os.Getwd()
	dir := filepath.Join(cwd, "data")
	_ = os.MkdirAll(dir, 0o755)
	mygo.App.SetPath(mygo.PathUserData, dir)
	return dir
}

// migrateLegacyUserDataDir 在新目录尚无有效配置时，将旧版数据目录的配置、历史与快照迁移至新目录。
func migrateLegacyUserDataDir(legacyDir, newDir string) {
	legacyInfo, err := os.Stat(legacyDir)
	if err != nil || !legacyInfo.IsDir() {
		return
	}
	if _, err := os.Stat(newDir); os.IsNotExist(err) {
		if renameErr := os.Rename(legacyDir, newDir); renameErr == nil {
			return
		} else {
			log.Printf("直接迁移旧数据目录失败，将改用复制方式迁移 (%s -> %s): %v", legacyDir, newDir, renameErr)
		}
	}
	if _, err := os.Stat(filepath.Join(newDir, "config.json")); err == nil {
		// 新目录已有独立配置时不再覆盖，避免污染当前环境。
		return
	}
	if err := copyMissingDir(legacyDir, newDir); err != nil {
		log.Printf("复制迁移旧数据目录失败 (%s -> %s): %v", legacyDir, newDir, err)
	}
}

func copyMissingDir(srcDir, dstDir string) error {
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		srcPath := filepath.Join(srcDir, entry.Name())
		dstPath := filepath.Join(dstDir, entry.Name())
		if entry.IsDir() {
			if err := copyMissingDir(srcPath, dstPath); err != nil {
				return err
			}
			continue
		}
		if _, err := os.Stat(dstPath); err == nil {
			continue
		}
		if err := copyMissingFile(srcPath, dstPath); err != nil {
			return err
		}
	}
	return nil
}

func copyMissingFile(srcPath, dstPath string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dstPath)
		return err
	}
	return out.Close()
}

func windowOptions(goos string) mygo.WindowOptions {
	opts := mygo.WindowOptions{
		Title:         "FFXIV Explorer",
		Width:         1502,
		Height:        845,
		MinWidth:      1024,
		MinHeight:     640,
		StateKey:      "xiv-explorer-main",
		TitleBarStyle: mygo.TitleBarHiddenInset,
	}
	switch goos {
	case "darwin":
		// macOS 使用侧边栏材质与隐藏原生标题栏，将交通灯垂直居中于自定义顶栏内
		opts.Vibrancy = mygo.VibrancySidebar
		opts.TitleBarStyle = mygo.TitleBarHidden
		opts.Transparent = true
		opts.TrafficLightPosition = &mygo.Point{X: 16, Y: 15}
	case "windows":
		// Windows 11 启用 Mica 材质与 40px 融合标题栏（参考 Godwit 客户端窗口规格）
		opts.Vibrancy = mygo.VibrancyMica
		opts.TitleBarHeight = 40
	}
	return opts
}

func main() {
	dataDir := resolveUserDataDir()

	ver := mygo.App.Version()
	if ver == "" {
		ver = appVersion
	}

	app := uiapp.NewApp(ver, dataDir, getSchemasFS())
	app.SetChangelogFS(getChangelogFS())

	mygo.App.WhenReady(func() {
		// 注册受支持语言并在窗口创建前同步原生控件语言与外观主题
		mygo.App.SetLanguages("zh-Hans", "ja", "en")
		mygo.App.SetLocale(app.BCP47Locale())
		mygo.Theme.SetSource(app.ThemeSource())
		if runtime.GOOS == "darwin" {
			_ = mygo.App.Dock.SetIcon(resources.IconPNG)
		}
		opts := windowOptions(runtime.GOOS)
		opts.Content = ui.View(app.View)
		win := mygo.NewWindow(opts)
		if err := win.SetIcon(resources.IconPNG); err != nil {
			log.Printf("设置窗口图标失败: %v", err)
		}
		app.AttachWindow(win, opts.Vibrancy != mygo.VibrancyNone)
	})

	mygo.App.OnQuit(func() {
		app.Close()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
