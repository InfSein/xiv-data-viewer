package render3d

import (
	"image"
	"math"
	"runtime"
	"sync"

	"github.com/InfSein/xiv-explorer/internal/model3d"
)

// SoftwareRenderer 提供跨平台纯 Go 多核并发软件光栅化 PBR 渲染器（无 GPU 或 CI 无头环境自动回退）。
type SoftwareRenderer struct {
	mu      sync.Mutex
	zbuf    []float32
	zW, zH  int
	workers int
}

// NewSoftwareRenderer 创建跨平台多核软件光栅化渲染器。
func NewSoftwareRenderer() *SoftwareRenderer {
	n := runtime.NumCPU()
	if n > 8 {
		n = 8
	}
	if n < 1 {
		n = 1
	}
	return &SoftwareRenderer{workers: n}
}

func (r *SoftwareRenderer) Backend() string { return "software-cpu" }

func (r *SoftwareRenderer) ResetCache() {}

func (r *SoftwareRenderer) Close() {}

type screenVert struct {
	sx, sy, sz, invW float32
	wpos             [3]float32
	wnorm            [3]float32
	wbinorm          [4]float32
	wflow            [4]float32
	uv               [2]float32
	uv1              [2]float32
	vcol             [4]float32
}

type triTask struct {
	v0, v1, v2 screenVert
	minX, maxX int
	minY, maxY int
	area       float32
	mat        *model3d.MaterialData
	frontFace  bool
}

// Render 使用多核分带并行软件光栅化绘制 3D 场景并返回 RGBA 图像。
func (r *SoftwareRenderer) Render(scene *model3d.Scene, cam OrbitCamera, opts RenderOptions) (*image.RGBA, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	w, h := max(opts.Width, 64), max(opts.Height, 64)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if r.zW != w || r.zH != h {
		r.zbuf = make([]float32, w*h)
		r.zW, r.zH = w, h
	}
	for i := range r.zbuf {
		r.zbuf[i] = 1.0
	}

	// 1. 绘制影棚渐变背景（透明导出时保持清空透明）
	if !opts.TransparentBG {
		renderStudioBackground(img, w, h, opts.DarkTheme)
	}
	if scene == nil || len(scene.Meshes) == 0 {
		return img, nil
	}

	_, _, vp := cam.ViewProj(w, h, scene.Radius)
	eye := cam.EyePos()

	// 2. 顶点变换与可见三角形收集（实体 -> 正片叠底遮蔽 -> 半透明/发丝边缘）
	var opaqueTris, mulTris, transTris []triTask
	fw, fh := float32(w), float32(h)

	for _, mesh := range scene.Meshes {
		if len(mesh.Vertices) == 0 || len(mesh.Indices) < 3 {
			continue
		}
		svs := make([]screenVert, len(mesh.Vertices))
		clipped := make([]bool, len(mesh.Vertices))
		for i, v := range mesh.Vertices {
			c := vp.MulVec4([4]float32{v.Pos[0], v.Pos[1], v.Pos[2], 1})
			if c[3] <= 0.001 {
				clipped[i] = true
				continue
			}
			invW := 1.0 / c[3]
			ndcX := c[0] * invW
			ndcY := c[1] * invW
			ndcZ := c[2] * invW
			svs[i] = screenVert{
				sx:      (ndcX*0.5 + 0.5) * fw,
				sy:      (0.5 - ndcY*0.5) * fh,
				sz:      ndcZ,
				invW:    invW,
				wpos:    v.Pos,
				wnorm:   v.Norm,
				wbinorm: v.Binorm,
				wflow:   v.Flow,
				uv:      v.UV0,
				uv1:     v.UV1,
				vcol:    v.Color,
			}
		}

		isMul := mesh.Material != nil && mesh.Material.IsMultiplyBlend
		isTrans := mesh.Material != nil && (mesh.Material.Transparent || mesh.Material.IsOverlayPass) && !isMul
		doubleSided := mesh.DoubleSided || mesh.Material == nil || mesh.Material.DoubleSided
		for i := 0; i+2 < len(mesh.Indices); i += 3 {
			i0, i1, i2 := int(mesh.Indices[i]), int(mesh.Indices[i+1]), int(mesh.Indices[i+2])
			if i0 >= len(svs) || i1 >= len(svs) || i2 >= len(svs) || clipped[i0] || clipped[i1] || clipped[i2] {
				continue
			}
			v0, v1, v2 := svs[i0], svs[i1], svs[i2]
			area := edgeFn(v0.sx, v0.sy, v1.sx, v1.sy, v2.sx, v2.sy)
			if math.Abs(float64(area)) < 0.05 {
				continue
			}
			front := area < 0 // 屏幕 Y 向下，CCW 正面为负面积
			if !front && !doubleSided {
				continue
			}
			if area < 0 {
				v1, v2 = v2, v1
				area = -area
			}
			minX := max(int(math.Floor(float64(min(v0.sx, min(v1.sx, v2.sx))))), 0)
			maxX := min(int(math.Ceil(float64(max(v0.sx, max(v1.sx, v2.sx))))), w-1)
			minY := max(int(math.Floor(float64(min(v0.sy, min(v1.sy, v2.sy))))), 0)
			maxY := min(int(math.Ceil(float64(max(v0.sy, max(v1.sy, v2.sy))))), h-1)
			if minX > maxX || minY > maxY {
				continue
			}
			t := triTask{
				v0: v0, v1: v1, v2: v2,
				minX: minX, maxX: maxX, minY: minY, maxY: maxY,
				area: area, mat: mesh.Material, frontFace: front,
			}
			switch {
			case isMul:
				mulTris = append(mulTris, t)
			case isTrans:
				transTris = append(transTris, t)
			default:
				opaqueTris = append(opaqueTris, t)
			}
		}
	}

	// 3. 多核水平分带并行光栅化（每个协程独占若干行，零锁竞争）
	rasterPass := func(tris []triTask, transparent bool) {
		if len(tris) == 0 {
			return
		}
		workers := r.workers
		if h < workers*16 {
			workers = max(1, h/16)
		}
		var wg sync.WaitGroup
		wg.Add(workers)
		for wi := 0; wi < workers; wi++ {
			yStart := wi * h / workers
			yEnd := (wi + 1) * h / workers
			go func(y0, y1 int) {
				defer wg.Done()
				for i := range tris {
					t := &tris[i]
					if t.maxY < y0 || t.minY >= y1 {
						continue
					}
					sy0 := max(t.minY, y0)
					sy1 := min(t.maxY, y1-1)
					rasterTriangleBand(img, r.zbuf, w, t, sy0, sy1, eye, cam.Target, opts.DarkTheme, transparent)
				}
			}(yStart, yEnd)
		}
		wg.Wait()
	}

	rasterPass(opaqueTris, false)
	rasterPass(mulTris, true)
	rasterPass(transTris, true)
	return img, nil
}

func edgeFn(ax, ay, bx, by, cx, cy float32) float32 {
	return (cx-ax)*(by-ay) - (cy-ay)*(bx-ax)
}

func renderStudioBackground(img *image.RGBA, w, h int, dark bool) {
	invW := 1.0 / float32(w)
	invH := 1.0 / float32(h)
	for y := 0; y < h; y++ {
		v := (float32(y) + 0.5) * invH
		dy := (v - 0.45) * 1.35
		horizon := smoothstep32(0.56, 0.96, v)
		hMul := float32(1.0)
		if dark {
			hMul = lerp32(1.0, 0.84, horizon)
		} else {
			hMul = lerp32(1.0, 0.95, horizon)
		}
		rowOff := y * img.Stride
		for x := 0; x < w; x++ {
			u := (float32(x) + 0.5) * invW
			dx := (u - 0.5) * 1.15
			rad := clamp32(float32(math.Sqrt(float64(dx*dx+dy*dy))), 0, 1)
			t := smoothstep32(0, 1, rad)
			var r, g, b float32
			if dark {
				r = lerp32(0.185, 0.088, t) * hMul
				g = lerp32(0.205, 0.098, t) * hMul
				b = lerp32(0.240, 0.118, t) * hMul
			} else {
				r = lerp32(0.955, 0.865, t) * hMul
				g = lerp32(0.965, 0.885, t) * hMul
				b = lerp32(0.978, 0.915, t) * hMul
			}
			o := rowOff + x*4
			img.Pix[o] = byte(clamp32(r, 0, 1) * 255)
			img.Pix[o+1] = byte(clamp32(g, 0, 1) * 255)
			img.Pix[o+2] = byte(clamp32(b, 0, 1) * 255)
			img.Pix[o+3] = 255
		}
	}
}

func rasterTriangleBand(
	img *image.RGBA,
	zbuf []float32,
	w int,
	t *triTask,
	yStart, yEnd int,
	eye, camTarget [3]float32,
	dark bool,
	transparent bool,
) {
	invArea := 1.0 / t.area
	v0, v1, v2 := t.v0, t.v1, t.v2
	for y := yStart; y <= yEnd; y++ {
		py := float32(y) + 0.5
		rowOff := y * img.Stride
		zRow := y * w
		for x := t.minX; x <= t.maxX; x++ {
			px := float32(x) + 0.5
			w0 := edgeFn(v1.sx, v1.sy, v2.sx, v2.sy, px, py)
			if w0 < 0 {
				continue
			}
			w1 := edgeFn(v2.sx, v2.sy, v0.sx, v0.sy, px, py)
			if w1 < 0 {
				continue
			}
			w2 := edgeFn(v0.sx, v0.sy, v1.sx, v1.sy, px, py)
			if w2 < 0 {
				continue
			}
			b0, b1, b2 := w0*invArea, w1*invArea, w2*invArea
			z := b0*v0.sz + b1*v1.sz + b2*v2.sz
			if z < 0 || z > zbuf[zRow+x] {
				continue
			}

			// 透视矫正插值
			pw0, pw1, pw2 := b0*v0.invW, b1*v1.invW, b2*v2.invW
			invSum := 1.0 / (pw0 + pw1 + pw2 + 1e-12)
			c0, c1, c2 := pw0*invSum, pw1*invSum, pw2*invSum

			wpos := [3]float32{
				c0*v0.wpos[0] + c1*v1.wpos[0] + c2*v2.wpos[0],
				c0*v0.wpos[1] + c1*v1.wpos[1] + c2*v2.wpos[1],
				c0*v0.wpos[2] + c1*v1.wpos[2] + c2*v2.wpos[2],
			}
			wnorm := norm3([3]float32{
				c0*v0.wnorm[0] + c1*v1.wnorm[0] + c2*v2.wnorm[0],
				c0*v0.wnorm[1] + c1*v1.wnorm[1] + c2*v2.wnorm[1],
				c0*v0.wnorm[2] + c1*v1.wnorm[2] + c2*v2.wnorm[2],
			})
			uv := [2]float32{
				c0*v0.uv[0] + c1*v1.uv[0] + c2*v2.uv[0],
				c0*v0.uv[1] + c1*v1.uv[1] + c2*v2.uv[1],
			}
			uv1 := [2]float32{
				c0*v0.uv1[0] + c1*v1.uv1[0] + c2*v2.uv1[0],
				c0*v0.uv1[1] + c1*v1.uv1[1] + c2*v2.uv1[1],
			}
			vcol := [4]float32{
				c0*v0.vcol[0] + c1*v1.vcol[0] + c2*v2.vcol[0],
				c0*v0.vcol[1] + c1*v1.vcol[1] + c2*v2.vcol[1],
				c0*v0.vcol[2] + c1*v1.vcol[2] + c2*v2.vcol[2],
				c0*v0.vcol[3] + c1*v1.vcol[3] + c2*v2.vcol[3],
			}

			col, alpha, ok := shadeSoftwarePixel(t.mat, wpos, wnorm, uv, uv1, vcol, eye, camTarget, t.frontFace, dark)
			if !ok {
				continue
			}

			o := rowOff + x*4
			if t.mat != nil && t.mat.IsMultiplyBlend {
				img.Pix[o] = byte(clamp32((float32(img.Pix[o])/255.0)*col[0], 0, 1) * 255)
				img.Pix[o+1] = byte(clamp32((float32(img.Pix[o+1])/255.0)*col[1], 0, 1) * 255)
				img.Pix[o+2] = byte(clamp32((float32(img.Pix[o+2])/255.0)*col[2], 0, 1) * 255)
				if img.Pix[o+3] == 0 {
					img.Pix[o+3] = 255
				}
			} else if transparent && alpha < 0.99 {
				invA := 1.0 - alpha
				img.Pix[o] = byte(clamp32(col[0]*alpha+float32(img.Pix[o])/255.0*invA, 0, 1) * 255)
				img.Pix[o+1] = byte(clamp32(col[1]*alpha+float32(img.Pix[o+1])/255.0*invA, 0, 1) * 255)
				img.Pix[o+2] = byte(clamp32(col[2]*alpha+float32(img.Pix[o+2])/255.0*invA, 0, 1) * 255)
				if img.Pix[o+3] == 0 {
					img.Pix[o+3] = byte(clamp32(alpha, 0, 1) * 255)
				}
			} else {
				zbuf[zRow+x] = z
				img.Pix[o] = byte(clamp32(col[0], 0, 1) * 255)
				img.Pix[o+1] = byte(clamp32(col[1], 0, 1) * 255)
				img.Pix[o+2] = byte(clamp32(col[2], 0, 1) * 255)
				img.Pix[o+3] = 255
			}
		}
	}
}

func sampleTexBilinear(tex *model3d.TextureData, u, v float32) [4]float32 {
	return sampleTexBilinearMode(tex, u, v, false)
}

func sampleTexBilinearClamp(tex *model3d.TextureData, u, v float32) [4]float32 {
	return sampleTexBilinearMode(tex, u, v, true)
}

func sampleTexBilinearMode(tex *model3d.TextureData, u, v float32, clamp bool) [4]float32 {
	if tex == nil || tex.Width <= 0 || tex.Height <= 0 || len(tex.Pix) < tex.Width*tex.Height*4 {
		return [4]float32{1, 1, 1, 1}
	}
	if clamp {
		u = clamp32(u, 0, 1)
		v = clamp32(v, 0, 1)
	} else {
		u = u - float32(math.Floor(float64(u)))
		v = v - float32(math.Floor(float64(v)))
	}
	fx := u*float32(tex.Width) - 0.5
	fy := v*float32(tex.Height) - 0.5
	x0 := int(math.Floor(float64(fx)))
	y0 := int(math.Floor(float64(fy)))
	tx := fx - float32(x0)
	ty := fy - float32(y0)
	var x1, y1 int
	if clamp {
		x0 = clampInt(x0, 0, tex.Width-1)
		y0 = clampInt(y0, 0, tex.Height-1)
		x1 = clampInt(x0+1, 0, tex.Width-1)
		y1 = clampInt(y0+1, 0, tex.Height-1)
	} else {
		x0 = ((x0 % tex.Width) + tex.Width) % tex.Width
		y0 = ((y0 % tex.Height) + tex.Height) % tex.Height
		x1 = (x0 + 1) % tex.Width
		y1 = (y0 + 1) % tex.Height
	}

	read := func(x, y int) [4]float32 {
		o := (y*tex.Width + x) * 4
		return [4]float32{
			float32(tex.Pix[o]) / 255.0,
			float32(tex.Pix[o+1]) / 255.0,
			float32(tex.Pix[o+2]) / 255.0,
			float32(tex.Pix[o+3]) / 255.0,
		}
	}
	c00, c10, c01, c11 := read(x0, y0), read(x1, y0), read(x0, y1), read(x1, y1)
	var out [4]float32
	for k := 0; k < 4; k++ {
		top := c00[k]*(1-tx) + c10[k]*tx
		bot := c01[k]*(1-tx) + c11[k]*tx
		out[k] = top*(1-ty) + bot*ty
	}
	return out
}

func shadeSoftwarePixel(
	m *model3d.MaterialData,
	wpos, N [3]float32,
	uv, uv1 [2]float32,
	vcol [4]float32,
	eye, camTarget [3]float32,
	frontFace bool,
	dark bool,
) ([3]float32, float32, bool) {
	if !frontFace {
		N = [3]float32{-N[0], -N[1], -N[2]}
	}
	if m == nil {
		m = &model3d.MaterialData{TintColor: [3]float32{0.8, 0.8, 0.8}, Opacity: 1}
	}

	normUV := uv
	if m.ShaderKind == model3d.ShaderHair {
		normUV = uv1
	}

	diffS := [4]float32{1, 1, 1, 1}
	if m.DiffuseTex != nil {
		diffS = sampleTexBilinear(m.DiffuseTex, uv[0], uv[1])
	}
	normS := [4]float32{0.5, 0.5, 1, 1}
	if m.NormalTex != nil {
		normS = sampleTexBilinear(m.NormalTex, normUV[0], normUV[1])
	}
	maskS := [4]float32{1, 0.5, 0.5, 1}
	if m.MaskTex != nil {
		maskS = sampleTexBilinear(m.MaskTex, uv[0], uv[1])
	}
	idxS := [4]float32{0, 0, 0, 1}
	if m.IndexTex != nil {
		idxS = sampleTexBilinear(m.IndexTex, uv[0], uv[1])
	}

	if m.ShaderKind == model3d.ShaderOcclusion {
		occ := clamp32(normS[3]*vcol[3]*0.70, 0, 1)
		if occ <= 0.005 {
			return [3]float32{}, 0, false
		}
		return [3]float32{
			lerp32(1.0, 0.58, occ),
			lerp32(1.0, 0.45, occ),
			lerp32(1.0, 0.42, occ),
		}, 1.0, true
	}

	alpha := m.Opacity
	if m.ShaderKind == model3d.ShaderHair {
		if m.NormalTex != nil {
			alpha = clamp32(normS[3]+m.AlphaOffset, 0, 1)
		} else if m.DiffuseTex != nil {
			alpha = diffS[3]
		}
		if m.HairPass == 1 {
			if alpha < m.AlphaThreshold {
				return [3]float32{}, 0, false
			}
			alpha = 1.0
		} else if m.HairPass == 2 {
			if alpha < m.AlphaThreshold {
				return [3]float32{}, 0, false
			}
			alpha = clamp32((alpha-m.AlphaThreshold)/0.65, 0, 1)
		}
	} else if m.ShaderKind == model3d.ShaderTattoo {
		alpha *= normS[3] * vcol[3]
		if alpha < m.AlphaThreshold {
			return [3]float32{}, 0, false
		}
	} else if m.ShaderKind == model3d.ShaderTransparent && m.DiffuseTex == nil && m.NormalTex != nil {
		alpha *= normS[3]
	} else if m.DiffuseTex != nil && !m.HasColorTable {
		alpha *= diffS[3]
	} else if m.NormalTex != nil && m.IsDawntrail && m.IndexTex != nil {
		if m.AlphaTest {
			alpha *= normS[2]
		} else if m.ShaderKind == model3d.ShaderStandard && normS[2] < 0.25 {
			return [3]float32{}, 0, false
		}
	}
	if m.ShaderKind != model3d.ShaderHair && m.ShaderKind != model3d.ShaderTattoo && m.AlphaTest && alpha < m.AlphaThreshold {
		return [3]float32{}, 0, false
	}

	albedo := [3]float32{0.78, 0.78, 0.78}
	emissive := m.EmissiveFactor
	roughness := float32(0.65)
	metalness := float32(0.0)
	specScale := float32(0.50)
	ao := float32(1.0)

	if m.HasColorTable && m.ColorTableRows >= 16 {
		var ctSpecMask float32 = 1.0
		if m.IsDawntrail && m.IndexTex != nil && m.ColorTableRows >= 32 {
			rA := clampInt(int(math.Floor(float64(idxS[0]*15.0+0.5)))*2, 0, 30)
			rB := min(rA+1, 31)
			b := clamp32(idxS[1], 0, 1)
			aRow, bRow := m.ColorTable[rA], m.ColorTable[rB]
			for k := 0; k < 3; k++ {
				albedo[k] = lerp32(aRow.DiffuseColor[k], bRow.DiffuseColor[k], b)
				emissive[k] += lerp32(aRow.EmissiveColor[k], bRow.EmissiveColor[k], b)
			}
			roughness = clamp32(lerp32(aRow.Roughness, bRow.Roughness, b), 0.14, 0.95)
			metalness = clamp32(lerp32(aRow.Metalness, bRow.Metalness, b), 0, 1)
			ctSpecMask = clamp32(lerp32(aRow.SpecularMask, bRow.SpecularMask, b), 0, 1)
		} else {
			srcIdx := normS[3]
			if m.IndexTex != nil {
				srcIdx = idxS[0]
			}
			row := clampInt(int(math.Floor(float64(srcIdx*15.0+0.5))), 0, m.ColorTableRows-1)
			ct := m.ColorTable[row]
			albedo = ct.DiffuseColor
			for k := 0; k < 3; k++ {
				emissive[k] += ct.EmissiveColor[k]
			}
			roughness = clamp32(ct.Roughness, 0.22, 0.95)
			metalness = clamp32(ct.Metalness, 0, 1)
			ctSpecMask = clamp32(ct.SpecularMask, 0, 1)
		}
		if m.DiffuseTex != nil {
			albedo[0] *= diffS[0] * diffS[0]
			albedo[1] *= diffS[1] * diffS[1]
			albedo[2] *= diffS[2] * diffS[2]
		}
		if m.IsLegacyShader || !m.IsDawntrail {
			specScale = lerp32(0.18, 0.85, ctSpecMask)
			if m.MaskTex != nil && m.MaskIsSpecular {
				sMap := clamp32(maskS[0]*0.30+maskS[1]*0.59+maskS[2]*0.11, 0, 1)
				specScale *= sMap
				roughness = clamp32(lerp32(max(roughness, 0.76), roughness, clamp32(sMap*1.6, 0, 1)), 0.24, 0.95)
				metalness *= clamp32(sMap*1.4, 0, 1)
			} else if m.MaskTex != nil {
				ao = lerp32(0.56, 1.0, maskS[1])
				specScale *= lerp32(0.25, 1.0, maskS[0])
			}
		} else if m.MaskTex != nil {
			if m.MaskIsSpecular {
				sMap := clamp32(maskS[0]*0.30+maskS[1]*0.59+maskS[2]*0.11, 0, 1)
				specScale = sMap
			} else {
				ao = lerp32(0.52, 1.0, min(maskS[0], maskS[2]))
				roughness = clamp32(roughness*lerp32(0.72, 1.45, maskS[1]), 0.14, 0.96)
				specScale = lerp32(0.35, 0.95, maskS[0])
			}
		}
	} else {
		linDiff := [3]float32{diffS[0] * diffS[0], diffS[1] * diffS[1], diffS[2] * diffS[2]}
		albedo = [3]float32{linDiff[0] * m.TintColor[0], linDiff[1] * m.TintColor[1], linDiff[2] * m.TintColor[2]}
		if m.ShaderKind == model3d.ShaderHair {
			hi := clamp32((normS[2]-0.015)*1.015228, 0, 1)
			strand := float32(0.75)
			if m.MaskTex != nil {
				strand = maskS[3] * maskS[3]
				ao = lerp32(0.58, 1.0, maskS[0])
			}
			for k := 0; k < 3; k++ {
				df := max(m.DiffuseFactor[k]*m.DiffuseFactor[k], 0.65)
				albedo[k] = lerp32(m.TintColor[k], m.SecondaryColor[k], hi) * strand * df
			}
			roughness = 0.46
			specScale = 0.44
		} else if m.ShaderKind == model3d.ShaderSkin {
			skinInf := float32(1.0)
			if m.NormalTex != nil {
				skinInf = normS[2]
			}
			lipMask := clamp32(normS[3]*m.LipColor[3], 0, 1)
			for k := 0; k < 3; k++ {
				albedo[k] = linDiff[k] * lerp32(1.0, m.TintColor[k], skinInf)
				albedo[k] = lerp32(albedo[k], linDiff[k]*m.LipColor[k], lipMask)
			}
			if m.DecalTex != nil && uv1[0] >= 0 && uv1[0] <= 1 && uv1[1] >= 0 && uv1[1] <= 1 {
				// FF14 面妆贴图（BC4/L8）仅 R 通道存放覆盖度遮罩，Alpha 恒为 1.0
				decS := sampleTexBilinearClamp(m.DecalTex, uv1[0], uv1[1])
				decA := clamp32(decS[0]*m.DecalColor[3]*vcol[3], 0, 1)
				for k := 0; k < 3; k++ {
					albedo[k] = lerp32(albedo[k], m.DecalColor[k], decA)
				}
			}
			roughness = 0.72
			metalness = 0
			specScale = 0.28
			if m.MaskTex != nil {
				ao = lerp32(0.68, 1.0, clamp32(maskS[0]*vcol[2], 0, 1))
			}
		} else if m.ShaderKind == model3d.ShaderIris {
			irisMask := maskS[2]
			if m.MaskTex == nil {
				dx, dy := uv[0]-0.5, uv[1]-0.5
				irisMask = clamp32(1.0-float32(math.Sqrt(float64(dx*dx+dy*dy)))*4.2, 0, 1)
			}
			eyeW := vcol[0] + vcol[1]
			for k := 0; k < 3; k++ {
				tint := m.TintColor[k]
				if eyeW > 0.01 {
					tint = (m.LeftEyeColor[k]*vcol[0] + m.TintColor[k]*vcol[1]) / eyeW
				}
				sclera := linDiff[k] * m.WhiteEyeColor[k] * lerp32(1.0, m.OptionColor[k], 0.14)
				irisC := linDiff[k] * tint * 1.48
				albedo[k] = lerp32(sclera, irisC, irisMask)
			}
			roughness = 0.06
			specScale = 1.0
		} else if m.ShaderKind == model3d.ShaderTattoo {
			tb := float32(0)
			if m.NormalTex != nil {
				tb = normS[2]
			}
			for k := 0; k < 3; k++ {
				albedo[k] = lerp32(vcol[k]*vcol[k], m.OptionColor[k], tb)
			}
			roughness = 0.65
			specScale = 0.36
		} else if m.MaskTex != nil && m.MaskIsSpecular {
			sMap := clamp32(maskS[0]*0.30+maskS[1]*0.59+maskS[2]*0.11, 0, 1)
			specScale = sMap
			roughness = lerp32(0.84, 0.36, sMap)
		}
	}

	if m.ShaderKind != model3d.ShaderSkin && m.ShaderKind != model3d.ShaderHair && m.ShaderKind != model3d.ShaderTattoo {
		ao *= lerp32(0.88, 1.0, clamp32(vcol[3], 0, 1))
	}
	V := norm3(sub3(eye, wpos))

	// 相机联动三点柔光箱布光
	camFwd := norm3(sub3(camTarget, eye))
	worldUp := [3]float32{0, 1, 0}
	if math.Abs(float64(camFwd[1])) > 0.96 {
		worldUp = [3]float32{0, 0, 1}
	}
	camRight := norm3(cross3(camFwd, worldUp))
	camUp := cross3(camRight, camFwd)
	camFront := [3]float32{-camFwd[0], -camFwd[1], -camFwd[2]}

	Lkey := norm3([3]float32{
		camFront[0]*0.72 + camRight[0]*0.46 + camUp[0]*0.52,
		camFront[1]*0.72 + camRight[1]*0.46 + camUp[1]*0.52,
		camFront[2]*0.72 + camRight[2]*0.46 + camUp[2]*0.52,
	})
	Lfill := norm3([3]float32{
		camFront[0]*0.60 - camRight[0]*0.74 + camUp[0]*0.28,
		camFront[1]*0.60 - camRight[1]*0.74 + camUp[1]*0.28,
		camFront[2]*0.60 - camRight[2]*0.74 + camUp[2]*0.28,
	})
	Lrim := norm3([3]float32{
		-camFront[0]*0.66 - camRight[0]*0.40 + camUp[0]*0.63,
		-camFront[1]*0.66 - camRight[1]*0.40 + camUp[1]*0.63,
		-camFront[2]*0.66 - camRight[2]*0.40 + camUp[2]*0.63,
	})

	wrap := float32(0.08)
	if m.ShaderKind == model3d.ShaderSkin {
		wrap = 0.42
	}

	ndKey := clamp32((dot3(N, Lkey)+wrap)/(1+wrap), 0, 1)
	ndFill := clamp32((dot3(N, Lfill)+wrap)/(1+wrap), 0, 1)
	ndRim := clamp32(dot3(N, Lrim), 0, 1)

	H := norm3([3]float32{V[0] + Lkey[0], V[1] + Lkey[1], V[2] + Lkey[2]})
	gloss := clamp32(1-roughness, 0, 1)
	specExp := lerp32(6, 72, gloss*gloss)
	specTerm := float32(math.Pow(float64(clamp32(dot3(N, H), 0, 1)), float64(specExp))) * gloss * gloss * specScale

	skyT := clamp32(N[1]*0.5+0.5, 0, 1)
	ambR := lerp32(0.46, 0.95, skyT) * ao * 0.58
	ambG := lerp32(0.46, 0.97, skyT) * ao * 0.58
	ambB := lerp32(0.50, 1.01, skyT) * ao * 0.58

	var hdr [3]float32
	lightRGB := [3]float32{
		ndKey*0.92 + ndFill*0.46 + ndRim*0.32 + ambR,
		ndKey*0.90 + ndFill*0.48 + ndRim*0.34 + ambG,
		ndKey*0.88 + ndFill*0.51 + ndRim*0.37 + ambB,
	}
	for k := 0; k < 3; k++ {
		specCol := lerp32(0.05, albedo[k], metalness)
		hdr[k] = (albedo[k]*lightRGB[k]*(1-metalness*0.45) + specCol*specTerm*1.1 + emissive[k]) * 1.04
	}
	// Khronos PBR Neutral 色调映射
	minC := min(hdr[0], min(hdr[1], hdr[2]))
	offset := float32(0.04)
	if minC < 0.08 {
		offset = minC - 6.25*minC*minC
	}
	for k := 0; k < 3; k++ {
		hdr[k] = max(hdr[k]-offset, 0)
	}
	peak := max(hdr[0], max(hdr[1], hdr[2]))
	const startComp = float32(0.76)
	if peak >= startComp {
		const d = float32(0.24)
		newPeak := 1.0 - d*d/(peak+d-startComp)
		scale := newPeak / max(peak, 1e-6)
		g := 1.0 - 1.0/(0.15*(peak-newPeak)+1.0)
		for k := 0; k < 3; k++ {
			hdr[k] = lerp32(hdr[k]*scale, newPeak, g)
		}
	}
	var out [3]float32
	for k := 0; k < 3; k++ {
		c := clamp32(hdr[k], 0, 1)
		if c <= 0.0031308 {
			out[k] = c * 12.92
		} else {
			out[k] = float32(1.055*math.Pow(float64(c), 1.0/2.4) - 0.055)
		}
	}
	return out, clamp32(alpha, 0, 1), true
}

func lerp32(a, b, t float32) float32 { return a + (b-a)*t }

func clamp32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smoothstep32(e0, e1, x float32) float32 {
	t := clamp32((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}
