// FFXIV 影棚级 PBR 离屏渲染着色器（HLSL 4.0 / Direct3D 11）
// 支持 Dawntrail 7.0 (character.shpk) 与旧版 (characterlegacy.shpk) 32/16 行 ColorTable、
// 区分 PBR _m 遮罩与旧版 _s 镜面贴图、切线空间法线、皮肤次表面包裹光/头发/虹膜/玻璃特化分支、
// 相机联动三点影棚柔光箱布光、Karis Split-Sum EnvBRDF 与 Khronos PBR Neutral 色调映射。

cbuffer FrameCB : register(b0) {
    float4x4 uViewProj;
    float4   uCameraPos;    // xyz = camera world pos, w = darkTheme (1=dark, 0=light)
    float4   uCamTarget;    // xyz = camera look-at target, w = reserved
    float4   uBoundsInfo;   // xyz = ground shadow center, w = shadow radius
    float4   uViewport;     // x = width, y = height, z = invW, w = invH
};

cbuffer MaterialCB : register(b1) {
    float4 uMatFlags;       // x = shaderKind (0..5), y = hasColorTable, z = colorTableRows (16/32), w = matMode (0=leg16, 1=dtPBR, 2=leg32)
    float4 uTexFlags;       // x = hasDiff, y = hasNorm, z = maskMode (0=none, 1=_m, 2=_s), w = hasIdx
    float4 uTintColor;      // xyz = linear tint color, w = opacity
    float4 uSecondaryColor; // xyz = secondary color (hair highlight), w = alphaThreshold
    float4 uEmissiveFlags;  // xyz = emissive factor, w = alphaTest (1/0)
    // 压缩后的 32 行 ColorTable：每行 3 个 float4
    // [r*3 + 0]: diffuse.rgb, roughness
    // [r*3 + 1]: specular.rgb, metalness
    // [r*3 + 2]: emissive.rgb, sheenRate (matMode==1) 或 specularMask (matMode!=1)
    float4 uColorTable[96];
};

Texture2D    tDiffuse : register(t0);
Texture2D    tNormal  : register(t1);
Texture2D    tMask    : register(t2);
Texture2D    tIndex   : register(t3);
SamplerState sLinear  : register(s0);

// ---------- 1. 全屏影棚渐变背景 Pass ----------

struct BGVSOut {
    float4 pos : SV_POSITION;
    float2 uv  : TEXCOORD0;
};

BGVSOut bg_vs(uint vid : SV_VertexID) {
    BGVSOut o;
    float2 p = float2((vid == 1) ? 3.0 : -1.0, (vid == 2) ? 3.0 : -1.0);
    o.pos = float4(p, 0.999999, 1.0);
    o.uv = float2(p.x * 0.5 + 0.5, 0.5 - p.y * 0.5);
    return o;
}

float4 bg_ps(BGVSOut i) : SV_Target {
    float2 d = i.uv - float2(0.5, 0.44);
    float rad = saturate(length(d * float2(1.12, 1.32)));
    float dark = uCameraPos.w;

    // 浅色影棚：干净冷白中心向淡雾灰过渡；深色影棚：柔和石墨灰向深炭蓝过渡
    float3 lightCenter = float3(0.968, 0.974, 0.984);
    float3 lightEdge   = float3(0.885, 0.902, 0.928);
    float3 darkCenter  = float3(0.210, 0.228, 0.262);
    float3 darkEdge    = float3(0.105, 0.116, 0.138);

    float3 colLight = lerp(lightCenter, lightEdge, smoothstep(0.0, 1.0, rad));
    float3 colDark  = lerp(darkCenter,  darkEdge,  smoothstep(0.0, 1.0, rad));
    float3 col = lerp(colLight, colDark, dark);

    // 柔和地平线过渡，增强 3D 空间纵深感
    float horizon = smoothstep(0.58, 0.96, i.uv.y);
    col *= lerp(1.0, dark > 0.5 ? 0.86 : 0.96, horizon);
    return float4(col, 1.0);
}

// ---------- 2. 脚底柔和接触阴影圆盘 Pass ----------

struct ShadowVSOut {
    float4 pos : SV_POSITION;
    float2 uv  : TEXCOORD0;
};

ShadowVSOut shadow_vs(uint vid : SV_VertexID) {
    static const float2 corners[6] = {
        float2(-1, -1), float2( 1, -1), float2( 1,  1),
        float2(-1, -1), float2( 1,  1), float2(-1,  1)
    };
    float2 c = corners[vid];
    float r = uBoundsInfo.w;
    float3 wp = float3(uBoundsInfo.x + c.x * r, uBoundsInfo.y + 0.001, uBoundsInfo.z + c.y * r);
    ShadowVSOut o;
    o.pos = mul(float4(wp, 1.0), uViewProj);
    o.uv = c;
    return o;
}

float4 shadow_ps(ShadowVSOut i) : SV_Target {
    float dist = length(i.uv);
    float falloff = exp(-dist * dist * 4.2) * smoothstep(1.0, 0.18, dist);
    float alpha = falloff * (uCameraPos.w > 0.5 ? 0.36 : 0.16);
    return float4(0.02, 0.03, 0.05, alpha);
}

// ---------- 3. 3D 网格 FFXIV PBR 主着色器 ----------

struct VSIn {
    float3 pos   : POSITION;
    float3 norm  : NORMAL;
    float4 tan   : TANGENT;
    float2 uv0   : TEXCOORD0;
    float4 color : COLOR;
};

struct VSOut {
    float4 pos      : SV_POSITION;
    float3 worldPos : TEXCOORD0;
    float3 worldN   : TEXCOORD1;
    float4 worldT   : TEXCOORD2;
    float2 uv       : TEXCOORD3;
    float4 vcolor   : TEXCOORD4;
};

VSOut mesh_vs(VSIn v) {
    VSOut o;
    o.worldPos = v.pos;
    o.worldN = normalize(v.norm);
    o.worldT = float4(normalize(v.tan.xyz), v.tan.w);
    o.uv = v.uv0;
    o.vcolor = v.color;
    o.pos = mul(float4(v.pos, 1.0), uViewProj);
    return o;
}

// 精确 IEC 61966-2-1 sRGB <-> Linear 互转
float3 srgbToLinear(float3 c) {
    float3 lo = c / 12.92;
    float3 hi = pow(max((c + 0.055) / 1.055, 0.0), 2.4);
    return (c <= 0.04045) ? lo : hi;
}

float3 linearToSRGB(float3 c) {
    c = saturate(c);
    float3 lo = c * 12.92;
    float3 hi = 1.055 * pow(max(c, 1e-6), 1.0 / 2.4) - 0.055;
    return (c <= 0.0031308) ? lo : hi;
}

// Khronos PBR Neutral 色调映射（glTF / Three.js 角色与装备展示标准：忠实保留原色与肤色，高光柔和滚降）
float3 pbrNeutralToneMap(float3 color) {
    const float startCompression = 0.8 - 0.04;
    const float desaturation = 0.15;
    float x = min(color.r, min(color.g, color.b));
    float offset = (x < 0.08) ? (x - 6.25 * x * x) : 0.04;
    color = max(color - offset, 0.0);
    float peak = max(color.r, max(color.g, color.b));
    if (peak < startCompression) {
        return color;
    }
    const float d = 1.0 - startCompression;
    float newPeak = 1.0 - d * d / (peak + d - startCompression);
    color *= newPeak / max(peak, 1e-6);
    float g = 1.0 - 1.0 / (desaturation * (peak - newPeak) + 1.0);
    return lerp(color, float3(newPeak, newPeak, newPeak), g);
}

// Cook-Torrance GGX PBR 核心函数
float distributionGGX(float NdotH, float roughness) {
    float a = max(roughness * roughness, 0.003);
    float a2 = a * a;
    float denom = NdotH * NdotH * (a2 - 1.0) + 1.0;
    return a2 / (3.14159265 * denom * denom + 1e-6);
}

float geometrySchlickGGX(float NdotV, float roughness) {
    float r = roughness + 1.0;
    float k = (r * r) / 8.0;
    return NdotV / (NdotV * (1.0 - k) + k + 1e-6);
}

float geometrySmith(float NdotV, float NdotL, float roughness) {
    return geometrySchlickGGX(NdotV, roughness) * geometrySchlickGGX(NdotL, roughness);
}

float3 fresnelSchlick(float cosTheta, float3 F0) {
    return F0 + (1.0 - F0) * pow(saturate(1.0 - cosTheta), 5.0);
}

// Brian Karis (UE4 / Frostbite) Split-Sum IBL 镜面反射近似：严格守恒能量，彻底消除非金属材质表面的油光塑料膜
float3 envBRDFApprox(float3 F0, float roughness, float NdotV) {
    const float4 c0 = float4(-1.0, -0.0275, -0.572, 0.022);
    const float4 c1 = float4( 1.0,  0.0425,  1.04,  -0.04);
    float4 r = roughness * c0 + c1;
    float a004 = min(r.x * r.x, exp2(-9.28 * NdotV)) * r.x + r.y;
    float2 AB = float2(-1.04, 1.04) * a004 + r.zw;
    // 对极低 F0 的哑光布料/皮肤抑制掠射角假反射
    float specOcclusion = saturate(50.0 * max(F0.r, max(F0.g, F0.b)));
    return max(F0 * AB.x + AB.y * specOcclusion, 0.0);
}

// 干净明亮的影棚环境光穹顶（Studio Softbox IBL）：随粗糙度自然模糊，金属呈现锐利柔光箱反射，哑光材质平滑柔和
float3 sampleStudioEnv(float3 R, float roughness, float3 camRight, float3 camUp, float3 camFront) {
    float y = R.y;
    float3 skyTop    = float3(1.02, 1.04, 1.08);
    float3 skyMid    = float3(0.76, 0.78, 0.82);
    float3 groundCol = float3(0.42, 0.41, 0.44);

    float3 env = (y >= 0.0)
        ? lerp(skyMid, skyTop, pow(saturate(y), 0.70))
        : lerp(skyMid * 0.82, groundCol, pow(saturate(-y), 0.75));

    // 高粗糙度下柔光箱完全散焦，仅低粗糙度金属/宝石/眼睛呈现清晰灯带反射
    float gloss = saturate(1.0 - roughness);
    float gloss2 = gloss * gloss;
    float sharp = lerp(2.0, 28.0, gloss2);

    float3 boxKey  = normalize(camFront * 0.65 + camRight * 0.55 + camUp * 0.52);
    float3 boxFill = normalize(camFront * 0.45 - camRight * 0.80 + camUp * 0.35);
    float3 boxTop  = normalize(float3(0.0, 0.94, 0.0) - camFront * 0.34);

    float s1 = pow(saturate(dot(R, boxKey)),  sharp)        * gloss2 * 1.35;
    float s2 = pow(saturate(dot(R, boxFill)), sharp * 0.75) * gloss2 * 0.85;
    float s3 = pow(saturate(dot(R, boxTop)),  sharp * 0.65) * gloss2 * 0.75;

    env += float3(1.02, 0.99, 0.95) * s1;
    env += float3(0.88, 0.94, 1.04) * s2;
    env += float3(0.96, 0.98, 1.02) * s3;
    return env;
}

float3 evalDirectLight(
    float3 N, float3 V, float3 L, float3 lightCol,
    float3 albedo, float roughness, float metalness, float3 F0,
    float wrap, bool isSkin
) {
    float rawNdotL = dot(N, L);
    float NdotL = saturate((rawNdotL + wrap) / (1.0 + wrap));
    if (NdotL <= 0.0001) return float3(0, 0, 0);

    float3 H = normalize(V + L);
    float NdotV = max(dot(N, V), 0.001);
    float NdotH = saturate(dot(N, H));
    float HdotV = saturate(dot(H, V));

    float D = distributionGGX(NdotH, roughness);
    float G = geometrySmith(NdotV, max(rawNdotL, 0.001), roughness);
    float3 F = fresnelSchlick(HdotV, F0);

    float3 spec = (D * G * F) / (4.0 * NdotV * max(rawNdotL, 0.001) + 0.001);
    float3 kD = (1.0 - F) * (1.0 - metalness);
    float3 diff = kD * albedo / 3.14159265;

    float3 outCol = (diff * NdotL + spec * saturate(rawNdotL)) * lightCol;

    // 皮肤明暗交界线温暖次表面散射（避免灰暗腊像感）
    if (isSkin) {
        float sssBand = saturate(1.0 - abs(rawNdotL * 1.35 + 0.08));
        sssBand *= sssBand;
        outCol += albedo * float3(0.95, 0.42, 0.28) * sssBand * 0.085 * lightCol;
    }
    return outCol;
}

float4 mesh_ps(VSOut i, bool isFrontFace : SV_IsFrontFace) : SV_Target {
    int shaderKind = (int)(uMatFlags.x + 0.5);
    bool hasCT     = uMatFlags.y > 0.5;
    int ctRows     = (int)(uMatFlags.z + 0.5);
    int matMode    = (int)(uMatFlags.w + 0.5); // 0=leg16, 1=dtPBR, 2=leg32

    bool hasDiff  = uTexFlags.x > 0.5;
    bool hasNorm  = uTexFlags.y > 0.5;
    int  maskMode = (int)(uTexFlags.z + 0.5); // 0=none, 1=_m, 2=_s
    bool hasMask  = maskMode > 0;
    bool hasIdx   = uTexFlags.w > 0.5;

    float4 diffSample = hasDiff ? tDiffuse.Sample(sLinear, i.uv) : float4(1, 1, 1, 1);
    float4 normSample = hasNorm ? tNormal.Sample(sLinear, i.uv)  : float4(0.5, 0.5, 1.0, 1.0);
    float4 maskSample = hasMask ? tMask.Sample(sLinear, i.uv)    : float4(1.0, 0.5, 0.5, 1.0);
    float4 idxSample  = hasIdx  ? tIndex.Sample(sLinear, i.uv)   : float4(0, 0, 0, 1);

    // Alpha 透明度与镂空裁剪判定
    float alpha = uTintColor.w;
    if (shaderKind == 2) { // ShaderHair: 法线贴图 Alpha 通道为发丝透明度
        alpha = hasNorm ? normSample.a : (hasDiff ? diffSample.a : 1.0);
    } else if (shaderKind == 5 && !hasDiff && hasNorm) { // charactertattoo.shpk 等无漫反射叠加层：法线 Alpha 为遮罩
        alpha *= normSample.a;
    } else if (hasDiff && !hasCT) {
        alpha *= diffSample.a;
    } else if (hasNorm && !hasIdx && matMode == 0 && !hasCT) {
        alpha *= normSample.a;
    } else if (hasNorm && matMode >= 1 && hasIdx) {
        // FF14 装备/武器法线贴图 B 通道存储镂空透明度（羽毛/蕾丝/链条边缘为 0，实体表面为 1）
        if (uEmissiveFlags.w > 0.5) {
            alpha *= normSample.b;
        } else if (shaderKind == 0 && normSample.b < 0.25) {
            discard;
        }
    }

    if (uEmissiveFlags.w > 0.5 && alpha < uSecondaryColor.w) {
        discard;
    }

    // 构造切线空间法线
    float3 N = normalize(i.worldN);
    if (!isFrontFace) {
        N = -N;
    }
    if (hasNorm) {
        float3 T = i.worldT.xyz - N * dot(i.worldT.xyz, N);
        float tLen = length(T);
        if (tLen > 1e-4) {
            T /= tLen;
            float3 B = cross(N, T) * i.worldT.w;
            float2 nxy = normSample.rg * 2.0 - 1.0;
            // 轻微平滑过强法线噪点并安全重构 Z 轴
            float nz = sqrt(saturate(1.0 - dot(nxy, nxy)));
            float3 tNorm = normalize(float3(nxy.x, nxy.y, max(nz, 0.12)));
            N = normalize(T * tNorm.x + B * tNorm.y + N * tNorm.z);
        }
    }

    // 计算 Albedo / Roughness / Metalness / SpecScale / Emissive / AO
    float3 albedo    = float3(0.78, 0.78, 0.78);
    float3 specTint  = float3(1.0, 1.0, 1.0);
    float3 emissive  = uEmissiveFlags.xyz;
    float  roughness = 0.65;
    float  metalness = 0.0;
    float  specScale = 0.55;
    float  ao        = 1.0;
    float  sheenRate = 0.0;

    if (hasCT && ctRows >= 16) {
        float3 ctDiff, ctSpec, ctEmis;
        float ctRough, ctMetal, ctExtra;

        if (matMode >= 1 && hasIdx && ctRows >= 32) {
            // 32 行 ColorTable（同时适用于 character.shpk 与 7.0 容器中的 characterlegacy.shpk）
            float rawIdx = idxSample.r * 15.0;
            int rowA = clamp((int)floor(rawIdx + 0.5) * 2, 0, 30);
            int rowB = min(rowA + 1, 31);
            float blend = saturate(idxSample.g);

            float4 dA = uColorTable[rowA * 3 + 0];
            float4 sA = uColorTable[rowA * 3 + 1];
            float4 eA = uColorTable[rowA * 3 + 2];
            float4 dB = uColorTable[rowB * 3 + 0];
            float4 sB = uColorTable[rowB * 3 + 1];
            float4 eB = uColorTable[rowB * 3 + 2];

            ctDiff  = lerp(dA.rgb, dB.rgb, blend);
            ctRough = lerp(dA.a,   dB.a,   blend);
            ctSpec  = lerp(sA.rgb, sB.rgb, blend);
            ctMetal = lerp(sA.a,   sB.a,   blend);
            ctEmis  = lerp(eA.rgb, eB.rgb, blend);
            ctExtra = lerp(eA.a,   eB.a,   blend);
        } else {
            // Legacy 16 行 ColorTable：_n.a 或 _id.r 编码行索引 (0..15)
            float rowF = (hasIdx ? idxSample.r : (hasNorm ? normSample.a : 0.0)) * 15.0;
            int row = clamp((int)floor(rowF + 0.5), 0, ctRows - 1);
            float4 dR = uColorTable[row * 3 + 0];
            float4 sR = uColorTable[row * 3 + 1];
            float4 eR = uColorTable[row * 3 + 2];

            ctDiff  = dR.rgb;
            ctRough = dR.a;
            ctSpec  = sR.rgb;
            ctMetal = sR.a;
            ctEmis  = eR.rgb;
            ctExtra = eR.a;
        }

        albedo    = max(ctDiff, 0.0);
        specTint  = max(ctSpec, 0.0);
        emissive += max(ctEmis, 0.0);
        metalness = saturate(ctMetal);

        if (hasDiff) {
            albedo *= srgbToLinear(diffSample.rgb);
        }

        if (matMode == 1) {
            // 原生 Dawntrail 7.0 PBR (character.shpk)
            roughness = clamp(ctRough, 0.12, 0.95);
            sheenRate = saturate(ctExtra);
            specScale = 0.85;
            if (maskMode == 1) {
                // _m.tex: R/B 含 AO 与表面遮蔽，G 为微表面粗糙度调制
                ao = lerp(0.52, 1.0, saturate(min(maskSample.r, maskSample.b)));
                roughness = clamp(roughness * lerp(0.72, 1.45, maskSample.g), 0.14, 0.96);
                specScale = lerp(0.35, 0.95, saturate(maskSample.r));
            } else if (maskMode == 2) {
                // 少数绑定 _s 镜面强度图的材质：不压暗漫反射/AO
                float sMap = saturate(dot(maskSample.rgb, float3(0.30, 0.59, 0.11)));
                specScale = sMap;
                roughness = clamp(lerp(max(roughness, 0.72), roughness, saturate(sMap * 1.5)), 0.16, 0.96);
            }
        } else {
            // 旧版着色器 (characterlegacy.shpk，含 7.0 32 行容器中的武器、旧装备、坐骑与怪物)
            roughness = clamp(ctRough, 0.24, 0.94);
            float ctSpecMask = saturate(ctExtra);
            specScale = lerp(0.18, 0.88, ctSpecMask);
            if (maskMode == 2) {
                // _s.tex 镜面强度贴图：决定高光强度与哑光区粗糙度，严禁当作 AO 压暗表面！
                float sMap = saturate(dot(maskSample.rgb, float3(0.30, 0.59, 0.11)));
                specScale *= sMap;
                roughness = clamp(lerp(max(roughness, 0.76), roughness, saturate(sMap * 1.6)), 0.24, 0.95);
                metalness *= saturate(sMap * 1.4);
            } else if (maskMode == 1) {
                // 旧版 _m.tex 多通道遮罩：G=漫反射/AO，R=高光强度
                ao = lerp(0.56, 1.0, saturate(maskSample.g));
                specScale *= lerp(0.25, 1.0, saturate(maskSample.r));
                roughness = clamp(lerp(max(roughness, 0.72), roughness, saturate(maskSample.r * 1.3)), 0.24, 0.95);
            }
        }
    } else {
        // 非 ColorTable 材质（皮肤 / 头发 / 瞳孔 / 玻璃 / 家具 / 独立贴图怪物）
        float3 baseTex = hasDiff ? srgbToLinear(diffSample.rgb) : float3(1.0, 1.0, 1.0);
        if (shaderKind == 1) { // ShaderSkin：柔和通透皮肤，杜绝塑料油光
            albedo = baseTex * uTintColor.rgb;
            roughness = hasMask ? clamp(lerp(0.68, 0.86, maskSample.g), 0.65, 0.88) : 0.76;
            metalness = 0.0;
            specScale = 0.36;
            ao = hasMask ? lerp(0.76, 1.0, saturate(maskSample.r)) : 1.0;
        } else if (shaderKind == 2) { // ShaderHair：柔和通透发丝与挑染（mask.r=发丝明暗，mask.b=挑染权重）
            float strand = hasMask ? maskSample.r : 0.85;
            float hiMask = hasMask ? saturate(maskSample.b) : 0.0;
            float3 hairCol = lerp(uTintColor.rgb, uSecondaryColor.rgb, hiMask);
            albedo = hairCol * lerp(0.74, 1.12, strand);
            roughness = hasMask ? clamp(lerp(0.42, 0.66, maskSample.g), 0.38, 0.72) : 0.52;
            metalness = 0.0;
            specScale = 0.48;
            ao = lerp(0.76, 1.0, strand);
        } else if (shaderKind == 3) { // ShaderIris：明亮清澈虹膜
            float irisMask = hasMask ? maskSample.g : 0.75;
            albedo = lerp(baseTex, baseTex * uTintColor.rgb * 1.55, saturate(irisMask));
            roughness = 0.14;
            metalness = 0.0;
            specScale = 1.0;
        } else if (shaderKind == 4) { // ShaderGlass：通透玻璃
            albedo = baseTex * uTintColor.rgb;
            roughness = 0.08;
            metalness = 0.10;
            specScale = 1.0;
        } else {
            albedo = baseTex * uTintColor.rgb;
            if (maskMode == 2) {
                float sMap = saturate(dot(maskSample.rgb, float3(0.30, 0.59, 0.11)));
                specScale = sMap;
                roughness = clamp(lerp(0.84, 0.36, sMap), 0.30, 0.94);
                metalness = saturate((sMap - 0.75) * 1.5);
            } else if (maskMode == 1) {
                ao = lerp(0.58, 1.0, saturate(maskSample.r));
                roughness = clamp(lerp(0.38, 0.88, maskSample.g), 0.28, 0.94);
                specScale = lerp(0.25, 0.85, saturate(1.0 - maskSample.g));
                metalness = 0.0;
            } else {
                roughness = 0.68;
                metalness = 0.0;
                specScale = 0.45;
            }
        }
    }

    // 轻微顶点 AO（防止部分模型未写顶点 AO 时被误压暗）
    float vAO = lerp(0.88, 1.0, saturate(i.vcolor.a));
    ao *= vAO;

    float3 V = normalize(uCameraPos.xyz - i.worldPos);
    float NdotV = max(dot(N, V), 0.001);
    float3 R = reflect(-V, N);

    // 构造相机正交基，使影棚主光/补光/轮廓光随视角联动，旋转至任意角度均明亮立体
    float3 camToTarget = uCamTarget.xyz - uCameraPos.xyz;
    float camLen = length(camToTarget);
    float3 camFwd = (camLen > 1e-4) ? (camToTarget / camLen) : float3(0, 0, -1);
    float3 worldUp = (abs(camFwd.y) > 0.96) ? float3(0, 0, 1) : float3(0, 1, 0);
    float3 camRight = normalize(cross(camFwd, worldUp));
    float3 camUp = cross(camRight, camFwd);
    float3 camFront = -camFwd; // 指向相机的正面方向

    // 基础反射率 F0：非金属按 specScale 精准控制（哑光材质低 F0 无油光），金属忠实取 albedo 本色避免暗色材质泛白
    float3 dielectricF0 = float3(0.04, 0.04, 0.04) * specScale * clamp(specTint, 0.55, 1.35);
    if (hasCT && matMode != 1) {
        // 旧版 Specular-Glossiness 管线：由 _s.tex 彩色高光强度直接驱动适度镜面反射，金属铆钉/饰片保持清晰光泽而不洗白底色
        float3 specRgb = (maskMode == 2) ? srgbToLinear(maskSample.rgb) : float3(1.0, 1.0, 1.0);
        dielectricF0 = clamp(specRgb * clamp(specTint, 0.4, 1.4) * specScale * 0.14, 0.0, 0.26);
    }
    float3 metalF0 = albedo;
    float3 F0 = lerp(dielectricF0, metalF0, metalness);

    bool isSkin = (shaderKind == 1);
    float wrap = isSkin ? 0.42 : 0.08; // 轻微柔光箱包裹，消除生硬黑边

    // 相机联动影棚三点柔光箱布光（明亮通透，细节清晰）
    float3 Lkey  = normalize(camFront * 0.72 + camRight * 0.46 + camUp * 0.52);
    float3 Lfill = normalize(camFront * 0.60 - camRight * 0.74 + camUp * 0.28);
    float3 Lrim  = normalize(-camFront * 0.66 - camRight * 0.40 + camUp * 0.63);

    float3 Lo = float3(0, 0, 0);
    Lo += evalDirectLight(N, V, Lkey,  float3(3.20, 3.16, 3.10), albedo, roughness, metalness, F0, wrap, isSkin);
    Lo += evalDirectLight(N, V, Lfill, float3(1.58, 1.64, 1.74), albedo, roughness, metalness, F0, wrap, isSkin);
    Lo += evalDirectLight(N, V, Lrim,  float3(1.15, 1.20, 1.28), albedo, roughness, metalness, F0, wrap * 0.4, false);

    // 丝绸 / 天鹅绒织物边缘微光泽 (Sheen)
    if (sheenRate > 0.04) {
        float fresnelSheen = pow(1.0 - NdotV, 3.8);
        Lo += albedo * fresnelSheen * sheenRate * 0.35;
    }

    // 头发柔和天使环高光带
    if (shaderKind == 2) {
        float3 H = normalize(V + Lkey);
        float hairGlint = pow(saturate(dot(N, H)), 24.0) * 0.22;
        Lo += lerp(uTintColor.rgb, float3(1.0, 1.0, 1.0), 0.45) * hairGlint;
    }

    // 瞳孔清澈眼神高光
    if (shaderKind == 3) {
        float3 H = normalize(V + Lkey);
        float catchlight = pow(saturate(dot(N, H)), 96.0) * 0.95;
        Lo += float3(1.0, 1.0, 1.0) * catchlight;
    }

    // 程序化 Studio IBL（明亮柔和穹顶漫反射 + Karis Split-Sum 能量守恒镜面反射）
    float3 envBRDF = envBRDFApprox(F0, roughness, NdotV);
    float3 kDenv = saturate(1.0 - envBRDF) * (1.0 - metalness);
    float3 irrSky = lerp(float3(0.50, 0.50, 0.54), float3(0.98, 1.00, 1.04), N.y * 0.5 + 0.5);
    float3 envSpec = sampleStudioEnv(R, roughness, camRight, camUp, camFront);
    float3 ambient = (kDenv * albedo * irrSky * 0.68 + envSpec * envBRDF * 0.78) * ao;

    float3 hdr = ambient + Lo + emissive * 1.15;
    float3 mapped = pbrNeutralToneMap(hdr * 1.04);
    float3 srgb = linearToSRGB(mapped);

    // 玻璃材质按菲涅尔增强边缘不透明度
    if (shaderKind == 4) {
        alpha = saturate(alpha + pow(1.0 - NdotV, 2.5) * 0.55);
    }

    return float4(srgb, saturate(alpha));
}
