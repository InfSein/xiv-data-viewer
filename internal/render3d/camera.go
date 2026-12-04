package render3d

import (
	"image"
	"math"

	"github.com/InfSein/xiv-explorer/internal/model3d"
)

// RenderOptions 控制单帧 3D 离屏渲染的分辨率与影棚明暗主题。
type RenderOptions struct {
	Width         int
	Height        int
	DarkTheme     bool
	TransparentBG bool
}

// Renderer 抽象 3D 场景离屏渲染器（Windows 优先 D3D11 GPU，失败或其他平台回退软件光栅化）。
type Renderer interface {
	Render(scene *model3d.Scene, cam OrbitCamera, opts RenderOptions) (*image.RGBA, error)
	ResetCache()
	Backend() string
	Close()
}

// NewRenderer 创建当前平台性能最优的 3D 离屏渲染器（Windows 上自动启用零 cgo Direct3D 11 硬件加速）。
func NewRenderer() Renderer {
	if r, err := newPlatformGPURenderer(); err == nil && r != nil {
		return r
	}
	return NewSoftwareRenderer()
}

// OrbitCamera 描述围绕模型中心旋转、缩放与平移的轨道相机。
type OrbitCamera struct {
	Target   [3]float32
	Yaw      float32 // 水平方位角（弧度），0 表示面向 +Z（角色正面）
	Pitch    float32 // 俯仰角（弧度），正值俯视，范围 [-1.42, 1.42]
	Distance float32
	FOVDeg   float32 // 垂直视场角（默认 35° 展品焦段，透视畸变小）
}

// DefaultCamera 返回默认构图参数的轨道相机。
func DefaultCamera() OrbitCamera {
	return OrbitCamera{
		Target:   [3]float32{0, 0.85, 0},
		Yaw:      0.32,
		Pitch:    0.12,
		Distance: 2.6,
		FOVDeg:   35,
	}
}

// FitScene 根据场景包围盒自动重置焦点与距离，使模型优雅居中且占画布高度约 78%。
func (c *OrbitCamera) FitScene(scene *model3d.Scene) {
	c.Yaw = 0.32
	c.Pitch = 0.12
	if c.FOVDeg <= 5 || c.FOVDeg >= 120 {
		c.FOVDeg = 35
	}
	if scene == nil {
		c.Target = [3]float32{0, 0.85, 0}
		c.Distance = 2.6
		return
	}
	c.Target = scene.Center
	halfFov := float64(c.FOVDeg) * 0.5 * math.Pi / 180.0
	rad := float64(scene.Radius)
	if rad < 0.05 {
		rad = 0.5
	}
	dist := rad / math.Sin(halfFov) * 1.06
	if dist < 0.25 {
		dist = 0.25
	}
	c.Distance = float32(dist)
}

// Rotate 按指针像素位移旋转轨道相机。
func (c *OrbitCamera) Rotate(dx, dy float32) {
	const sens = 0.0095
	c.Yaw -= dx * sens
	c.Pitch += dy * sens
	if c.Pitch > 1.42 {
		c.Pitch = 1.42
	}
	if c.Pitch < -1.42 {
		c.Pitch = -1.42
	}
}

// Pan 按屏幕空间像素位移平移相机焦点（与当前距离成比例）。
func (c *OrbitCamera) Pan(dx, dy float32, viewH float32) {
	if viewH < 1 {
		viewH = 360
	}
	fovRad := float64(c.FOVDeg) * math.Pi / 180.0
	worldPerPx := float32(2.0 * float64(c.Distance) * math.Tan(fovRad*0.5) / float64(viewH))
	eye := c.EyePos()
	fwd := norm3(sub3(c.Target, eye))
	right := norm3(cross3(fwd, [3]float32{0, 1, 0}))
	up := norm3(cross3(right, fwd))
	shiftX := -dx * worldPerPx
	shiftY := dy * worldPerPx
	c.Target[0] += right[0]*shiftX + up[0]*shiftY
	c.Target[1] += right[1]*shiftX + up[1]*shiftY
	c.Target[2] += right[2]*shiftX + up[2]*shiftY
}

// Zoom 按比例缩放相机与目标距离（factor < 1 放大，> 1 缩小）。
func (c *OrbitCamera) Zoom(factor float32, sceneRadius float32) {
	if factor <= 0 {
		return
	}
	minD := sceneRadius * 0.45
	if minD < 0.12 {
		minD = 0.12
	}
	maxD := sceneRadius * 12.0
	if maxD < 6.0 {
		maxD = 6.0
	}
	c.Distance *= factor
	if c.Distance < minD {
		c.Distance = minD
	}
	if c.Distance > maxD {
		c.Distance = maxD
	}
}

// EyePos 计算当前相机在世界空间中的位置（右手系，+Y 向上，+Z 朝前）。
func (c OrbitCamera) EyePos() [3]float32 {
	cp := float32(math.Cos(float64(c.Pitch)))
	sp := float32(math.Sin(float64(c.Pitch)))
	cy := float32(math.Cos(float64(c.Yaw)))
	sy := float32(math.Sin(float64(c.Yaw)))
	return [3]float32{
		c.Target[0] + c.Distance*cp*sy,
		c.Target[1] + c.Distance*sp,
		c.Target[2] + c.Distance*cp*cy,
	}
}

// Mat4 表示行优先 4×4 变换矩阵（与 HLSL row_major float4x4 及软件光栅化一致）。
type Mat4 [16]float32

func (m Mat4) Mul(b Mat4) Mat4 {
	var r Mat4
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			r[row*4+col] =
				m[row*4+0]*b[0*4+col] +
					m[row*4+1]*b[1*4+col] +
					m[row*4+2]*b[2*4+col] +
					m[row*4+3]*b[3*4+col]
		}
	}
	return r
}

func (m Mat4) MulVec4(v [4]float32) [4]float32 {
	return [4]float32{
		m[0]*v[0] + m[1]*v[1] + m[2]*v[2] + m[3]*v[3],
		m[4]*v[0] + m[5]*v[1] + m[6]*v[2] + m[7]*v[3],
		m[8]*v[0] + m[9]*v[1] + m[10]*v[2] + m[11]*v[3],
		m[12]*v[0] + m[13]*v[1] + m[14]*v[2] + m[15]*v[3],
	}
}

// Transpose 返回矩阵转置（供 HLSL 默认列优先矩阵直接传入）。
func (m Mat4) Transpose() Mat4 {
	return Mat4{
		m[0], m[4], m[8], m[12],
		m[1], m[5], m[9], m[13],
		m[2], m[6], m[10], m[14],
		m[3], m[7], m[11], m[15],
	}
}

// LookAtRH 构建右手坐标系视图矩阵（+Y 向上）。
func LookAtRH(eye, target, up [3]float32) Mat4 {
	z := norm3(sub3(eye, target))
	x := norm3(cross3(up, z))
	y := cross3(z, x)
	return Mat4{
		x[0], x[1], x[2], -dot3(x, eye),
		y[0], y[1], y[2], -dot3(y, eye),
		z[0], z[1], z[2], -dot3(z, eye),
		0, 0, 0, 1,
	}
}

// PerspectiveRHZO 构建右手坐标系、深度范围 [0, 1] 的透视投影矩阵（Direct3D 规范）。
func PerspectiveRHZO(fovDeg, aspect, nearZ, farZ float32) Mat4 {
	if aspect < 0.01 {
		aspect = 1
	}
	f := float32(1.0 / math.Tan(float64(fovDeg)*0.5*math.Pi/180.0))
	invRange := 1.0 / (nearZ - farZ)
	return Mat4{
		f / aspect, 0, 0, 0,
		0, f, 0, 0,
		0, 0, farZ * invRange, nearZ * farZ * invRange,
		0, 0, -1, 0,
	}
}

// OrthoRHZO 生成右手坐标系（-Z 朝前）零到一深度区间 [0, 1] 的正交投影矩阵（供定向自阴影贴图使用）。
func OrthoRHZO(left, right, bottom, top, nearZ, farZ float32) Mat4 {
	rl := right - left
	if math.Abs(float64(rl)) < 1e-6 {
		rl = 1
	}
	tb := top - bottom
	if math.Abs(float64(tb)) < 1e-6 {
		tb = 1
	}
	fn := farZ - nearZ
	if math.Abs(float64(fn)) < 1e-6 {
		fn = 1
	}
	return Mat4{
		2.0 / rl, 0, 0, -(right + left) / rl,
		0, 2.0 / tb, 0, -(top + bottom) / tb,
		0, 0, -1.0 / fn, -nearZ / fn,
		0, 0, 0, 1,
	}
}

// ViewProj 计算给定宽高下的 View、Proj 与 ViewProj 组合矩阵。
func (c OrbitCamera) ViewProj(w, h int, sceneRadius float32) (view, proj, vp Mat4) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	fov := c.FOVDeg
	if fov <= 5 || fov >= 120 {
		fov = 35
	}
	nearZ := sceneRadius * 0.02
	if nearZ < 0.02 {
		nearZ = 0.02
	}
	farZ := c.Distance + sceneRadius*8 + 20
	if farZ < nearZ+10 {
		farZ = nearZ + 10
	}
	view = LookAtRH(c.EyePos(), c.Target, [3]float32{0, 1, 0})
	proj = PerspectiveRHZO(fov, float32(w)/float32(h), nearZ, farZ)
	vp = proj.Mul(view)
	return
}

func sub3(a, b [3]float32) [3]float32 {
	return [3]float32{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func dot3(a, b [3]float32) float32 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func cross3(a, b [3]float32) [3]float32 {
	return [3]float32{
		a[1]*b[2] - a[2]*b[1],
		a[2]*b[0] - a[0]*b[2],
		a[0]*b[1] - a[1]*b[0],
	}
}

func norm3(v [3]float32) [3]float32 {
	l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
	if l < 1e-6 {
		return [3]float32{0, 1, 0}
	}
	inv := 1 / l
	return [3]float32{v[0] * inv, v[1] * inv, v[2] * inv}
}
