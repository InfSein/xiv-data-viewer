package exporter

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/InfSein/xiv-explorer/internal/i18n"
)

type xlsxCellKind uint8

const (
	xlsxCellString xlsxCellKind = iota
	xlsxCellNumber
)

type xlsxCell struct {
	kind  xlsxCellKind
	str   string
	num   int
	style int
}

type xlsxColumnSpec struct {
	header string
	width  float64
}

type xlsxSheetData struct {
	name string
	cols []xlsxColumnSpec
	rows [][]xlsxCell
}

// RenderActionSheetXLSX 将结构化职业技能文档生成标准多工作表 OOXML Excel (.xlsx) 字节流。
func RenderActionSheetXLSX(doc *ActionSheetDocument) ([]byte, error) {
	if doc == nil {
		return nil, errors.New("action sheet document is nil")
	}
	sheets := buildXLSXSheets(doc)
	if len(sheets) == 0 {
		return nil, errors.New(i18n.T(doc.Lang, "actions_export.err_no_data"))
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	writePart := func(name string, content []byte) error {
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	}

	if err := writePart("[Content_Types].xml", buildXLSXContentTypes(len(sheets))); err != nil {
		return nil, err
	}
	if err := writePart("_rels/.rels", buildXLSXRootRels()); err != nil {
		return nil, err
	}
	if err := writePart("xl/workbook.xml", buildXLSXWorkbook(sheets)); err != nil {
		return nil, err
	}
	if err := writePart("xl/_rels/workbook.xml.rels", buildXLSXWorkbookRels(len(sheets))); err != nil {
		return nil, err
	}
	if err := writePart("xl/styles.xml", buildXLSXStyles()); err != nil {
		return nil, err
	}
	for i, sh := range sheets {
		part := fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1)
		if err := writePart(part, buildXLSXWorksheetXML(sh, i == 0)); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildXLSXSheets(doc *ActionSheetDocument) []xlsxSheetData {
	lang := doc.Lang
	secLangs := i18n.SecondaryDataLangs(lang)
	usedNames := make(map[string]bool)

	var sheets []xlsxSheetData

	// 1. 技能工作表（包含除特性外的全部分组）
	skillCols := []xlsxColumnSpec{
		{header: i18n.T(lang, "actions_export.xlsx_col_id"), width: 9},
		{header: i18n.T(lang, "actions_export.xlsx_col_section"), width: 18},
		{header: i18n.T(lang, "actions_export.xlsx_col_name"), width: 22},
	}
	for _, sl := range secLangs {
		skillCols = append(skillCols, xlsxColumnSpec{
			header: i18n.T(lang, secondaryNameColKey(sl)),
			width:  22,
		})
	}
	skillCols = append(skillCols,
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_level"), width: 9},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_category"), width: 12},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_cast"), width: 11},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_recast"), width: 13},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_charges"), width: 10},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_cost"), width: 14},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_range"), width: 11},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_radius"), width: 18},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_desc"), width: 64},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_relations"), width: 34},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_jobs"), width: 24},
	)

	var skillRows [][]xlsxCell
	for _, sec := range doc.Sections {
		if sec.IsTrait {
			continue
		}
		for _, r := range sec.Rows {
			row := make([]xlsxCell, 0, len(skillCols))
			row = append(row,
				xlsxNumCell(r.ID, 4),
				xlsxStrCell(sec.Title, 3),
				xlsxStrCell(r.Name, 2),
			)
			for _, sl := range secLangs {
				row = append(row, xlsxStrCell(rowNameByLang(r, sl), 2))
			}

			lvCell := xlsxStrCell("-", 3)
			if r.Level > 0 {
				lvCell = xlsxNumCell(r.Level, 4)
			}
			chargesCell := xlsxStrCell("-", 3)
			if r.MaxCharges > 1 {
				chargesCell = xlsxNumCell(r.MaxCharges, 4)
			}
			cat := r.CategoryName
			if cat == "" {
				cat = "-"
			}
			desc := formatRowFullDescriptionForExcel(r, lang)

			row = append(row,
				lvCell,
				xlsxStrCell(cat, 3),
				xlsxStrCell(r.CastText, 3),
				xlsxStrCell(r.RecastText, 3),
				chargesCell,
				xlsxStrCell(r.CostText, 3),
				xlsxStrCell(r.RangeText, 3),
				xlsxStrCell(r.RadiusText, 3),
				xlsxStrCell(desc, 2),
				xlsxStrCell(r.RelationsText, 2),
				xlsxStrCell(r.ClassJobCategory, 2),
			)
			skillRows = append(skillRows, row)
		}
	}
	if len(skillRows) > 0 {
		sheets = append(sheets, xlsxSheetData{
			name: sanitizeExcelSheetName(i18n.T(lang, "actions_export.xlsx_sheet_skills"), usedNames),
			cols: skillCols,
			rows: skillRows,
		})
	}

	// 2. 职业特性工作表（仅当存在特性数据时追加）
	var traitRows [][]xlsxCell
	traitCols := []xlsxColumnSpec{
		{header: i18n.T(lang, "actions_export.xlsx_col_id"), width: 9},
		{header: i18n.T(lang, "actions_export.xlsx_col_name"), width: 22},
	}
	for _, sl := range secLangs {
		traitCols = append(traitCols, xlsxColumnSpec{
			header: i18n.T(lang, secondaryNameColKey(sl)),
			width:  22,
		})
	}
	traitCols = append(traitCols,
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_level"), width: 9},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_desc"), width: 64},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_relations"), width: 34},
		xlsxColumnSpec{header: i18n.T(lang, "actions_export.xlsx_col_jobs"), width: 24},
	)

	for _, sec := range doc.Sections {
		if !sec.IsTrait {
			continue
		}
		for _, r := range sec.Rows {
			row := make([]xlsxCell, 0, len(traitCols))
			row = append(row,
				xlsxNumCell(r.ID, 4),
				xlsxStrCell(r.Name, 2),
			)
			for _, sl := range secLangs {
				row = append(row, xlsxStrCell(rowNameByLang(r, sl), 2))
			}
			lvCell := xlsxStrCell("-", 3)
			if r.Level > 0 {
				lvCell = xlsxNumCell(r.Level, 4)
			}
			row = append(row,
				lvCell,
				xlsxStrCell(r.Description, 2),
				xlsxStrCell(r.RelationsText, 2),
				xlsxStrCell(r.ClassJobCategory, 2),
			)
			traitRows = append(traitRows, row)
		}
	}
	if len(traitRows) > 0 {
		sheets = append(sheets, xlsxSheetData{
			name: sanitizeExcelSheetName(i18n.T(lang, "actions_export.xlsx_sheet_traits"), usedNames),
			cols: traitCols,
			rows: traitRows,
		})
	}

	return sheets
}

func formatRowFullDescriptionForExcel(r ActionSheetRow, lang i18n.Lang) string {
	var parts []string
	if r.Description != "" {
		parts = append(parts, r.Description)
	}
	if r.AozNumber > 0 || r.AozRank > 0 || r.AozLore != "" {
		var aozMeta []string
		if r.AozNumber > 0 {
			aozMeta = append(aozMeta, i18n.Tf(lang, "actions.aoz_no", "num", fmt.Sprintf("%03d", r.AozNumber)))
		}
		if r.AozRank > 0 {
			aozMeta = append(aozMeta, i18n.Tf(lang, "common.stars", "stars", strconv.Itoa(r.AozRank)))
		}
		if len(aozMeta) > 0 {
			parts = append(parts, strings.Join(aozMeta, " · "))
		}
		if r.AozLore != "" {
			parts = append(parts, r.AozLore)
		}
	}
	return strings.Join(parts, "\n")
}

func secondaryNameColKey(lang i18n.Lang) string {
	switch lang {
	case i18n.LangZH:
		return "actions_export.xlsx_col_name_zh"
	case i18n.LangJA:
		return "actions_export.xlsx_col_name_ja"
	default:
		return "actions_export.xlsx_col_name_en"
	}
}

func rowNameByLang(r ActionSheetRow, lang i18n.Lang) string {
	switch lang {
	case i18n.LangZH:
		return r.NameZh
	case i18n.LangJA:
		return r.NameJa
	case i18n.LangEN:
		return r.NameEn
	default:
		return ""
	}
}

func xlsxStrCell(s string, style int) xlsxCell {
	return xlsxCell{kind: xlsxCellString, str: s, style: style}
}

func xlsxNumCell(n int, style int) xlsxCell {
	return xlsxCell{kind: xlsxCellNumber, num: n, style: style}
}

func sanitizeExcelSheetName(raw string, used map[string]bool) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		switch {
		case r < 0x20:
			continue
		case strings.ContainsRune(`\/?*[]：:`, r):
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	clean := strings.Trim(strings.TrimSpace(b.String()), "'")
	if clean == "" {
		clean = "Sheet"
	}
	runes := []rune(clean)
	if len(runes) > 31 {
		clean = string(runes[:31])
	}
	cand := clean
	idx := 2
	for used[cand] {
		suffix := fmt.Sprintf(" %d", idx)
		baseRunes := []rune(clean)
		maxBase := 31 - utf8.RuneCountInString(suffix)
		if len(baseRunes) > maxBase {
			baseRunes = baseRunes[:maxBase]
		}
		cand = string(baseRunes) + suffix
		idx++
	}
	used[cand] = true
	return cand
}

func sanitizeXMLText(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r != 0xFFFE && r != 0xFFFF) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func writeEscapedXML(b *strings.Builder, s string) {
	_ = xml.EscapeText(b, []byte(sanitizeXMLText(s)))
}

func xlsxColName(idx int) string {
	var buf [8]byte
	pos := len(buf)
	n := idx + 1
	for n > 0 {
		n--
		pos--
		buf[pos] = byte('A' + (n % 26))
		n /= 26
	}
	return string(buf[pos:])
}

func buildXLSXContentTypes(sheetCount int) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	b.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	b.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	b.WriteString(`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`)
	b.WriteString(`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	for i := 1; i <= sheetCount; i++ {
		fmt.Fprintf(&b, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i)
	}
	b.WriteString(`</Types>`)
	return []byte(b.String())
}

func buildXLSXRootRels() []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
		`</Relationships>`)
}

func buildXLSXWorkbook(sheets []xlsxSheetData) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	b.WriteString(`<sheets>`)
	for i, sh := range sheets {
		b.WriteString(`<sheet name="`)
		writeEscapedXML(&b, sh.name)
		fmt.Fprintf(&b, `" sheetId="%d" r:id="rId%d"/>`, i+1, i+1)
	}
	b.WriteString(`</sheets></workbook>`)
	return []byte(b.String())
}

func buildXLSXWorkbookRels(sheetCount int) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i := 1; i <= sheetCount; i++ {
		fmt.Fprintf(&b, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i, i)
	}
	fmt.Fprintf(&b, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, sheetCount+1)
	b.WriteString(`</Relationships>`)
	return []byte(b.String())
}

func buildXLSXStyles() []byte {
	// 注意：OOXML 规范要求 fill 0 (none) 与 fill 1 (gray125) 必须保留在最前，否则 Excel 填充索引会错位
	return []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<fonts count="2">` +
		`<font><sz val="10"/><color rgb="FF1F2430"/><name val="Microsoft YaHei"/><family val="2"/></font>` +
		`<font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Microsoft YaHei"/><family val="2"/></font>` +
		`</fonts>` +
		`<fills count="3">` +
		`<fill><patternFill patternType="none"/></fill>` +
		`<fill><patternFill patternType="gray125"/></fill>` +
		`<fill><patternFill patternType="solid"><fgColor rgb="FF2E3B82"/></patternFill></fill>` +
		`</fills>` +
		`<borders count="3">` +
		`<border><left/><right/><top/><bottom/><diagonal/></border>` +
		`<border><left style="thin"><color rgb="FFD8DCE6"/></left><right style="thin"><color rgb="FFD8DCE6"/></right><top style="thin"><color rgb="FFD8DCE6"/></top><bottom style="thin"><color rgb="FFD8DCE6"/></bottom><diagonal/></border>` +
		`<border><left style="thin"><color rgb="FF2E3B82"/></left><right style="thin"><color rgb="FF2E3B82"/></right><top style="thin"><color rgb="FF2E3B82"/></top><bottom style="thin"><color rgb="FF2E3B82"/></bottom><diagonal/></border>` +
		`</borders>` +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		`<cellXfs count="5">` +
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
		`<xf numFmtId="0" fontId="1" fillId="2" borderId="2" xfId="0" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="center" wrapText="1"/></xf>` +
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyFont="1" applyBorder="1" applyAlignment="1"><alignment horizontal="left" vertical="top" wrapText="1"/></xf>` +
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyFont="1" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="top" wrapText="1"/></xf>` +
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyFont="1" applyBorder="1" applyAlignment="1"><alignment horizontal="right" vertical="top"/></xf>` +
		`</cellXfs>` +
		`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
		`</styleSheet>`)
}

func buildXLSXWorksheetXML(sh xlsxSheetData, selected bool) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)

	tabSel := "0"
	if selected {
		tabSel = "1"
	}
	fmt.Fprintf(&b, `<sheetViews><sheetView tabSelected="%s" workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`, tabSel)

	b.WriteString(`<cols>`)
	for i, col := range sh.cols {
		fmt.Fprintf(&b, `<col min="%d" max="%d" width="%.1f" customWidth="1"/>`, i+1, i+1, col.width)
	}
	b.WriteString(`</cols>`)

	b.WriteString(`<sheetData>`)
	// 表头行
	b.WriteString(`<row r="1" ht="26" customHeight="1">`)
	for cIdx, col := range sh.cols {
		ref := xlsxColName(cIdx) + "1"
		fmt.Fprintf(&b, `<c r="%s" t="inlineStr" s="1"><is><t xml:space="preserve">`, ref)
		writeEscapedXML(&b, col.header)
		b.WriteString(`</t></is></c>`)
	}
	b.WriteString(`</row>`)

	// 数据行
	for rIdx, row := range sh.rows {
		excelRow := rIdx + 2
		ht := estimateXLSXRowHeight(row, sh.cols)
		fmt.Fprintf(&b, `<row r="%d" ht="%.1f" customHeight="1">`, excelRow, ht)
		for cIdx, cell := range row {
			ref := xlsxColName(cIdx) + strconv.Itoa(excelRow)
			if cell.kind == xlsxCellNumber {
				fmt.Fprintf(&b, `<c r="%s" t="n" s="%d"><v>%d</v></c>`, ref, cell.style, cell.num)
			} else {
				fmt.Fprintf(&b, `<c r="%s" t="inlineStr" s="%d"><is><t xml:space="preserve">`, ref, cell.style)
				writeEscapedXML(&b, cell.str)
				b.WriteString(`</t></is></c>`)
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>`)

	if len(sh.cols) > 0 {
		lastCol := xlsxColName(len(sh.cols) - 1)
		lastRow := len(sh.rows) + 1
		fmt.Fprintf(&b, `<autoFilter ref="A1:%s%d"/>`, lastCol, lastRow)
	}
	b.WriteString(`</worksheet>`)
	return []byte(b.String())
}

func estimateXLSXRowHeight(row []xlsxCell, cols []xlsxColumnSpec) float64 {
	maxLines := 1
	for i, cell := range row {
		if cell.kind != xlsxCellString || cell.str == "" {
			continue
		}
		colW := 20.0
		if i < len(cols) && cols[i].width > 4 {
			colW = cols[i].width
		}
		// 粗略按每行可容纳约 colW-2 个 ASCII 字符（全角按 2 算）估算换行数
		capUnits := max(8, int((colW-2)*1.0))
		lines := 0
		for _, para := range strings.Split(cell.str, "\n") {
			if para == "" {
				lines++
				continue
			}
			units := 0
			for _, r := range para {
				if r > 0x7f {
					units += 2
				} else {
					units++
				}
			}
			lines += max(1, (units+capUnits-1)/capUnits)
		}
		if lines > maxLines {
			maxLines = lines
		}
	}
	return max(22.0, float64(maxLines)*16.0+8.0)
}
