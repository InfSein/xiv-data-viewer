package gamedata

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
)

// ModelPreviewKind 标识可进行 3D 模型预览的数据类型。
type ModelPreviewKind string

const (
	ModelKindNone      ModelPreviewKind = ""
	ModelKindEquipment ModelPreviewKind = "equipment" // 防具（头/身/手/腿/脚）
	ModelKindAccessory ModelPreviewKind = "accessory" // 首饰（耳/颈/腕/戒）
	ModelKindWeapon    ModelPreviewKind = "weapon"    // 主手/副手武器、盾牌、工具
	ModelKindMonster   ModelPreviewKind = "monster"   // 怪物型坐骑/宠物
	ModelKindDemihuman ModelPreviewKind = "demihuman" // 亚人型坐骑/宠物
	ModelKindFurniture ModelPreviewKind = "furniture" // 室内家具 (.sgb)
	ModelKindYard      ModelPreviewKind = "yard"      // 庭院家具 (.sgb)
)

// ModelPreviewSpec 描述单个物品、坐骑或宠物的 3D 模型定位与试穿规格。
type ModelPreviewSpec struct {
	Kind              ModelPreviewKind
	EquipSlot         string  // met|top|glv|dwn|sho|ear|nek|wrs|rir|ril|main|off
	CanTryOn          bool    // 装备/首饰/武器支持角色试穿切换
	DyeCount          int     // 可染色通道数（0/1/2）
	ModelMain         uint64  // Item.ModelMain 原始 64 位模型编码
	ModelSub          uint64  // Item.ModelSub 原始 64 位副模型编码（如双刀/拳套副手/盾）
	ModelCharaType    int     // ModelChara.Type (1=human, 2=demihuman, 3=monster)
	ModelCharaModel   int     // ModelChara.Model
	ModelCharaBase    int     // ModelChara.Base
	ModelCharaVariant int     // ModelChara.Variant
	MountEquipHead    int     // 坐骑附加头部装备（如陆行鸟装甲）
	MountEquipBody    int     // 坐骑附加身体装备
	MountEquipLeg     int     // 坐骑附加腿部装备
	MountEquipFoot    int     // 坐骑附加脚部装备
	HousingModelKey   int     // HousingFurniture / HousingYardObject 的 ModelKey
	Scale             float32 // 缩放比例（宠物使用，<=0 视为 1.0）
}

// ModelCharaRecord 保存 ModelChara 表中与模型路径定位相关的核心字段。
type ModelCharaRecord struct {
	Type    int
	Model   int
	Base    int
	Variant int
}

// StainInfo 表示游戏 Stain 表中的单种染料（用于装备 3D 实时染色）。
type StainInfo struct {
	ID         uint16
	Name       string
	ColorRGB   uint32 // 0xRRGGBB
	Shade      int
	SubOrder   int
	IsMetallic bool
}

// TribeOption 表示可配置角色部族信息（ID 1..16）。
type TribeOption struct {
	ID   int
	Name string
}

// RaceOption 表示可配置角色种族及其下属两个部族。
type RaceOption struct {
	ID     int
	Name   string
	Tribes []TribeOption
}

// ItemModelCols 保存 Item 表通过 EXDSchema 对齐得到的模型相关列索引。
type ItemModelCols struct {
	ModelMain         int
	ModelSub          int
	EquipSlotCategory int
	FilterGroup       int
	AdditionalData    int
	DyeCount          int
	EquipRestriction  int
}

func defaultItemModelCols() ItemModelCols {
	return ItemModelCols{
		ModelMain:         -1,
		ModelSub:          -1,
		EquipSlotCategory: -1,
		FilterGroup:       -1,
		AdditionalData:    -1,
		DyeCount:          -1,
		EquipRestriction:  -1,
	}
}

// resolveItemModelCols 根据 Item.exh 与 schemas/Item.yml 精确对齐 Item 表模型相关列索引。
func resolveItemModelCols(reader sqpack.FileReader, schemasFS fs.FS) ItemModelCols {
	cols := defaultItemModelCols()
	if reader == nil || schemasFS == nil {
		return cols
	}
	rawEXH, err := reader.ReadFile("exd/item.exh")
	if err != nil || len(rawEXH) == 0 {
		return cols
	}
	exh, err := sqpack.ReadEXHHeader(rawEXH)
	if err != nil {
		return cols
	}
	names, err := sqpack.LoadSchemaFieldNames(schemasFS, "Item")
	if err != nil {
		return cols
	}
	_, colMap := sqpack.AlignEXHColumns(exh, names)
	lookup := func(name string) int {
		if idx, ok := colMap[name]; ok {
			return idx
		}
		return -1
	}
	cols.ModelMain = lookup("ModelMain")
	cols.ModelSub = lookup("ModelSub")
	cols.EquipSlotCategory = lookup("EquipSlotCategory")
	cols.FilterGroup = lookup("FilterGroup")
	cols.AdditionalData = lookup("AdditionalData")
	cols.DyeCount = lookup("DyeCount")
	cols.EquipRestriction = lookup("EquipRestriction")
	return cols
}

// EquipSlotMeta 描述装备槽位对应的 3D 模型类型与网格后缀代码。
type EquipSlotMeta struct {
	Kind     ModelPreviewKind
	SlotCode string
}

func buildEquipSlotMetaMap(rawEquipSlots map[int]sqpack.Row) map[int]EquipSlotMeta {
	out := make(map[int]EquipSlotMeta, len(rawEquipSlots))
	for id, row := range rawEquipSlots {
		if id <= 0 {
			continue
		}
		// EquipSlotCategory 列序：0=MainHand, 1=OffHand, 2=Head, 3=Body, 4=Gloves,
		// 5=Waist, 6=Legs, 7=Feet, 8=Ears, 9=Neck, 10=Wrists, 11=FingerL, 12=FingerR, 13=SoulCrystal
		switch {
		case row.IntAt(0) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindWeapon, SlotCode: "main"}
		case row.IntAt(1) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindWeapon, SlotCode: "off"}
		case row.IntAt(2) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindEquipment, SlotCode: "met"}
		case row.IntAt(3) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindEquipment, SlotCode: "top"}
		case row.IntAt(4) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindEquipment, SlotCode: "glv"}
		case row.IntAt(6) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindEquipment, SlotCode: "dwn"}
		case row.IntAt(7) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindEquipment, SlotCode: "sho"}
		case row.IntAt(8) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindAccessory, SlotCode: "ear"}
		case row.IntAt(9) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindAccessory, SlotCode: "nek"}
		case row.IntAt(10) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindAccessory, SlotCode: "wrs"}
		case row.IntAt(12) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindAccessory, SlotCode: "rir"}
		case row.IntAt(11) > 0:
			out[id] = EquipSlotMeta{Kind: ModelKindAccessory, SlotCode: "ril"}
		}
	}
	return out
}

func buildModelCharaMap(sheet *sqpack.SchemaSheet) map[int]ModelCharaRecord {
	out := make(map[int]ModelCharaRecord)
	if sheet == nil {
		return out
	}
	for id, row := range sheet.Rows {
		if id <= 0 {
			continue
		}
		out[id] = ModelCharaRecord{
			Type:    sheet.Int(row, "Type"),
			Model:   sheet.Int(row, "Model"),
			Base:    sheet.Int(row, "Base"),
			Variant: sheet.Int(row, "Variant"),
		}
	}
	return out
}

func buildHousingModelKeyMap(sheet *sqpack.SchemaSheet) map[int]int {
	out := make(map[int]int)
	if sheet == nil {
		return out
	}
	for _, row := range sheet.Rows {
		itemID := sheet.Int(row, "Item")
		modelKey := sheet.Int(row, "ModelKey")
		if itemID > 0 && modelKey > 0 {
			out[itemID] = modelKey
		}
	}
	return out
}

func buildStainList(sheet *sqpack.SchemaSheet) []StainInfo {
	if sheet == nil {
		return nil
	}
	out := make([]StainInfo, 0, len(sheet.Rows))
	for id, row := range sheet.Rows {
		if id <= 0 || id > 254 {
			continue
		}
		name := strings.TrimSpace(sheet.Str(row, "Name"))
		if name == "" {
			continue
		}
		out = append(out, StainInfo{
			ID:         uint16(id),
			Name:       name,
			ColorRGB:   uint32(sheet.Int(row, "Color")) & 0xFFFFFF,
			Shade:      sheet.Int(row, "Shade"),
			SubOrder:   sheet.Int(row, "SubOrder"),
			IsMetallic: sheet.Bool(row, "IsMetallic"),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Shade != out[j].Shade {
			return out[i].Shade < out[j].Shade
		}
		if out[i].SubOrder != out[j].SubOrder {
			return out[i].SubOrder < out[j].SubOrder
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func buildRaceOptions(raceSheet, tribeSheet *sqpack.SchemaSheet) []RaceOption {
	if raceSheet == nil || tribeSheet == nil {
		return nil
	}
	out := make([]RaceOption, 0, 8)
	for raceID := 1; raceID <= 8; raceID++ {
		rRow, ok := raceSheet.Rows[raceID]
		if !ok {
			continue
		}
		rName := strings.TrimSpace(raceSheet.Str(rRow, "Masculine"))
		if rName == "" {
			rName = strings.TrimSpace(raceSheet.Str(rRow, "Feminine"))
		}
		if rName == "" {
			continue
		}
		t1 := (raceID-1)*2 + 1
		t2 := t1 + 1
		var tribes []TribeOption
		for _, tid := range []int{t1, t2} {
			if tRow, ok := tribeSheet.Rows[tid]; ok {
				tn := strings.TrimSpace(tribeSheet.Str(tRow, "Masculine"))
				if tn == "" {
					tn = strings.TrimSpace(tribeSheet.Str(tRow, "Feminine"))
				}
				if tn != "" {
					tribes = append(tribes, TribeOption{ID: tid, Name: tn})
				}
			}
		}
		out = append(out, RaceOption{
			ID:     raceID,
			Name:   rName,
			Tribes: tribes,
		})
	}
	return out
}

func buildModelCharaSpec(mc ModelCharaRecord, scale float32) *ModelPreviewSpec {
	if mc.Model <= 0 {
		return nil
	}
	var kind ModelPreviewKind
	switch mc.Type {
	case 3:
		kind = ModelKindMonster
	case 2:
		kind = ModelKindDemihuman
	default:
		return nil
	}
	if scale <= 0 {
		scale = 1
	}
	return &ModelPreviewSpec{
		Kind:              kind,
		ModelCharaType:    mc.Type,
		ModelCharaModel:   mc.Model,
		ModelCharaBase:    mc.Base,
		ModelCharaVariant: mc.Variant,
		Scale:             scale,
	}
}

// ModelReader 返回用于只读解包 3D 模型与贴图的本地客户端 SqPack 读取器。
func (s *Service) ModelReader() *sqpack.GameReader {
	if s == nil || s.store == nil {
		return nil
	}
	if s.store.PrimaryReader != nil {
		return s.store.PrimaryReader
	}
	if s.store.GlobalReader != nil {
		return s.store.GlobalReader
	}
	return s.store.CNReader
}

// GetStains 返回当前客户端本地化的全部可用染料列表。
func (s *Service) GetStains() []StainInfo {
	if s == nil || s.store == nil {
		return nil
	}
	return s.store.Stains
}

// GetRaces 返回当前客户端本地化的玩家种族与部族列表。
func (s *Service) GetRaces() []RaceOption {
	if s == nil || s.store == nil {
		return nil
	}
	return s.store.Races
}

// GetMountModelSpec 返回指定坐骑的 3D 模型定位规格，不可预览时返回 nil。
func (s *Service) GetMountModelSpec(mountID int) *ModelPreviewSpec {
	if s == nil || s.store == nil {
		return nil
	}
	m, ok := s.store.MountByID[mountID]
	if !ok || m.ModelCharaID <= 0 {
		return nil
	}
	mc, ok := s.store.ModelCharas[m.ModelCharaID]
	if !ok {
		return nil
	}
	spec := buildModelCharaSpec(mc, 1)
	if spec == nil {
		return nil
	}
	spec.MountEquipHead = m.EquipHead
	spec.MountEquipBody = m.EquipBody
	spec.MountEquipLeg = m.EquipLeg
	spec.MountEquipFoot = m.EquipFoot
	return spec
}

// GetCompanionModelSpec 返回指定宠物的 3D 模型定位规格，不可预览时返回 nil。
func (s *Service) GetCompanionModelSpec(compID int) *ModelPreviewSpec {
	if s == nil || s.store == nil {
		return nil
	}
	c, ok := s.store.CompanionByID[compID]
	if !ok || c.ModelCharaID <= 0 {
		return nil
	}
	mc, ok := s.store.ModelCharas[c.ModelCharaID]
	if !ok {
		return nil
	}
	scale := c.Scale
	if scale <= 0 {
		scale = 1
	}
	return buildModelCharaSpec(mc, scale)
}

// GetItemModelSpec 返回指定物品的 3D 模型定位规格；该物品在游戏内无模型时返回 nil。
func (s *Service) GetItemModelSpec(itemID int) *ModelPreviewSpec {
	if s == nil || s.store == nil {
		return nil
	}
	row, ok := s.store.ItemsPrimary[itemID]
	if !ok {
		return nil
	}
	cols := s.store.ItemModelCols

	// 1. 装备 / 首饰 / 武器与副手
	equipSlotID := row.IntAt(17)
	if cols.EquipSlotCategory >= 0 {
		equipSlotID = row.IntAt(cols.EquipSlotCategory)
	}
	if meta, hasSlot := s.store.EquipSlotMeta[equipSlotID]; hasSlot {
		var modelMain, modelSub uint64
		if cols.ModelMain >= 0 {
			modelMain = row.Uint64At(cols.ModelMain)
		}
		if cols.ModelSub >= 0 {
			modelSub = row.Uint64At(cols.ModelSub)
		}
		if modelMain != 0 {
			dyeCount := row.IntAt(28)
			if cols.DyeCount >= 0 {
				dyeCount = row.IntAt(cols.DyeCount)
			}
			return &ModelPreviewSpec{
				Kind:      meta.Kind,
				EquipSlot: meta.SlotCode,
				CanTryOn:  meta.Kind != ModelKindWeapon,
				DyeCount:  dyeCount,
				ModelMain: modelMain,
				ModelSub:  modelSub,
				Scale:     1,
			}
		}
	}

	// 2. 室内家具
	if key := s.store.HousingFurnitureByItem[itemID]; key > 0 {
		return &ModelPreviewSpec{
			Kind:            ModelKindFurniture,
			HousingModelKey: key,
			Scale:           1,
		}
	}

	// 3. 庭院家具
	if key := s.store.HousingYardByItem[itemID]; key > 0 {
		return &ModelPreviewSpec{
			Kind:            ModelKindYard,
			HousingModelKey: key,
			Scale:           1,
		}
	}

	// 4. 坐骑笛/召唤道具 -> 复用对应坐骑模型
	if mountID := s.store.MountByItemID[itemID]; mountID > 0 {
		if spec := s.GetMountModelSpec(mountID); spec != nil {
			return spec
		}
	}

	// 5. 宠物道具 -> 复用对应宠物模型
	if compID := s.store.CompanionByItemID[itemID]; compID > 0 {
		if spec := s.GetCompanionModelSpec(compID); spec != nil {
			return spec
		}
	}

	return nil
}
