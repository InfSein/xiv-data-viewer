package sqpack

import (
	"path/filepath"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/config"
)

func TestHashAndSeString(t *testing.T) {
	// 验证基础纯文本与含 0x02 换行控制符的 SeString 解析
	plain := DecodeSeString([]byte("  图拉尔菠萝蛋糕  "))
	if plain != "图拉尔菠萝蛋糕" {
		t.Fatalf("期望纯文本 '图拉尔菠萝蛋糕'，实际 %q", plain)
	}

	// 含 LineBreak 标签: 0x02, 0x10 (16=LineBreak), 0x01 (len=0), 0x03
	withBreak := []byte{'A', 0x02, 0x10, 0x01, 0x03, 'B'}
	if got := DecodeSeString(withBreak); got != "A\nB" {
		t.Fatalf("期望换行解析 'A\\nB'，实际 %q", got)
	}

	// 验证 Sheet 表引用展开、ObjectParameter(1) 转冒险者及 PUA 清理
	// "将" + <Sheet(Item, 35588, 0)/> + "交给" + <Highlight>ObjectParameter(1)</Highlight>
	sheetRaw := append([]byte("将"), 0x02, 0x28, 0x0b, 0xff, 0x05)
	sheetRaw = append(sheetRaw, []byte("Item")...)
	sheetRaw = append(sheetRaw, 0xf2, 0x8b, 0x04, 0x01, 0x03)
	sheetRaw = append(sheetRaw, []byte("交给")...)
	sheetRaw = append(sheetRaw, 0x02, 0x29, 0x03, 0xeb, 0x02, 0x03)
	gotDisp := DecodeSeStringDisplay(sheetRaw, func(sheetName string, rowID int, colIdx int) string {
		if sheetName == "Item" && rowID == 35588 {
			return "黄金外壳零件"
		}
		return ""
	})
	if gotDisp != "将黄金外壳零件交给冒险者" {
		t.Fatalf("DecodeSeStringDisplay 解析不符合预期: got %q", gotDisp)
	}

	if cleaned := CleanPUARunes("\ue0be 羊佑织梦降神节"); cleaned != "羊佑织梦降神节" {
		t.Fatalf("CleanPUARunes 清理失败: got %q", cleaned)
	}
}

func TestRealLocalSqPackIfPresent(t *testing.T) {
	envPath := filepath.Join("..", "..", ".env")
	cfg := config.LoadAppConfigFromEnv(envPath)
	resolved, err := config.ValidateAndResolve(cfg)
	if err != nil {
		t.Skipf("本地未配置可用 FF14 客户端，跳过真实数据验证: %v", err)
	}

	if resolved.HasCN() {
		reader := NewGameReader(resolved.CN.GamePath)
		defer reader.Close()

		// 1. 测试 root.exl 读取
		exlRaw, err := reader.ReadFile("exd/root.exl")
		if err != nil || exlRaw == nil {
			t.Fatalf("读取 exd/root.exl 失败: %v", err)
		}
		exl := ReadEXLFile(exlRaw)
		if len(exl.Entries) < 7000 {
			t.Fatalf("期望 root.exl 表数量 > 7000，实际 %d", len(exl.Entries))
		}

		// 2. 测试 Item 表读取（道具 #44099 图拉尔菠萝蛋糕）
		items, err := LoadSheetRows(reader, "Item", LangChineseSimplified, []int{9, 10, 11})
		if err != nil {
			t.Fatalf("读取 Item 表失败: %v", err)
		}
		row, ok := items[44099]
		if !ok {
			t.Fatalf("Item 表未找到 #44099")
		}
		if name := row.StringAt(9); name != "图拉尔菠萝蛋糕" {
			t.Fatalf("Item #44099 名称不匹配: got %q", name)
		}

		// 3. 测试图标 .tex 解码
		iconID := row.IntAt(10)
		img, err := ReadIconImage(reader, NewTextureCache(16), iconID, false)
		if err != nil || img == nil || img.Bounds().Dx() <= 0 {
			t.Fatalf("解码图标 %d 失败: img=%v err=%v", iconID, img, err)
		}

		// 4. 测试地图 .tex 解码 (s1f1/00)
		mapImg, err := ReadMapImage(reader, NewTextureCache(16), "s1f1/00")
		if err != nil || mapImg == nil || mapImg.Bounds().Dx() <= 0 {
			t.Fatalf("解码地图贴图 s1f1/00 失败: img=%v err=%v", mapImg, err)
		}

		// 5. 测试任务类型图标 061431 解码
		qIconImg, err := ReadIconImage(reader, NewTextureCache(16), 61431, false)
		if err != nil || qIconImg == nil || qIconImg.Bounds().Dx() <= 0 {
			t.Fatalf("解码任务类型图标 061431 失败: img=%v err=%v", qIconImg, err)
		}
	}

	if resolved.HasGlobal() {
		reader := NewGameReader(resolved.Global.GamePath)
		defer reader.Close()

		itemsEn, err := LoadSheetRows(reader, "Item", LangEnglish, []int{9})
		if err != nil {
			t.Fatalf("读取国际服英文 Item 表失败: %v", err)
		}
		if name := itemsEn[44099].StringAt(9); name != "Turali Pineapple Ponzecake" {
			t.Fatalf("国际服英文名不匹配: got %q", name)
		}
	}
}

func TestRealLocalItemUICategoryIcons(t *testing.T) {
	envPath := filepath.Join("..", "..", ".env")
	cfg := config.LoadAppConfigFromEnv(envPath)
	resolved, err := config.ValidateAndResolve(cfg)
	if err != nil {
		t.Skipf("本地未配置可用 FF14 客户端，跳过物品类型图标验证: %v", err)
	}

	gamePath := ""
	lang := LangChineseSimplified
	if resolved.HasCN() {
		gamePath = resolved.CN.GamePath
	} else if resolved.HasGlobal() {
		gamePath = resolved.Global.GamePath
		lang = LangEnglish
	}
	if gamePath == "" {
		t.Skip("未配置可用客户端路径")
	}

	reader := NewGameReader(gamePath)
	defer reader.Close()

	cats, err := LoadSheetRows(reader, "ItemUICategory", lang, []int{0, 1})
	if err != nil {
		t.Fatalf("读取 ItemUICategory 表失败: %v", err)
	}
	if len(cats) < 50 {
		t.Fatalf("ItemUICategory 行数异常: %d", len(cats))
	}

	cache := NewTextureCache(64)
	validCount := 0
	for id := 1; id <= 120; id++ {
		row, ok := cats[id]
		if !ok {
			continue
		}
		name := row.StringAt(0)
		iconID := row.IntAt(1)
		if name == "" || iconID <= 0 {
			continue
		}
		img, err := ReadIconImage(reader, cache, iconID, false)
		if err != nil || img == nil || img.Bounds().Dx() <= 0 {
			t.Fatalf("解码物品类型 #%d (%s) 图标 %d 失败: img=%v err=%v", id, name, iconID, img, err)
		}
		validCount++
		if validCount <= 10 || name == "布料" || name == "石材" || name == "木材" || name == "金属" {
			var sumR, sumG, sumB, cnt uint64
			b := img.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					px := img.RGBAAt(x, y)
					if px.A > 20 {
						sumR += uint64(px.R)
						sumG += uint64(px.G)
						sumB += uint64(px.B)
						cnt++
					}
				}
			}
			var avgR, avgG, avgB uint64
			if cnt > 0 {
				avgR, avgG, avgB = sumR/cnt, sumG/cnt, sumB/cnt
			}
			t.Logf("cat #%d %q icon=%d size=%dx%d opaque=%d avgRGB=(%d,%d,%d)", id, name, iconID, b.Dx(), b.Dy(), cnt, avgR, avgG, avgB)
		}
	}
	if validCount < 50 {
		t.Fatalf("有效物品类型图标数量异常: %d", validCount)
	}
}
