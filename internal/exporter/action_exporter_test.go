package exporter

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/i18n"
)

func buildTestActionStore() *gamedata.Store {
	pldJob := gamedata.JobSkillGroup{
		ID:              19,
		NameCn:          "骑士",
		NameZh:          "骑士",
		NameEn:          "Paladin",
		NameJa:          "ナイト",
		Abbreviation:    "PLD",
		IconID:          62119,
		ParentID:        1,
		ParentNameCn:    "剑术师",
		RoleGroup:       gamedata.JobRoleTank,
		HasPvP:          true,
		PvPHastePercent: 5,
	}
	bluJob := gamedata.JobSkillGroup{
		ID:           36,
		NameCn:       "青魔法师",
		NameZh:       "青魔法师",
		NameEn:       "Blue Mage",
		NameJa:       "青魔道士",
		Abbreviation: "BLU",
		IconID:       62136,
		RoleGroup:    gamedata.JobRoleLimited,
		IsLimited:    true,
	}

	actions := []gamedata.JobActionEntry{
		{
			ID:              9,
			Source:          "action",
			NameCn:          "先锋剑",
			NameZh:          "先锋剑",
			NameEn:          "Fast Blade",
			NameJa:          "ファストブレード",
			IconID:          158,
			Description:     "对目标发动物理攻击\n威力：220",
			ClassJobID:      1,
			ClassJobName:    "剑术师",
			CategoryName:    "战技",
			Level:           1,
			RecastTime100ms: 25,
			EffectiveRange:  3,
			CastType:        1,
		},
		{
			ID:               20,
			Source:           "action",
			NameCn:           "战逃反应",
			NameZh:           "战逃反应",
			NameEn:           "Fight or Flight",
			NameJa:           "ファイト・オア・フライト",
			IconID:           166,
			Description:      "一定时间内，自身发动攻击造成的伤害提高25%\n持续时间：20秒\n追加效果：沥血剑预备\n持续时间：30秒",
			ClassJobID:       1,
			ClassJobName:     "剑术师",
			CategoryName:     "能力",
			Level:            2,
			RecastTime100ms:  600,
			EffectiveRange:   0,
			CastType:         1,
			UpgradesToID:     36918,
			UpgradesToName:   "圣灵强化",
			UnlockQuestName:  "剑术师的证明",
			ClassJobCategory: "剑术师 骑士",
		},
		{
			ID:               15,
			Source:           "action",
			NameCn:           "暴乱剑",
			NameZh:           "暴乱剑",
			NameEn:           "Riot Blade",
			NameJa:           "ライオットソード",
			IconID:           156,
			Description:      "对目标发动物理攻击 威力：170\n连击条件：先锋剑\n连击中威力：330\n连击成功：恢复自身魔力",
			ClassJobID:       1,
			ClassJobName:     "剑术师",
			CategoryName:     "战技",
			Level:            4,
			RecastTime100ms:  25,
			EffectiveRange:   3,
			CastType:         1,
			ActionComboName:  "先锋剑",
			ClassJobCategory: "剑术师 骑士",
		},
		{
			ID:                 3538,
			Source:             "action",
			NameCn:             "沥血剑",
			NameZh:             "沥血剑",
			NameEn:             "Goring Blade",
			NameJa:             "ゴアブレード",
			IconID:             2506,
			Description:        "对目标发动物理攻击\n威力：700\n发动条件：沥血剑预备状态中",
			ClassJobID:         19,
			ClassJobName:       "骑士",
			CategoryName:       "战技",
			Level:              54,
			RecastTime100ms:    25,
			EffectiveRange:     3,
			CastType:           1,
			IsDerived:          true,
			PreviousActionName: "战逃反应",
			ClassJobCategory:   "骑士",
		},
		{
			ID:               7531,
			Source:           "action",
			NameCn:           "铁壁",
			NameZh:           "铁壁",
			NameEn:           "Rampart",
			NameJa:           "ランパート",
			IconID:           801,
			Description:      "普通描述",
			RawDescription:   "<If(Equal(PlayerParameter(68),19))>骑士专属铁壁：减伤20%并提升受治疗量<Else/>通用铁壁：减伤20%</If>",
			ClassJobID:       -1,
			CategoryName:     "能力",
			Level:            8,
			IsRoleAction:     true,
			RecastTime100ms:  900,
			MaxCharges:       2,
			EffectiveRange:   0,
			CastType:         1,
			ClassJobCategory: "防护职业",
		},
		{
			ID:              29054,
			Source:          "action",
			NameCn:          "神圣领域（PvP）",
			NameZh:          "神圣领域（PvP）",
			NameEn:          "Guardian",
			NameJa:          "かばう",
			IconID:          2508,
			Description:     "冲向目标队员并为其承担伤害。",
			ClassJobID:      19,
			ClassJobName:    "骑士",
			CategoryName:    "能力",
			IsPvP:           true,
			RecastTime100ms: 300,
			EffectiveRange:  20,
			EffectRange:     5,
			CastType:        2,
		},
		{
			ID:               11385,
			Source:           "action",
			NameCn:           "水炮",
			NameZh:           "水炮",
			NameEn:           "Water Cannon",
			NameJa:           "水鉄砲",
			IconID:           3251,
			Description:      "对目标发动水属性魔法攻击\n威力：200",
			ClassJobID:       36,
			ClassJobName:     "青魔法师",
			CategoryName:     "魔法",
			Level:            1,
			CastTime100ms:    20,
			RecastTime100ms:  25,
			EffectiveRange:   25,
			PrimaryCostValue: 200,
			CostLabel:        "200 MP",
			AozNumber:        1,
			AozRank:          3,
			AozLore:          "青魔法师的基础水属性攻击魔法。",
		},
	}

	actionByID := make(map[int]gamedata.JobActionEntry, len(actions))
	for _, a := range actions {
		actionByID[a.ID] = a
	}

	pldRoster := &gamedata.JobSkillRoster{
		Job:               pldJob,
		PvEBaseActions:    []int{9, 20, 15},
		PvEJobActions:     []int{3538},
		PvERoleActions:    []int{7531},
		PvPGeneralActions: []int{29054},
		PvETraits: []gamedata.JobTraitEntry{
			{
				ID:               101,
				NameCn:           "忠义之心",
				NameZh:           "忠义之心",
				NameEn:           "Oath Mastery",
				NameJa:           "忠義の心",
				IconID:           5001,
				Level:            35,
				ClassJobID:       19,
				ClassJobName:     "骑士",
				Description:      "自身发动战技命中目标时积累忠义值。\n带有控制字符测试：\x01\x02正常",
				UnlockQuestName:  "骑士的誓言",
				ClassJobCategory: "骑士",
			},
		},
	}
	bluRoster := &gamedata.JobSkillRoster{
		Job:           bluJob,
		PvEJobActions: []int{11385},
	}

	return &gamedata.Store{
		PrimaryVersion: "2026.12.04.0000.0000",
		AppLang:        i18n.LangZH,
		JobSkillGroups: []gamedata.JobSkillGroup{pldJob, bluJob},
		JobRosterByID: map[int]*gamedata.JobSkillRoster{
			19: pldRoster,
			36: bluRoster,
		},
		Actions:    actions,
		ActionByID: actionByID,
	}
}

func makeSyntheticIconRGBA(seed int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	c := color.RGBA{
		R: uint8((seed*47 + 60) % 256),
		G: uint8((seed*97 + 80) % 256),
		B: uint8((seed*151 + 100) % 256),
		A: 255,
	}
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestBuildActionSheetDocumentPvEAndPvP(t *testing.T) {
	svc := gamedata.NewService(buildTestActionStore())

	doc, err := BuildActionSheetDocument(svc, 19, ActionExportPvE, i18n.LangZH)
	if err != nil {
		t.Fatalf("BuildActionSheetDocument PvE 失败: %v", err)
	}
	if doc.TotalItems != 6 || doc.SkillCount != 4 || doc.RoleCount != 1 || doc.TraitCount != 1 {
		t.Fatalf("PvE 统计异常: total=%d skill=%d role=%d trait=%d", doc.TotalItems, doc.SkillCount, doc.RoleCount, doc.TraitCount)
	}
	if len(doc.Sections) != 4 {
		t.Fatalf("期望 4 个分组（基职/特职/职能/特性），实际 %d", len(doc.Sections))
	}
	// 验证职能技能按骑士 ID 19 动态求值了 <If(...)>
	roleRow := doc.Sections[2].Rows[0]
	if !strings.Contains(roleRow.Description, "骑士专属铁壁") {
		t.Fatalf("职能技能条件求值异常: %q", roleRow.Description)
	}
	if roleRow.ClassJobIconID != 62119 {
		t.Fatalf("职能技能应使用当前职业图标 62119，实际 %d", roleRow.ClassJobIconID)
	}
	if doc.Sections[0].Rows[0].ClassJobIconID != 62101 {
		t.Fatalf("基职技能应保留基职图标 62101，实际 %d", doc.Sections[0].Rows[0].ClassJobIconID)
	}

	pvpDoc, err := BuildActionSheetDocument(svc, 19, ActionExportPvP, i18n.LangZH)
	if err != nil {
		t.Fatalf("BuildActionSheetDocument PvP 失败: %v", err)
	}
	if pvpDoc.PvPHasteNotice == "" || !strings.Contains(pvpDoc.PvPHasteNotice, "5%") {
		t.Fatalf("PvP 加速提示缺失: %q", pvpDoc.PvPHasteNotice)
	}
	if pvpDoc.TotalItems != 1 || pvpDoc.TraitCount != 0 {
		t.Fatalf("PvP 统计异常: %+v", pvpDoc)
	}
}

func TestRenderActionSheetXLSXValidOOXML(t *testing.T) {
	svc := gamedata.NewService(buildTestActionStore())
	doc, err := BuildActionSheetDocument(svc, 19, ActionExportPvE, i18n.LangZH)
	if err != nil {
		t.Fatalf("构建文档失败: %v", err)
	}

	raw, err := RenderActionSheetXLSX(doc)
	if err != nil {
		t.Fatalf("RenderActionSheetXLSX 失败: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("XLSX 不是合法 ZIP: %v", err)
	}

	parts := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("打开 ZIP 条目 %s 失败: %v", f.Name, err)
		}
		data, rErr := io.ReadAll(rc)
		_ = rc.Close()
		if rErr != nil {
			t.Fatalf("读取 %s 失败: %v", f.Name, rErr)
		}
		dec := xml.NewDecoder(bytes.NewReader(data))
		for {
			_, tokErr := dec.Token()
			if tokErr == io.EOF {
				break
			}
			if tokErr != nil {
				t.Fatalf("XML 语法解析失败 (%s): %v", f.Name, tokErr)
			}
		}
		parts[f.Name] = string(data)
	}

	for _, req := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/worksheets/sheet1.xml", "xl/worksheets/sheet2.xml"} {
		if _, ok := parts[req]; !ok {
			t.Fatalf("缺少必需 OOXML 组件: %s", req)
		}
	}

	styles := parts["xl/styles.xml"]
	if !strings.Contains(styles, `patternType="none"`) || !strings.Contains(styles, `patternType="gray125"`) {
		t.Fatalf("styles.xml 缺少 Excel 保留填充 none / gray125")
	}
	sheet1 := parts["xl/worksheets/sheet1.xml"]
	if !strings.Contains(sheet1, "先锋剑") || !strings.Contains(sheet1, "骑士专属铁壁") || !strings.Contains(sheet1, "<autoFilter") {
		t.Fatalf("sheet1.xml 内容不完整")
	}
	sheet2 := parts["xl/worksheets/sheet2.xml"]
	if !strings.Contains(sheet2, "忠义之心") || strings.Contains(sheet2, "\x01") || strings.Contains(sheet2, "\x02") {
		t.Fatalf("sheet2.xml 特性内容异常或未过滤 XML 控制字符")
	}
}

func TestRenderActionSheetImagesAndBalancedSlicing(t *testing.T) {
	// 构造含 24 个技能（2 个分组）+ 6 个特性的完整测试职业，并校验切分平衡性与体积上限
	job := gamedata.JobSkillGroup{
		ID:           19,
		NameCn:       "骑士",
		NameEn:       "Paladin",
		NameJa:       "ナイト",
		Abbreviation: "PLD",
		IconID:       62119,
		ParentID:     1,
		ParentNameCn: "剑术师",
		RoleGroup:    gamedata.JobRoleTank,
	}
	actionByID := make(map[int]gamedata.JobActionEntry)
	var jobIDs []int
	for i := 1; i <= 18; i++ {
		id := 1000 + i
		jobIDs = append(jobIDs, id)
		desc := fmt.Sprintf("对目标发动物理攻击 威力：%d\n追加效果：持续伤害与减伤防护。\n第 %d 条技能测试说明文本，用于验证多行自动换行排版与等高均衡切分效果。", 200+i*15, i)
		if i%3 == 0 {
			desc += "\n连击条件：前置技能\n连击中威力：480\n连击成功：恢复自身体力并获得忠义值。"
		}
		actionByID[id] = gamedata.JobActionEntry{
			ID:              id,
			Source:          "action",
			NameCn:          fmt.Sprintf("测试剑技 %02d", i),
			IconID:          2000 + i,
			ClassJobID:      19,
			ClassJobName:    "骑士",
			CategoryName:    "战技",
			Level:           i * 5,
			RecastTime100ms: 25,
			EffectiveRange:  3,
			EffectRange:     5,
			CastType:        2,
			CostLabel:       "1000 MP",
			Description:     desc,
		}
	}
	var roleIDs []int
	for i := 1; i <= 6; i++ {
		id := 2000 + i
		roleIDs = append(roleIDs, id)
		actionByID[id] = gamedata.JobActionEntry{
			ID:              id,
			Source:          "action",
			NameCn:          fmt.Sprintf("职能防御技 %02d", i),
			IconID:          3000 + i,
			ClassJobID:      -1,
			IsRoleAction:    true,
			CategoryName:    "能力",
			Level:           i * 10,
			RecastTime100ms: 900,
			EffectiveRange:  0,
			CastType:        1,
			Description:     "一定时间内减轻自身受到的伤害 20%。",
		}
	}
	var traits []gamedata.JobTraitEntry
	for i := 1; i <= 6; i++ {
		traits = append(traits, gamedata.JobTraitEntry{
			ID:          4000 + i,
			NameCn:      fmt.Sprintf("骑士特性 %02d", i),
			IconID:      5000 + i,
			ClassJobID:  19,
			Level:       i * 15,
			Description: "特定技能的威力获得提升并追加新的衍生效果。",
		})
	}

	roster := &gamedata.JobSkillRoster{
		Job:            job,
		PvEJobActions:  jobIDs,
		PvERoleActions: roleIDs,
		PvETraits:      traits,
	}
	doc, err := BuildActionSheetDocumentFromResolver(roster, ActionExportPvE, i18n.LangZH, "7.58", func(id, _ int) *gamedata.JobActionEntry {
		a, ok := actionByID[id]
		if !ok {
			return nil
		}
		cp := a
		return &cp
	})
	if err != nil {
		t.Fatalf("BuildActionSheetDocumentFromResolver 失败: %v", err)
	}

	// 1. 常规高度目标：校验完整长图 + 均分切片
	const tightLimit = 220_000
	bundle, err := RenderActionSheetImages(context.Background(), doc, ActionExportOptions{
		MaxSliceBytes:       tightLimit,
		TargetPageHeightDIP: 950,
	}, func(iconID int) (*image.RGBA, error) {
		return makeSyntheticIconRGBA(iconID), nil
	})
	if err != nil {
		t.Fatalf("RenderActionSheetImages 失败: %v", err)
	}

	fullImg, err := png.Decode(bytes.NewReader(bundle.FullPNG))
	if err != nil {
		t.Fatalf("完整长图不是合法 PNG: %v", err)
	}
	if fullImg.Bounds().Dx() != actionImgWidthDIP*int(actionImgScale) || fullImg.Bounds().Dy() < 1500 {
		t.Fatalf("完整长图尺寸异常: %+v", fullImg.Bounds())
	}

	if len(bundle.Slices) < 2 {
		t.Fatalf("期望至少切分为 2 张图片，实际 %d", len(bundle.Slices))
	}

	covered := 0
	minH, maxH := 1<<30, 0
	for i, sl := range bundle.Slices {
		if sl.Index != i+1 || sl.Total != len(bundle.Slices) {
			t.Fatalf("切片编号异常: %+v", sl)
		}
		if sl.ItemStart != covered || sl.ItemCount <= 0 || sl.ItemEnd != sl.ItemStart+sl.ItemCount {
			t.Fatalf("切片覆盖区间断裂或重叠: prevEnd=%d slice=%+v", covered, sl)
		}
		covered = sl.ItemEnd

		if len(sl.PNG) > tightLimit {
			t.Fatalf("第 %d 张切片超过大小上限 %d > %d", sl.Index, len(sl.PNG), tightLimit)
		}
		img, dErr := png.Decode(bytes.NewReader(sl.PNG))
		if dErr != nil {
			t.Fatalf("第 %d 张切片不是合法 PNG: %v", sl.Index, dErr)
		}
		h := img.Bounds().Dy()
		if h < minH {
			minH = h
		}
		if h > maxH {
			maxH = h
		}
	}
	if covered != doc.TotalItems {
		t.Fatalf("切片未覆盖全部条目: covered=%d total=%d", covered, doc.TotalItems)
	}
	if maxH > minH*2 {
		t.Fatalf("切分高度不够均匀: minH=%d maxH=%d", minH, maxH)
	}
}

func TestActionServiceEndToEndExports(t *testing.T) {
	svc := gamedata.NewService(buildTestActionStore())
	expSvc := NewActionService(svc)
	expSvc.iconLoader = func(iconID int) (*image.RGBA, error) {
		return makeSyntheticIconRGBA(iconID), nil
	}

	waitDone := func() ActionExportProgress {
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			p := expSvc.GetProgress()
			if p != nil && !p.IsRunning {
				return *p
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("等待职业技能导出超时")
		return ActionExportProgress{}
	}

	// 1. Excel 单文件导出
	xlsxPath := filepath.Join(t.TempDir(), "pld.xlsx")
	if err := expSvc.StartExport(ActionExportOptions{
		JobID:      19,
		Mode:       ActionExportPvE,
		Format:     ActionExportExcel,
		Lang:       i18n.LangZH,
		OutputPath: xlsxPath,
	}, nil); err != nil {
		t.Fatalf("StartExport Excel 失败: %v", err)
	}
	p := waitDone()
	if !p.IsCompleted || p.ErrorMessage != "" || p.XLSXBytes == 0 {
		t.Fatalf("Excel 导出未完成: %+v", p)
	}
	if st, err := os.Stat(xlsxPath); err != nil || st.Size() == 0 {
		t.Fatalf("Excel 输出文件缺失: %v", err)
	}

	// 2. 图片到本地目录导出（同时包含完整图与切分图）
	dirOut := t.TempDir()
	if err := expSvc.StartExport(ActionExportOptions{
		JobID:               19,
		Mode:                ActionExportPvE,
		Format:              ActionExportImage,
		Lang:                i18n.LangZH,
		OutputPath:          dirOut,
		MaxSliceBytes:       DefaultMaxActionSliceBytes,
		TargetPageHeightDIP: 650,
	}, nil); err != nil {
		t.Fatalf("StartExport Image Dir 失败: %v", err)
	}
	p = waitDone()
	if !p.IsCompleted || p.FullImageBytes == 0 || p.SliceCount < 2 || p.MaxSliceBytes > DefaultMaxActionSliceBytes {
		t.Fatalf("图片目录导出结果异常: %+v", p)
	}
	base := DefaultActionExportBaseName(buildTestActionStore().JobSkillGroups[0], ActionExportPvE)
	subDir := filepath.Join(dirOut, base)
	if _, err := os.Stat(filepath.Join(subDir, ActionFullImageFileName(base, i18n.LangZH))); err != nil {
		t.Fatalf("未生成完整长图文件: %v", err)
	}
	if _, err := os.Stat(filepath.Join(subDir, ActionSliceImageFileName(base, 1, p.SliceCount))); err != nil {
		t.Fatalf("未生成第一张切分图: %v", err)
	}

	// 3. 图片 + Excel 打包为 ZIP
	zipPath := filepath.Join(t.TempDir(), "pld-both.zip")
	if err := expSvc.StartExport(ActionExportOptions{
		JobID:               19,
		Mode:                ActionExportPvE,
		Format:              ActionExportBoth,
		Lang:                i18n.LangZH,
		ToZip:               true,
		OutputPath:          zipPath,
		MaxSliceBytes:       DefaultMaxActionSliceBytes,
		TargetPageHeightDIP: 650,
	}, nil); err != nil {
		t.Fatalf("StartExport Both Zip 失败: %v", err)
	}
	p = waitDone()
	if !p.IsCompleted || p.FullImageBytes == 0 || p.XLSXBytes == 0 {
		t.Fatalf("组合 ZIP 导出异常: %+v", p)
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("打开组合 ZIP 失败: %v", err)
	}
	defer zr.Close()
	if len(zr.File) != 1+p.SliceCount+1 {
		t.Fatalf("组合 ZIP 文件数量异常: got=%d want=%d", len(zr.File), 2+p.SliceCount)
	}
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, ".png") && !strings.Contains(f.Name, i18n.T(i18n.LangZH, "actions_export.file_suffix_full")) {
			if f.UncompressedSize64 > uint64(DefaultMaxActionSliceBytes) {
				t.Fatalf("ZIP 中切分图片 %s 超过 4MB: %d", f.Name, f.UncompressedSize64)
			}
		}
	}
}

func TestActionExporterRealClientIfConfigured(t *testing.T) {
	cfg := config.LoadAppConfigFromEnv(filepath.Join("..", "..", ".env"))
	resolved, err := config.ValidateAndResolve(cfg)
	if err != nil || (!resolved.HasCN() && !resolved.HasGlobal()) {
		t.Skip("未配置本地客户端，跳过真实职业技能导出验证")
	}

	store, err := gamedata.LoadGameDataStoreWithOptions(resolved, os.DirFS(filepath.Join("..", "..", "schemas")), gamedata.StoreLoadOptions{
		DeferIcons: true,
	})
	if err != nil {
		t.Fatalf("加载游戏数据失败: %v", err)
	}
	defer store.Close()

	svc := gamedata.NewService(store)
	// 验证骑士 (#19) 与青魔法师 (#36，含大量技能) 的完整/切分图片与 Excel 导出
	for _, jobID := range []int{19, 36} {
		doc, dErr := BuildActionSheetDocument(svc, jobID, ActionExportPvE, i18n.LangZH)
		if dErr != nil {
			t.Fatalf("构建职业 #%d 文档失败: %v", jobID, dErr)
		}
		xlsxData, xErr := RenderActionSheetXLSX(doc)
		if xErr != nil || len(xlsxData) == 0 {
			t.Fatalf("职业 #%d XLSX 导出失败: %v", jobID, xErr)
		}

		actSvc := NewActionService(svc)
		bundle, iErr := actSvc.renderActionImagesWithProgress(context.Background(), doc, ActionExportOptions{
			MaxSliceBytes:       DefaultMaxActionSliceBytes,
			TargetPageHeightDIP: DefaultActionPageHeightDIP,
		}, nil)
		if iErr != nil {
			t.Fatalf("职业 #%d 图片渲染失败: %v", jobID, iErr)
		}
		if len(bundle.FullPNG) == 0 || len(bundle.Slices) == 0 {
			t.Fatalf("职业 #%d 图片结果为空", jobID)
		}
		for _, sl := range bundle.Slices {
			if len(sl.PNG) > DefaultMaxActionSliceBytes {
				t.Fatalf("职业 #%d 第 %d 张切片超过 4MB: %d", jobID, sl.Index, len(sl.PNG))
			}
		}
	}
}
