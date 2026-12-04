//go:build windows

package render3d

import (
	_ "embed"
	"fmt"
	"image"
	"math"
	"sort"
	"sync"
	"syscall"
	"unsafe"

	"github.com/InfSein/xiv-explorer/internal/model3d"
	"golang.org/x/sys/windows"
)

//go:embed pbr_shader.hlsl
var pbrShaderSource string

var (
	d3d11Once       sync.Once
	procD3D11Create *windows.LazyProc
	procD3DCompile  *windows.LazyProc
)

func initD3D11Procs() {
	d3d11Once.Do(func() {
		sysDir, err := windows.GetSystemDirectory()
		if err != nil {
			sysDir = `C:\Windows\System32`
		}
		d3d11DLL := windows.NewLazyDLL(sysDir + `\d3d11.dll`)
		procD3D11Create = d3d11DLL.NewProc("D3D11CreateDevice")
		compDLL := windows.NewLazyDLL(sysDir + `\d3dcompiler_47.dll`)
		procD3DCompile = compDLL.NewProc("D3DCompile")
	})
}

// D3D11 COM vtable 索引（Windows SDK d3d11.h）。
const (
	comRelease = 2

	// ID3D11Device
	devCreateBuffer             = 3
	devCreateTexture2D          = 5
	devCreateShaderResourceView = 7
	devCreateRenderTargetView   = 9
	devCreateDepthStencilView   = 10
	devCreateInputLayout        = 11
	devCreateVertexShader       = 12
	devCreatePixelShader        = 15
	devCreateBlendState         = 20
	devCreateDepthStencilState  = 21
	devCreateRasterizerState    = 22
	devCreateSamplerState       = 23

	// ID3D11DeviceContext
	ctxVSSetConstantBuffers   = 7
	ctxPSSetShaderResources   = 8
	ctxPSSetShader            = 9
	ctxPSSetSamplers          = 10
	ctxVSSetShader            = 11
	ctxDrawIndexed            = 12
	ctxDraw                   = 13
	ctxMap                    = 14
	ctxUnmap                  = 15
	ctxPSSetConstantBuffers   = 16
	ctxIASetInputLayout       = 17
	ctxIASetVertexBuffers     = 18
	ctxIASetIndexBuffer       = 19
	ctxIASetPrimitiveTopology = 24
	ctxOMSetRenderTargets     = 33
	ctxOMSetBlendState        = 35
	ctxOMSetDepthStencilState = 36
	ctxRSSetState             = 43
	ctxRSSetViewports         = 44
	ctxCopyResource           = 47
	ctxUpdateSubresource      = 48
	ctxClearRenderTargetView  = 50
	ctxClearDepthStencilView  = 53
	ctxGenerateMips           = 54
	ctxResolveSubresource     = 57
	ctxFlush                  = 111

	// ID3DBlob
	blobGetBufferPointer = 3
	blobGetBufferSize    = 4
)

// DXGI / D3D11 常量定义。
const (
	d3dDriverTypeHardware = 1
	d3dDriverTypeWarp     = 5
	d3dFeatureLevel11_0   = 0xb000
	d3d11SDKVersion       = 7

	dxgiFormatR32G32B32A32Float = 2
	dxgiFormatR32G32B32Float    = 6
	dxgiFormatR16G16B16A16Float = 10
	dxgiFormatR32G32Float       = 16
	dxgiFormatR8G8B8A8Unorm     = 28
	dxgiFormatR32Typeless       = 39
	dxgiFormatD32Float          = 40
	dxgiFormatR32Float          = 41
	dxgiFormatR32Uint           = 42
	dxgiFormatD24UnormS8Uint    = 45

	d3d11UsageDefault = 0
	d3d11UsageDynamic = 2
	d3d11UsageStaging = 3

	d3d11BindVertexBuffer   = 0x01
	d3d11BindIndexBuffer    = 0x02
	d3d11BindConstantBuffer = 0x04
	d3d11BindShaderResource = 0x08
	d3d11BindRenderTarget   = 0x20
	d3d11BindDepthStencil   = 0x40

	d3d11ResourceMiscGenerateMips = 0x1

	d3d11CPUAccessWrite  = 0x10000
	d3d11CPUAccessRead   = 0x20000
	d3d11MapRead         = 1
	d3d11MapWriteDiscard = 4

	d3d11PrimitiveTopologyTriangleList = 4
	d3d11ClearDepth                    = 0x01
	d3d11ClearStencil                  = 0x02

	d3d11FillSolid = 3
	d3d11CullNone  = 1
	d3d11CullBack  = 3

	d3d11ComparisonLess      = 2
	d3d11ComparisonLessEqual = 4
	d3d11ComparisonAlways    = 8

	d3d11FilterMinMagMipLinear                = 0x15
	d3d11FilterAnisotropic                    = 0x55
	d3d11FilterComparisonMinMagLinearMipPoint = 0x94
	d3d11TextureAddressWrap                   = 1
	d3d11TextureAddressClamp                  = 3
	d3d11TextureAddressBorder                 = 4

	shadowMapSize = 1024
)

type d3dBufferDesc struct {
	ByteWidth           uint32
	Usage               uint32
	BindFlags           uint32
	CPUAccessFlags      uint32
	MiscFlags           uint32
	StructureByteStride uint32
}

type d3dSubresourceData struct {
	SysMem           uintptr
	SysMemPitch      uint32
	SysMemSlicePitch uint32
}

type d3dTexture2DDesc struct {
	Width          uint32
	Height         uint32
	MipLevels      uint32
	ArraySize      uint32
	Format         uint32
	SampleCount    uint32
	SampleQuality  uint32
	Usage          uint32
	BindFlags      uint32
	CPUAccessFlags uint32
	MiscFlags      uint32
}

type d3dInputElementDesc struct {
	SemanticName         uintptr
	SemanticIndex        uint32
	Format               uint32
	InputSlot            uint32
	AlignedByteOffset    uint32
	InputSlotClass       uint32
	InstanceDataStepRate uint32
}

type d3dRasterizerDesc struct {
	FillMode              uint32
	CullMode              uint32
	FrontCounterClockwise int32
	DepthBias             int32
	DepthBiasClamp        float32
	SlopeScaledDepthBias  float32
	DepthClipEnable       int32
	ScissorEnable         int32
	MultisampleEnable     int32
	AntialiasedLineEnable int32
}

type d3dDepthStencilOpDesc struct {
	StencilFailOp      uint32
	StencilDepthFailOp uint32
	StencilPassOp      uint32
	StencilFunc        uint32
}

type d3dDepthStencilDesc struct {
	DepthEnable      int32
	DepthWriteMask   uint32
	DepthFunc        uint32
	StencilEnable    int32
	StencilReadMask  uint8
	StencilWriteMask uint8
	_                [2]byte
	FrontFace        d3dDepthStencilOpDesc
	BackFace         d3dDepthStencilOpDesc
}

type d3dRenderTargetBlendDesc struct {
	BlendEnable           int32
	SrcBlend              uint32
	DestBlend             uint32
	BlendOp               uint32
	SrcBlendAlpha         uint32
	DestBlendAlpha        uint32
	BlendOpAlpha          uint32
	RenderTargetWriteMask uint8
	_                     [3]byte
}

type d3dBlendDesc struct {
	AlphaToCoverageEnable  int32
	IndependentBlendEnable int32
	RenderTarget           [8]d3dRenderTargetBlendDesc
}

type d3dSamplerDesc struct {
	Filter         uint32
	AddressU       uint32
	AddressV       uint32
	AddressW       uint32
	MipLODBias     float32
	MaxAnisotropy  uint32
	ComparisonFunc uint32
	BorderColor    [4]float32
	MinLOD         float32
	MaxLOD         float32
}

type d3dViewport struct {
	TopLeftX float32
	TopLeftY float32
	Width    float32
	Height   float32
	MinDepth float32
	MaxDepth float32
}

type d3dMappedSubresource struct {
	Data       uintptr
	RowPitch   uint32
	DepthPitch uint32
}

type d3dDepthStencilViewDesc struct {
	Format        uint32
	ViewDimension uint32 // 3 = D3D11_DSV_DIMENSION_TEXTURE2D
	Flags         uint32
	MipSlice      uint32
}

type d3dShaderResourceViewDesc struct {
	Format        uint32
	ViewDimension uint32    // 4 = D3D11_SRV_DIMENSION_TEXTURE2D
	Params        [4]uint32 // Texture2D: MostDetailedMip, MipLevels
}

// FrameCB 与 pbr_shader.hlsl register(b0) 字节对齐。
type gpuFrameCB struct {
	ViewProj      [16]float32
	LightViewProj [16]float32
	CameraPos     [4]float32
	CamTarget     [4]float32
	BoundsInfo    [4]float32
	Viewport      [4]float32
	ShadowInfo    [4]float32
	LightDir      [4]float32
}

// MaterialCB 与 pbr_shader.hlsl register(b1) 字节对齐。
type gpuMaterialCB struct {
	MatFlags       [4]float32
	TexFlags       [4]float32
	ExtraTexFlags  [4]float32
	TintColor      [4]float32
	SecondaryColor [4]float32
	DiffuseFactor  [4]float32
	EmissiveFlags  [4]float32
	LipColor       [4]float32
	WhiteEyeColor  [4]float32
	LeftEyeColor   [4]float32
	DecalColor     [4]float32
	OptionColor    [4]float32
	ColorTable     [96][4]float32
}

type triDistItem struct {
	triIdx int
	distSq float32
}

type gpuMeshCache struct {
	vb            uintptr
	ib            uintptr
	indexCount    uint32
	mat           *model3d.MaterialData
	matCBData     gpuMaterialCB
	needsSort     bool
	origIndices   []uint32
	sortedIndices []uint32
	triCentroids  [][3]float32
	sortScratch   []triDistItem
	lastSortEye   [3]float32
	hasSorted     bool
}

type gpuTexEntry struct {
	tex    uintptr
	srv    uintptr
	path   string
	width  int
	height int
	pixPtr uintptr // 仅当 tex.ID == 0 时用于区分手写测试贴图
}

// D3D11Renderer 提供纯 Go 零 cgo 的 Direct3D 11 HDR MSAA + 自阴影离屏 PBR 硬件渲染。
type D3D11Renderer struct {
	mu      sync.Mutex
	device  uintptr
	ctx     uintptr
	backend string

	// 管线状态对象
	bgVS, bgPS                     uintptr
	groundShadowVS, groundShadowPS uintptr
	shadowVS, shadowPS             uintptr
	meshVS, meshPS                 uintptr
	tonemapVS, tonemapPS           uintptr
	inputLayout                    uintptr
	rsCullBack                     uintptr
	rsCullNone                     uintptr
	rsOverlayBack                  uintptr
	rsOverlayNone                  uintptr
	rsShadow                       uintptr
	dsOpaque                       uintptr
	dsTransparent                  uintptr
	dsDisabled                     uintptr
	blendOpaque                    uintptr
	blendAlpha                     uintptr
	blendMultiply                  uintptr
	samplerLinear                  uintptr
	samplerShadow                  uintptr
	samplerClamp                   uintptr
	frameCB                        uintptr
	materialCB                     uintptr
	dummyWhiteTex                  uintptr
	dummyWhiteSRV                  uintptr

	// 1024x1024 定向自阴影贴图
	shadowMapTex uintptr
	shadowDSV    uintptr
	shadowSRV    uintptr

	// 离屏线性 HDR MSAA + Tonemap 目标与读回缓冲
	rtW, rtH      int
	msaaSamples   uint32
	msaaColor     uintptr
	msaaRTV       uintptr
	msaaDepth     uintptr
	msaaDSV       uintptr
	hdrResolveTex uintptr
	hdrResolveSRV uintptr
	ldrTex        uintptr
	ldrRTV        uintptr
	stagingTex    uintptr
	outImg        *image.RGBA

	// 当前绑定场景的 GPU 几何缓存与贴图 SRV LRU
	cachedScene *model3d.Scene
	cachedMesh  []gpuMeshCache
	texOrder    []uint64
	texCache    map[uint64]gpuTexEntry
}

func ptrOf(a uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&a)) }

//go:uintptrescapes
func comCall(obj uintptr, method int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(ptrOf(obj))
	fn := *(*uintptr)(unsafe.Add(ptrOf(vtbl), method*int(unsafe.Sizeof(uintptr(0)))))
	var a [16]uintptr
	a[0] = obj
	n := copy(a[1:], args)
	r, _, _ := syscall.SyscallN(fn, a[:n+1]...)
	return r
}

func comFree(p *uintptr) {
	if p != nil && *p != 0 {
		comCall(*p, comRelease)
		*p = 0
	}
}

func hrFailed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

func newPlatformGPURenderer() (Renderer, error) {
	return NewD3D11Renderer()
}

// NewD3D11Renderer 初始化纯 Go Direct3D 11 离屏 3D 渲染器。
func NewD3D11Renderer() (*D3D11Renderer, error) {
	initD3D11Procs()
	if err := procD3D11Create.Find(); err != nil {
		return nil, fmt.Errorf("未找到 d3d11.dll: %w", err)
	}
	if err := procD3DCompile.Find(); err != nil {
		return nil, fmt.Errorf("未找到 d3dcompiler_47.dll: %w", err)
	}

	r := &D3D11Renderer{
		msaaSamples: 8,
		texCache:    make(map[uint64]gpuTexEntry, 128),
	}

	featureLevels := [1]uint32{d3dFeatureLevel11_0}
	var gotLevel uint32

	// 优先硬件 GPU，失败再尝试 WARP 软光栅加速设备
	createDev := func(driverType uint32) error {
		hr, _, _ := procD3D11Create.Call(
			0,
			uintptr(driverType),
			0,
			0,
			uintptr(unsafe.Pointer(&featureLevels[0])),
			1,
			d3d11SDKVersion,
			uintptr(unsafe.Pointer(&r.device)),
			uintptr(unsafe.Pointer(&gotLevel)),
			uintptr(unsafe.Pointer(&r.ctx)),
		)
		if hrFailed(hr) || r.device == 0 || r.ctx == 0 {
			return fmt.Errorf("D3D11CreateDevice 失败: 0x%x", uint32(hr))
		}
		return nil
	}

	if err := createDev(d3dDriverTypeHardware); err == nil {
		r.backend = "d3d11-hw"
	} else if err := createDev(d3dDriverTypeWarp); err == nil {
		r.backend = "d3d11-warp"
		r.msaaSamples = 1
	} else {
		return nil, err
	}

	if err := r.initPipeline(); err != nil {
		r.Close()
		return nil, err
	}
	return r, nil
}

func compileHLSL(source, entry, target string) ([]byte, error) {
	src := []byte(source)
	name, _ := syscall.BytePtrFromString("pbr_shader.hlsl")
	e, _ := syscall.BytePtrFromString(entry)
	t, _ := syscall.BytePtrFromString(target)
	const flags = 1 << 15 // D3DCOMPILE_OPTIMIZATION_LEVEL3
	var blob, errBlob uintptr
	hr, _, _ := procD3DCompile.Call(
		uintptr(unsafe.Pointer(&src[0])),
		uintptr(len(src)),
		uintptr(unsafe.Pointer(name)),
		0, 0,
		uintptr(unsafe.Pointer(e)),
		uintptr(unsafe.Pointer(t)),
		flags, 0,
		uintptr(unsafe.Pointer(&blob)),
		uintptr(unsafe.Pointer(&errBlob)),
	)
	if errBlob != 0 {
		defer comFree(&errBlob)
	}
	if hrFailed(hr) || blob == 0 {
		msg := fmt.Sprintf("hr=0x%x", uint32(hr))
		if errBlob != 0 {
			p := comCall(errBlob, blobGetBufferPointer)
			n := comCall(errBlob, blobGetBufferSize)
			msg = string(unsafe.Slice((*byte)(ptrOf(p)), n))
		}
		return nil, fmt.Errorf("编译 HLSL %s (%s) 失败: %s", entry, target, msg)
	}
	defer comFree(&blob)
	p := comCall(blob, blobGetBufferPointer)
	n := comCall(blob, blobGetBufferSize)
	return append([]byte(nil), unsafe.Slice((*byte)(ptrOf(p)), n)...), nil
}

func (r *D3D11Renderer) initPipeline() error {
	if unsafe.Sizeof(model3d.Vertex{}) != 88 {
		return fmt.Errorf("Vertex 结构体大小异常: %d != 88", unsafe.Sizeof(model3d.Vertex{}))
	}

	// 编译 5 组 HLSL 5.0 着色器：影棚背景、脚底接触阴影、方向阴影深度、主 PBR、HDR->sRGB 色调映射
	bgVSCode, err := compileHLSL(pbrShaderSource, "bg_vs", "vs_5_0")
	if err != nil {
		return err
	}
	bgPSCode, err := compileHLSL(pbrShaderSource, "bg_ps", "ps_5_0")
	if err != nil {
		return err
	}
	gsVSCode, err := compileHLSL(pbrShaderSource, "ground_shadow_vs", "vs_5_0")
	if err != nil {
		return err
	}
	gsPSCode, err := compileHLSL(pbrShaderSource, "ground_shadow_ps", "ps_5_0")
	if err != nil {
		return err
	}
	shVSCode, err := compileHLSL(pbrShaderSource, "shadow_vs", "vs_5_0")
	if err != nil {
		return err
	}
	shPSCode, err := compileHLSL(pbrShaderSource, "shadow_ps", "ps_5_0")
	if err != nil {
		return err
	}
	meshVSCode, err := compileHLSL(pbrShaderSource, "mesh_vs", "vs_5_0")
	if err != nil {
		return err
	}
	meshPSCode, err := compileHLSL(pbrShaderSource, "mesh_ps", "ps_5_0")
	if err != nil {
		return err
	}
	tmVSCode, err := compileHLSL(pbrShaderSource, "tonemap_vs", "vs_5_0")
	if err != nil {
		return err
	}
	tmPSCode, err := compileHLSL(pbrShaderSource, "tonemap_ps", "ps_5_0")
	if err != nil {
		return err
	}

	createVS := func(code []byte, dst *uintptr) error {
		hr := comCall(r.device, devCreateVertexShader, uintptr(unsafe.Pointer(&code[0])), uintptr(len(code)), 0, uintptr(unsafe.Pointer(dst)))
		if hrFailed(hr) {
			return fmt.Errorf("CreateVertexShader 失败: 0x%x", uint32(hr))
		}
		return nil
	}
	createPS := func(code []byte, dst *uintptr) error {
		hr := comCall(r.device, devCreatePixelShader, uintptr(unsafe.Pointer(&code[0])), uintptr(len(code)), 0, uintptr(unsafe.Pointer(dst)))
		if hrFailed(hr) {
			return fmt.Errorf("CreatePixelShader 失败: 0x%x", uint32(hr))
		}
		return nil
	}
	if err := createVS(bgVSCode, &r.bgVS); err != nil {
		return err
	}
	if err := createPS(bgPSCode, &r.bgPS); err != nil {
		return err
	}
	if err := createVS(gsVSCode, &r.groundShadowVS); err != nil {
		return err
	}
	if err := createPS(gsPSCode, &r.groundShadowPS); err != nil {
		return err
	}
	if err := createVS(shVSCode, &r.shadowVS); err != nil {
		return err
	}
	if err := createPS(shPSCode, &r.shadowPS); err != nil {
		return err
	}
	if err := createVS(meshVSCode, &r.meshVS); err != nil {
		return err
	}
	if err := createPS(meshPSCode, &r.meshPS); err != nil {
		return err
	}
	if err := createVS(tmVSCode, &r.tonemapVS); err != nil {
		return err
	}
	if err := createPS(tmPSCode, &r.tonemapPS); err != nil {
		return err
	}

	// 顶点输入布局（与 model3d.Vertex 88 字节结构体 7 字段逐字节对齐）
	semPos, _ := syscall.BytePtrFromString("POSITION")
	semNorm, _ := syscall.BytePtrFromString("NORMAL")
	semBinorm, _ := syscall.BytePtrFromString("BINORMAL")
	semTan, _ := syscall.BytePtrFromString("TANGENT")
	semUV, _ := syscall.BytePtrFromString("TEXCOORD")
	semCol, _ := syscall.BytePtrFromString("COLOR")
	elems := [7]d3dInputElementDesc{
		{SemanticName: uintptr(unsafe.Pointer(semPos)), Format: dxgiFormatR32G32B32Float, AlignedByteOffset: 0},
		{SemanticName: uintptr(unsafe.Pointer(semNorm)), Format: dxgiFormatR32G32B32Float, AlignedByteOffset: 12},
		{SemanticName: uintptr(unsafe.Pointer(semBinorm)), Format: dxgiFormatR32G32B32A32Float, AlignedByteOffset: 24},
		{SemanticName: uintptr(unsafe.Pointer(semTan)), Format: dxgiFormatR32G32B32A32Float, AlignedByteOffset: 40},
		{SemanticName: uintptr(unsafe.Pointer(semUV)), SemanticIndex: 0, Format: dxgiFormatR32G32Float, AlignedByteOffset: 56},
		{SemanticName: uintptr(unsafe.Pointer(semUV)), SemanticIndex: 1, Format: dxgiFormatR32G32Float, AlignedByteOffset: 64},
		{SemanticName: uintptr(unsafe.Pointer(semCol)), Format: dxgiFormatR32G32B32A32Float, AlignedByteOffset: 72},
	}
	if hr := comCall(r.device, devCreateInputLayout,
		uintptr(unsafe.Pointer(&elems[0])), 7,
		uintptr(unsafe.Pointer(&meshVSCode[0])), uintptr(len(meshVSCode)),
		uintptr(unsafe.Pointer(&r.inputLayout))); hrFailed(hr) {
		return fmt.Errorf("CreateInputLayout 失败: 0x%x", uint32(hr))
	}

	// 光栅化状态：常规单双面、轻偏移叠加层、阴影深度偏移
	rsBack := d3dRasterizerDesc{
		FillMode:              d3d11FillSolid,
		CullMode:              d3d11CullBack,
		FrontCounterClockwise: 1,
		DepthClipEnable:       1,
		MultisampleEnable:     1,
	}
	if hr := comCall(r.device, devCreateRasterizerState, uintptr(unsafe.Pointer(&rsBack)), uintptr(unsafe.Pointer(&r.rsCullBack))); hrFailed(hr) {
		return fmt.Errorf("CreateRasterizerState(back) 失败: 0x%x", uint32(hr))
	}
	rsNone := rsBack
	rsNone.CullMode = d3d11CullNone
	if hr := comCall(r.device, devCreateRasterizerState, uintptr(unsafe.Pointer(&rsNone)), uintptr(unsafe.Pointer(&r.rsCullNone))); hrFailed(hr) {
		return fmt.Errorf("CreateRasterizerState(none) 失败: 0x%x", uint32(hr))
	}
	rsOvBack := rsBack
	rsOvBack.DepthBias = -48
	rsOvBack.SlopeScaledDepthBias = -1.2
	if hr := comCall(r.device, devCreateRasterizerState, uintptr(unsafe.Pointer(&rsOvBack)), uintptr(unsafe.Pointer(&r.rsOverlayBack))); hrFailed(hr) {
		return fmt.Errorf("CreateRasterizerState(ovBack) 失败: 0x%x", uint32(hr))
	}
	rsOvNone := rsOvBack
	rsOvNone.CullMode = d3d11CullNone
	if hr := comCall(r.device, devCreateRasterizerState, uintptr(unsafe.Pointer(&rsOvNone)), uintptr(unsafe.Pointer(&r.rsOverlayNone))); hrFailed(hr) {
		return fmt.Errorf("CreateRasterizerState(ovNone) 失败: 0x%x", uint32(hr))
	}
	rsShad := d3dRasterizerDesc{
		FillMode:              d3d11FillSolid,
		CullMode:              d3d11CullNone,
		FrontCounterClockwise: 1,
		DepthBias:             1200,
		DepthBiasClamp:        0.015,
		SlopeScaledDepthBias:  1.8,
		DepthClipEnable:       1,
	}
	if hr := comCall(r.device, devCreateRasterizerState, uintptr(unsafe.Pointer(&rsShad)), uintptr(unsafe.Pointer(&r.rsShadow))); hrFailed(hr) {
		return fmt.Errorf("CreateRasterizerState(shadow) 失败: 0x%x", uint32(hr))
	}

	// 深度模板状态：不透明（读写）、半透明（只读不写）、背景/后处理（关闭）
	dsOpaque := d3dDepthStencilDesc{DepthEnable: 1, DepthWriteMask: 1, DepthFunc: d3d11ComparisonLessEqual}
	if hr := comCall(r.device, devCreateDepthStencilState, uintptr(unsafe.Pointer(&dsOpaque)), uintptr(unsafe.Pointer(&r.dsOpaque))); hrFailed(hr) {
		return fmt.Errorf("CreateDepthStencilState(opaque) 失败: 0x%x", uint32(hr))
	}
	dsTrans := d3dDepthStencilDesc{DepthEnable: 1, DepthWriteMask: 0, DepthFunc: d3d11ComparisonLess}
	if hr := comCall(r.device, devCreateDepthStencilState, uintptr(unsafe.Pointer(&dsTrans)), uintptr(unsafe.Pointer(&r.dsTransparent))); hrFailed(hr) {
		return fmt.Errorf("CreateDepthStencilState(trans) 失败: 0x%x", uint32(hr))
	}
	dsOff := d3dDepthStencilDesc{DepthEnable: 0, DepthWriteMask: 0, DepthFunc: d3d11ComparisonAlways}
	if hr := comCall(r.device, devCreateDepthStencilState, uintptr(unsafe.Pointer(&dsOff)), uintptr(unsafe.Pointer(&r.dsDisabled))); hrFailed(hr) {
		return fmt.Errorf("CreateDepthStencilState(off) 失败: 0x%x", uint32(hr))
	}

	// 混合状态：不透明、标准 Alpha 混合、正片叠底混合（保留目标 Alpha）
	var bOpaque d3dBlendDesc
	bOpaque.RenderTarget[0].RenderTargetWriteMask = 0x0F
	if hr := comCall(r.device, devCreateBlendState, uintptr(unsafe.Pointer(&bOpaque)), uintptr(unsafe.Pointer(&r.blendOpaque))); hrFailed(hr) {
		return fmt.Errorf("CreateBlendState(opaque) 失败: 0x%x", uint32(hr))
	}
	var bAlpha d3dBlendDesc
	bAlpha.RenderTarget[0] = d3dRenderTargetBlendDesc{
		BlendEnable:           1,
		SrcBlend:              5, // SRC_ALPHA
		DestBlend:             6, // INV_SRC_ALPHA
		BlendOp:               1, // ADD
		SrcBlendAlpha:         2, // ONE
		DestBlendAlpha:        6, // INV_SRC_ALPHA
		BlendOpAlpha:          1,
		RenderTargetWriteMask: 0x0F,
	}
	if hr := comCall(r.device, devCreateBlendState, uintptr(unsafe.Pointer(&bAlpha)), uintptr(unsafe.Pointer(&r.blendAlpha))); hrFailed(hr) {
		return fmt.Errorf("CreateBlendState(alpha) 失败: 0x%x", uint32(hr))
	}
	var bMul d3dBlendDesc
	bMul.RenderTarget[0] = d3dRenderTargetBlendDesc{
		BlendEnable:           1,
		SrcBlend:              9, // DEST_COLOR
		DestBlend:             1, // ZERO
		BlendOp:               1, // ADD
		SrcBlendAlpha:         1, // ZERO
		DestBlendAlpha:        2, // ONE
		BlendOpAlpha:          1,
		RenderTargetWriteMask: 0x07, // 仅调制 HDR RGB，不破坏目标 Alpha
	}
	if hr := comCall(r.device, devCreateBlendState, uintptr(unsafe.Pointer(&bMul)), uintptr(unsafe.Pointer(&r.blendMultiply))); hrFailed(hr) {
		return fmt.Errorf("CreateBlendState(multiply) 失败: 0x%x", uint32(hr))
	}

	// 采样器：16x 各向异性 Wrap、PCF 阴影比较、Clamp 线性后处理
	samp := d3dSamplerDesc{
		Filter:         d3d11FilterAnisotropic,
		AddressU:       d3d11TextureAddressWrap,
		AddressV:       d3d11TextureAddressWrap,
		AddressW:       d3d11TextureAddressWrap,
		MaxAnisotropy:  16,
		ComparisonFunc: d3d11ComparisonAlways,
		MinLOD:         0,
		MaxLOD:         3.4028235e+38,
	}
	if hr := comCall(r.device, devCreateSamplerState, uintptr(unsafe.Pointer(&samp)), uintptr(unsafe.Pointer(&r.samplerLinear))); hrFailed(hr) {
		return fmt.Errorf("CreateSamplerState(linear) 失败: 0x%x", uint32(hr))
	}
	sampSh := d3dSamplerDesc{
		Filter:         d3d11FilterComparisonMinMagLinearMipPoint,
		AddressU:       d3d11TextureAddressBorder,
		AddressV:       d3d11TextureAddressBorder,
		AddressW:       d3d11TextureAddressBorder,
		MaxAnisotropy:  1,
		ComparisonFunc: d3d11ComparisonLessEqual,
		BorderColor:    [4]float32{1, 1, 1, 1},
		MaxLOD:         3.4028235e+38,
	}
	if hr := comCall(r.device, devCreateSamplerState, uintptr(unsafe.Pointer(&sampSh)), uintptr(unsafe.Pointer(&r.samplerShadow))); hrFailed(hr) {
		return fmt.Errorf("CreateSamplerState(shadow) 失败: 0x%x", uint32(hr))
	}
	sampClamp := d3dSamplerDesc{
		Filter:         d3d11FilterMinMagMipLinear,
		AddressU:       d3d11TextureAddressClamp,
		AddressV:       d3d11TextureAddressClamp,
		AddressW:       d3d11TextureAddressClamp,
		MaxAnisotropy:  1,
		ComparisonFunc: d3d11ComparisonAlways,
		MaxLOD:         3.4028235e+38,
	}
	if hr := comCall(r.device, devCreateSamplerState, uintptr(unsafe.Pointer(&sampClamp)), uintptr(unsafe.Pointer(&r.samplerClamp))); hrFailed(hr) {
		return fmt.Errorf("CreateSamplerState(clamp) 失败: 0x%x", uint32(hr))
	}

	// 1024x1024 方向自阴影贴图
	smDesc := d3dTexture2DDesc{
		Width: shadowMapSize, Height: shadowMapSize, MipLevels: 1, ArraySize: 1,
		Format: dxgiFormatR32Typeless, SampleCount: 1,
		Usage:     d3d11UsageDefault,
		BindFlags: d3d11BindDepthStencil | d3d11BindShaderResource,
	}
	if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&smDesc)), 0, uintptr(unsafe.Pointer(&r.shadowMapTex))); hrFailed(hr) {
		return fmt.Errorf("CreateTexture2D(shadowMap) 失败: 0x%x", uint32(hr))
	}
	smDSVDesc := d3dDepthStencilViewDesc{Format: dxgiFormatD32Float, ViewDimension: 3}
	if hr := comCall(r.device, devCreateDepthStencilView, r.shadowMapTex, uintptr(unsafe.Pointer(&smDSVDesc)), uintptr(unsafe.Pointer(&r.shadowDSV))); hrFailed(hr) {
		return fmt.Errorf("CreateDepthStencilView(shadowMap) 失败: 0x%x", uint32(hr))
	}
	smSRVDesc := d3dShaderResourceViewDesc{Format: dxgiFormatR32Float, ViewDimension: 4, Params: [4]uint32{0, 1, 0, 0}}
	if hr := comCall(r.device, devCreateShaderResourceView, r.shadowMapTex, uintptr(unsafe.Pointer(&smSRVDesc)), uintptr(unsafe.Pointer(&r.shadowSRV))); hrFailed(hr) {
		return fmt.Errorf("CreateSRV(shadowMap) 失败: 0x%x", uint32(hr))
	}

	// Constant Buffers (FrameCB & MaterialCB)
	fbDesc := d3dBufferDesc{
		ByteWidth: uint32(unsafe.Sizeof(gpuFrameCB{})),
		Usage:     d3d11UsageDefault,
		BindFlags: d3d11BindConstantBuffer,
	}
	if hr := comCall(r.device, devCreateBuffer, uintptr(unsafe.Pointer(&fbDesc)), 0, uintptr(unsafe.Pointer(&r.frameCB))); hrFailed(hr) {
		return fmt.Errorf("CreateBuffer(FrameCB) 失败: 0x%x", uint32(hr))
	}
	mbDesc := d3dBufferDesc{
		ByteWidth: uint32(unsafe.Sizeof(gpuMaterialCB{})),
		Usage:     d3d11UsageDefault,
		BindFlags: d3d11BindConstantBuffer,
	}
	if hr := comCall(r.device, devCreateBuffer, uintptr(unsafe.Pointer(&mbDesc)), 0, uintptr(unsafe.Pointer(&r.materialCB))); hrFailed(hr) {
		return fmt.Errorf("CreateBuffer(MaterialCB) 失败: 0x%x", uint32(hr))
	}

	// 1x1 白色占位纹理
	whitePix := [4]byte{255, 255, 255, 255}
	wDesc := d3dTexture2DDesc{
		Width: 1, Height: 1, MipLevels: 1, ArraySize: 1,
		Format: dxgiFormatR8G8B8A8Unorm, SampleCount: 1,
		Usage: d3d11UsageDefault, BindFlags: d3d11BindShaderResource,
	}
	wInit := d3dSubresourceData{SysMem: uintptr(unsafe.Pointer(&whitePix[0])), SysMemPitch: 4}
	if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&wDesc)), uintptr(unsafe.Pointer(&wInit)), uintptr(unsafe.Pointer(&r.dummyWhiteTex))); hrFailed(hr) {
		return fmt.Errorf("CreateTexture2D(dummy) 失败: 0x%x", uint32(hr))
	}
	if hr := comCall(r.device, devCreateShaderResourceView, r.dummyWhiteTex, 0, uintptr(unsafe.Pointer(&r.dummyWhiteSRV))); hrFailed(hr) {
		return fmt.Errorf("CreateSRV(dummy) 失败: 0x%x", uint32(hr))
	}
	return nil
}

func (r *D3D11Renderer) ensureRenderTargets(w, h int) error {
	if r.rtW == w && r.rtH == h && r.msaaRTV != 0 {
		return nil
	}
	comFree(&r.msaaRTV)
	comFree(&r.msaaColor)
	comFree(&r.msaaDSV)
	comFree(&r.msaaDepth)
	comFree(&r.hdrResolveSRV)
	comFree(&r.hdrResolveTex)
	comFree(&r.ldrRTV)
	comFree(&r.ldrTex)
	comFree(&r.stagingTex)

	samples := r.msaaSamples
	// 线性 HDR 渲染目标 (R16G16B16A16_FLOAT)：优先 8x MSAA，驱动不支持自动降级 4x -> 1x
	for {
		bind := uint32(d3d11BindRenderTarget)
		if samples == 1 {
			bind |= d3d11BindShaderResource
		}
		cDesc := d3dTexture2DDesc{
			Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1,
			Format: dxgiFormatR16G16B16A16Float, SampleCount: samples,
			Usage: d3d11UsageDefault, BindFlags: bind,
		}
		hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&cDesc)), 0, uintptr(unsafe.Pointer(&r.msaaColor)))
		if !hrFailed(hr) {
			break
		}
		if samples > 4 {
			samples = 4
			r.msaaSamples = 4
			continue
		}
		if samples > 1 {
			samples = 1
			r.msaaSamples = 1
			continue
		}
		return fmt.Errorf("CreateTexture2D(hdrColor) 失败: 0x%x", uint32(hr))
	}
	if hr := comCall(r.device, devCreateRenderTargetView, r.msaaColor, 0, uintptr(unsafe.Pointer(&r.msaaRTV))); hrFailed(hr) {
		return fmt.Errorf("CreateRenderTargetView(hdr) 失败: 0x%x", uint32(hr))
	}

	dDesc := d3dTexture2DDesc{
		Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1,
		Format: dxgiFormatD24UnormS8Uint, SampleCount: samples,
		Usage: d3d11UsageDefault, BindFlags: d3d11BindDepthStencil,
	}
	if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&dDesc)), 0, uintptr(unsafe.Pointer(&r.msaaDepth))); hrFailed(hr) {
		return fmt.Errorf("CreateTexture2D(depth) 失败: 0x%x", uint32(hr))
	}
	if hr := comCall(r.device, devCreateDepthStencilView, r.msaaDepth, 0, uintptr(unsafe.Pointer(&r.msaaDSV))); hrFailed(hr) {
		return fmt.Errorf("CreateDepthStencilView 失败: 0x%x", uint32(hr))
	}

	hdrSrcTex := r.msaaColor
	if samples > 1 {
		resDesc := d3dTexture2DDesc{
			Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1,
			Format: dxgiFormatR16G16B16A16Float, SampleCount: 1,
			Usage: d3d11UsageDefault, BindFlags: d3d11BindShaderResource,
		}
		if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&resDesc)), 0, uintptr(unsafe.Pointer(&r.hdrResolveTex))); hrFailed(hr) {
			return fmt.Errorf("CreateTexture2D(hdrResolve) 失败: 0x%x", uint32(hr))
		}
		hdrSrcTex = r.hdrResolveTex
	}
	if hr := comCall(r.device, devCreateShaderResourceView, hdrSrcTex, 0, uintptr(unsafe.Pointer(&r.hdrResolveSRV))); hrFailed(hr) {
		return fmt.Errorf("CreateSRV(hdrResolve) 失败: 0x%x", uint32(hr))
	}

	// Tonemap 后输出 sRGB R8G8B8A8 目标及 CPU 读回 Staging
	ldrDesc := d3dTexture2DDesc{
		Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1,
		Format: dxgiFormatR8G8B8A8Unorm, SampleCount: 1,
		Usage: d3d11UsageDefault, BindFlags: d3d11BindRenderTarget,
	}
	if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&ldrDesc)), 0, uintptr(unsafe.Pointer(&r.ldrTex))); hrFailed(hr) {
		return fmt.Errorf("CreateTexture2D(ldr) 失败: 0x%x", uint32(hr))
	}
	if hr := comCall(r.device, devCreateRenderTargetView, r.ldrTex, 0, uintptr(unsafe.Pointer(&r.ldrRTV))); hrFailed(hr) {
		return fmt.Errorf("CreateRenderTargetView(ldr) 失败: 0x%x", uint32(hr))
	}

	stDesc := d3dTexture2DDesc{
		Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1,
		Format: dxgiFormatR8G8B8A8Unorm, SampleCount: 1,
		Usage: d3d11UsageStaging, CPUAccessFlags: d3d11CPUAccessRead,
	}
	if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&stDesc)), 0, uintptr(unsafe.Pointer(&r.stagingTex))); hrFailed(hr) {
		return fmt.Errorf("CreateTexture2D(staging) 失败: 0x%x", uint32(hr))
	}

	r.rtW, r.rtH = w, h
	r.outImg = image.NewRGBA(image.Rect(0, 0, w, h))
	return nil
}

func (r *D3D11Renderer) clearSceneCache() {
	for i := range r.cachedMesh {
		comFree(&r.cachedMesh[i].vb)
		comFree(&r.cachedMesh[i].ib)
	}
	r.cachedMesh = nil
	r.cachedScene = nil
}

func (r *D3D11Renderer) ensureSceneUploaded(scene *model3d.Scene) error {
	if r.cachedScene == scene {
		return nil
	}
	r.clearSceneCache()
	r.cachedScene = scene
	if scene == nil || len(scene.Meshes) == 0 {
		return nil
	}

	r.cachedMesh = make([]gpuMeshCache, 0, len(scene.Meshes))
	for _, m := range scene.Meshes {
		if len(m.Vertices) == 0 || len(m.Indices) == 0 {
			continue
		}
		var vb, ib uintptr
		vbDesc := d3dBufferDesc{
			ByteWidth: uint32(len(m.Vertices)) * uint32(unsafe.Sizeof(model3d.Vertex{})),
			Usage:     d3d11UsageDefault,
			BindFlags: d3d11BindVertexBuffer,
		}
		vbInit := d3dSubresourceData{SysMem: uintptr(unsafe.Pointer(&m.Vertices[0]))}
		if hr := comCall(r.device, devCreateBuffer, uintptr(unsafe.Pointer(&vbDesc)), uintptr(unsafe.Pointer(&vbInit)), uintptr(unsafe.Pointer(&vb))); hrFailed(hr) {
			continue
		}
		needsSort := m.Material != nil && m.Material.NeedsBackToFrontSort && len(m.Indices) >= 3
		ibUsage := uint32(d3d11UsageDefault)
		var ibCPU uint32
		if needsSort {
			ibUsage = d3d11UsageDynamic
			ibCPU = d3d11CPUAccessWrite
		}
		ibDesc := d3dBufferDesc{
			ByteWidth:      uint32(len(m.Indices)) * 4,
			Usage:          ibUsage,
			BindFlags:      d3d11BindIndexBuffer,
			CPUAccessFlags: ibCPU,
		}
		ibInit := d3dSubresourceData{SysMem: uintptr(unsafe.Pointer(&m.Indices[0]))}
		if hr := comCall(r.device, devCreateBuffer, uintptr(unsafe.Pointer(&ibDesc)), uintptr(unsafe.Pointer(&ibInit)), uintptr(unsafe.Pointer(&ib))); hrFailed(hr) {
			comFree(&vb)
			continue
		}
		gm := gpuMeshCache{
			vb:         vb,
			ib:         ib,
			indexCount: uint32(len(m.Indices)),
			mat:        m.Material,
			matCBData:  buildMaterialCB(m.Material),
			needsSort:  needsSort,
		}
		if needsSort {
			nTris := len(m.Indices) / 3
			gm.origIndices = append([]uint32(nil), m.Indices...)
			gm.sortedIndices = make([]uint32, len(m.Indices))
			gm.triCentroids = make([][3]float32, nTris)
			gm.sortScratch = make([]triDistItem, nTris)
			for t := 0; t < nTris; t++ {
				p0 := m.Vertices[m.Indices[t*3+0]].Pos
				p1 := m.Vertices[m.Indices[t*3+1]].Pos
				p2 := m.Vertices[m.Indices[t*3+2]].Pos
				gm.triCentroids[t] = [3]float32{
					(p0[0] + p1[0] + p2[0]) / 3.0,
					(p0[1] + p1[1] + p2[1]) / 3.0,
					(p0[2] + p1[2] + p2[2]) / 3.0,
				}
			}
		}
		r.cachedMesh = append(r.cachedMesh, gm)
	}
	return nil
}

func buildMaterialCB(m *model3d.MaterialData) gpuMaterialCB {
	var cb gpuMaterialCB
	if m == nil {
		cb.ExtraTexFlags = [4]float32{0, 1, 0.7, 0}
		cb.TintColor = [4]float32{0.8, 0.8, 0.8, 1.0}
		cb.SecondaryColor = [4]float32{0.8, 0.8, 0.8, 0.5}
		cb.DiffuseFactor = [4]float32{1, 1, 1, 0}
		return cb
	}
	var hasCT, matMode, hasDiff, hasNorm, maskMode, hasIdx, hasDecal, alphaTest, isMul float32
	if m.HasColorTable {
		hasCT = 1
	}
	if m.IsDawntrail {
		if m.IsLegacyShader {
			matMode = 2 // 7.0 32 行容器中的 characterlegacy.shpk
		} else {
			matMode = 1 // 原生 Dawntrail 7.0 PBR
		}
	}
	if m.DiffuseTex != nil {
		hasDiff = 1
	}
	if m.NormalTex != nil {
		hasNorm = 1
	}
	if m.MaskTex != nil {
		if m.MaskIsSpecular {
			maskMode = 2 // 旧版 _s 镜面强度贴图
		} else {
			maskMode = 1 // PBR _m 遮罩贴图
		}
	}
	if m.IndexTex != nil {
		hasIdx = 1
	}
	if m.DecalTex != nil {
		hasDecal = 1
	}
	if m.AlphaTest {
		alphaTest = 1
	}
	if m.IsMultiplyBlend {
		isMul = 1
	}
	normScale := m.NormalScale
	if normScale <= 0 {
		normScale = 1.0
	}
	df := m.DiffuseFactor
	if df[0] == 0 && df[1] == 0 && df[2] == 0 {
		df = [3]float32{1, 1, 1}
	}
	cb.MatFlags = [4]float32{float32(m.ShaderKind), hasCT, float32(m.ColorTableRows), matMode}
	cb.TexFlags = [4]float32{hasDiff, hasNorm, maskMode, hasIdx}
	cb.ExtraTexFlags = [4]float32{hasDecal, normScale, m.LipRoughnessScale, float32(m.HairPass)}
	cb.TintColor = [4]float32{m.TintColor[0], m.TintColor[1], m.TintColor[2], m.Opacity}
	cb.SecondaryColor = [4]float32{m.SecondaryColor[0], m.SecondaryColor[1], m.SecondaryColor[2], m.AlphaThreshold}
	cb.DiffuseFactor = [4]float32{df[0], df[1], df[2], m.AlphaOffset}
	cb.EmissiveFlags = [4]float32{m.EmissiveFactor[0], m.EmissiveFactor[1], m.EmissiveFactor[2], alphaTest}
	cb.LipColor = m.LipColor
	cb.WhiteEyeColor = [4]float32{m.WhiteEyeColor[0], m.WhiteEyeColor[1], m.WhiteEyeColor[2], m.IrisThickness}
	cb.LeftEyeColor = [4]float32{m.LeftEyeColor[0], m.LeftEyeColor[1], m.LeftEyeColor[2], m.IrisOptionColorRate}
	cb.DecalColor = m.DecalColor
	cb.OptionColor = [4]float32{m.OptionColor[0], m.OptionColor[1], m.OptionColor[2], isMul}

	for row := 0; row < 32; row++ {
		ct := m.ColorTable[row]
		extra := ct.SheenRate
		if matMode != 1 {
			extra = ct.SpecularMask
		}
		cb.ColorTable[row*3+0] = [4]float32{ct.DiffuseColor[0], ct.DiffuseColor[1], ct.DiffuseColor[2], ct.Roughness}
		cb.ColorTable[row*3+1] = [4]float32{ct.SpecularColor[0], ct.SpecularColor[1], ct.SpecularColor[2], ct.Metalness}
		cb.ColorTable[row*3+2] = [4]float32{ct.EmissiveColor[0], ct.EmissiveColor[1], ct.EmissiveColor[2], extra}
	}
	return cb
}

func (r *D3D11Renderer) touchTexOrderLocked(id uint64) {
	n := len(r.texOrder)
	if n <= 1 || r.texOrder[n-1] == id {
		return
	}
	for i := 0; i < n-1; i++ {
		if r.texOrder[i] == id {
			copy(r.texOrder[i:], r.texOrder[i+1:])
			r.texOrder[n-1] = id
			return
		}
	}
}

func (r *D3D11Renderer) removeTexOrderLocked(id uint64) {
	for i, v := range r.texOrder {
		if v == id {
			r.texOrder = append(r.texOrder[:i], r.texOrder[i+1:]...)
			return
		}
	}
}

func (r *D3D11Renderer) clearTextureCacheLocked() {
	for id, e := range r.texCache {
		comFree(&e.srv)
		comFree(&e.tex)
		delete(r.texCache, id)
	}
	r.texOrder = nil
}

func (r *D3D11Renderer) getTextureSRV(tex *model3d.TextureData) uintptr {
	if tex == nil || tex.Width <= 0 || tex.Height <= 0 || len(tex.Pix) < tex.Width*tex.Height*4 {
		return r.dummyWhiteSRV
	}
	pixPtr := uintptr(unsafe.Pointer(&tex.Pix[0]))
	if e, ok := r.texCache[tex.ID]; ok {
		// 校验贴图元信息防止复用 ID 误命中，命中后刷新 LRU 顺位避免同帧绑定期间被提前释放
		if e.width == tex.Width && e.height == tex.Height && e.path == tex.Path && (tex.ID != 0 || e.pixPtr == pixPtr) {
			r.touchTexOrderLocked(tex.ID)
			return e.srv
		}
		comFree(&e.srv)
		comFree(&e.tex)
		delete(r.texCache, tex.ID)
		r.removeTexOrderLocked(tex.ID)
	}

	// 有界 LRU 释放，防止浏览大量装备后显存无限增长
	const maxGPUTex = 160
	if len(r.texOrder) >= maxGPUTex {
		oldID := r.texOrder[0]
		r.texOrder = r.texOrder[1:]
		if old, ok := r.texCache[oldID]; ok {
			comFree(&old.srv)
			comFree(&old.tex)
			delete(r.texCache, oldID)
		}
	}

	var t2d, srv uintptr
	// 创建带完整 Mipmap 链的 GPU 纹理并通过 GenerateMips 硬件生成，消除斜视与缩小时的锯齿与噪点
	desc := d3dTexture2DDesc{
		Width: uint32(tex.Width), Height: uint32(tex.Height), MipLevels: 0, ArraySize: 1,
		Format: dxgiFormatR8G8B8A8Unorm, SampleCount: 1,
		Usage:     d3d11UsageDefault,
		BindFlags: d3d11BindShaderResource | d3d11BindRenderTarget,
		MiscFlags: d3d11ResourceMiscGenerateMips,
	}
	if hr := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&t2d))); hrFailed(hr) {
		// 兜底：若驱动拒绝 GenerateMips 则回退单级纹理
		desc.MipLevels = 1
		desc.BindFlags = d3d11BindShaderResource
		desc.MiscFlags = 0
		initData := d3dSubresourceData{
			SysMem:      uintptr(unsafe.Pointer(&tex.Pix[0])),
			SysMemPitch: uint32(tex.Width * 4),
		}
		if hr2 := comCall(r.device, devCreateTexture2D, uintptr(unsafe.Pointer(&desc)), uintptr(unsafe.Pointer(&initData)), uintptr(unsafe.Pointer(&t2d))); hrFailed(hr2) {
			return r.dummyWhiteSRV
		}
		if hr2 := comCall(r.device, devCreateShaderResourceView, t2d, 0, uintptr(unsafe.Pointer(&srv))); hrFailed(hr2) {
			comFree(&t2d)
			return r.dummyWhiteSRV
		}
	} else {
		comCall(r.ctx, ctxUpdateSubresource, t2d, 0, 0, uintptr(unsafe.Pointer(&tex.Pix[0])), uintptr(tex.Width*4), 0)
		if hr := comCall(r.device, devCreateShaderResourceView, t2d, 0, uintptr(unsafe.Pointer(&srv))); hrFailed(hr) {
			comFree(&t2d)
			return r.dummyWhiteSRV
		}
		comCall(r.ctx, ctxGenerateMips, srv)
	}
	r.texOrder = append(r.texOrder, tex.ID)
	r.texCache[tex.ID] = gpuTexEntry{
		tex:    t2d,
		srv:    srv,
		path:   tex.Path,
		width:  tex.Width,
		height: tex.Height,
		pixPtr: pixPtr,
	}
	return srv
}

func (r *D3D11Renderer) sortDynamicIndicesIfNeeded(gm *gpuMeshCache, eye [3]float32) {
	if !gm.needsSort || len(gm.triCentroids) == 0 {
		return
	}
	dx := eye[0] - gm.lastSortEye[0]
	dy := eye[1] - gm.lastSortEye[1]
	dz := eye[2] - gm.lastSortEye[2]
	if gm.hasSorted && dx*dx+dy*dy+dz*dz < 1e-4 {
		return
	}
	for t, c := range gm.triCentroids {
		vx, vy, vz := c[0]-eye[0], c[1]-eye[1], c[2]-eye[2]
		gm.sortScratch[t] = triDistItem{triIdx: t, distSq: vx*vx + vy*vy + vz*vz}
	}
	sort.Slice(gm.sortScratch, func(i, j int) bool {
		return gm.sortScratch[i].distSq > gm.sortScratch[j].distSq
	})
	for outT, item := range gm.sortScratch {
		src := item.triIdx * 3
		dst := outT * 3
		gm.sortedIndices[dst+0] = gm.origIndices[src+0]
		gm.sortedIndices[dst+1] = gm.origIndices[src+1]
		gm.sortedIndices[dst+2] = gm.origIndices[src+2]
	}
	var mapped d3dMappedSubresource
	if hr := comCall(r.ctx, ctxMap, gm.ib, 0, d3d11MapWriteDiscard, 0, uintptr(unsafe.Pointer(&mapped))); !hrFailed(hr) {
		dst := unsafe.Slice((*uint32)(ptrOf(mapped.Data)), len(gm.sortedIndices))
		copy(dst, gm.sortedIndices)
		comCall(r.ctx, ctxUnmap, gm.ib, 0)
		gm.lastSortEye = eye
		gm.hasSorted = true
	}
}

// Render 使用 Direct3D 11 离屏渲染完整 3D 场景并返回 RGBA 像素图（每次调用返回独立像素副本以安全交给 ui.Bitmap.Update）。
func (r *D3D11Renderer) Render(scene *model3d.Scene, cam OrbitCamera, opts RenderOptions) (*image.RGBA, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.device == 0 || r.ctx == 0 {
		return nil, fmt.Errorf("D3D11 渲染器已关闭")
	}
	w, h := max(opts.Width, 64), max(opts.Height, 64)
	if err := r.ensureRenderTargets(w, h); err != nil {
		return nil, err
	}
	if err := r.ensureSceneUploaded(scene); err != nil {
		return nil, err
	}

	// 计算相机与 1024x1024 主光定向阴影矩阵
	radius := float32(1.0)
	center := [3]float32{0, 0.85, 0}
	groundCenter := [3]float32{0, 0, 0}
	shadowR := float32(0.75)
	if scene != nil {
		radius = max(scene.Radius, 0.35)
		center = scene.Center
		groundCenter = [3]float32{scene.Center[0], scene.BoundsMin[1], scene.Center[2]}
		dx := scene.BoundsMax[0] - scene.BoundsMin[0]
		dz := scene.BoundsMax[2] - scene.BoundsMin[2]
		shadowR = max(max(dx, dz)*0.72, radius*0.55)
	}
	_, _, viewProj := cam.ViewProj(w, h, radius)
	eye := cam.EyePos()

	camFwd := norm3(sub3(cam.Target, eye))
	worldUp := [3]float32{0, 1, 0}
	if math.Abs(float64(camFwd[1])) > 0.96 {
		worldUp = [3]float32{0, 0, 1}
	}
	camRight := norm3(cross3(camFwd, worldUp))
	camUp := cross3(camRight, camFwd)
	camFront := [3]float32{-camFwd[0], -camFwd[1], -camFwd[2]}
	lightDir := norm3([3]float32{
		camFront[0]*0.68 + camRight[0]*0.48 + camUp[0]*0.55,
		camFront[1]*0.68 + camRight[1]*0.48 + camUp[1]*0.55,
		camFront[2]*0.68 + camRight[2]*0.48 + camUp[2]*0.55,
	})
	orthoExt := max(radius*1.20, 0.55)
	lightPos := [3]float32{
		center[0] + lightDir[0]*orthoExt*3.2,
		center[1] + lightDir[1]*orthoExt*3.2,
		center[2] + lightDir[2]*orthoExt*3.2,
	}
	lightUp := [3]float32{0, 1, 0}
	if math.Abs(float64(lightDir[1])) > 0.96 {
		lightUp = [3]float32{0, 0, 1}
	}
	lightView := LookAtRH(lightPos, center, lightUp)
	lightProj := OrthoRHZO(-orthoExt, orthoExt, -orthoExt, orthoExt, 0.05, orthoExt*6.4)
	lightVP := lightProj.Mul(lightView)

	var darkF, transBGF, hasShadowF float32
	if opts.DarkTheme {
		darkF = 1
	}
	if opts.TransparentBG {
		transBGF = 1
	}
	if scene != nil && len(r.cachedMesh) > 0 {
		hasShadowF = 1
	}
	fcb := gpuFrameCB{
		ViewProj:      viewProj,
		LightViewProj: lightVP,
		CameraPos:     [4]float32{eye[0], eye[1], eye[2], darkF},
		CamTarget:     [4]float32{cam.Target[0], cam.Target[1], cam.Target[2], transBGF},
		BoundsInfo:    [4]float32{groundCenter[0], groundCenter[1], groundCenter[2], shadowR},
		Viewport:      [4]float32{float32(w), float32(h), 1.0 / float32(w), 1.0 / float32(h)},
		ShadowInfo:    [4]float32{1.0 / float32(shadowMapSize), 0.0014, 0.56, hasShadowF},
		LightDir:      [4]float32{lightDir[0], lightDir[1], lightDir[2], 0},
	}
	comCall(r.ctx, ctxUpdateSubresource, r.frameCB, 0, 0, uintptr(unsafe.Pointer(&fcb)), 0, 0)
	comCall(r.ctx, ctxVSSetConstantBuffers, 0, 1, uintptr(unsafe.Pointer(&r.frameCB)))
	comCall(r.ctx, ctxPSSetConstantBuffers, 0, 1, uintptr(unsafe.Pointer(&r.frameCB)))
	comCall(r.ctx, ctxIASetPrimitiveTopology, d3d11PrimitiveTopologyTriangleList)

	samplers := [3]uintptr{r.samplerLinear, r.samplerShadow, r.samplerClamp}
	comCall(r.ctx, ctxPSSetSamplers, 0, 3, uintptr(unsafe.Pointer(&samplers[0])))

	stride := uint32(unsafe.Sizeof(model3d.Vertex{}))
	var zeroOff uint32

	// 先解绑 t0..t5 再执行 1024x1024 定向阴影深度 Pass
	var nullSRVs [6]uintptr
	comCall(r.ctx, ctxPSSetShaderResources, 0, 6, uintptr(unsafe.Pointer(&nullSRVs[0])))
	if hasShadowF > 0.5 {
		comCall(r.ctx, ctxOMSetRenderTargets, 0, 0, r.shadowDSV)
		sVP := d3dViewport{Width: shadowMapSize, Height: shadowMapSize, MaxDepth: 1.0}
		comCall(r.ctx, ctxRSSetViewports, 1, uintptr(unsafe.Pointer(&sVP)))
		comCall(r.ctx, ctxClearDepthStencilView, r.shadowDSV, d3d11ClearDepth, uintptr(0x3f800000), 0)
		comCall(r.ctx, ctxOMSetDepthStencilState, r.dsOpaque, 0)
		comCall(r.ctx, ctxOMSetBlendState, r.blendOpaque, 0, 0xFFFFFFFF)
		comCall(r.ctx, ctxRSSetState, r.rsShadow)
		comCall(r.ctx, ctxIASetInputLayout, r.inputLayout)
		comCall(r.ctx, ctxVSSetShader, r.shadowVS, 0, 0)
		comCall(r.ctx, ctxPSSetShader, r.shadowPS, 0, 0)
		comCall(r.ctx, ctxPSSetConstantBuffers, 1, 1, uintptr(unsafe.Pointer(&r.materialCB)))

		for idx := range r.cachedMesh {
			gm := &r.cachedMesh[idx]
			if gm.mat != nil && (gm.mat.IsOverlayPass || gm.mat.Transparent || gm.mat.ShaderKind == model3d.ShaderGlass) {
				continue
			}
			comCall(r.ctx, ctxUpdateSubresource, r.materialCB, 0, 0, uintptr(unsafe.Pointer(&gm.matCBData)), 0, 0)
			var srvs [2]uintptr
			if gm.mat != nil {
				srvs[0] = r.getTextureSRV(gm.mat.DiffuseTex)
				srvs[1] = r.getTextureSRV(gm.mat.NormalTex)
			} else {
				srvs = [2]uintptr{r.dummyWhiteSRV, r.dummyWhiteSRV}
			}
			comCall(r.ctx, ctxPSSetShaderResources, 0, 2, uintptr(unsafe.Pointer(&srvs[0])))
			comCall(r.ctx, ctxIASetVertexBuffers, 0, 1, uintptr(unsafe.Pointer(&gm.vb)), uintptr(unsafe.Pointer(&stride)), uintptr(unsafe.Pointer(&zeroOff)))
			comCall(r.ctx, ctxIASetIndexBuffer, gm.ib, dxgiFormatR32Uint, 0)
			comCall(r.ctx, ctxDrawIndexed, uintptr(gm.indexCount), 0, 0)
		}
	}

	// 切换至主线性 HDR MSAA 渲染目标
	comCall(r.ctx, ctxOMSetRenderTargets, 1, uintptr(unsafe.Pointer(&r.msaaRTV)), r.msaaDSV)
	vp := d3dViewport{Width: float32(w), Height: float32(h), MaxDepth: 1.0}
	comCall(r.ctx, ctxRSSetViewports, 1, uintptr(unsafe.Pointer(&vp)))

	clearCol := [4]float32{0.86, 0.88, 0.90, 1.0}
	if opts.TransparentBG {
		clearCol = [4]float32{0, 0, 0, 0}
	} else if opts.DarkTheme {
		clearCol = [4]float32{0.02, 0.02, 0.03, 1.0}
	}
	comCall(r.ctx, ctxClearRenderTargetView, r.msaaRTV, uintptr(unsafe.Pointer(&clearCol[0])))
	comCall(r.ctx, ctxClearDepthStencilView, r.msaaDSV, d3d11ClearDepth|d3d11ClearStencil, uintptr(0x3f800000), 0)

	// Pass 1: 线性影棚渐变背景
	comCall(r.ctx, ctxOMSetDepthStencilState, r.dsDisabled, 0)
	comCall(r.ctx, ctxOMSetBlendState, r.blendOpaque, 0, 0xFFFFFFFF)
	comCall(r.ctx, ctxRSSetState, r.rsCullNone)
	comCall(r.ctx, ctxIASetInputLayout, 0)
	comCall(r.ctx, ctxVSSetShader, r.bgVS, 0, 0)
	comCall(r.ctx, ctxPSSetShader, r.bgPS, 0, 0)
	comCall(r.ctx, ctxDraw, 3, 0)

	// Pass 2: 脚底柔和接触阴影圆盘
	if !opts.TransparentBG && scene != nil && len(r.cachedMesh) > 0 {
		comCall(r.ctx, ctxOMSetDepthStencilState, r.dsTransparent, 0)
		comCall(r.ctx, ctxOMSetBlendState, r.blendAlpha, 0, 0xFFFFFFFF)
		comCall(r.ctx, ctxVSSetShader, r.groundShadowVS, 0, 0)
		comCall(r.ctx, ctxPSSetShader, r.groundShadowPS, 0, 0)
		comCall(r.ctx, ctxDraw, 6, 0)
	}

	// Pass 3~7: 3D 网格分阶段渲染
	comCall(r.ctx, ctxIASetInputLayout, r.inputLayout)
	comCall(r.ctx, ctxVSSetShader, r.meshVS, 0, 0)
	comCall(r.ctx, ctxPSSetShader, r.meshPS, 0, 0)
	comCall(r.ctx, ctxPSSetConstantBuffers, 1, 1, uintptr(unsafe.Pointer(&r.materialCB)))

	const (
		batchOpaque       = 0 // 实体/镂空/发芯
		batchMulOverlay   = 1 // 眼周环境遮蔽正片叠底
		batchAlphaOverlay = 2 // 眉睫与面部纹身轻偏移 Alpha 叠加
		batchTransparent  = 3 // 发丝柔化边缘/玻璃/半透明布料
	)
	drawBatch := func(mode int) {
		switch mode {
		case batchOpaque:
			comCall(r.ctx, ctxOMSetDepthStencilState, r.dsOpaque, 0)
			comCall(r.ctx, ctxOMSetBlendState, r.blendOpaque, 0, 0xFFFFFFFF)
		case batchMulOverlay:
			comCall(r.ctx, ctxOMSetDepthStencilState, r.dsTransparent, 0)
			comCall(r.ctx, ctxOMSetBlendState, r.blendMultiply, 0, 0xFFFFFFFF)
		default:
			comCall(r.ctx, ctxOMSetDepthStencilState, r.dsTransparent, 0)
			comCall(r.ctx, ctxOMSetBlendState, r.blendAlpha, 0, 0xFFFFFFFF)
		}
		for idx := range r.cachedMesh {
			gm := &r.cachedMesh[idx]
			var gmMode int
			if gm.mat != nil {
				switch {
				case gm.mat.IsMultiplyBlend:
					gmMode = batchMulOverlay
				case gm.mat.IsOverlayPass:
					gmMode = batchAlphaOverlay
				case gm.mat.Transparent:
					gmMode = batchTransparent
				default:
					gmMode = batchOpaque
				}
			}
			if gmMode != mode {
				continue
			}
			if gm.needsSort {
				r.sortDynamicIndicesIfNeeded(gm, eye)
			}
			doubleSided := gm.mat == nil || gm.mat.DoubleSided
			if mode == batchMulOverlay || mode == batchAlphaOverlay {
				if doubleSided {
					comCall(r.ctx, ctxRSSetState, r.rsOverlayNone)
				} else {
					comCall(r.ctx, ctxRSSetState, r.rsOverlayBack)
				}
			} else if doubleSided {
				comCall(r.ctx, ctxRSSetState, r.rsCullNone)
			} else {
				comCall(r.ctx, ctxRSSetState, r.rsCullBack)
			}

			comCall(r.ctx, ctxUpdateSubresource, r.materialCB, 0, 0, uintptr(unsafe.Pointer(&gm.matCBData)), 0, 0)
			var srvs [6]uintptr
			if gm.mat != nil {
				srvs[0] = r.getTextureSRV(gm.mat.DiffuseTex)
				srvs[1] = r.getTextureSRV(gm.mat.NormalTex)
				srvs[2] = r.getTextureSRV(gm.mat.MaskTex)
				srvs[3] = r.getTextureSRV(gm.mat.IndexTex)
				srvs[4] = r.getTextureSRV(gm.mat.DecalTex)
			} else {
				srvs[0], srvs[1], srvs[2], srvs[3], srvs[4] = r.dummyWhiteSRV, r.dummyWhiteSRV, r.dummyWhiteSRV, r.dummyWhiteSRV, r.dummyWhiteSRV
			}
			srvs[5] = r.shadowSRV
			comCall(r.ctx, ctxPSSetShaderResources, 0, 6, uintptr(unsafe.Pointer(&srvs[0])))
			comCall(r.ctx, ctxIASetVertexBuffers, 0, 1, uintptr(unsafe.Pointer(&gm.vb)), uintptr(unsafe.Pointer(&stride)), uintptr(unsafe.Pointer(&zeroOff)))
			comCall(r.ctx, ctxIASetIndexBuffer, gm.ib, dxgiFormatR32Uint, 0)
			comCall(r.ctx, ctxDrawIndexed, uintptr(gm.indexCount), 0, 0)
		}
	}
	drawBatch(batchOpaque)
	drawBatch(batchMulOverlay)
	drawBatch(batchAlphaOverlay)
	drawBatch(batchTransparent)

	// 解绑 ShaderResource，Resolve HDR MSAA -> 执行全屏 Khronos PBR Neutral + sRGB Tonemap
	comCall(r.ctx, ctxPSSetShaderResources, 0, 6, uintptr(unsafe.Pointer(&nullSRVs[0])))
	if r.msaaSamples > 1 && r.hdrResolveTex != 0 {
		comCall(r.ctx, ctxResolveSubresource, r.hdrResolveTex, 0, r.msaaColor, 0, dxgiFormatR16G16B16A16Float)
	}

	comCall(r.ctx, ctxOMSetRenderTargets, 1, uintptr(unsafe.Pointer(&r.ldrRTV)), 0)
	comCall(r.ctx, ctxOMSetDepthStencilState, r.dsDisabled, 0)
	comCall(r.ctx, ctxOMSetBlendState, r.blendOpaque, 0, 0xFFFFFFFF)
	comCall(r.ctx, ctxRSSetState, r.rsCullNone)
	comCall(r.ctx, ctxIASetInputLayout, 0)
	comCall(r.ctx, ctxVSSetShader, r.tonemapVS, 0, 0)
	comCall(r.ctx, ctxPSSetShader, r.tonemapPS, 0, 0)
	comCall(r.ctx, ctxPSSetShaderResources, 0, 1, uintptr(unsafe.Pointer(&r.hdrResolveSRV)))
	comCall(r.ctx, ctxDraw, 3, 0)

	comCall(r.ctx, ctxPSSetShaderResources, 0, 1, uintptr(unsafe.Pointer(&nullSRVs[0])))
	comCall(r.ctx, ctxCopyResource, r.stagingTex, r.ldrTex)

	var mapped d3dMappedSubresource
	if hr := comCall(r.ctx, ctxMap, r.stagingTex, 0, d3d11MapRead, 0, uintptr(unsafe.Pointer(&mapped))); hrFailed(hr) {
		return nil, fmt.Errorf("Map Staging 失败: 0x%x", uint32(hr))
	}
	defer comCall(r.ctx, ctxUnmap, r.stagingTex, 0)

	// 返回新 *image.RGBA 切片供 ui.Bitmap.Update 零拷贝安全持有
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	rowBytes := w * 4
	for y := 0; y < h; y++ {
		srcRow := unsafe.Slice((*byte)(ptrOf(mapped.Data+uintptr(y)*uintptr(mapped.RowPitch))), rowBytes)
		dstRow := out.Pix[y*out.Stride : y*out.Stride+rowBytes]
		copy(dstRow, srcRow)
		if !opts.TransparentBG {
			for x := 3; x < rowBytes; x += 4 {
				dstRow[x] = 255
			}
		}
	}
	return out, nil
}

// ResetCache 释放已缓存的场景几何与 GPU 贴图资源（如切换客户端或语言数据源后清空旧显存缓存）。
func (r *D3D11Renderer) ResetCache() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clearSceneCache()
	r.clearTextureCacheLocked()
}

// Backend 返回当前渲染后端名称。
func (r *D3D11Renderer) Backend() string {
	return r.backend
}

// Close 释放所有 Direct3D 11 显存与管线资源。
func (r *D3D11Renderer) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clearSceneCache()
	r.clearTextureCacheLocked()
	comFree(&r.msaaRTV)
	comFree(&r.msaaColor)
	comFree(&r.msaaDSV)
	comFree(&r.msaaDepth)
	comFree(&r.hdrResolveSRV)
	comFree(&r.hdrResolveTex)
	comFree(&r.ldrRTV)
	comFree(&r.ldrTex)
	comFree(&r.stagingTex)
	comFree(&r.shadowSRV)
	comFree(&r.shadowDSV)
	comFree(&r.shadowMapTex)
	comFree(&r.dummyWhiteSRV)
	comFree(&r.dummyWhiteTex)
	comFree(&r.frameCB)
	comFree(&r.materialCB)
	comFree(&r.samplerClamp)
	comFree(&r.samplerShadow)
	comFree(&r.samplerLinear)
	comFree(&r.blendMultiply)
	comFree(&r.blendAlpha)
	comFree(&r.blendOpaque)
	comFree(&r.dsDisabled)
	comFree(&r.dsTransparent)
	comFree(&r.dsOpaque)
	comFree(&r.rsShadow)
	comFree(&r.rsOverlayNone)
	comFree(&r.rsOverlayBack)
	comFree(&r.rsCullNone)
	comFree(&r.rsCullBack)
	comFree(&r.inputLayout)
	comFree(&r.tonemapPS)
	comFree(&r.tonemapVS)
	comFree(&r.meshPS)
	comFree(&r.meshVS)
	comFree(&r.shadowPS)
	comFree(&r.shadowVS)
	comFree(&r.groundShadowPS)
	comFree(&r.groundShadowVS)
	comFree(&r.bgPS)
	comFree(&r.bgVS)
	comFree(&r.ctx)
	comFree(&r.device)
}
