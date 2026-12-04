// FFXIV 影棚级 PBR 离屏渲染着色器（HLSL 5.0 / Direct3D 11）
// 支持 1024x1024 3x3 PCF 方向自阴影、线性 HDR MSAA + Khronos PBR Neutral 全屏色调映射、
// FFXIV BINORMAL0 / TANGENT0 切线空间法线与发丝流向、Dawntrail 7.x 皮肤/双 Pass 发丝/角膜折射虹膜/眼周遮蔽/面纹/丝袜特化分支。

cbuffer FrameCB : register(b0) {
    float4x4 uViewProj;
    float4x4 uLightViewProj;
    float4   uCameraPos;      // xyz = camera world pos, w = darkTheme (1=dark, 0=light)
    float4   uCamTarget;      // xyz = camera look-at target, w = transparentBG (1/0)
    float4   uBoundsInfo;     // xyz = ground contact shadow center, w = ground radius
    float4   uViewport;       // x = width, y = height, z = invW, w = invH
    float4   uShadowInfo;     // x = invShadowSize (1/1024), y = depthBias, z = shadowStrength, w = shadowEnabled (1/0)
    float4   uLightDir;       // xyz = directional shadow key light dir, w = reserved
};

cbuffer MaterialCB : register(b1) {
    float4 uMatFlags;       // x = shaderKind (0..8), y = hasColorTable, z = colorTableRows (16/32), w = matMode (0=leg16, 1=dtPBR, 2=leg32)
    float4 uTexFlags;       // x = hasDiff, y = hasNorm, z = maskMode (0=none, 1=_m, 2=_s), w = hasIdx
    float4 uExtraTexFlags;  // x = hasDecal, y = normalScale, z = lipRoughnessScale, w = hairPass (0/1/2)
    float4 uTintColor;      // xyz = linear skin/hair/rightEye/tint, w = opacity
    float4 uSecondaryColor; // xyz = linear highlight color, w = alphaThreshold
    float4 uDiffuseFactor;  // xyz = raw mtrl g_DiffuseColor, w = alphaOffset
    float4 uEmissiveFlags;  // xyz = emissive factor, w = alphaTest (1/0)
    float4 uLipColor;       // xyz = linear lip color, w = lip intensity
    float4 uWhiteEyeColor;  // xyz = linear sclera color, w = irisThickness
    float4 uLeftEyeColor;   // xyz = linear left eye iris color, w = irisOptionColorRate
    float4 uDecalColor;     // xyz = linear face paint color, w = decal alpha
    float4 uOptionColor;    // xyz = linear tattoo/skin-bleed/stocking tint, w = isMultiplyBlend (1/0)
    // 压缩后的 32 行 ColorTable：每行 3 个 float4
    float4 uColorTable[96];
};

Texture2D              tDiffuse   : register(t0);
Texture2D              tNormal    : register(t1);
Texture2D              tMask      : register(t2);
Texture2D              tIndex     : register(t3);
Texture2D              tDecal     : register(t4);
Texture2D<float>       tShadowMap : register(t5);

SamplerState           sLinear    : register(s0);
SamplerComparisonState sShadow    : register(s1);
SamplerState           sClamp     : register(s2);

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

// Khronos PBR Neutral 色调映射（严格保留中性灰与自然肤色，柔和高光滚降）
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

// ---------- 1. 线性 HDR 影棚渐变背景 + 脚底柔光接触阴影 ----------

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
    if (uCamTarget.w > 0.5) {
        return float4(0.0, 0.0, 0.0, 0.0);
    }
    float2 d = i.uv - float2(0.5, 0.44);
    float rad = saturate(length(d * float2(1.12, 1.32)));
    float dark = uCameraPos.w;

    float3 lightCenter = srgbToLinear(float3(0.955, 0.960, 0.968));
    float3 lightEdge   = srgbToLinear(float3(0.860, 0.875, 0.898));
    float3 darkCenter  = srgbToLinear(float3(0.245, 0.258, 0.285));
    float3 darkEdge    = srgbToLinear(float3(0.135, 0.145, 0.168));

    float3 colLight = lerp(lightCenter, lightEdge, smoothstep(0.0, 1.0, rad));
    float3 colDark  = lerp(darkCenter,  darkEdge,  smoothstep(0.0, 1.0, rad));
    float3 col = lerp(colLight, colDark, dark);

    float horizon = smoothstep(0.58, 0.96, i.uv.y);
    col *= lerp(1.0, dark > 0.5 ? 0.84 : 0.95, horizon);
    return float4(col, 1.0);
}

struct GroundVSOut {
    float4 pos : SV_POSITION;
    float2 uv  : TEXCOORD0;
};

GroundVSOut ground_shadow_vs(uint vid : SV_VertexID) {
    static const float2 corners[6] = {
        float2(-1, -1), float2( 1, -1), float2( 1,  1),
        float2(-1, -1), float2( 1,  1), float2(-1,  1)
    };
    float2 c = corners[vid];
    float r = uBoundsInfo.w;
    float3 wp = float3(uBoundsInfo.x + c.x * r, uBoundsInfo.y + 0.001, uBoundsInfo.z + c.y * r);
    GroundVSOut o;
    o.pos = mul(float4(wp, 1.0), uViewProj);
    o.uv = c;
    return o;
}

float4 ground_shadow_ps(GroundVSOut i) : SV_Target {
    if (uCamTarget.w > 0.5) {
        discard;
    }
    float dist = length(i.uv);
    float falloff = exp(-dist * dist * 4.2) * smoothstep(1.0, 0.18, dist);
    float alpha = falloff * (uCameraPos.w > 0.5 ? 0.34 : 0.14);
    return float4(0.004, 0.005, 0.008, alpha);
}

// ---------- 2. 方向自阴影深度 Pass (1024x1024 R32_FLOAT) ----------

struct VSIn {
    float3 pos    : POSITION;
    float3 norm   : NORMAL;
    float4 binorm : BINORMAL;
    float4 flow   : TANGENT;
    float2 uv0    : TEXCOORD0;
    float2 uv1    : TEXCOORD1;
    float4 color  : COLOR0;
};

struct DepthVSOut {
    float4 pos  : SV_POSITION;
    float4 uv01 : TEXCOORD0;
};

DepthVSOut shadow_vs(VSIn v) {
    DepthVSOut o;
    o.pos = mul(float4(v.pos, 1.0), uLightViewProj);
    o.uv01 = float4(v.uv0, v.uv1);
    return o;
}

void shadow_ps(DepthVSOut i) {
    int shaderKind = (int)(uMatFlags.x + 0.5);
    bool hasCT   = uMatFlags.y > 0.5;
    int  matMode = (int)(uMatFlags.w + 0.5);
    bool hasDiff = uTexFlags.x > 0.5;
    bool hasNorm = uTexFlags.y > 0.5;
    bool hasIdx  = uTexFlags.w > 0.5;

    if (shaderKind == 2) { // Hair core cutout uses UV1 Normal alpha
        if (hasNorm) {
            float a = tNormal.Sample(sLinear, i.uv01.zw).a + uDiffuseFactor.w;
            clip(a - uSecondaryColor.w);
        }
        return;
    }

    if (uEmissiveFlags.w > 0.5) {
        float a = uTintColor.w;
        if (hasDiff && !hasCT) {
            a *= tDiffuse.Sample(sLinear, i.uv01.xy).a;
        } else if (hasNorm && matMode >= 1 && hasIdx) {
            a *= tNormal.Sample(sLinear, i.uv01.xy).b;
        } else if (hasNorm && !hasCT) {
            a *= tNormal.Sample(sLinear, i.uv01.xy).a;
        }
        clip(a - uSecondaryColor.w);
    } else if (shaderKind == 0 && hasNorm && matMode >= 1 && hasIdx) {
        if (tNormal.Sample(sLinear, i.uv01.xy).b < 0.25) {
            discard;
        }
    }
}

// ---------- 3. 3D 网格 FFXIV 主着色器（输出线性 HDR 空间） ----------

struct VSOut {
    float4 pos       : SV_POSITION;
    float3 worldPos  : TEXCOORD0;
    float3 worldN    : TEXCOORD1;
    float4 worldB    : TEXCOORD2;
    float4 worldFlow : TEXCOORD3;
    float4 uv01      : TEXCOORD4;
    float4 vcolor    : TEXCOORD5;
    float4 shadowPos : TEXCOORD6;
};

VSOut mesh_vs(VSIn v) {
    VSOut o;
    o.worldPos  = v.pos;
    o.worldN    = normalize(v.norm);
    o.worldB    = float4(normalize(v.binorm.xyz), v.binorm.w);
    o.worldFlow = float4(normalize(v.flow.xyz), v.flow.w);
    o.uv01      = float4(v.uv0, v.uv1);
    o.vcolor    = v.color;
    o.pos       = mul(float4(v.pos, 1.0), uViewProj);
    o.shadowPos = mul(float4(v.pos, 1.0), uLightViewProj);
    return o;
}

float computePCFShadow(float4 shadowPos, float3 Ngeom) {
    if (uShadowInfo.w < 0.5) {
        return 1.0;
    }
    float3 sp = shadowPos.xyz / max(shadowPos.w, 1e-6);
    float2 suv = float2(sp.x * 0.5 + 0.5, 0.5 - sp.y * 0.5);
    if (suv.x <= 0.002 || suv.x >= 0.998 || suv.y <= 0.002 || suv.y >= 0.998 || sp.z <= 0.0 || sp.z >= 1.0) {
        return 1.0;
    }
    float ndl = saturate(dot(Ngeom, normalize(uLightDir.xyz)));
    float bias = uShadowInfo.y + (1.0 - ndl) * uShadowInfo.y * 2.2;
    float cmpDepth = saturate(sp.z - bias);

    float texel = uShadowInfo.x;
    float sum = 0.0;
    [unroll]
    for (int oy = -1; oy <= 1; oy++) {
        [unroll]
        for (int ox = -1; ox <= 1; ox++) {
            sum += tShadowMap.SampleCmpLevelZero(sShadow, suv + float2(ox, oy) * texel, cmpDepth);
        }
    }
    float pcf = sum / 9.0;
    return lerp(1.0, pcf, uShadowInfo.z);
}

// Cook-Torrance GGX PBR 核心函数
float distributionGGX(float NdotH, float roughness) {
    float a = max(roughness * roughness, 0.0025);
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

float3 envBRDFApprox(float3 F0, float roughness, float NdotV) {
    const float4 c0 = float4(-1.0, -0.0275, -0.572, 0.022);
    const float4 c1 = float4( 1.0,  0.0425,  1.04,  -0.04);
    float4 r = roughness * c0 + c1;
    float a004 = min(r.x * r.x, exp2(-9.28 * NdotV)) * r.x + r.y;
    float2 AB = float2(-1.04, 1.04) * a004 + r.zw;
    float specOcclusion = saturate(50.0 * max(F0.r, max(F0.g, F0.b)));
    return max(F0 * AB.x + AB.y * specOcclusion, 0.0);
}

// 影棚三面中性柔光箱 IBL 环境反射
float3 sampleStudioEnv(float3 R, float roughness, float3 camRight, float3 camUp, float3 camFront) {
    float y = R.y;
    float3 skyTop    = float3(0.98, 0.99, 1.02);
    float3 skyMid    = float3(0.74, 0.75, 0.78);
    float3 groundCol = float3(0.40, 0.39, 0.41);

    float3 env = (y >= 0.0)
        ? lerp(skyMid, skyTop, pow(saturate(y), 0.72))
        : lerp(skyMid * 0.80, groundCol, pow(saturate(-y), 0.75));

    float gloss = saturate(1.0 - roughness);
    float gloss2 = gloss * gloss;
    float sharp = lerp(2.2, 34.0, gloss2);

    float3 boxKey  = normalize(camFront * 0.65 + camRight * 0.55 + camUp * 0.52);
    float3 boxFill = normalize(camFront * 0.45 - camRight * 0.80 + camUp * 0.35);
    float3 boxTop  = normalize(float3(0.0, 0.94, 0.0) - camFront * 0.34);

    float s1 = pow(saturate(dot(R, boxKey)),  sharp)        * gloss2 * 1.45;
    float s2 = pow(saturate(dot(R, boxFill)), sharp * 0.75) * gloss2 * 0.85;
    float s3 = pow(saturate(dot(R, boxTop)),  sharp * 0.65) * gloss2 * 0.80;

    env += float3(1.00, 0.99, 0.97) * s1;
    env += float3(0.92, 0.95, 1.00) * s2;
    env += float3(0.97, 0.98, 1.00) * s3;
    return env;
}

float3 evalDirectLight(
    float3 N, float3 V, float3 L, float3 lightCol,
    float3 albedo, float roughness, float metalness, float3 F0,
    float wrap, bool isSkin, float sssWeight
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

    // 皮肤明暗交界带温暖血色次表面散射（杜绝灰暗死黑边界）
    if (isSkin) {
        float sssBand = saturate(1.0 - abs(rawNdotL * 1.32 + 0.08));
        sssBand *= sssBand;
        outCol += albedo * float3(0.96, 0.44, 0.30) * sssBand * (0.045 + 0.075 * sssWeight) * lightCol;
    }
    return outCol;
}

// Kajiya-Kay 双瓣发丝各向异性高光
float evalKajiyaKay(float3 T, float3 N, float3 V, float3 L, float shift, float power) {
    float3 H = normalize(V + L);
    float3 Tshift = normalize(T + N * shift);
    float TdotH = dot(Tshift, H);
    float sinTH = sqrt(max(1.0 - TdotH * TdotH, 0.0));
    float dirAtten = smoothstep(-0.85, 0.15, TdotH);
    float NdotL = smoothstep(-0.35, 0.55, dot(N, L));
    return dirAtten * NdotL * pow(sinTH, power);
}

float4 mesh_ps(VSOut i, bool isFrontFace : SV_IsFrontFace) : SV_Target {
    int  shaderKind   = (int)(uMatFlags.x + 0.5);
    bool hasCT        = uMatFlags.y > 0.5;
    int  ctRows       = (int)(uMatFlags.z + 0.5);
    int  matMode      = (int)(uMatFlags.w + 0.5); // 0=leg16, 1=dtPBR, 2=leg32

    bool hasDiff      = uTexFlags.x > 0.5;
    bool hasNorm      = uTexFlags.y > 0.5;
    int  maskMode     = (int)(uTexFlags.z + 0.5); // 0=none, 1=_m, 2=_s
    bool hasMask      = maskMode > 0;
    bool hasIdx       = uTexFlags.w > 0.5;
    bool hasDecal     = uExtraTexFlags.x > 0.5;
    float normalScale = (uExtraTexFlags.y > 0.01) ? uExtraTexFlags.y : 1.0;
    float lipRoughMul = uExtraTexFlags.z;
    int  hairPass     = (int)(uExtraTexFlags.w + 0.5); // 0=tail/solid, 1=core, 2=fringe

    float2 uv0 = i.uv01.xy;
    float2 uv1 = i.uv01.zw;
    float2 normUV = (shaderKind == 2) ? uv1 : uv0;

    float4 diffSample = hasDiff ? tDiffuse.Sample(sLinear, uv0) : float4(1, 1, 1, 1);
    float4 normSample = hasNorm ? tNormal.Sample(sLinear, normUV) : float4(0.5, 0.5, 1.0, 1.0);
    float4 maskSample = hasMask ? tMask.Sample(sLinear, uv0)     : float4(1.0, 0.5, 0.5, 1.0);
    float4 idxSample  = hasIdx  ? tIndex.Sample(sLinear, uv0)    : float4(0, 0, 0, 1);

    // ShaderOcclusion (6)：眼眶/泪阜正片叠底环境遮蔽，输出乘色混合因子（HDR 线性空间乘法）
    if (shaderKind == 6) {
        float occ = hasNorm ? saturate(normSample.a * i.vcolor.a * 0.70) : 0.0;
        if (occ <= 0.005) {
            discard;
        }
        float3 mulCol = lerp(float3(1.0, 1.0, 1.0), float3(0.58, 0.45, 0.42), occ);
        return float4(mulCol, 1.0);
    }

    // Alpha 透明度与镂空裁剪判定
    float alpha = uTintColor.w;
    if (shaderKind == 2) { // ShaderHair：从 UV1 Normal.a 获取发丝覆盖度
        alpha = hasNorm ? saturate(normSample.a + uDiffuseFactor.w) : (hasDiff ? diffSample.a : 1.0);
        if (hairPass == 1) {
            clip(alpha - uSecondaryColor.w);
            alpha = 1.0;
        } else if (hairPass == 2) {
            clip(alpha - uSecondaryColor.w);
            alpha = saturate((alpha - uSecondaryColor.w) / 0.65);
        }
    } else if (shaderKind == 7) { // ShaderTattoo：法线 Alpha * 顶点 Alpha
        alpha *= hasNorm ? saturate(normSample.a * i.vcolor.a) : i.vcolor.a;
        clip(alpha - uSecondaryColor.w);
    } else if (shaderKind == 5 && !hasDiff && hasNorm) {
        alpha *= normSample.a;
    } else if (hasDiff && !hasCT) {
        alpha *= diffSample.a;
    } else if (hasNorm && !hasIdx && matMode == 0 && !hasCT) {
        alpha *= normSample.a;
    } else if (hasNorm && matMode >= 1 && hasIdx) {
        if (uEmissiveFlags.w > 0.5) {
            alpha *= normSample.b;
        } else if (shaderKind == 0 && normSample.b < 0.25) {
            discard;
        }
    }

    if (shaderKind != 2 && shaderKind != 7 && uEmissiveFlags.w > 0.5 && alpha < uSecondaryColor.w) {
        discard;
    }

    // 几何法线（供眼球角膜高光/阴影偏移）与 FFXIV BINORMAL0 切线空间重构
    float3 Ngeom = normalize(i.worldN);
    if (!isFrontFace) {
        Ngeom = -Ngeom;
    }
    float3 N = Ngeom;
    float3 T = float3(1, 0, 0);
    float3 B = float3(0, 1, 0);
    float3 B_in = i.worldB.xyz - N * dot(i.worldB.xyz, N);
    float bLen = length(B_in);
    if (bLen > 1e-4) {
        B_in /= bLen;
        T = normalize(cross(N, B_in) * i.worldB.w);
        B = normalize(cross(T, N) * i.worldB.w);
        if (hasNorm) {
            float2 nxy = (normSample.rg * 2.0 - 1.0) * normalScale;
            float nz = sqrt(saturate(1.0 - dot(nxy, nxy)));
            float3 tNorm = normalize(float3(nxy.x, nxy.y, max(nz, 0.14)));
            N = normalize(T * tNorm.x + B * tNorm.y + N * tNorm.z);
        }
    }

    float3 V = normalize(uCameraPos.xyz - i.worldPos);
    float NdotV = max(dot(N, V), 0.001);

    // 计算基础 PBR 参数
    float3 albedo    = float3(0.78, 0.78, 0.78);
    float3 specTint  = float3(1.0, 1.0, 1.0);
    float3 emissive  = uEmissiveFlags.xyz;
    float  roughness = 0.65;
    float  metalness = 0.0;
    float  specScale = 0.55;
    float  ao        = 1.0;
    float  sheenRate = 0.0;
    float  sssWeight = 0.0;

    if (hasCT && ctRows >= 16) {
        float3 ctDiff, ctSpec, ctEmis;
        float ctRough, ctMetal, ctExtra;

        if (matMode >= 1 && hasIdx && ctRows >= 32) {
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
            roughness = clamp(ctRough, 0.12, 0.95);
            sheenRate = saturate(ctExtra);
            specScale = 0.85;
            if (maskMode == 1) {
                ao = lerp(0.56, 1.0, saturate(min(maskSample.r, maskSample.b)));
                roughness = clamp(roughness * lerp(0.72, 1.45, maskSample.g), 0.14, 0.96);
                specScale = lerp(0.35, 0.95, saturate(maskSample.r));
            } else if (maskMode == 2) {
                float sMap = saturate(dot(maskSample.rgb, float3(0.30, 0.59, 0.11)));
                specScale = sMap;
                roughness = clamp(lerp(max(roughness, 0.72), roughness, saturate(sMap * 1.5)), 0.16, 0.96);
            }
        } else {
            roughness = clamp(ctRough, 0.24, 0.94);
            float ctSpecMask = saturate(ctExtra);
            specScale = lerp(0.18, 0.88, ctSpecMask);
            if (maskMode == 2) {
                float sMap = saturate(dot(maskSample.rgb, float3(0.30, 0.59, 0.11)));
                specScale *= sMap;
                roughness = clamp(lerp(max(roughness, 0.76), roughness, saturate(sMap * 1.6)), 0.24, 0.95);
                metalness *= saturate(sMap * 1.4);
            } else if (maskMode == 1) {
                ao = lerp(0.60, 1.0, saturate(maskSample.g));
                specScale *= lerp(0.25, 1.0, saturate(maskSample.r));
                roughness = clamp(lerp(max(roughness, 0.72), roughness, saturate(maskSample.r * 1.3)), 0.24, 0.95);
            }
        }
    } else {
        float3 baseTex = hasDiff ? srgbToLinear(diffSample.rgb) : float3(1.0, 1.0, 1.0);
        if (shaderKind == 1) { // ShaderSkin：肤色影响 + 唇彩 + 面部彩绘 + 次表面散射
            float skinInfluence = hasNorm ? saturate(normSample.b) : 1.0;
            albedo = baseTex * lerp(float3(1.0, 1.0, 1.0), uTintColor.rgb, skinInfluence);

            float lipMask = saturate((hasNorm ? normSample.a : 0.0) * uLipColor.w);
            albedo = lerp(albedo, baseTex * uLipColor.rgb, lipMask);

            if (hasDecal && uv1.x >= 0.0 && uv1.x <= 1.0 && uv1.y >= 0.0 && uv1.y <= 1.0) {
                // FF14 面妆贴图（BC4/L8）仅 R 通道存放覆盖度遮罩，Alpha 恒为 1.0，须使用 Clamp 采样
                float4 decS = tDecal.Sample(sClamp, uv1);
                float decA = saturate(decS.r * uDecalColor.w * i.vcolor.a);
                albedo = lerp(albedo, uDecalColor.rgb, decA);
            }

            float rawRough = hasMask ? clamp(lerp(0.34, 0.84, maskSample.g), 0.30, 0.88) : 0.72;
            roughness = clamp(rawRough * lerp(1.0, max(lipRoughMul, 0.35), lipMask), 0.28, 0.88);
            metalness = 0.0;
            specScale = hasMask ? lerp(0.20, 0.44, saturate(maskSample.r)) : 0.28;
            ao = hasMask ? lerp(0.68, 1.0, saturate(maskSample.r * i.vcolor.b)) : 1.0;
            sssWeight = hasMask ? saturate(maskSample.b) : 0.65;
        } else if (shaderKind == 2) { // ShaderHair：UV1.b 挑染混合 + mask.a^2 * DiffuseColor^2 发丝明暗
            float hiMask = hasNorm ? saturate((normSample.b - 0.015) * 1.015228) : 0.0;
            float3 hairCol = lerp(uTintColor.rgb, uSecondaryColor.rgb, hiMask);
            float3 diffGain = clamp(uDiffuseFactor.rgb * uDiffuseFactor.rgb, 0.65, 2.4);
            float strandVal = hasMask ? (maskSample.a * maskSample.a) : 0.75;
            float3 vcTint = lerp(float3(0.75, 0.75, 0.75), i.vcolor.rgb * i.vcolor.rgb, 0.65);
            albedo = hairCol * strandVal * diffGain * vcTint;
            roughness = hasMask ? clamp(lerp(0.34, 0.64, maskSample.g), 0.30, 0.72) : 0.46;
            metalness = 0.0;
            specScale = 0.44;
            ao = hasMask ? lerp(0.58, 1.0, saturate(maskSample.r)) : 0.90;
        } else if (shaderKind == 3) { // ShaderIris：左右异色瞳 + 角膜折射视差 + mask.b 虹膜蒙版
            float2 irisOff = uv0 - float2(0.5, 0.5);
            float eyeWeightSum = i.vcolor.r + i.vcolor.g;
            float3 eyeTint = (eyeWeightSum > 0.01)
                ? ((uLeftEyeColor.rgb * i.vcolor.r + uTintColor.rgb * i.vcolor.g) / max(eyeWeightSum, 0.01))
                : uTintColor.rgb;

            float irisMask = hasMask ? saturate(maskSample.b) : saturate(1.0 - length(irisOff) * 4.2);
            float2 vTan = float2(dot(V, T), dot(V, B));
            float2 refrUV = uv0 - vTan * (0.042 * max(uWhiteEyeColor.w, 0.25) * irisMask);
            float3 refrDiff = hasDiff ? srgbToLinear(tDiffuse.Sample(sLinear, refrUV).rgb) : baseTex;

            float3 irisCol = refrDiff * eyeTint * 1.48;
            float3 scleraCol = baseTex * uWhiteEyeColor.rgb * lerp(float3(1.0, 1.0, 1.0), uOptionColor.rgb, 0.14);
            albedo = lerp(scleraCol, irisCol, irisMask);
            // 外角膜保持超光滑湿润，高光改用平滑几何法线 Ngeom 采样
            N = lerp(N, Ngeom, 0.85);
            roughness = lerp(0.10, 0.045, irisMask);
            metalness = 0.0;
            specScale = 1.0;
            ao = lerp(0.86, 1.0, hasMask ? saturate(maskSample.r) : 1.0);
        } else if (shaderKind == 4) { // ShaderGlass：通透玻璃
            albedo = baseTex * uTintColor.rgb;
            roughness = 0.08;
            metalness = 0.10;
            specScale = 1.0;
        } else if (shaderKind == 7) { // ShaderTattoo：面部特征/角鳞/面纹
            float tBlend = hasNorm ? saturate(normSample.b) : 0.0;
            float3 df = clamp(uDiffuseFactor.rgb * uDiffuseFactor.rgb, 0.5, 2.0);
            albedo = lerp(srgbToLinear(i.vcolor.rgb), uOptionColor.rgb, tBlend) * df;
            roughness = hasMask ? clamp(lerp(0.38, 0.82, maskSample.g), 0.32, 0.86) : 0.65;
            metalness = 0.0;
            specScale = 0.36;
        } else if (shaderKind == 8) { // ShaderStockings：丝袜/透肤渐变
            float peek = pow(saturate(1.0 - NdotV), 1.4);
            float3 skinBg = uTintColor.rgb;
            float3 stockingCol = max(uOptionColor.rgb, float3(0.02, 0.02, 0.02));
            albedo = lerp(skinBg * lerp(0.45, 0.85, stockingCol), stockingCol * baseTex, lerp(0.38, 0.88, peek));
            roughness = hasMask ? clamp(lerp(0.42, 0.78, maskSample.g), 0.38, 0.82) : 0.54;
            metalness = 0.0;
            specScale = 0.42;
            sheenRate = 0.32;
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

    if (shaderKind != 1 && shaderKind != 2 && shaderKind != 7) {
        ao *= lerp(0.88, 1.0, saturate(i.vcolor.a));
    }

    float3 R = reflect(-V, N);

    // 相机正交基 + 中性影棚三点柔光箱（3200K/6000K 不过度偏色，保留角色原貌）
    float3 camToTarget = uCamTarget.xyz - uCameraPos.xyz;
    float camLen = length(camToTarget);
    float3 camFwd = (camLen > 1e-4) ? (camToTarget / camLen) : float3(0, 0, -1);
    float3 worldUp = (abs(camFwd.y) > 0.96) ? float3(0, 0, 1) : float3(0, 1, 0);
    float3 camRight = normalize(cross(camFwd, worldUp));
    float3 camUp = cross(camRight, camFwd);
    float3 camFront = -camFwd;

    float3 dielectricF0 = float3(0.04, 0.04, 0.04) * specScale * clamp(specTint, 0.55, 1.35);
    if (hasCT && matMode != 1) {
        float3 specRgb = (maskMode == 2) ? srgbToLinear(maskSample.rgb) : float3(1.0, 1.0, 1.0);
        dielectricF0 = clamp(specRgb * clamp(specTint, 0.4, 1.4) * specScale * 0.14, 0.0, 0.26);
    }
    float3 metalF0 = albedo;
    float3 F0 = lerp(dielectricF0, metalF0, metalness);

    bool isSkin = (shaderKind == 1);
    float wrap = isSkin ? lerp(0.28, 0.50, sssWeight) : 0.10;

    float3 Lkey  = normalize(camFront * 0.68 + camRight * 0.48 + camUp * 0.55);
    float3 Lfill = normalize(camFront * 0.60 - camRight * 0.74 + camUp * 0.28);
    float3 Lrim  = normalize(-camFront * 0.66 - camRight * 0.40 + camUp * 0.63);

    float shadowKey = (shaderKind == 3) ? 1.0 : computePCFShadow(i.shadowPos, Ngeom);

    float3 Lo = float3(0, 0, 0);
    Lo += evalDirectLight(N, V, Lkey,  float3(2.95, 2.92, 2.88) * shadowKey, albedo, roughness, metalness, F0, wrap, isSkin, sssWeight);
    Lo += evalDirectLight(N, V, Lfill, float3(1.52, 1.56, 1.62), albedo, roughness, metalness, F0, wrap, isSkin, sssWeight);
    Lo += evalDirectLight(N, V, Lrim,  float3(1.08, 1.12, 1.18), albedo, roughness, metalness, F0, wrap * 0.35, false, 0.0);

    // 丝绸 / 丝袜微绒光泽 (Sheen)
    if (sheenRate > 0.04) {
        float fresnelSheen = pow(1.0 - NdotV, 3.6);
        Lo += albedo * fresnelSheen * sheenRate * 0.34;
    }

    // 发丝双瓣 Kajiya-Kay 各向异性高光
    if (shaderKind == 2) {
        float3 Tstrand = normalize(i.worldFlow.xyz);
        float kkMask = hasMask ? saturate(maskSample.r) : 0.8;
        float kPrimary = evalKajiyaKay(Tstrand, N, V, Lkey, -0.10, lerp(36.0, 92.0, 1.0 - roughness));
        float kSecondary = evalKajiyaKay(Tstrand, N, V, Lkey, 0.16, lerp(16.0, 44.0, 1.0 - roughness));
        Lo += (float3(1.0, 0.99, 0.97) * kPrimary * 0.30 + lerp(uTintColor.rgb, float3(1, 1, 1), 0.35) * kSecondary * 0.24) * kkMask * shadowKey;
    }

    // 眼球角膜湿润双柔光箱高光反射 (Catchlights)
    if (shaderKind == 3) {
        float3 H1 = normalize(V + Lkey);
        float3 H2 = normalize(V + Lfill);
        float c1 = smoothstep(0.992, 0.9992, dot(Ngeom, H1)) * 2.2 + pow(saturate(dot(Ngeom, H1)), 96.0) * 0.55;
        float c2 = smoothstep(0.994, 0.9994, dot(Ngeom, H2)) * 1.1;
        Lo += float3(1.0, 0.99, 0.98) * (c1 + c2);
    }

    // 影棚半球 IBL 漫反射 + Karis Split-Sum 镜面反射
    float3 envBRDF = envBRDFApprox(F0, roughness, NdotV);
    float3 kDenv = saturate(1.0 - envBRDF) * (1.0 - metalness);
    float3 irrSky = lerp(float3(0.48, 0.48, 0.51), float3(0.96, 0.98, 1.01), N.y * 0.5 + 0.5);
    float3 envSpec = sampleStudioEnv(R, roughness, camRight, camUp, camFront);
    float3 ambient = (kDenv * albedo * irrSky * 0.64 + envSpec * envBRDF * 0.72) * ao;

    float3 hdr = ambient + Lo + emissive * 1.15;

    if (shaderKind == 4) {
        alpha = saturate(alpha + pow(1.0 - NdotV, 2.5) * 0.55);
    }

    return float4(max(hdr, 0.0), saturate(alpha));
}

// ---------- 4. 线性 HDR -> sRGB 全屏后处理 Pass (Khronos PBR Neutral) ----------

BGVSOut tonemap_vs(uint vid : SV_VertexID) {
    BGVSOut o;
    float2 p = float2((vid == 1) ? 3.0 : -1.0, (vid == 2) ? 3.0 : -1.0);
    o.pos = float4(p, 0.5, 1.0);
    o.uv = float2(p.x * 0.5 + 0.5, 0.5 - p.y * 0.5);
    return o;
}

float4 tonemap_ps(BGVSOut i) : SV_Target {
    float4 hdr = tDiffuse.Sample(sClamp, i.uv);
    if (hdr.a < 0.001) {
        return float4(0.0, 0.0, 0.0, 0.0);
    }
    float3 mapped = pbrNeutralToneMap(max(hdr.rgb, 0.0) * 1.04);
    float3 srgb = linearToSRGB(mapped);
    return float4(srgb, saturate(hdr.a));
}
