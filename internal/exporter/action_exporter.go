package exporter

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/i18n"
)

// ActionExportFormat 定义职业技能表的导出格式。
type ActionExportFormat string

const (
	ActionExportImage ActionExportFormat = "image"
	ActionExportExcel ActionExportFormat = "xlsx"
	ActionExportBoth  ActionExportFormat = "both"
)

// ActionExportMode 定义导出 PvE 或 PvP 技能表。
type ActionExportMode string

const (
	ActionExportPvE ActionExportMode = "pve"
	ActionExportPvP ActionExportMode = "pvp"
)

const (
	// DefaultMaxActionSliceBytes 严格控制单张切分图不超过 4 MB（4,000,000 字节，同时小于 4 MiB）。
	DefaultMaxActionSliceBytes = 4_000_000
	// DefaultActionPageHeightDIP 为每张切分图片设定的目标逻辑阅读高度（2.0x 分辨率下约 4800 px）。
	DefaultActionPageHeightDIP = 2400
)

// ActionExportOptions 描述一次职业技能表导出任务的完整配置。
type ActionExportOptions struct {
	JobID               int
	Mode                ActionExportMode
	Format              ActionExportFormat
	Lang                i18n.Lang
	ToZip               bool
	OutputPath          string
	MaxSliceBytes       int
	TargetPageHeightDIP int
}

// ActionExportProgress 汇报职业技能表导出任务的实时进度与结果摘要。
type ActionExportProgress struct {
	IsRunning      bool
	IsCompleted    bool
	IsCancelled    bool
	Percent        int
	Stage          string
	CurrentItem    string
	OutputPath     string
	TotalItems     int
	FullImageBytes int
	SliceCount     int
	MaxSliceBytes  int
	XLSXBytes      int
	ErrorMessage   string
}

// ActionSheetRow 表示技能表（图像或 Excel）中的单个完整技能或特性条目。
type ActionSheetRow struct {
	ID               int
	IsTrait          bool
	Source           string // "action" | "craft" | "trait"
	Name             string
	NameZh           string
	NameJa           string
	NameEn           string
	IconID           int
	ClassJobIconID   int
	ClassJobName     string
	ClassJobCategory string
	CategoryName     string
	Level            int
	CastText         string
	RecastText       string
	ChargesText      string
	MaxCharges       int
	CostText         string
	RangeText        string
	RadiusText       string
	Description      string
	RelationsText    string
	AozNumber        int
	AozRank          int
	AozLore          string
	IsRoleAction     bool
	IsDerived        bool
	IsSpecialist     bool
	IsPvP            bool
}

// ActionSheetSection 表示技能表中的一个分组区块（如职业技能、特职技能、职能技能、职业特性）。
type ActionSheetSection struct {
	Key     string
	Title   string
	IsTrait bool
	Rows    []ActionSheetRow
}

// ActionSheetDocument 汇总单个职业在指定模式下用于图片渲染与 Excel 生成的完整结构化数据。
type ActionSheetDocument struct {
	Job            gamedata.JobSkillGroup
	Mode           ActionExportMode
	Lang           i18n.Lang
	GameVersion    string
	SheetTitle     string
	PvPHasteNotice string
	Sections       []ActionSheetSection
	TotalItems     int
	SkillCount     int
	RoleCount      int
	TraitCount     int
}

// ActionService 负责将职业技能数据导出为高清晰度完整/切分图片与 Excel 工作簿。
type ActionService struct {
	gameSvc *gamedata.Service

	// 供单元测试替换图标读取，正常运行时为空
	iconLoader func(iconID int) (*image.RGBA, error)

	mu       sync.Mutex
	progress *ActionExportProgress
	cancelFn context.CancelFunc
}

// NewActionService 创建职业技能表导出服务。
func NewActionService(gameSvc *gamedata.Service) *ActionService {
	return &ActionService{gameSvc: gameSvc}
}

// GetProgress 获取当前职业技能导出任务的最新进度快照。
func (s *ActionService) GetProgress() *ActionExportProgress {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.progress == nil {
		return nil
	}
	cp := *s.progress
	return &cp
}

// Cancel 中断当前运行中的职业技能导出任务。
func (s *ActionService) Cancel() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.progress != nil && s.progress.IsRunning && s.cancelFn != nil {
		s.cancelFn()
		return true
	}
	return false
}

// DefaultActionExportBaseName 返回规范化后的职业技能导出基础名称（不含扩展名）。
func DefaultActionExportBaseName(job gamedata.JobSkillGroup, mode ActionExportMode) string {
	name := SanitizeFileName(job.NameCn)
	if name == "" {
		name = SanitizeFileName(job.Abbreviation)
	}
	if name == "" {
		name = fmt.Sprintf("job_%d", job.ID)
	}
	modeTag := "PvE"
	if mode == ActionExportPvP {
		modeTag = "PvP"
	}
	if abbr := SanitizeFileName(job.Abbreviation); abbr != "" && !strings.Contains(name, abbr) {
		return fmt.Sprintf("%s_%s_%s", name, abbr, modeTag)
	}
	return fmt.Sprintf("%s_%s", name, modeTag)
}

// ActionFullImageFileName 返回完整长图的导出文件名。
func ActionFullImageFileName(base string, lang i18n.Lang) string {
	return fmt.Sprintf("%s_%s.png", base, SanitizeFileName(i18n.T(lang, "actions_export.file_suffix_full")))
}

// ActionSliceImageFileName 返回第 idx（从 1 开始）张切分图片的导出文件名。
func ActionSliceImageFileName(base string, idx, total int) string {
	width := 2
	if total >= 100 {
		width = 3
	}
	return fmt.Sprintf("%s_%0*d.png", base, width, idx)
}

// ActionXLSXFileName 返回 Excel 工作簿的导出文件名。
func ActionXLSXFileName(base string, lang i18n.Lang) string {
	return fmt.Sprintf("%s_%s.xlsx", base, SanitizeFileName(i18n.T(lang, "actions_export.file_suffix_xlsx")))
}

// FormatActionBytes 将字节数格式化为易读的文件大小字符串（按十进制 MB 与 4 MB 上限对齐）。
func FormatActionBytes(n int) string {
	if n <= 0 {
		return "0 B"
	}
	if n >= 1_000_000 {
		return fmt.Sprintf("%.2f MB", float64(n)/1_000_000.0)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.0f KB", float64(n)/1_000.0)
	}
	return fmt.Sprintf("%d B", n)
}

// BuildActionSheetDocument 从游戏数据服务构建指定职业与模式的技能表文档。
func BuildActionSheetDocument(gameSvc *gamedata.Service, jobID int, mode ActionExportMode, lang i18n.Lang) (*ActionSheetDocument, error) {
	if gameSvc == nil {
		return nil, errors.New("gamedata service is nil")
	}
	roster := gameSvc.GetJobSkillRoster(jobID)
	if roster == nil {
		return nil, fmt.Errorf("未找到职业 #%d 的技能数据", jobID)
	}
	ver := gameSvc.GetSystemStatus().PrimaryVersion
	return BuildActionSheetDocumentFromResolver(roster, mode, lang, ver, gameSvc.GetActionDetail)
}

// BuildActionSheetDocumentFromResolver 基于给定的技能清单与详情解析函数构建技能表文档（便于无数据源单元测试）。
func BuildActionSheetDocumentFromResolver(
	roster *gamedata.JobSkillRoster,
	mode ActionExportMode,
	lang i18n.Lang,
	gameVersion string,
	resolveAction func(id, contextJobID int) *gamedata.JobActionEntry,
) (*ActionSheetDocument, error) {
	if roster == nil {
		return nil, errors.New("roster is nil")
	}
	if mode != ActionExportPvP {
		mode = ActionExportPvE
	} else if !roster.Job.HasPvP {
		mode = ActionExportPvE
	}
	lang = i18n.NormalizeLang(string(lang))

	doc := &ActionSheetDocument{
		Job:         roster.Job,
		Mode:        mode,
		Lang:        lang,
		GameVersion: strings.TrimSpace(gameVersion),
	}
	if mode == ActionExportPvP {
		doc.SheetTitle = i18n.T(lang, "actions_export.sheet_title_pvp")
		if roster.Job.PvPHastePercent > 0 {
			doc.PvPHasteNotice = i18n.Tf(lang, "actions.pvp_haste_notice",
				"job", roster.Job.NameCn,
				"pct", strconv.Itoa(roster.Job.PvPHastePercent),
			)
		}
	} else {
		doc.SheetTitle = i18n.T(lang, "actions_export.sheet_title_pve")
	}

	buildActionSection := func(key, title string, ids []int, isRoleGroup bool) {
		if len(ids) == 0 || resolveAction == nil {
			return
		}
		rows := make([]ActionSheetRow, 0, len(ids))
		for _, id := range ids {
			act := resolveAction(id, roster.Job.ID)
			if act == nil {
				continue
			}
			row := buildActionSheetRow(roster.Job, act, lang)
			rows = append(rows, row)
			if isRoleGroup || act.IsRoleAction {
				doc.RoleCount++
			} else {
				doc.SkillCount++
			}
		}
		if len(rows) > 0 {
			doc.Sections = append(doc.Sections, ActionSheetSection{
				Key:   key,
				Title: title,
				Rows:  rows,
			})
			doc.TotalItems += len(rows)
		}
	}

	if mode == ActionExportPvP {
		buildActionSection("pvp-gen", i18n.T(lang, "actions.pvp_group_general"), roster.PvPGeneralActions, false)
		buildActionSection("pvp-lb", i18n.T(lang, "actions.pvp_group_limitbreak"), roster.PvPLimitBreakActions, false)
		buildActionSection("pvp-com", i18n.T(lang, "actions.pvp_group_common"), roster.PvPCommonActions, false)
		buildActionSection("pvp-role", i18n.T(lang, "actions.pvp_group_role"), roster.PvPRoleActions, true)
	} else {
		if len(roster.PvEBaseActions) > 0 {
			title := i18n.Tf(lang, "actions.group_base_class", "job", roster.Job.ParentNameCn)
			if roster.Job.ParentNameCn == "" {
				title = i18n.T(lang, "actions.group_class_skills")
			}
			buildActionSection("pve-base", title, roster.PvEBaseActions, false)
		}
		if len(roster.PvEJobActions) > 0 {
			title := i18n.T(lang, "actions.group_job_skills")
			if roster.Job.ParentID == 0 && (roster.Job.RoleGroup == gamedata.JobRoleCrafter || roster.Job.RoleGroup == gamedata.JobRoleGatherer) {
				title = i18n.T(lang, "actions.group_class_skills")
			}
			buildActionSection("pve-job", title, roster.PvEJobActions, false)
		}
		buildActionSection("pve-role", i18n.T(lang, "actions.group_role"), roster.PvERoleActions, true)

		if len(roster.PvETraits) > 0 {
			traitRows := make([]ActionSheetRow, 0, len(roster.PvETraits))
			for _, tr := range roster.PvETraits {
				traitRows = append(traitRows, buildTraitSheetRow(roster.Job, tr, lang))
			}
			doc.Sections = append(doc.Sections, ActionSheetSection{
				Key:     "pve-trait",
				Title:   i18n.T(lang, "actions.group_traits"),
				IsTrait: true,
				Rows:    traitRows,
			})
			doc.TraitCount = len(traitRows)
			doc.TotalItems += len(traitRows)
		}
	}

	if doc.TotalItems == 0 {
		return nil, errors.New(i18n.T(lang, "actions_export.err_no_data"))
	}
	return doc, nil
}

func buildActionSheetRow(job gamedata.JobSkillGroup, act *gamedata.JobActionEntry, lang i18n.Lang) ActionSheetRow {
	jobIconID := 0
	if act.ClassJobID > 0 {
		jobIconID = 62100 + act.ClassJobID
	} else if act.IsRoleAction {
		jobIconID = job.IconID
	}

	costText := strings.TrimSpace(act.CostLabel)
	if costText == "" {
		costText = "-"
	}
	chargesText := ""
	if act.MaxCharges > 1 {
		chargesText = i18n.Tf(lang, "actions.charges_badge", "count", strconv.Itoa(act.MaxCharges))
	}

	return ActionSheetRow{
		ID:               act.ID,
		Source:           act.Source,
		Name:             act.NameCn,
		NameZh:           act.NameZh,
		NameJa:           act.NameJa,
		NameEn:           act.NameEn,
		IconID:           act.IconID,
		ClassJobIconID:   jobIconID,
		ClassJobName:     act.ClassJobName,
		ClassJobCategory: act.ClassJobCategory,
		CategoryName:     act.CategoryName,
		Level:            act.Level,
		CastText:         formatActionDurationExport(lang, act.CastTime100ms, true),
		RecastText:       formatActionDurationExport(lang, act.RecastTime100ms, false),
		ChargesText:      chargesText,
		MaxCharges:       act.MaxCharges,
		CostText:         costText,
		RangeText:        formatActionRangeExport(lang, act),
		RadiusText:       formatActionRadiusExport(lang, act),
		Description:      strings.TrimSpace(act.Description),
		RelationsText:    formatActionRelationsExport(lang, act),
		AozNumber:        act.AozNumber,
		AozRank:          act.AozRank,
		AozLore:          strings.TrimSpace(act.AozLore),
		IsRoleAction:     act.IsRoleAction,
		IsDerived:        act.IsDerived,
		IsSpecialist:     act.IsSpecialist,
		IsPvP:            act.IsPvP,
	}
}

func buildTraitSheetRow(job gamedata.JobSkillGroup, tr gamedata.JobTraitEntry, lang i18n.Lang) ActionSheetRow {
	jobIconID := job.IconID
	if tr.ClassJobID > 0 {
		jobIconID = 62100 + tr.ClassJobID
	}
	rel := ""
	if tr.UnlockQuestName != "" {
		rel = fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_unlock_quest"), tr.UnlockQuestName)
	}
	return ActionSheetRow{
		ID:               tr.ID,
		IsTrait:          true,
		Source:           "trait",
		Name:             tr.NameCn,
		NameZh:           tr.NameZh,
		NameJa:           tr.NameJa,
		NameEn:           tr.NameEn,
		IconID:           tr.IconID,
		ClassJobIconID:   jobIconID,
		ClassJobName:     tr.ClassJobName,
		ClassJobCategory: tr.ClassJobCategory,
		CategoryName:     i18n.T(lang, "actions.group_traits"),
		Level:            tr.Level,
		CastText:         "-",
		RecastText:       "-",
		CostText:         "-",
		RangeText:        "-",
		RadiusText:       "-",
		Description:      strings.TrimSpace(tr.Description),
		RelationsText:    rel,
	}
}

func formatActionDurationExport(lang i18n.Lang, d100ms int, isCast bool) string {
	if d100ms <= 0 {
		if isCast {
			return i18n.T(lang, "actions.cast_instant")
		}
		return "-"
	}
	var num string
	if d100ms%10 == 0 {
		num = strconv.Itoa(d100ms / 10)
	} else {
		num = strconv.FormatFloat(float64(d100ms)/10.0, 'f', 1, 64)
	}
	return i18n.Tf(lang, "actions.seconds_val", "sec", num)
}

func formatActionRangeExport(lang i18n.Lang, act *gamedata.JobActionEntry) string {
	if act == nil || act.Source == "craft" {
		return "-"
	}
	if act.EffectiveRange <= 0 {
		return i18n.T(lang, "actions.range_self")
	}
	return i18n.Tf(lang, "actions.meters_val", "m", strconv.Itoa(act.EffectiveRange))
}

func formatActionRadiusExport(lang i18n.Lang, act *gamedata.JobActionEntry) string {
	if act == nil || act.Source == "craft" {
		return "-"
	}
	if act.EffectRange <= 0 {
		return i18n.T(lang, "actions.radius_single")
	}
	m := strconv.Itoa(act.EffectRange)
	switch act.CastType {
	case 2, 5:
		return i18n.Tf(lang, "actions.radius_circle", "m", m)
	case 3:
		return i18n.Tf(lang, "actions.radius_cone", "m", m)
	case 4, 8, 15:
		if act.XAxisModifier > 0 {
			return i18n.Tf(lang, "actions.radius_line_val", "len", m, "wid", strconv.Itoa(act.XAxisModifier))
		}
		return i18n.Tf(lang, "actions.radius_line_len", "len", m)
	case 7:
		return i18n.Tf(lang, "actions.radius_ground", "m", m)
	case 10:
		return i18n.Tf(lang, "actions.radius_donut", "m", m)
	case 11:
		return i18n.Tf(lang, "actions.radius_cross", "m", m)
	default:
		return i18n.Tf(lang, "actions.meters_val", "m", m)
	}
}

func formatActionRelationsExport(lang i18n.Lang, act *gamedata.JobActionEntry) string {
	if act == nil {
		return ""
	}
	var parts []string
	if act.UnlockQuestName != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_unlock_quest"), act.UnlockQuestName))
	}
	if act.ActionComboName != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_combo"), act.ActionComboName))
	}
	if act.PreviousActionName != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_derived_from"), act.PreviousActionName))
	}
	if len(act.DerivedActions) > 0 {
		names := make([]string, 0, len(act.DerivedActions))
		for _, d := range act.DerivedActions {
			if d.Name != "" {
				names = append(names, d.Name)
			}
		}
		if len(names) > 0 {
			parts = append(parts, fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_derived_to"), strings.Join(names, " / ")))
		}
	}
	if act.UpgradesFromName != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_upgrades_from"), act.UpgradesFromName))
	}
	if act.UpgradesToName != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", i18n.T(lang, "actions.rel_upgrades_to"), act.UpgradesToName))
	}
	return strings.Join(parts, " | ")
}

// StartExport 在后台启动职业技能表导出任务。
func (s *ActionService) StartExport(opts ActionExportOptions, onUpdate func(ActionExportProgress)) error {
	if s.gameSvc == nil {
		return errors.New("数据源尚未初始化")
	}
	if strings.TrimSpace(opts.OutputPath) == "" {
		return errors.New("未指定导出目标路径")
	}
	if opts.Format == "" {
		opts.Format = ActionExportImage
	}
	if opts.Mode != ActionExportPvP {
		opts.Mode = ActionExportPvE
	}
	if opts.MaxSliceBytes <= 0 {
		opts.MaxSliceBytes = DefaultMaxActionSliceBytes
	}
	if opts.TargetPageHeightDIP <= 0 {
		opts.TargetPageHeightDIP = DefaultActionPageHeightDIP
	}

	s.mu.Lock()
	if s.progress != nil && s.progress.IsRunning {
		s.mu.Unlock()
		return errors.New("已有职业技能导出任务正在进行中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelFn = cancel
	s.progress = &ActionExportProgress{
		IsRunning:  true,
		Percent:    2,
		Stage:      i18n.T(opts.Lang, "actions_export.stage_prepare"),
		OutputPath: opts.OutputPath,
	}
	initSnap := *s.progress
	s.mu.Unlock()

	if onUpdate != nil {
		onUpdate(initSnap)
	}

	go s.runExport(ctx, opts, onUpdate)
	return nil
}

func (s *ActionService) updateProgress(mut func(p *ActionExportProgress), onUpdate func(ActionExportProgress)) {
	s.mu.Lock()
	if s.progress == nil {
		s.progress = &ActionExportProgress{}
	}
	mut(s.progress)
	snap := *s.progress
	s.mu.Unlock()
	if onUpdate != nil {
		onUpdate(snap)
	}
}

func (s *ActionService) failProgress(err error, onUpdate func(ActionExportProgress)) {
	s.updateProgress(func(p *ActionExportProgress) {
		p.IsRunning = false
		p.ErrorMessage = err.Error()
	}, onUpdate)
}

func (s *ActionService) cancelProgress(onUpdate func(ActionExportProgress)) {
	s.updateProgress(func(p *ActionExportProgress) {
		p.IsRunning = false
		p.IsCancelled = true
	}, onUpdate)
}

func (s *ActionService) runExport(ctx context.Context, opts ActionExportOptions, onUpdate func(ActionExportProgress)) {
	doc, err := BuildActionSheetDocument(s.gameSvc, opts.JobID, opts.Mode, opts.Lang)
	if err != nil {
		s.failProgress(err, onUpdate)
		return
	}
	if ctx.Err() != nil {
		s.cancelProgress(onUpdate)
		return
	}

	s.updateProgress(func(p *ActionExportProgress) {
		p.TotalItems = doc.TotalItems
		p.Percent = 8
	}, onUpdate)

	baseName := DefaultActionExportBaseName(doc.Job, doc.Mode)

	// 纯 Excel 导出直接写单文件
	if opts.Format == ActionExportExcel {
		s.updateProgress(func(p *ActionExportProgress) {
			p.Percent = 45
			p.Stage = i18n.T(opts.Lang, "actions_export.stage_xlsx")
			p.CurrentItem = ActionXLSXFileName(baseName, doc.Lang)
		}, onUpdate)
		xlsxData, xErr := RenderActionSheetXLSX(doc)
		if xErr != nil {
			s.failProgress(xErr, onUpdate)
			return
		}
		if ctx.Err() != nil {
			s.cancelProgress(onUpdate)
			return
		}
		if wErr := writeFileAtomic(opts.OutputPath, xlsxData); wErr != nil {
			s.failProgress(wErr, onUpdate)
			return
		}
		s.updateProgress(func(p *ActionExportProgress) {
			p.IsRunning = false
			p.IsCompleted = true
			p.Percent = 100
			p.OutputPath = opts.OutputPath
			p.XLSXBytes = len(xlsxData)
		}, onUpdate)
		return
	}

	// 图片或图片+Excel：先生成完整长图与切分图片
	bundle, imgErr := s.renderActionImagesWithProgress(ctx, doc, opts, onUpdate)
	if imgErr != nil {
		if errors.Is(imgErr, context.Canceled) || ctx.Err() != nil {
			s.cancelProgress(onUpdate)
			return
		}
		s.failProgress(imgErr, onUpdate)
		return
	}

	type outputArtifact struct {
		name     string
		data     []byte
		compress bool
	}

	var artifacts []outputArtifact
	artifacts = append(artifacts, outputArtifact{
		name:     ActionFullImageFileName(baseName, doc.Lang),
		data:     bundle.FullPNG,
		compress: false,
	})
	maxSliceBytes := 0
	for _, sl := range bundle.Slices {
		if len(sl.PNG) > maxSliceBytes {
			maxSliceBytes = len(sl.PNG)
		}
		artifacts = append(artifacts, outputArtifact{
			name:     ActionSliceImageFileName(baseName, sl.Index, sl.Total),
			data:     sl.PNG,
			compress: false,
		})
	}

	xlsxSize := 0
	if opts.Format == ActionExportBoth {
		s.updateProgress(func(p *ActionExportProgress) {
			p.Percent = 88
			p.Stage = i18n.T(opts.Lang, "actions_export.stage_xlsx")
			p.CurrentItem = ActionXLSXFileName(baseName, doc.Lang)
		}, onUpdate)
		xlsxData, xErr := RenderActionSheetXLSX(doc)
		if xErr != nil {
			s.failProgress(xErr, onUpdate)
			return
		}
		xlsxSize = len(xlsxData)
		artifacts = append(artifacts, outputArtifact{
			name:     ActionXLSXFileName(baseName, doc.Lang),
			data:     xlsxData,
			compress: true,
		})
	}

	if ctx.Err() != nil {
		s.cancelProgress(onUpdate)
		return
	}

	s.updateProgress(func(p *ActionExportProgress) {
		p.Percent = 94
		p.Stage = i18n.T(opts.Lang, "actions_export.stage_write")
	}, onUpdate)

	finalOut := opts.OutputPath
	if opts.ToZip {
		if err := os.MkdirAll(filepath.Dir(opts.OutputPath), 0o755); err != nil {
			s.failProgress(err, onUpdate)
			return
		}
		tmpZip := opts.OutputPath + ".tmp"
		f, err := os.Create(tmpZip)
		if err != nil {
			s.failProgress(err, onUpdate)
			return
		}
		zw := zip.NewWriter(f)
		writeOK := true
		var writeErr error
		for _, art := range artifacts {
			if ctx.Err() != nil {
				writeOK = false
				writeErr = context.Canceled
				break
			}
			method := zip.Store
			if art.compress {
				method = zip.Deflate
			}
			hdr := &zip.FileHeader{Name: art.name, Method: method}
			w, cErr := zw.CreateHeader(hdr)
			if cErr != nil {
				writeOK = false
				writeErr = cErr
				break
			}
			if _, wErr := w.Write(art.data); wErr != nil {
				writeOK = false
				writeErr = wErr
				break
			}
		}
		if closeErr := zw.Close(); closeErr != nil && writeOK {
			writeOK = false
			writeErr = closeErr
		}
		if fCloseErr := f.Close(); fCloseErr != nil && writeOK {
			writeOK = false
			writeErr = fCloseErr
		}
		if !writeOK {
			_ = os.Remove(tmpZip)
			if errors.Is(writeErr, context.Canceled) {
				s.cancelProgress(onUpdate)
				return
			}
			s.failProgress(writeErr, onUpdate)
			return
		}
		if rErr := os.Rename(tmpZip, opts.OutputPath); rErr != nil {
			_ = os.Remove(tmpZip)
			s.failProgress(rErr, onUpdate)
			return
		}
	} else {
		targetDir := filepath.Join(opts.OutputPath, baseName)
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			s.failProgress(err, onUpdate)
			return
		}
		for _, art := range artifacts {
			if ctx.Err() != nil {
				s.cancelProgress(onUpdate)
				return
			}
			if err := writeFileAtomic(filepath.Join(targetDir, art.name), art.data); err != nil {
				s.failProgress(err, onUpdate)
				return
			}
		}
		finalOut = targetDir
	}

	s.updateProgress(func(p *ActionExportProgress) {
		p.IsRunning = false
		p.IsCompleted = true
		p.Percent = 100
		p.OutputPath = finalOut
		p.FullImageBytes = len(bundle.FullPNG)
		p.SliceCount = len(bundle.Slices)
		p.MaxSliceBytes = maxSliceBytes
		p.XLSXBytes = xlsxSize
	}, onUpdate)
}

func writeFileAtomic(targetPath string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	tmp := targetPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, targetPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
