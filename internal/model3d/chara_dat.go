package model3d

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// charaDatMagic 是 FF14 原生外观预设文件（FFXIV_CHARA_XX.dat）固定魔数。
	charaDatMagic uint32 = 0x2013FF14
	// charaDatMinLen 至少包含 16 字节头 + 26 字节 CustomizeData + 6 字节时间/保留区。
	charaDatMinLen = 48
	// charaDatStdLen 是游戏本体保存的标准 FFXIV_CHARA_XX.dat 长度（212 字节）。
	charaDatStdLen = 212
)

// CharaDatPreset 表示从 FF14 游戏原生角色外观文件（FFXIV_CHARA_XX.dat）解析出的完整预设。
type CharaDatPreset struct {
	Version      uint32
	Comment      string
	Config       CharacterConfig
	RawCustomize [26]byte
}

// ComputeCharaDatChecksum 计算 FFXIV_CHARA_XX.dat 从偏移 16 开始的官方校验和（与游戏客户端一致）。
func ComputeCharaDatChecksum(payload []byte) uint32 {
	var sum uint32
	for i, b := range payload {
		sum ^= uint32(b) << uint(i%24)
	}
	return sum
}

// ParseCharaDat 解析游戏原生角色外观预设字节（FFXIV_CHARA_XX.dat，严格只读解析）。
// 偏移规范严格对齐 Penumbra CustomizeIndex 与 FF14 客户端 212 字节结构：
//   - [0:4]   魔数 0x2013FF14 (Little-Endian)
//   - [4:8]   版本号 (ARR..Dawntrail 通常为 1..7)
//   - [8:12]  校验和 (payload[16:] 逐字节按 i%24 左移异或)
//   - [16:42] 26 字节 CustomizeData
//   - [48:]   UTF-8 备注字符串（以 \x00 结尾）
func ParseCharaDat(raw []byte) (*CharaDatPreset, error) {
	if len(raw) < charaDatMinLen || len(raw) > 4096 {
		return nil, fmt.Errorf("外观预设文件长度异常（%d 字节，标准文件应为 212 字节）", len(raw))
	}
	magic := binary.LittleEndian.Uint32(raw[0:4])
	if magic != charaDatMagic {
		return nil, errors.New("不是有效的 FF14 角色外观预设文件（FFXIV_CHARA_*.dat）")
	}
	version := binary.LittleEndian.Uint32(raw[4:8])
	if version == 0 || version > 32 {
		return nil, fmt.Errorf("暂不支持的外观预设版本：%d", version)
	}
	savedChecksum := binary.LittleEndian.Uint32(raw[8:12])
	calcChecksum := ComputeCharaDatChecksum(raw[16:])
	if savedChecksum != calcChecksum {
		return nil, errors.New("角色外观预设文件校验和不一致，文件可能已损坏")
	}

	var c [26]byte
	copy(c[:], raw[16:42])

	raceID := int(c[0])
	if raceID < 1 || raceID > 8 {
		return nil, fmt.Errorf("不支持的种族编号：%d", raceID)
	}
	female := c[1] != 0
	tribeID := int(c[4])
	minTribe := (raceID-1)*2 + 1
	if tribeID < minTribe || tribeID > minTribe+1 {
		tribeID = minTribe
	}

	faceID := int(c[5])
	if faceID < 1 {
		faceID = 1
	}
	// 部分种族（如硌狮族）捏脸脸型编号可能从 5 开始，映射到标准 1..4 或保留原值由加载器自动回退
	if faceID > 8 {
		faceID = ((faceID - 1) % 4) + 1
	}

	hairID := int(c[6])
	if hairID < 1 {
		hairID = 1
	}

	highlightsOn := (c[7] & 0x80) != 0
	skinIdx := int(c[8])
	eyeRightIdx := int(c[9])
	hairColorIdx := int(c[10])
	highlightColorIdx := int(c[11])
	facialFeatures := c[12] & 0x7F
	facialFeatureColorIdx := int(c[13])
	eyeLeftIdx := int(c[15])
	eyeIdx := eyeRightIdx
	oddEyeEnabled := eyeLeftIdx != eyeRightIdx
	// 硌狮族（RaceID=7）将 CustomizeData[20] 用作毛纹而非唇彩
	lipEnabled := raceID != 7 && (c[19]&0x80) != 0
	lipColorIdx := int(c[20])
	tailID := int(c[22])
	if tailID < 1 {
		tailID = 1
	}
	facePaintID := int(c[24] & 0x7F)
	facePaintFlipped := (c[24] & 0x80) != 0
	facePaintColorIdx := int(c[25])

	comment := ""
	if len(raw) > 48 {
		cb := raw[48:]
		if nul := bytes.IndexByte(cb, 0); nul >= 0 {
			cb = cb[:nul]
		}
		comment = strings.TrimSpace(string(cb))
	}

	cfg := CharacterConfig{
		RaceID:                raceID,
		TribeID:               tribeID,
		Female:                female,
		FaceID:                faceID,
		HairID:                hairID,
		TailID:                tailID,
		SkinColorIdx:          skinIdx,
		HairColorIdx:          hairColorIdx,
		HighlightsEnabled:     highlightsOn,
		HighlightColorIdx:     highlightColorIdx,
		EyeColorIdx:           eyeIdx,
		OddEyeEnabled:         oddEyeEnabled,
		LeftEyeColorIdx:       eyeLeftIdx,
		LipEnabled:            lipEnabled,
		LipColorIdx:           lipColorIdx,
		FacePaintID:           facePaintID,
		FacePaintFlipped:      facePaintFlipped,
		FacePaintColorIdx:     facePaintColorIdx,
		FacialFeatures:        facialFeatures,
		FacialFeatureColorIdx: facialFeatureColorIdx,
	}.Normalized()

	return &CharaDatPreset{
		Version:      version,
		Comment:      comment,
		Config:       cfg,
		RawCustomize: c,
	}, nil
}

// ParseCharaDatFile 从磁盘只读加载并解析 FFXIV_CHARA_XX.dat 文件。
func ParseCharaDatFile(path string) (*CharaDatPreset, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseCharaDat(raw)
}

// DefaultCharaDatDir 探测最可能存放 FFXIV_CHARA_*.dat 的本地目录，供文件选择器默认打开。
func DefaultCharaDatDir(cnPath, globalPath string) string {
	var cands []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		cands = append(cands,
			filepath.Join(home, "Documents", "My Games", "FINAL FANTASY XIV - A Realm Reborn"),
			filepath.Join(home, "Documents", "My Games", "FINAL FANTASY XIV - A Realm Reborn (Benchmark)"),
		)
	}
	for _, root := range []string{cnPath, globalPath} {
		root = strings.TrimSpace(root)
		if root == "" {
			continue
		}
		cands = append(cands,
			filepath.Join(root, "game", "My Games", "FINAL FANTASY XIV - A Realm Reborn"),
			filepath.Join(root, "My Games", "FINAL FANTASY XIV - A Realm Reborn"),
		)
	}
	for _, dir := range cands {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}
