package sqpack

import (
	"math"
	"testing"
)

func TestShaderCRC32(t *testing.T) {
	if got := ShaderCRC32([]byte("g_SamplerDiffuse")); got != SamplerIDDiffuse {
		t.Fatalf("ShaderCRC32(g_SamplerDiffuse)=0x%08X, want 0x%08X", got, SamplerIDDiffuse)
	}
	if got := ShaderCRC32([]byte("g_DiffuseColor")); got != 0x2C2A34DD {
		t.Fatalf("ShaderCRC32(g_DiffuseColor)=0x%08X, want 0x2C2A34DD", got)
	}
}

func TestHavokSKLBAndPAPLive(t *testing.T) {
	gamePath := loadEnvClientGamePath(t)
	if gamePath == "" {
		t.Skip("未配置客户端路径，跳过 Havok 实时解码测试")
	}
	gr := NewGameReader(gamePath)
	defer func() { _ = gr.Close() }()

	sklbData, err := gr.ReadFile("chara/human/c0201/skeleton/base/b0001/skl_c0201b0001.sklb")
	if err != nil {
		t.Fatalf("读取 SKLB 失败: %v", err)
	}
	skel, err := ParseSKLB(sklbData)
	if err != nil {
		t.Fatalf("ParseSKLB 失败: %v", err)
	}
	if len(skel.BoneNames) < 50 || len(skel.BoneNames) != len(skel.ReferencePose) {
		t.Fatalf("骨骼数量异常: names=%d pose=%d", len(skel.BoneNames), len(skel.ReferencePose))
	}

	papData, err := gr.ReadFile("chara/human/c0201/animation/a0001/bt_common/resident/idle.pap")
	if err != nil {
		t.Fatalf("读取 idle.pap 失败: %v", err)
	}
	pap, err := ParsePAP(papData)
	if err != nil {
		t.Fatalf("ParsePAP 失败: %v", err)
	}
	if len(pap.Animations) == 0 {
		t.Fatalf("idle.pap 动画为空")
	}
	animIdx := pap.SelectIdleAnimIndex()
	mats, err := ComputeStandingSkinMatrices(skel, pap, animIdx)
	if err != nil {
		t.Fatalf("ComputeStandingSkinMatrices 失败: %v", err)
	}
	if len(mats) != len(skel.BoneNames) {
		t.Fatalf("蒙皮矩阵数量不匹配: %d vs %d", len(mats), len(skel.BoneNames))
	}
	// 验证上臂骨骼确实偏离单位矩阵（从僵硬 A-Pose 变为自然垂臂站姿）并无 NaN
	armName := ""
	for _, bn := range skel.BoneNames {
		if bn == "j_ude_a_l" || bn == "j_ude_l" {
			armName = bn
			break
		}
	}
	if armName == "" {
		t.Fatalf("未找到上臂骨骼: %v", skel.BoneNames)
	}
	arm := mats[armName]
	diffSum := float64(0)
	id := Mat3x4Identity()
	for i := 0; i < 12; i++ {
		if math.IsNaN(float64(arm[i])) || math.IsInf(float64(arm[i]), 0) {
			t.Fatalf("%s 矩阵含 NaN/Inf: %v", armName, arm)
		}
		diffSum += math.Abs(float64(arm[i] - id[i]))
	}
	if diffSum < 0.05 {
		t.Fatalf("%s 站姿变化过小 (diffSum=%f)，疑似未应用动画第 0 帧: %v", armName, diffSum, arm)
	}
	// 检查头部（j_kao）保持直立朝前、手臂末端（j_te_l）自然下垂
	findBone := func(name string) int {
		for i, bn := range skel.BoneNames {
			if bn == name {
				return i
			}
		}
		return -1
	}
	bindW := computeWorldTransforms(skel.ParentIndices, skel.ReferencePose)
	if kaoIdx := findBone("j_kao"); kaoIdx >= 0 {
		kaoBind := [3]float32{bindW[kaoIdx][3], bindW[kaoIdx][7], bindW[kaoIdx][11]}
		kaoPose := mats["j_kao"].TransformPoint(kaoBind)
		fwdPose := mats["j_kao"].TransformDir([3]float32{0, 0, 1})
		t.Logf("j_kao bind=%v -> pose=%v fwdPose=%v", kaoBind, kaoPose, fwdPose)
		if kaoPose[1] < kaoBind[1]-0.08 || fwdPose[2] < 0.75 {
			t.Fatalf("j_kao 姿态倾斜异常: bind=%v pose=%v fwd=%v", kaoBind, kaoPose, fwdPose)
		}
	}
	if handIdx := findBone("j_te_l"); handIdx >= 0 {
		handBind := [3]float32{bindW[handIdx][3], bindW[handIdx][7], bindW[handIdx][11]}
		handPose := mats["j_te_l"].TransformPoint(handBind)
		t.Logf("j_te_l bind=%v -> pose=%v", handBind, handPose)
		if handPose[1] >= handBind[1]-0.05 {
			t.Fatalf("j_te_l 未向下自然垂臂: bind=%v pose=%v", handBind, handPose)
		}
	}
	assertThumbDown := func(label string, sk *HkSkeleton, m map[string]Mat3x4) {
		bw := computeWorldTransforms(sk.ParentIndices, sk.ReferencePose)
		idxA, idxB := -1, -1
		for i, bn := range sk.BoneNames {
			if bn == "j_oya_a_l" {
				idxA = i
			} else if bn == "j_oya_b_l" {
				idxB = i
			}
		}
		if idxA >= 0 && idxB >= 0 {
			posA := m["j_oya_a_l"].TransformPoint([3]float32{bw[idxA][3], bw[idxA][7], bw[idxA][11]})
			posB := m["j_oya_b_l"].TransformPoint([3]float32{bw[idxB][3], bw[idxB][7], bw[idxB][11]})
			if posB[1] >= posA[1] {
				t.Fatalf("%s 拇指末节异常上翘 (POLAR32 回归): j_oya_a_l=%v j_oya_b_l=%v", label, posA, posB)
			}
		}
	}
	assertThumbDown("c0201", skel, mats)
	if sk8, err1 := gr.ReadFile("chara/human/c0801/skeleton/base/b0001/skl_c0801b0001.sklb"); err1 == nil {
		if p8, err2 := gr.ReadFile("chara/human/c0801/animation/a0001/bt_common/resident/idle.pap"); err2 == nil {
			s8, errS := ParseSKLB(sk8)
			pa8, errP := ParsePAP(p8)
			if errS == nil && errP == nil {
				if m8, errM := ComputeStandingSkinMatrices(s8, pa8, pa8.SelectIdleAnimIndex()); errM == nil {
					assertThumbDown("c0801", s8, m8)
				}
			}
		}
	}
	t.Logf("c0201b0001 骨架 %d 根骨骼，idle.pap 解码 %d 动画，%s 偏离度=%.4f", len(skel.BoneNames), len(pap.Animations), armName, diffSum)
}
