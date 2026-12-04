package model3d

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

var (
	reMatEquip     = regexp.MustCompile(`^mt_c(\d{4})e(\d{4})_`)
	reMatAccessory = regexp.MustCompile(`^mt_c(\d{4})a(\d{4})_`)
	reMatBody      = regexp.MustCompile(`^mt_c(\d{4})b(\d{4})_`)
	reMatFace      = regexp.MustCompile(`^mt_c(\d{4})f(\d{4})_`)
	reMatHair      = regexp.MustCompile(`^mt_c(\d{4})h(\d{4})_`)
	reMatTail      = regexp.MustCompile(`^mt_c(\d{4})t(\d{4})_`)
	reMatZear      = regexp.MustCompile(`^mt_c(\d{4})z(\d{4})_`)
	reMatWeapon    = regexp.MustCompile(`^mt_w(\d{4})b(\d{4})_`)
	reMatMonster   = regexp.MustCompile(`^mt_m(\d{4})b(\d{4})_`)
	reMatDemihuman = regexp.MustCompile(`^mt_d(\d{4})e(\d{4})_`)
)

// allPlayerRaceCodes 列出所有 18 种玩家可玩种族性别代码（用于跨种族专属装备兜底探测）。
var allPlayerRaceCodes = []uint16{
	201, 101, 801, 701, 1401, 1301, 1801, 1701,
	1201, 1101, 601, 501, 401, 301, 1001, 901, 1601, 1501,
}

type slotInfo struct {
	suffix    string
	imcPart   int
	eqdpBit   int
	accessory bool
}

var slotTable = map[string]slotInfo{
	"met": {suffix: "met", imcPart: 0, eqdpBit: 0, accessory: false},
	"top": {suffix: "top", imcPart: 1, eqdpBit: 1, accessory: false},
	"glv": {suffix: "glv", imcPart: 2, eqdpBit: 2, accessory: false},
	"dwn": {suffix: "dwn", imcPart: 3, eqdpBit: 3, accessory: false},
	"sho": {suffix: "sho", imcPart: 4, eqdpBit: 4, accessory: false},
	"ear": {suffix: "ear", imcPart: 0, eqdpBit: 0, accessory: true},
	"nek": {suffix: "nek", imcPart: 1, eqdpBit: 1, accessory: true},
	"wrs": {suffix: "wrs", imcPart: 2, eqdpBit: 2, accessory: true},
	"rir": {suffix: "rir", imcPart: 3, eqdpBit: 3, accessory: true},
	"ril": {suffix: "ril", imcPart: 4, eqdpBit: 4, accessory: true},
}

// BuildScene 根据游戏数据模型规格与试穿选项装配完整可渲染的 3D 场景。
func (l *Loader) BuildScene(spec *gamedata.ModelPreviewSpec, opts BuildOptions) (*Scene, error) {
	if l == nil || l.reader == nil {
		return nil, fmt.Errorf("未挂载客户端资源读取器")
	}
	if spec == nil || spec.Kind == gamedata.ModelKindNone {
		return nil, fmt.Errorf("该项目没有可预览的 3D 模型")
	}
	l.ensureMeta()
	opts.Character = opts.Character.Normalized()

	scene := &Scene{}

	switch spec.Kind {
	case gamedata.ModelKindEquipment, gamedata.ModelKindAccessory:
		if opts.TryOn {
			if err := l.assembleCharacterWithEquipment(scene, spec, opts); err != nil {
				return nil, err
			}
		} else {
			if err := l.assembleStandaloneEquipment(scene, spec, opts); err != nil {
				return nil, err
			}
		}
	case gamedata.ModelKindWeapon:
		// 武器、盾牌与生产采集工具仅展示单独模型，不装配试穿角色
		if err := l.assembleStandaloneWeapon(scene, spec, opts); err != nil {
			return nil, err
		}
	case gamedata.ModelKindMonster:
		if err := l.assembleMonster(scene, spec); err != nil {
			return nil, err
		}
	case gamedata.ModelKindDemihuman:
		if err := l.assembleDemihuman(scene, spec); err != nil {
			return nil, err
		}
	case gamedata.ModelKindFurniture:
		if err := l.assembleHousing(scene, spec.HousingModelKey, false); err != nil {
			return nil, err
		}
	case gamedata.ModelKindYard:
		if err := l.assembleHousing(scene, spec.HousingModelKey, true); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("暂不支持的模型类型: %s", spec.Kind)
	}

	if len(scene.Meshes) == 0 {
		return nil, fmt.Errorf("未能从客户端解析出有效 3D 网格")
	}
	scene.ComputeBounds()
	return scene, nil
}

// ---------- 1. 装备与首饰（单独查看 / 角色试穿） ----------

func unpackEquipModelID(model uint64) (setID int, variant int) {
	setID = int(model & 0xFFFF)
	variant = int((model >> 16) & 0xFFFF)
	return
}

func unpackWeaponModelID(model uint64) (skelID, bodyID, variant int) {
	skelID = int(model & 0xFFFF)
	bodyID = int((model >> 16) & 0xFFFF)
	variant = int((model >> 32) & 0xFFFF)
	return
}

func (l *Loader) resolveEquipRaceAndPath(setID int, info slotInfo, targetRace uint16) (uint16, string) {
	makePath := func(race uint16) string {
		if info.accessory {
			return fmt.Sprintf("chara/accessory/a%04d/model/c%04da%04d_%s.mdl", setID, race, setID, info.suffix)
		}
		return fmt.Sprintf("chara/equipment/e%04d/model/c%04de%04d_%s.mdl", setID, race, setID, info.suffix)
	}

	// 1. 先沿 PBD / 官方回退链检查 EQDP 与文件存在性
	seen := make(map[uint16]bool, 8)
	cur := targetRace
	for cur != 0 && !seen[cur] {
		seen[cur] = true
		eqdp := l.loadEQDP(cur, info.accessory)
		p := makePath(cur)
		if (eqdp == nil || eqdp.HasModel(setID, info.eqdpBit)) && l.hasFile(p) {
			return cur, p
		}
		if next, ok := l.pbd.ParentRace(cur); ok && next != 0 {
			cur = next
		} else {
			cur = FallbackRaceCode(cur)
		}
	}

	// 2. 不检查 EQDP，再沿回退链直接探文件（兼容某些未标记 EQDP 的特殊装备）
	seen = make(map[uint16]bool, 8)
	cur = targetRace
	for cur != 0 && !seen[cur] {
		seen[cur] = true
		p := makePath(cur)
		if l.hasFile(p) {
			return cur, p
		}
		cur = FallbackRaceCode(cur)
	}

	// 3. 跨种族/性别专属装备兜底扫描
	for _, r := range allPlayerRaceCodes {
		p := makePath(r)
		if l.hasFile(p) {
			return r, p
		}
	}
	return 0, ""
}

func (l *Loader) assembleStandaloneEquipment(scene *Scene, spec *gamedata.ModelPreviewSpec, opts BuildOptions) error {
	info, ok := slotTable[spec.EquipSlot]
	if !ok {
		return fmt.Errorf("未知的装备部位: %s", spec.EquipSlot)
	}
	setID, variant := unpackEquipModelID(spec.ModelMain)
	targetRace := opts.Character.GenderRaceCode()
	resolvedRace, mdlPath := l.resolveEquipRaceAndPath(setID, info, targetRace)
	if mdlPath == "" {
		return fmt.Errorf("未找到装备模型文件 (set=%d, slot=%s)", setID, spec.EquipSlot)
	}
	scene.ResolvedRace = resolvedRace

	imcPath := fmt.Sprintf("chara/equipment/e%04d/e%04d.imc", setID, setID)
	if info.accessory {
		imcPath = fmt.Sprintf("chara/accessory/a%04d/a%04d.imc", setID, setID)
	}
	imc := l.loadIMC(imcPath)
	imcVar := imc.GetVariant(info.imcPart, variant)
	matID := int(imcVar.MaterialID)
	if matID <= 0 {
		matID = 1
	}

	return l.appendMDLToScene(scene, mdlLoadParams{
		mdlPath:       mdlPath,
		matVariantID:  matID,
		attrHideMask:  imcVar.AttributeMask,
		stain1:        opts.Stain1,
		stain2:        opts.Stain2,
		character:     opts.Character,
		deformMats:    nil, // 单独建模不强制变形，保持原模型比例；但若想按角色体型变形在试穿模式生效
		skipSkinParts: false,
	})
}

func (l *Loader) assembleCharacterWithEquipment(scene *Scene, spec *gamedata.ModelPreviewSpec, opts BuildOptions) error {
	info, ok := slotTable[spec.EquipSlot]
	if !ok {
		return fmt.Errorf("未知的装备部位: %s", spec.EquipSlot)
	}
	setID, variant := unpackEquipModelID(spec.ModelMain)
	targetRace := opts.Character.GenderRaceCode()

	// 解析 EQP 部位隐藏规则（严格参照 Penumbra EqpEntry 64 位位图）
	hideHair := false
	hideTail := false
	hideBodySlots := make(map[string]bool)
	if !info.accessory && l.eqp != nil {
		eqpFlags := l.eqp.Entry(setID)
		if spec.EquipSlot == "met" && (eqpFlags&(1<<40)) != 0 {
			// HeadEnabled (bit 40) 且 HeadHideHair (bit 42)
			if (eqpFlags & (0x04 << 40)) != 0 {
				hideHair = true
			}
		}
		if spec.EquipSlot == "top" && (eqpFlags&0x0001) != 0 {
			// BodyEnabled (bit 0): BodyShowLeg=0x0100, BodyShowHand=0x0200, BodyShowTail=0x2000
			if (eqpFlags & 0x0100) == 0 {
				hideBodySlots["dwn"] = true
			}
			if (eqpFlags & 0x0200) == 0 {
				hideBodySlots["glv"] = true
			}
			if (eqpFlags & 0x2000) == 0 {
				hideTail = true
			}
		}
		if spec.EquipSlot == "dwn" && (eqpFlags&(1<<16)) != 0 {
			// LegsEnabled (bit 16): LegsShowFoot=0x20<<16, LegsShowTail=0x40<<16
			if (eqpFlags & (0x20 << 16)) == 0 {
				hideBodySlots["sho"] = true
			}
			if (eqpFlags & (0x40 << 16)) == 0 {
				hideTail = true
			}
		}
	}

	// 1. 先装配基础角色模型（头部、脸部、发型、尾巴/耳朵 + 未被当前装备占用的小衣槽位）并加载站姿
	standingPose := l.loadStandingPose(targetRace)
	skipSlots := map[string]bool{spec.EquipSlot: true}
	for k, v := range hideBodySlots {
		if v {
			skipSlots[k] = true
		}
	}
	l.appendBaseCharacter(scene, opts.Character, standingPose, skipSlots, hideHair, hideTail)

	// 2. 装配目标装备，并在需要时应用 PBD 骨骼体型变形与站姿蒙皮
	resolvedRace, mdlPath := l.resolveEquipRaceAndPath(setID, info, targetRace)
	if mdlPath == "" {
		return fmt.Errorf("未找到装备模型文件 (set=%d, slot=%s)", setID, spec.EquipSlot)
	}
	scene.ResolvedRace = resolvedRace

	imcPath := fmt.Sprintf("chara/equipment/e%04d/e%04d.imc", setID, setID)
	if info.accessory {
		imcPath = fmt.Sprintf("chara/accessory/a%04d/a%04d.imc", setID, setID)
	}
	imc := l.loadIMC(imcPath)
	imcVar := imc.GetVariant(info.imcPart, variant)
	matID := int(imcVar.MaterialID)
	if matID <= 0 {
		matID = 1
	}

	var deform map[string]sqpack.Mat3x4
	if resolvedRace != targetRace && l.pbd != nil {
		deform = l.pbd.GetDeformMatrices(targetRace, resolvedRace)
	}

	fbBone := ""
	switch spec.EquipSlot {
	case "met", "ear", "nek":
		fbBone = "j_kao"
	}

	return l.appendMDLToScene(scene, mdlLoadParams{
		mdlPath:      mdlPath,
		matVariantID: matID,
		attrHideMask: imcVar.AttributeMask,
		stain1:       opts.Stain1,
		stain2:       opts.Stain2,
		character:    opts.Character,
		deformMats:   deform,
		skinMats:     standingPose,
		fallbackBone: fbBone,
	})
}

// appendBaseCharacter 装配指定种族性别的基础角色身体（小衣、脸、瞳孔、发型、尾巴/维埃拉耳）。
func (l *Loader) appendBaseCharacter(scene *Scene, ch CharacterConfig, standingPose map[string]sqpack.Mat3x4, skipSlots map[string]bool, hideHair, hideTail bool) {
	race := ch.GenderRaceCode()

	// 基础身体素体/小衣（优先沿种族回退链加载 chara/equipment/e0000 完整四件套并用 PBD 贴合体型，其次兜底 b0001）
	for _, slot := range []string{"top", "glv", "dwn", "sho"} {
		if skipSlots[slot] {
			continue
		}
		foundRace := uint16(0)
		foundPath := ""
		cur := race
		for cur != 0 {
			cand := fmt.Sprintf("chara/equipment/e0000/model/c%04de0000_%s.mdl", cur, slot)
			if l.hasFile(cand) {
				foundRace = cur
				foundPath = cand
				break
			}
			cur = FallbackRaceCode(cur)
		}
		if foundPath == "" {
			cur = race
			for cur != 0 {
				cand := fmt.Sprintf("chara/human/c%04d/obj/body/b0001/model/c%04db0001_%s.mdl", cur, cur, slot)
				if l.hasFile(cand) {
					foundRace = cur
					foundPath = cand
					break
				}
				cur = FallbackRaceCode(cur)
			}
		}
		if foundPath != "" {
			var deform map[string]sqpack.Mat3x4
			if foundRace != race && l.pbd != nil {
				deform = l.pbd.GetDeformMatrices(race, foundRace)
			}
			_ = l.appendMDLToScene(scene, mdlLoadParams{
				mdlPath:      foundPath,
				matVariantID: 1,
				character:    ch,
				deformMats:   deform,
				skinMats:     standingPose,
			})
		}
	}

	// 脸部主模型（已内置面部皮肤、眼球、睫毛、面纹与眼周遮蔽等全部网格）
	faceID := ch.FaceID
	facPath := fmt.Sprintf("chara/human/c%04d/obj/face/f%04d/model/c%04df%04d_fac.mdl", race, faceID, race, faceID)
	if !l.hasFile(facPath) {
		faceID = 1
		facPath = fmt.Sprintf("chara/human/c%04d/obj/face/f0001/model/c%04df0001_fac.mdl", race, race)
	}
	if l.hasFile(facPath) {
		_ = l.appendMDLToScene(scene, mdlLoadParams{
			mdlPath:      facPath,
			matVariantID: 1,
			character:    ch,
			skinMats:     standingPose,
			fallbackBone: "j_kao",
		})
	}

	// 发型（未被全盔遮挡时加载）
	if !hideHair {
		hairRace := race
		hairPath := ""
		cur := race
		for cur != 0 {
			p := fmt.Sprintf("chara/human/c%04d/obj/hair/h%04d/model/c%04dh%04d_hir.mdl", cur, ch.HairID, cur, ch.HairID)
			if l.hasFile(p) {
				hairRace = cur
				hairPath = p
				break
			}
			cur = FallbackRaceCode(cur)
		}
		if hairPath == "" {
			// 回退 1 号基础发型
			hairRace = race
			p := fmt.Sprintf("chara/human/c%04d/obj/hair/h0001/model/c%04dh0001_hir.mdl", race, race)
			if l.hasFile(p) {
				hairPath = p
			}
		}
		if hairPath != "" {
			var deform map[string]sqpack.Mat3x4
			if hairRace != race && l.pbd != nil {
				deform = l.pbd.GetDeformMatrices(race, hairRace)
			}
			_ = l.appendMDLToScene(scene, mdlLoadParams{
				mdlPath:      hairPath,
				matVariantID: 1,
				character:    ch,
				deformMats:   deform,
				skinMats:     standingPose,
				fallbackBone: "j_kao",
			})
		}
	}

	// 猫魅/敖龙/硌狮尾巴
	if !hideTail {
		switch race {
		case 701, 801, 1301, 1401, 1501, 1601:
			tailID := ch.TailID
			p := fmt.Sprintf("chara/human/c%04d/obj/tail/t%04d/model/c%04dt%04d_til.mdl", race, tailID, race, tailID)
			if !l.hasFile(p) {
				p = fmt.Sprintf("chara/human/c%04d/obj/tail/t0001/model/c%04dt0001_til.mdl", race, race)
			}
			if l.hasFile(p) {
				_ = l.appendMDLToScene(scene, mdlLoadParams{
					mdlPath:      p,
					matVariantID: 1,
					character:    ch,
					skinMats:     standingPose,
					fallbackBone: "j_kosi",
				})
			}
		case 1701, 1801: // 维埃拉兔耳
			earID := ch.TailID
			p := fmt.Sprintf("chara/human/c%04d/obj/zear/z%04d/model/c%04dz%04d_zer.mdl", race, earID, race, earID)
			if !l.hasFile(p) {
				p = fmt.Sprintf("chara/human/c%04d/obj/zear/z0001/model/c%04dz0001_zer.mdl", race, race)
			}
			if l.hasFile(p) {
				_ = l.appendMDLToScene(scene, mdlLoadParams{
					mdlPath:      p,
					matVariantID: 1,
					character:    ch,
					skinMats:     standingPose,
					fallbackBone: "j_kao",
				})
			}
		}
	}
}

// ---------- 2. 武器与副手（单独查看 / 角色配戴预览） ----------

func (l *Loader) assembleWeaponPart(scene *Scene, model uint64, opts BuildOptions, xform *sqpack.Mat3x4) error {
	skelID, bodyID, variant := unpackWeaponModelID(model)
	if skelID <= 0 || bodyID <= 0 {
		return nil
	}
	mdlPath := fmt.Sprintf("chara/weapon/w%04d/obj/body/b%04d/model/w%04db%04d.mdl", skelID, bodyID, skelID, bodyID)
	if !l.hasFile(mdlPath) {
		return fmt.Errorf("未找到武器模型: %s", mdlPath)
	}
	imcPath := fmt.Sprintf("chara/weapon/w%04d/obj/body/b%04d/b%04d.imc", skelID, bodyID, bodyID)
	imc := l.loadIMC(imcPath)
	imcVar := imc.GetVariant(0, variant)
	matID := int(imcVar.MaterialID)
	if matID <= 0 {
		matID = 1
	}
	return l.appendMDLToScene(scene, mdlLoadParams{
		mdlPath:      mdlPath,
		matVariantID: matID,
		attrHideMask: imcVar.AttributeMask,
		stain1:       opts.Stain1,
		stain2:       opts.Stain2,
		character:    opts.Character,
		worldXform:   xform,
	})
}

func (l *Loader) assembleStandaloneWeapon(scene *Scene, spec *gamedata.ModelPreviewSpec, opts BuildOptions) error {
	if err := l.assembleWeaponPart(scene, spec.ModelMain, opts, nil); err != nil {
		return err
	}
	if spec.ModelSub != 0 {
		// 若有副手/成对武器，微微错开展示，避免重叠
		offset := sqpack.Mat3x4{
			1, 0, 0, -0.35,
			0, 1, 0, 0,
			0, 0, 1, 0.08,
		}
		_ = l.assembleWeaponPart(scene, spec.ModelSub, opts, &offset)
	}
	return nil
}

// ---------- 3. 怪物 / 亚人（坐骑与宠物） ----------

func (l *Loader) assembleMonster(scene *Scene, spec *gamedata.ModelPreviewSpec) error {
	mID := spec.ModelCharaModel
	bID := spec.ModelCharaBase
	if bID <= 0 {
		bID = 1
	}
	mdlPath := fmt.Sprintf("chara/monster/m%04d/obj/body/b%04d/model/m%04db%04d.mdl", mID, bID, mID, bID)
	if !l.hasFile(mdlPath) {
		return fmt.Errorf("未找到怪物/坐骑模型: %s", mdlPath)
	}
	imcPath := fmt.Sprintf("chara/monster/m%04d/obj/body/b%04d/b%04d.imc", mID, bID, bID)
	imc := l.loadIMC(imcPath)
	imcVar := imc.GetVariant(0, spec.ModelCharaVariant)
	matID := int(imcVar.MaterialID)
	if matID <= 0 {
		matID = 1
	}

	var xform *sqpack.Mat3x4
	if spec.Scale > 0 && math.Abs(float64(spec.Scale-1.0)) > 1e-3 {
		m := makeTRS([3]float32{}, [3]float32{}, [3]float32{spec.Scale, spec.Scale, spec.Scale})
		xform = &m
	}
	return l.appendMDLToScene(scene, mdlLoadParams{
		mdlPath:      mdlPath,
		matVariantID: matID,
		attrHideMask: imcVar.AttributeMask,
		worldXform:   xform,
	})
}

func (l *Loader) assembleDemihuman(scene *Scene, spec *gamedata.ModelPreviewSpec) error {
	dID := spec.ModelCharaModel
	eID := spec.ModelCharaBase
	if eID <= 0 {
		eID = 1
	}
	imcPath := fmt.Sprintf("chara/demihuman/d%04d/obj/equipment/e%04d/e%04d.imc", dID, eID, eID)
	imc := l.loadIMC(imcPath)

	var xform *sqpack.Mat3x4
	if spec.Scale > 0 && math.Abs(float64(spec.Scale-1.0)) > 1e-3 {
		m := makeTRS([3]float32{}, [3]float32{}, [3]float32{spec.Scale, spec.Scale, spec.Scale})
		xform = &m
	}

	slots := []struct {
		suffix   string
		imcPart  int
		override int
	}{
		{"met", 0, spec.MountEquipHead},
		{"top", 1, spec.MountEquipBody},
		{"glv", 2, 0},
		{"dwn", 3, spec.MountEquipLeg},
		{"sho", 4, spec.MountEquipFoot},
	}

	loaded := 0
	for _, s := range slots {
		equipID := eID
		if s.override > 0 {
			equipID = s.override
		}
		mdlPath := fmt.Sprintf("chara/demihuman/d%04d/obj/equipment/e%04d/model/d%04de%04d_%s.mdl", dID, equipID, dID, equipID, s.suffix)
		if !l.hasFile(mdlPath) {
			continue
		}
		curIMC := imc
		if equipID != eID {
			curIMC = l.loadIMC(fmt.Sprintf("chara/demihuman/d%04d/obj/equipment/e%04d/e%04d.imc", dID, equipID, equipID))
		}
		imcVar := curIMC.GetVariant(s.imcPart, spec.ModelCharaVariant)
		matID := int(imcVar.MaterialID)
		if matID <= 0 {
			matID = 1
		}
		if err := l.appendMDLToScene(scene, mdlLoadParams{
			mdlPath:      mdlPath,
			matVariantID: matID,
			attrHideMask: imcVar.AttributeMask,
			worldXform:   xform,
		}); err == nil {
			loaded++
		}
	}
	if loaded == 0 {
		return fmt.Errorf("未找到亚人模型部件 (d%04de%04d)", dID, eID)
	}
	return nil
}

// ---------- 4. 室内家具与庭具 (.sgb) ----------

func (l *Loader) assembleHousing(scene *Scene, modelKey int, yard bool) error {
	if modelKey <= 0 {
		return fmt.Errorf("无效的家具模型编号")
	}
	var sgbPath string
	if yard {
		sgbPath = fmt.Sprintf("bgcommon/hou/outdoor/general/%04d/asset/gar_b0_m%04d.sgb", modelKey, modelKey)
	} else {
		sgbPath = fmt.Sprintf("bgcommon/hou/indoor/general/%04d/asset/fun_b0_m%04d.sgb", modelKey, modelKey)
	}
	raw, err := l.reader.ReadFile(sgbPath)
	if err != nil || len(raw) == 0 {
		return fmt.Errorf("未找到家具组合文件: %s", sgbPath)
	}
	refs, err := sqpack.ParseSGBModels(raw)
	if err != nil || len(refs) == 0 {
		return fmt.Errorf("家具组合文件未包含模型: %s", sgbPath)
	}
	loaded := 0
	for _, ref := range refs {
		if !l.hasFile(ref.ModelPath) {
			continue
		}
		m := makeTRS(ref.Translation, ref.Rotation, ref.Scale)
		if err := l.appendMDLToScene(scene, mdlLoadParams{
			mdlPath:      ref.ModelPath,
			matVariantID: 1,
			worldXform:   &m,
		}); err == nil {
			loaded++
		}
	}
	if loaded == 0 {
		return fmt.Errorf("未能加载家具内部模型: %s", sgbPath)
	}
	return nil
}

// ---------- 5. 通用 MDL + 材质加载、骨骼变形与子网格过滤 ----------

type mdlLoadParams struct {
	mdlPath       string
	matVariantID  int
	attrHideMask  uint16
	stain1        uint16
	stain2        uint16
	character     CharacterConfig
	deformMats    map[string]sqpack.Mat3x4
	skinMats      map[string]sqpack.Mat3x4
	fallbackBone  string
	worldXform    *sqpack.Mat3x4
	skipSkinParts bool
}

func (l *Loader) appendMDLToScene(scene *Scene, p mdlLoadParams) error {
	mdl, err := l.readMDL(p.mdlPath)
	if err != nil {
		return err
	}
	meshes, err := mdl.ExtractLOD(0)
	if err != nil || len(meshes) == 0 {
		return fmt.Errorf("提取网格失败 (%s): %v", p.mdlPath, err)
	}

	// 计算子网格属性过滤掩码（面部特征开关 atr_fv_a..g 及 IMC 部件掩码）
	hiddenAttrBits := computeHiddenAttrBitmask(mdl.Attributes, p.attrHideMask, p.character.FacialFeatures)

	for _, dm := range meshes {
		mat := l.resolveAndBuildMaterial(dm.MaterialName, p)
		if p.skipSkinParts && mat.ShaderKind == ShaderSkin {
			continue
		}

		// 按子网格过滤可见三角形索引
		indices := make([]uint32, 0, len(dm.Indices))
		for _, sm := range dm.SubMeshes {
			if (sm.AttributeIndexMask & hiddenAttrBits) != 0 {
				continue
			}
			start := int(sm.IndexOffset)
			end := min(start+int(sm.IndexCount), len(dm.Indices))
			for i := start; i < end; i++ {
				indices = append(indices, uint32(dm.Indices[i]))
			}
		}
		if len(indices) == 0 {
			// 若被属性掩码（如未启用的面部特征 atr_fv_*）全部隐藏，则跳过整个网格，不再兜底显示
			if hiddenAttrBits != 0 {
				continue
			}
			indices = make([]uint32, len(dm.Indices))
			for i, idx := range dm.Indices {
				indices[i] = uint32(idx)
			}
		}

		flipUV1X := mat.DecalTex != nil && p.character.FacePaintFlipped
		verts := make([]Vertex, len(dm.Vertices))
		for vi, sv := range dm.Vertices {
			pos := sv.Position
			norm := sv.Normal
			binormDir := [3]float32{sv.Tangent[0], sv.Tangent[1], sv.Tangent[2]}
			flowDir := [3]float32{sv.Tangent2[0], sv.Tangent2[1], sv.Tangent2[2]}

			// 1. PBD 骨骼体型变形（不同种族穿戴装备自动贴合体型）
			if len(p.deformMats) > 0 && len(dm.BoneNames) > 0 {
				pos, norm, binormDir, flowDir = applySkeletonMatrices(pos, norm, binormDir, flowDir, sv.BoneIndices, sv.BoneWeights, dm.BoneNames, p.deformMats, "")
			}

			// 2. 原生待机站姿蒙皮（.sklb + idle.pap 第 0 帧）
			if len(p.skinMats) > 0 {
				pos, norm, binormDir, flowDir = applySkeletonMatrices(pos, norm, binormDir, flowDir, sv.BoneIndices, sv.BoneWeights, dm.BoneNames, p.skinMats, p.fallbackBone)
			}

			// 3. 世界/部件局部变换（家具子部件、宠物缩放、武器挂载）
			if p.worldXform != nil {
				pos = p.worldXform.TransformPoint(pos)
				norm = normalizeVec3(p.worldXform.TransformDir(norm))
				binormDir = normalizeVec3(p.worldXform.TransformDir(binormDir))
				flowDir = normalizeVec3(p.worldXform.TransformDir(flowDir))
			}

			uv1 := sv.UV1
			if flipUV1X {
				uv1[0] = 1.0 - uv1[0]
			}

			verts[vi] = Vertex{
				Pos:    pos,
				Norm:   norm,
				Binorm: [4]float32{binormDir[0], binormDir[1], binormDir[2], sv.Tangent[3]},
				Flow:   [4]float32{flowDir[0], flowDir[1], flowDir[2], sv.Tangent2[3]},
				UV0:    sv.UV0,
				UV1:    uv1,
				Color:  sv.Color,
			}
		}

		scene.Meshes = append(scene.Meshes, DrawMesh{
			Vertices:    verts,
			Indices:     indices,
			Material:    mat,
			Transparent: mat.Transparent,
			DoubleSided: mat.DoubleSided,
		})

		// 标准发型拆为双 Pass：先绘制实心发芯（HairPass=1）写深度，再绘制柔化外层发丝（HairPass=2）并由远到近排序
		if mat.ShaderKind == ShaderHair && mat.HairPass == 1 {
			fringeMat := *mat
			fringeMat.Key = mat.Key + "#fringe"
			fringeMat.HairPass = 2
			fringeMat.AlphaTest = false
			fringeMat.AlphaThreshold = 0.02
			fringeMat.Transparent = true
			fringeMat.DoubleSided = mat.DoubleSided
			fringeMat.NeedsBackToFrontSort = true
			scene.Meshes = append(scene.Meshes, DrawMesh{
				Vertices:    verts,
				Indices:     indices,
				Material:    &fringeMat,
				Transparent: true,
				DoubleSided: mat.DoubleSided,
			})
		}
	}
	return nil
}

func computeHiddenAttrBitmask(attrs []string, imcAttrMask uint16, facialFeatures uint8) uint32 {
	var hidden uint32
	for i, name := range attrs {
		if i >= 32 {
			break
		}
		low := strings.ToLower(name)
		// 面部特征可选子网格 atr_fv_a..atr_fv_g 对应角色捏脸 FacialFeatures 的 0..6 位（疤痕、面纹、雀斑、额外胡须等）
		if len(low) == 8 && strings.HasPrefix(low, "atr_fv_") {
			ch := low[7]
			if ch >= 'a' && ch <= 'g' {
				bit := uint8(1) << uint(ch-'a')
				if (facialFeatures & bit) == 0 {
					hidden |= 1 << uint(i)
				}
			}
		}
	}
	_ = imcAttrMask
	return hidden
}

func applySkeletonMatrices(
	pos, norm, binorm, flow [3]float32,
	boneIdx [4]uint8,
	boneW [4]float32,
	boneNames []string,
	mats map[string]sqpack.Mat3x4,
	fallbackBone string,
) ([3]float32, [3]float32, [3]float32, [3]float32) {
	var outPos, outNorm, outBin, outFlow [3]float32
	var totalW float32
	var fbMat sqpack.Mat3x4
	hasFB := false
	if fallbackBone != "" {
		fbMat, hasFB = mats[fallbackBone]
	}

	resolveBoneMat := func(bi int) sqpack.Mat3x4 {
		if bi < len(boneNames) {
			if dm, ok := mats[boneNames[bi]]; ok {
				return dm
			}
		}
		if hasFB {
			return fbMat
		}
		return sqpack.Mat3x4Identity()
	}

	for k := 0; k < 4; k++ {
		w := boneW[k]
		if w <= 1e-5 {
			continue
		}
		m := resolveBoneMat(int(boneIdx[k]))
		tp := m.TransformPoint(pos)
		tn := m.TransformDir(norm)
		tb := m.TransformDir(binorm)
		tf := m.TransformDir(flow)
		outPos[0] += tp[0] * w
		outPos[1] += tp[1] * w
		outPos[2] += tp[2] * w
		outNorm[0] += tn[0] * w
		outNorm[1] += tn[1] * w
		outNorm[2] += tn[2] * w
		outBin[0] += tb[0] * w
		outBin[1] += tb[1] * w
		outBin[2] += tb[2] * w
		outFlow[0] += tf[0] * w
		outFlow[1] += tf[1] * w
		outFlow[2] += tf[2] * w
		totalW += w
	}
	if totalW < 1e-4 {
		if hasFB {
			return fbMat.TransformPoint(pos),
				normalizeVec3(fbMat.TransformDir(norm)),
				normalizeVec3(fbMat.TransformDir(binorm)),
				normalizeVec3(fbMat.TransformDir(flow))
		}
		return pos, norm, binorm, flow
	}
	inv := 1.0 / totalW
	outPos[0] *= inv
	outPos[1] *= inv
	outPos[2] *= inv
	return outPos, normalizeVec3(outNorm), normalizeVec3(outBin), normalizeVec3(outFlow)
}

func (l *Loader) resolveAndBuildMaterial(matRef string, p mdlLoadParams) *MaterialData {
	mtrlPath := l.resolveMaterialPath(matRef, p.mdlPath, p.matVariantID)
	rawMtrl := l.loadMTRL(mtrlPath)

	md := &MaterialData{
		Key:               mtrlPath,
		ShaderKind:        ShaderStandard,
		TintColor:         [3]float32{1, 1, 1},
		SecondaryColor:    [3]float32{0.8, 0.8, 0.8},
		DiffuseFactor:     [3]float32{1, 1, 1},
		WhiteEyeColor:     [3]float32{0.61, 0.56, 0.55},
		LeftEyeColor:      [3]float32{1, 1, 1},
		RightEyeColor:     [3]float32{1, 1, 1},
		NormalScale:       1.0,
		LipRoughnessScale: 0.7,
		IrisThickness:     0.5,
		AlphaThreshold:    0.45,
		Opacity:           1.0,
		DoubleSided:       true,
	}
	if rawMtrl == nil {
		return md
	}

	mtrl := rawMtrl
	if p.stain1 > 0 || p.stain2 > 0 {
		mtrl = rawMtrl.Clone()
		mtrl.ApplyDye(l.stmGUD, l.stmLegacy, p.stain1, p.stain2)
		md.Key = fmt.Sprintf("%s#d%d_%d", mtrlPath, p.stain1, p.stain2)
	}

	md.ShaderName = mtrl.ShaderPackageName
	md.IsDawntrail = mtrl.IsDawntrail
	md.IsLegacyShader = mtrl.IsLegacyShader
	md.MaskIsSpecular = mtrl.MaskIsSpecular
	md.HasColorTable = mtrl.HasColorTable
	md.ColorTableRows = mtrl.ColorTableRows
	md.ColorTable = mtrl.ColorTable
	md.DiffuseFactor = mtrl.DiffuseFactor
	md.TintColor = mtrl.DiffuseFactor
	md.EmissiveFactor = mtrl.EmissiveFactor
	md.AlphaThreshold = mtrl.AlphaThreshold
	md.AlphaOffset = mtrl.AlphaOffset
	if mtrl.NormalScale > 0 {
		md.NormalScale = mtrl.NormalScale
	}
	md.LipRoughnessScale = mtrl.LipRoughnessScale
	md.IrisThickness = mtrl.IrisThickness
	md.IrisOptionColorRate = mtrl.IrisOptionColorRate
	md.DoubleSided = !mtrl.HideBackfaces
	md.Opacity = mtrl.Transparency
	if md.Opacity <= 0.01 {
		md.Opacity = 1.0
	}

	skinLin := srgbBytesToLinear(l.cmp.SkinColor(p.character.TribeID, p.character.Female, p.character.SkinColorIdx))
	hairLin := srgbBytesToLinear(l.cmp.HairColor(p.character.TribeID, p.character.Female, p.character.HairColorIdx))

	// 根据 FF14 着色器包名称分类材质行为
	sh := mtrl.ShaderPackageName
	switch {
	case strings.Contains(sh, "skin"):
		md.ShaderKind = ShaderSkin
		md.TintColor = skinLin
		md.OptionColor = hairLin
		md.DoubleSided = false
		if p.character.RaceID != 7 && p.character.LipEnabled && strings.Contains(p.mdlPath, "_fac.mdl") {
			lipRGBA := l.cmp.LipColor(p.character.LipColorIdx)
			lipLin := srgbBytesToLinear(lipRGBA)
			lipAlpha := float32(lipRGBA[3]) / 255.0
			if lipRGBA[3] == 255 {
				if p.character.LipColorIdx >= 128 {
					lipAlpha = 0.35
				} else {
					lipAlpha = 0.65
				}
			}
			md.LipColor = [4]float32{lipLin[0], lipLin[1], lipLin[2], lipAlpha}
		}
		if strings.Contains(p.mdlPath, "_fac.mdl") && p.character.FacePaintID > 0 {
			md.DecalTex = l.loadFacePaintDecal(p.character.FacePaintID)
			if md.DecalTex != nil {
				fpRGBA := l.cmp.FacePaintColor(p.character.FacePaintColorIdx)
				fpLin := srgbBytesToLinear(fpRGBA)
				fpAlpha := float32(fpRGBA[3]) / 255.0
				if fpRGBA[3] == 255 {
					if p.character.FacePaintColorIdx >= 128 {
						fpAlpha = 0.42
					} else {
						fpAlpha = 0.80
					}
				} else if fpAlpha <= 0.01 {
					fpAlpha = 0.80
				}
				md.DecalColor = [4]float32{fpLin[0], fpLin[1], fpLin[2], fpAlpha}
			}
		}

	case strings.Contains(sh, "hair"):
		md.ShaderKind = ShaderHair
		md.TintColor = hairLin
		if p.character.HighlightsEnabled {
			md.SecondaryColor = srgbBytesToLinear(l.cmp.HighlightColor(p.character.HighlightColorIdx))
		} else {
			md.SecondaryColor = hairLin
		}
		isBrowsLashes := mtrl.ShaderID == 2 || strings.Contains(mtrlPath, "_etc_") || (mtrl.EnableTransparency && mtrl.AlphaThreshold >= 0.99)
		switch {
		case strings.Contains(mtrlPath, "/tail/"):
			md.HairPass = 0
			md.DoubleSided = !mtrl.HideBackfaces
		case isBrowsLashes:
			md.HairPass = 2
			md.IsOverlayPass = true
			md.Transparent = true
			md.AlphaTest = false
			md.AlphaThreshold = 0.01
			md.DoubleSided = true
			md.NeedsBackToFrontSort = true
		default:
			md.HairPass = 1
			md.AlphaTest = true
			md.AlphaThreshold = 0.72
			md.Transparent = false
			md.DoubleSided = !mtrl.HideBackfaces
		}

	case strings.Contains(sh, "iris"):
		md.ShaderKind = ShaderIris
		rightEye := srgbBytesToLinear(l.cmp.EyeColor(p.character.EyeColorIdx))
		leftEye := rightEye
		if p.character.OddEyeEnabled {
			leftEye = srgbBytesToLinear(l.cmp.EyeColor(p.character.LeftEyeColorIdx))
		}
		md.RightEyeColor = rightEye
		md.LeftEyeColor = leftEye
		md.TintColor = rightEye
		md.WhiteEyeColor = srgbFloat3ToLinear(mtrl.WhiteEyeColor)
		md.OptionColor = skinLin
		md.DoubleSided = false

	case strings.Contains(sh, "occlusion"):
		md.ShaderKind = ShaderOcclusion
		md.IsOverlayPass = true
		md.IsMultiplyBlend = true
		md.Transparent = true
		md.DoubleSided = !mtrl.HideBackfaces

	case strings.Contains(sh, "tattoo"):
		md.ShaderKind = ShaderTattoo
		md.IsOverlayPass = true
		md.Transparent = true
		md.AlphaTest = false
		md.AlphaThreshold = 0.02
		md.NeedsBackToFrontSort = true
		md.DoubleSided = !mtrl.HideBackfaces
		featLin := srgbBytesToLinear(l.cmp.FacialFeatureColor(p.character.FacialFeatureColorIdx))
		md.OptionColor = featLin
		md.TintColor = featLin

	case strings.Contains(sh, "stocking"):
		md.ShaderKind = ShaderStockings
		md.TintColor = skinLin
		md.OptionColor = srgbFloat3ToLinear(mtrl.DiffuseFactor)

	case strings.Contains(sh, "glass"):
		md.ShaderKind = ShaderGlass
		md.Transparent = true
		md.NeedsBackToFrontSort = true
		md.Opacity = 0.42

	case strings.Contains(sh, "transparency"):
		md.ShaderKind = ShaderTransparent
		md.Transparent = true
		md.NeedsBackToFrontSort = true
		md.AlphaTest = true
		md.AlphaThreshold = 0.25

	default:
		md.ShaderKind = ShaderStandard
		if mtrl.EnableTransparency {
			md.AlphaTest = true
			md.Transparent = true
			md.NeedsBackToFrontSort = true
		}
	}

	// 加载所需贴图（带缓存）
	if mtrl.DiffusePath != "" {
		md.DiffuseTex = l.loadTexture(mtrl.DiffusePath)
	}
	if mtrl.NormalPath != "" {
		md.NormalTex = l.loadTexture(mtrl.NormalPath)
	}
	if mtrl.MaskPath != "" {
		md.MaskTex = l.loadTexture(mtrl.MaskPath)
	}
	if mtrl.IndexPath != "" {
		md.IndexTex = l.loadTexture(mtrl.IndexPath)
	}
	return md
}

func (l *Loader) resolveMaterialPath(matRef, mdlPath string, variantID int) string {
	clean := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(matRef), "/"))
	if clean == "" {
		return ""
	}
	if variantID <= 0 {
		variantID = 1
	}
	// 已经带完整目录的材质路径（如家具 bgcommon/.../material/xxx.mtrl）
	if strings.Contains(clean, "/") {
		if l.hasFile(clean) {
			return clean
		}
		return clean
	}

	tryCandidates := func(cands ...string) string {
		for _, c := range cands {
			if c != "" && l.hasFile(c) {
				return c
			}
		}
		if len(cands) > 0 {
			return cands[0]
		}
		return ""
	}

	// 1. 装备材质 mt_cXXXXeYYYY_...
	if m := reMatEquip.FindStringSubmatch(clean); m != nil {
		setID := m[2]
		return tryCandidates(
			fmt.Sprintf("chara/equipment/e%s/material/v%04d/%s", setID, variantID, clean),
			fmt.Sprintf("chara/equipment/e%s/material/v0001/%s", setID, clean),
		)
	}
	// 2. 首饰材质 mt_cXXXXaYYYY_...
	if m := reMatAccessory.FindStringSubmatch(clean); m != nil {
		setID := m[2]
		return tryCandidates(
			fmt.Sprintf("chara/accessory/a%s/material/v%04d/%s", setID, variantID, clean),
			fmt.Sprintf("chara/accessory/a%s/material/v0001/%s", setID, clean),
		)
	}
	// 3. 基础人体皮肤材质 mt_cXXXXbYYYY_...
	if m := reMatBody.FindStringSubmatch(clean); m != nil {
		race, body := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/human/c%s/obj/body/b%s/material/v0001/%s", race, body, clean),
			fmt.Sprintf("chara/human/c%s/obj/body/b0001/material/v0001/mt_c%sb0001_a.mtrl", race, race),
		)
	}
	// 4. 脸部材质 mt_cXXXXfYYYY_...（FF14 脸部材质位于 material/ 根目录而非 v0001/）
	if m := reMatFace.FindStringSubmatch(clean); m != nil {
		race, face := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/human/c%s/obj/face/f%s/material/%s", race, face, clean),
			fmt.Sprintf("chara/human/c%s/obj/face/f%s/material/v0001/%s", race, face, clean),
			fmt.Sprintf("chara/human/c%s/obj/face/f0001/material/%s", race, clean),
		)
	}
	// 5. 发型材质 mt_cXXXXhYYYY_...
	if m := reMatHair.FindStringSubmatch(clean); m != nil {
		race, hair := m[1], m[2]
		cands := []string{
			fmt.Sprintf("chara/human/c%s/obj/hair/h%s/material/v0001/%s", race, hair, clean),
		}
		if rNum, err := strconv.Atoi(race); err == nil {
			fb := FallbackRaceCode(uint16(rNum))
			for fb != 0 {
				fbName := strings.Replace(clean, "c"+race, fmt.Sprintf("c%04d", fb), 1)
				cands = append(cands, fmt.Sprintf("chara/human/c%04d/obj/hair/h%s/material/v0001/%s", fb, hair, fbName))
				fb = FallbackRaceCode(fb)
			}
		}
		return tryCandidates(cands...)
	}
	// 6. 尾巴材质 mt_cXXXXtYYYY_...
	if m := reMatTail.FindStringSubmatch(clean); m != nil {
		race, tail := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/human/c%s/obj/tail/t%s/material/v0001/%s", race, tail, clean),
			fmt.Sprintf("chara/human/c%s/obj/tail/t0001/material/v0001/%s", race, clean),
		)
	}
	// 7. 维埃拉耳朵材质 mt_cXXXXzYYYY_...
	if m := reMatZear.FindStringSubmatch(clean); m != nil {
		race, ear := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/human/c%s/obj/zear/z%s/material/v0001/%s", race, ear, clean),
		)
	}
	// 8. 武器材质 mt_wXXXXbYYYY_...
	if m := reMatWeapon.FindStringSubmatch(clean); m != nil {
		skel, body := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/weapon/w%s/obj/body/b%s/material/v%04d/%s", skel, body, variantID, clean),
			fmt.Sprintf("chara/weapon/w%s/obj/body/b%s/material/v0001/%s", skel, body, clean),
		)
	}
	// 9. 怪物材质 mt_mXXXXbYYYY_...
	if m := reMatMonster.FindStringSubmatch(clean); m != nil {
		mid, body := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/monster/m%s/obj/body/b%s/material/v%04d/%s", mid, body, variantID, clean),
			fmt.Sprintf("chara/monster/m%s/obj/body/b%s/material/v0001/%s", mid, body, clean),
		)
	}
	// 10. 亚人材质 mt_dXXXXeYYYY_...
	if m := reMatDemihuman.FindStringSubmatch(clean); m != nil {
		did, equip := m[1], m[2]
		return tryCandidates(
			fmt.Sprintf("chara/demihuman/d%s/obj/equipment/e%s/material/v%04d/%s", did, equip, variantID, clean),
			fmt.Sprintf("chara/demihuman/d%s/obj/equipment/e%s/material/v0001/%s", did, equip, clean),
		)
	}

	// 兜底：基于 .mdl 所在目录将 /model/ 替换为 /material/vXXXX/
	if idx := strings.LastIndex(mdlPath, "/model/"); idx > 0 {
		prefix := mdlPath[:idx]
		return tryCandidates(
			fmt.Sprintf("%s/material/v%04d/%s", prefix, variantID, clean),
			fmt.Sprintf("%s/material/v0001/%s", prefix, clean),
			fmt.Sprintf("%s/material/%s", prefix, clean),
		)
	}
	if idx := strings.LastIndex(mdlPath, "/bgparts/"); idx > 0 {
		prefix := mdlPath[:idx]
		return tryCandidates(fmt.Sprintf("%s/material/%s", prefix, clean))
	}
	return clean
}

func srgbChannelToLinear(c float64) float32 {
	if c <= 0 {
		return 0
	}
	if c <= 0.04045 {
		return float32(c / 12.92)
	}
	return float32(math.Pow((c+0.055)/1.055, 2.4))
}

func srgbBytesToLinear(c [4]uint8) [3]float32 {
	return [3]float32{
		srgbChannelToLinear(float64(c[0]) / 255.0),
		srgbChannelToLinear(float64(c[1]) / 255.0),
		srgbChannelToLinear(float64(c[2]) / 255.0),
	}
}

func srgbFloat3ToLinear(c [3]float32) [3]float32 {
	return [3]float32{
		srgbChannelToLinear(float64(c[0])),
		srgbChannelToLinear(float64(c[1])),
		srgbChannelToLinear(float64(c[2])),
	}
}

func normalizeVec3(v [3]float32) [3]float32 {
	l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
	if l < 1e-6 {
		return [3]float32{0, 1, 0}
	}
	inv := 1 / l
	return [3]float32{v[0] * inv, v[1] * inv, v[2] * inv}
}

func makeTRS(t, r, s [3]float32) sqpack.Mat3x4 {
	if s[0] == 0 && s[1] == 0 && s[2] == 0 {
		s = [3]float32{1, 1, 1}
	}
	cx, sx := float32(math.Cos(float64(r[0]))), float32(math.Sin(float64(r[0])))
	cy, sy := float32(math.Cos(float64(r[1]))), float32(math.Sin(float64(r[1])))
	cz, sz := float32(math.Cos(float64(r[2]))), float32(math.Sin(float64(r[2])))

	// R = Rz * Ry * Rx (标准欧拉 XYZ)
	r00 := cy * cz
	r01 := sx*sy*cz - cx*sz
	r02 := cx*sy*cz + sx*sz
	r10 := cy * sz
	r11 := sx*sy*sz + cx*cz
	r12 := cx*sy*sz - sx*cz
	r20 := -sy
	r21 := sx * cy
	r22 := cx * cy

	return sqpack.Mat3x4{
		r00 * s[0], r01 * s[1], r02 * s[2], t[0],
		r10 * s[0], r11 * s[1], r12 * s[2], t[1],
		r20 * s[0], r21 * s[1], r22 * s[2], t[2],
	}
}
