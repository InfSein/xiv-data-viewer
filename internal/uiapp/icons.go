package uiapp

import (
	"fmt"
	"sync"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/resources"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var (
	appLogoOnce sync.Once
	appLogoBmp  *ui.Bitmap
)

// appLogoBitmap 返回内嵌的应用品牌图标 GPU 位图（缩放到 128×128 以兼顾高分屏清晰度与内存占用）。
func appLogoBitmap() *ui.Bitmap {
	appLogoOnce.Do(func() {
		if len(resources.IconPNG) == 0 {
			return
		}
		if bmp, err := ui.DecodeBitmapScaled(resources.IconPNG, 128); err == nil {
			appLogoBmp = bmp
		}
	})
	return appLogoBmp
}

// BitmapCache 管理游戏图标与地图贴图的异步解码与 GPU 位图缓存，防止在 UI 主线程阻塞。
type BitmapCache struct {
	mu      sync.Mutex
	maxSize int
	order   []string
	bitmaps map[string]*ui.Bitmap
	missing map[string]bool
	pending map[string]bool
	sem     chan struct{}
}

// NewBitmapCache 创建容量上限为 maxSize 的 GPU 位图缓存。
func NewBitmapCache(maxSize int) *BitmapCache {
	if maxSize <= 0 {
		maxSize = 600
	}
	return &BitmapCache{
		maxSize: maxSize,
		order:   make([]string, 0, maxSize),
		bitmaps: make(map[string]*ui.Bitmap, maxSize),
		missing: make(map[string]bool),
		pending: make(map[string]bool),
		sem:     make(chan struct{}, 4),
	}
}

// Clear 清空所有缓存位图（切换客户端路径重新加载数据时调用）。
func (b *BitmapCache) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.order = b.order[:0]
	b.bitmaps = make(map[string]*ui.Bitmap, b.maxSize)
	b.missing = make(map[string]bool)
	b.pending = make(map[string]bool)
}

func (b *BitmapCache) put(key string, bmp *ui.Bitmap) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pending, key)
	if bmp == nil {
		b.missing[key] = true
		return
	}
	if _, exists := b.bitmaps[key]; !exists {
		if len(b.order) >= b.maxSize {
			oldest := b.order[0]
			b.order = b.order[1:]
			delete(b.bitmaps, oldest)
		}
		b.order = append(b.order, key)
	}
	b.bitmaps[key] = bmp
}

// GetIcon 获取道具或职业图标位图；未命中时异步解码并在完成后通知窗口重绘。
func (b *BitmapCache) GetIcon(svc *gamedata.Service, win *mygo.Window, iconID int, isHQ bool) *ui.Bitmap {
	if svc == nil || iconID <= 0 {
		return nil
	}
	key := fmt.Sprintf("icon:%d:%v", iconID, isHQ)
	b.mu.Lock()
	if bmp, ok := b.bitmaps[key]; ok {
		b.mu.Unlock()
		return bmp
	}
	if b.missing[key] || b.pending[key] {
		b.mu.Unlock()
		return nil
	}
	b.pending[key] = true
	b.mu.Unlock()

	if win == nil {
		// 无窗口测试模式：避免后台 goroutine 竞争，直接跳过位图解码
		b.mu.Lock()
		delete(b.pending, key)
		b.mu.Unlock()
		return nil
	}

	go func() {
		b.sem <- struct{}{}
		img, err := svc.GetIconImage(iconID, isHQ)
		<-b.sem

		var bmp *ui.Bitmap
		if err == nil && img != nil {
			bmp = ui.NewBitmap(img)
		}
		b.put(key, bmp)
		win.Update(func() {})
	}()

	return nil
}

// GetMap 获取游戏地图贴图位图；未命中时异步解码并在完成后通知窗口重绘。
func (b *BitmapCache) GetMap(svc *gamedata.Service, win *mygo.Window, mapPath string) (*ui.Bitmap, bool) {
	if svc == nil || mapPath == "" {
		return nil, false
	}
	key := "map:" + mapPath
	b.mu.Lock()
	if bmp, ok := b.bitmaps[key]; ok {
		b.mu.Unlock()
		return bmp, false
	}
	if b.missing[key] {
		b.mu.Unlock()
		return nil, false
	}
	if b.pending[key] {
		b.mu.Unlock()
		return nil, true
	}
	b.pending[key] = true
	b.mu.Unlock()

	if win == nil {
		b.mu.Lock()
		delete(b.pending, key)
		b.mu.Unlock()
		return nil, false
	}

	go func() {
		b.sem <- struct{}{}
		img, err := svc.GetMapImage(mapPath)
		<-b.sem

		var bmp *ui.Bitmap
		if err == nil && img != nil {
			bmp = ui.NewBitmap(img)
		}
		b.put(key, bmp)
		win.Update(func() {})
	}()

	return nil, true
}

// drawGameIcon 绘制指定尺寸的游戏图标；未加载完成时显示柔和微灰占位块。
func (a *App) drawGameIcon(c *ui.Context, iconID int, isHQ bool, size float32, radius float32) {
	t := themeOf(c)
	bmp := a.bitmaps.GetIcon(a.service, a.win, iconID, isHQ)
	box := ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Background(t.card).Border(hairline, t.border).Clip().Center()
	if bmp != nil {
		box.Children(func() {
			ui.Image(c, bmp).Size(size-2, size-2).Fit(ui.Contain)
		})
	}
}

// drawInlineGameIcon 绘制嵌入文字行内的紧凑游戏图标（如物品类型图标），无外边框以便与小字号文本自然对齐。
func (a *App) drawInlineGameIcon(c *ui.Context, iconID int, size float32, radius float32) {
	if iconID <= 0 {
		return
	}
	t := themeOf(c)
	bmp := a.bitmaps.GetIcon(a.service, a.win, iconID, false)
	box := ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Clip().Center()
	if bmp != nil {
		box.Children(func() {
			ui.Image(c, bmp).Size(size, size).Fit(ui.Contain)
		})
	} else {
		box.Background(t.card)
	}
}
