package uiapp

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/InfSein/xiv-explorer/internal/backup"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type extLinkGroup uint8

const (
	extGroupGeneral extLinkGroup = iota
	extGroupCraft
	extGroupFish
)

// externalSiteLink 描述列表项右键菜单中指向外部网站的单个快捷入口。
type externalSiteLink struct {
	labelKey string
	url      string
	group    extLinkGroup
}

// entityContextMenuSpec 汇总单个列表项右键菜单所需的复制、收藏与外部链接信息。
type entityContextMenuSpec struct {
	primaryName       string
	nameZh            string
	nameJa            string
	nameEn            string
	id                int
	idText            string
	copyPrimaryKey    string
	isearchName       string
	extraCopyLabelKey string
	extraCopyValue    string
	favoriteKind      config.RecordKind
	favoriteID        int
	links             []externalSiteLink
}

var (
	ctxMenuIconsOnce sync.Once
	ctxMenuIcoCopy   *mygo.MenuIcon
	ctxMenuIcoOpen   *mygo.MenuIcon
	ctxMenuIcoGlobe  *mygo.MenuIcon
	ctxMenuIcoStar   *mygo.MenuIcon
	ctxMenuIcoStarOn *mygo.MenuIcon
)

func ensureContextMenuIcons() {
	ctxMenuIconsOnce.Do(func() {
		ctxMenuIcoCopy, _ = mygo.NewMenuIconSVG(icoCopy, true)
		ctxMenuIcoOpen, _ = mygo.NewMenuIconSVG(icoExternalLink, true)
		ctxMenuIcoGlobe, _ = mygo.NewMenuIconSVG(icoGlobe, true)
		ctxMenuIcoStar, _ = mygo.NewMenuIconSVG(icoStar, true)
		ctxMenuIcoStarOn, _ = mygo.NewMenuIconSVG(icoStarFill, true)
	})
}

// contextMenuOpts 统一配置右键弹出菜单样式（无阴影、遵循 framed-sheet 边框与配色规范）。
func contextMenuOpts(c *ui.Context) ui.PopoverMenuOptions {
	t := themeOf(c)
	return ui.PopoverMenuOptions{
		Panel: func(panel ui.Element) {
			panel.NoShadow().Background(t.raised).Border(hairline, t.border).Radius(t.radius.lg).Padding(4)
		},
		Item: func(item ui.Element) {
			item.Padding(5, 10).Radius(t.radius.md)
		},
	}
}

func garlandDomain(lang i18n.Lang) string {
	if lang == i18n.LangZH {
		return "garlandtools.cn"
	}
	return "www.garlandtools.org"
}

func teamcraftLang(lang i18n.Lang) string {
	switch lang {
	case i18n.LangZH:
		return "zh"
	case i18n.LangJA:
		return "ja"
	default:
		return "en"
	}
}

func anglerSubdomain(lang i18n.Lang) string {
	switch lang {
	case i18n.LangZH:
		return "cn"
	case i18n.LangJA:
		return "jp"
	default:
		return "en"
	}
}

// mediaWikiPathEscape 按 MediaWiki 页面路径规则编码标题（空格转为下划线，保留冒号，转义其余特殊字符）。
func mediaWikiPathEscape(title string) string {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return ""
	}
	return url.PathEscape(strings.ReplaceAll(trimmed, " ", "_"))
}

func huijiWikiPageURL(title string) string {
	escaped := mediaWikiPathEscape(title)
	if escaped == "" {
		return ""
	}
	return "https://ff14.huijiwiki.com/wiki/" + escaped
}

func huijiWikiSearchURL(keyword string) string {
	trimmed := strings.TrimSpace(keyword)
	if trimmed == "" {
		return ""
	}
	return "https://ff14.huijiwiki.com/wiki/Special:Search?search=" + url.QueryEscape(trimmed)
}

func gamerEscapePageURL(nameEn string) string {
	escaped := mediaWikiPathEscape(nameEn)
	if escaped == "" {
		return ""
	}
	return "https://ffxiv.gamerescape.com/wiki/" + escaped
}

func appendNonEmptyLink(links []externalSiteLink, labelKey, rawURL string, group extLinkGroup) []externalSiteLink {
	if strings.TrimSpace(rawURL) == "" {
		return links
	}
	return append(links, externalSiteLink{
		labelKey: labelKey,
		url:      rawURL,
		group:    group,
	})
}

// promoteHuijiIfChinese 在中文界面下将灰机维基置于首位，作为一级快捷打开入口。
func reorderPrimaryLink(links []externalSiteLink, lang i18n.Lang) []externalSiteLink {
	if len(links) <= 1 || lang != i18n.LangZH {
		return links
	}
	for i, lk := range links {
		if lk.labelKey == "ctxmenu.open_huijiwiki" || lk.labelKey == "ctxmenu.search_huijiwiki" {
			if i == 0 {
				return links
			}
			out := make([]externalSiteLink, 0, len(links))
			out = append(out, lk)
			out = append(out, links[:i]...)
			out = append(out, links[i+1:]...)
			return out
		}
	}
	return links
}

// buildItemExternalLinks 构建物品的外部网站链接（参考 HQHelper 规则并结合市场板/配方/垂钓状态动态展示）。
func buildItemExternalLinks(item gamedata.ItemSummary, recipeID int, isFishable bool, lang i18n.Lang) []externalSiteLink {
	if item.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	garlandURL := fmt.Sprintf("https://%s/db/#item/%d", garlandDomain(lang), item.ID)
	teamcraftURL := fmt.Sprintf("https://ffxivteamcraft.com/db/%s/item/%d", teamcraftLang(lang), item.ID)

	if item.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("物品:"+item.NameZh), extGroupGeneral)
	}
	if lang != i18n.LangZH {
		// 非中文界面下将花环数据库放在最前作为默认主入口
		links = append([]externalSiteLink{{labelKey: "ctxmenu.open_garland", url: garlandURL, group: extGroupGeneral}}, links...)
	} else {
		links = appendNonEmptyLink(links, "ctxmenu.open_garland", garlandURL, extGroupGeneral)
	}
	links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", teamcraftURL, extGroupGeneral)
	if item.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(item.NameEn), extGroupGeneral)
	}
	if item.IsMarketable {
		links = appendNonEmptyLink(links, "ctxmenu.open_universalis", fmt.Sprintf("https://universalis.app/market/%d", item.ID), extGroupGeneral)
	}

	if recipeID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.simulate_bestcraft", fmt.Sprintf("https://tnze.yyyy.games/#/recipe?recipeId=%d", recipeID), extGroupCraft)
		links = appendNonEmptyLink(links, "ctxmenu.simulate_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/simulator/%d/%d", item.ID, recipeID), extGroupCraft)
	}

	if isFishable {
		fishName := preferredDisplayName(lang, item.NameCn, item.NameZh, item.NameJa, item.NameEn)
		if fishName != "" {
			links = appendNonEmptyLink(links, "ctxmenu.search_angler", fmt.Sprintf("https://%s.ff14angler.com/?search=%s", anglerSubdomain(lang), url.QueryEscape(fishName)), extGroupFish)
		}
		links = appendNonEmptyLink(links, "ctxmenu.open_ffmomola", fmt.Sprintf("https://fish.ffmomola.com/ng/#/wiki/fish/%d", item.ID), extGroupFish)
	}

	return reorderPrimaryLink(links, lang)
}

// buildQuestExternalLinks 构建任务的外部网站链接。
func buildQuestExternalLinks(q gamedata.QuestEntry, lang i18n.Lang) []externalSiteLink {
	if q.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	garlandURL := fmt.Sprintf("https://%s/db/#quest/%d", garlandDomain(lang), q.ID)
	teamcraftURL := fmt.Sprintf("https://ffxivteamcraft.com/db/%s/quest/%d", teamcraftLang(lang), q.ID)

	cleanZh := gamedata.CleanQuestTitle(q.NameZh)
	cleanEn := gamedata.CleanQuestTitle(q.NameEn)

	links = appendNonEmptyLink(links, "ctxmenu.open_garland", garlandURL, extGroupGeneral)
	if cleanZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("任务:"+cleanZh), extGroupGeneral)
	}
	links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", teamcraftURL, extGroupGeneral)
	if cleanEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(cleanEn), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildLeveExternalLinks 构建理符的外部网站链接（灰机维基理符条目归入「任务:」命名空间）。
func buildLeveExternalLinks(lv gamedata.LeveEntry, lang i18n.Lang) []externalSiteLink {
	if lv.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	garlandURL := fmt.Sprintf("https://%s/db/#leve/%d", garlandDomain(lang), lv.ID)
	teamcraftURL := fmt.Sprintf("https://ffxivteamcraft.com/db/%s/leve/%d", teamcraftLang(lang), lv.ID)

	links = appendNonEmptyLink(links, "ctxmenu.open_garland", garlandURL, extGroupGeneral)
	if lv.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("任务:"+lv.NameZh), extGroupGeneral)
	}
	links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", teamcraftURL, extGroupGeneral)
	if lv.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(lv.NameEn), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildAchievementExternalLinks 构建成就的外部网站链接。
func buildAchievementExternalLinks(ach gamedata.AchievementEntry, lang i18n.Lang) []externalSiteLink {
	if ach.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	garlandURL := fmt.Sprintf("https://%s/db/#achievement/%d", garlandDomain(lang), ach.ID)
	collectURL := fmt.Sprintf("https://ffxivcollect.com/achievements/%d", ach.ID)
	teamcraftURL := fmt.Sprintf("https://ffxivteamcraft.com/db/%s/achievement/%d", teamcraftLang(lang), ach.ID)

	links = appendNonEmptyLink(links, "ctxmenu.open_garland", garlandURL, extGroupGeneral)
	links = appendNonEmptyLink(links, "ctxmenu.open_ffxivcollect", collectURL, extGroupGeneral)
	if ach.NameZh != "" {
		// 灰机维基成就汇总在分类表格中，通过站内搜索定位最可靠
		links = appendNonEmptyLink(links, "ctxmenu.search_huijiwiki", huijiWikiSearchURL(ach.NameZh), extGroupGeneral)
	}
	links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", teamcraftURL, extGroupGeneral)
	if ach.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(ach.NameEn), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildDutyExternalLinks 构建副本的外部网站链接（Garland 与 Teamcraft 仅对 InstanceContent 类型副本有效）。
func buildDutyExternalLinks(d gamedata.DutyEntry, lang i18n.Lang) []externalSiteLink {
	if d.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	hasInstance := d.ContentLinkType == 1 && d.ContentID > 0

	if hasInstance {
		links = appendNonEmptyLink(links, "ctxmenu.open_garland", fmt.Sprintf("https://%s/db/#instance/%d", garlandDomain(lang), d.ContentID), extGroupGeneral)
	}
	if d.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL(d.NameZh), extGroupGeneral)
	}
	if hasInstance {
		links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/instance/%d", teamcraftLang(lang), d.ContentID), extGroupGeneral)
	}
	if d.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(d.NameEn), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildMountExternalLinks 构建坐骑的外部网站链接。
func buildMountExternalLinks(m gamedata.MountEntry, item *gamedata.ItemSummary, lang i18n.Lang) []externalSiteLink {
	if m.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	links = appendNonEmptyLink(links, "ctxmenu.open_ffxivcollect", fmt.Sprintf("https://ffxivcollect.com/mounts/%d", m.ID), extGroupGeneral)

	if item != nil && item.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("物品:"+item.NameZh), extGroupGeneral)
	} else if m.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL(m.NameZh), extGroupGeneral)
	}

	if m.ItemID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_garland", fmt.Sprintf("https://%s/db/#item/%d", garlandDomain(lang), m.ItemID), extGroupGeneral)
		links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/item/%d", teamcraftLang(lang), m.ItemID), extGroupGeneral)
	}
	if m.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(m.NameEn+" (Mount)"), extGroupGeneral)
	}
	if item != nil && item.IsMarketable && item.ID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_universalis", fmt.Sprintf("https://universalis.app/market/%d", item.ID), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildCompanionExternalLinks 构建宠物的外部网站链接。
func buildCompanionExternalLinks(comp gamedata.CompanionEntry, item *gamedata.ItemSummary, lang i18n.Lang) []externalSiteLink {
	if comp.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	links = appendNonEmptyLink(links, "ctxmenu.open_ffxivcollect", fmt.Sprintf("https://ffxivcollect.com/minions/%d", comp.ID), extGroupGeneral)

	if item != nil && item.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("物品:"+item.NameZh), extGroupGeneral)
	} else if comp.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL(comp.NameZh), extGroupGeneral)
	}

	if comp.ItemID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_garland", fmt.Sprintf("https://%s/db/#item/%d", garlandDomain(lang), comp.ItemID), extGroupGeneral)
		links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/item/%d", teamcraftLang(lang), comp.ItemID), extGroupGeneral)
	}
	if comp.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(comp.NameEn+" (Minion)"), extGroupGeneral)
	}
	if item != nil && item.IsMarketable && item.ID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_universalis", fmt.Sprintf("https://universalis.app/market/%d", item.ID), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildTripleTriadExternalLinks 构建九宫幻卡的外部网站链接。
func buildTripleTriadExternalLinks(card gamedata.TripleTriadCardEntry, item *gamedata.ItemSummary, lang i18n.Lang) []externalSiteLink {
	if card.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	links = appendNonEmptyLink(links, "ctxmenu.open_ffxivcollect", fmt.Sprintf("https://ffxivcollect.com/triad/cards/%d", card.ID), extGroupGeneral)

	if item != nil && item.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("物品:"+item.NameZh), extGroupGeneral)
	} else if card.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("物品:九宫幻卡："+card.NameZh), extGroupGeneral)
	}

	if card.ItemID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_garland", fmt.Sprintf("https://%s/db/#item/%d", garlandDomain(lang), card.ItemID), extGroupGeneral)
		links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/item/%d", teamcraftLang(lang), card.ItemID), extGroupGeneral)
	}
	if item != nil && item.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(item.NameEn), extGroupGeneral)
	} else if card.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(card.NameEn+" Card"), extGroupGeneral)
	}
	if item != nil && item.IsMarketable && item.ID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_universalis", fmt.Sprintf("https://universalis.app/market/%d", item.ID), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildActionExternalLinks 构建技能（含战斗/采集/制作技能）的外部网站链接。
func buildActionExternalLinks(act gamedata.JobActionEntry, lang i18n.Lang) []externalSiteLink {
	if act.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	links = appendNonEmptyLink(links, "ctxmenu.open_garland", fmt.Sprintf("https://%s/db/#action/%d", garlandDomain(lang), act.ID), extGroupGeneral)
	links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", fmt.Sprintf("https://ff14.huijiwiki.com/wiki/Action:%d", act.ID), extGroupGeneral)
	links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/action/%d", teamcraftLang(lang), act.ID), extGroupGeneral)
	if act.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(act.NameEn), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildTraitExternalLinks 构建职业特性的外部网站链接（灰机维基将特性映射至 Action:200000+ID）。
func buildTraitExternalLinks(tr gamedata.JobTraitEntry, lang i18n.Lang) []externalSiteLink {
	if tr.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/trait/%d", teamcraftLang(lang), tr.ID), extGroupGeneral)
	links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", fmt.Sprintf("https://ff14.huijiwiki.com/wiki/Action:%d", 200000+tr.ID), extGroupGeneral)
	if tr.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(tr.NameEn), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

// buildMusicExternalLinks 构建音乐（管弦乐琴乐谱 / BGM）的外部网站链接。
func buildMusicExternalLinks(m gamedata.MusicEntry, item *gamedata.ItemSummary, lang i18n.Lang) []externalSiteLink {
	if m.ID <= 0 {
		return nil
	}
	var links []externalSiteLink
	if m.Kind == gamedata.MusicKindOrchestrion {
		links = appendNonEmptyLink(links, "ctxmenu.open_ffxivcollect", fmt.Sprintf("https://ffxivcollect.com/orchestrions/%d", m.ID), extGroupGeneral)
	}
	if item != nil && item.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_huijiwiki", huijiWikiPageURL("物品:"+item.NameZh), extGroupGeneral)
	} else if m.NameZh != "" {
		links = appendNonEmptyLink(links, "ctxmenu.search_huijiwiki", huijiWikiSearchURL(m.NameZh), extGroupGeneral)
	}
	if m.ItemID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_garland", fmt.Sprintf("https://%s/db/#item/%d", garlandDomain(lang), m.ItemID), extGroupGeneral)
		links = appendNonEmptyLink(links, "ctxmenu.open_teamcraft", fmt.Sprintf("https://ffxivteamcraft.com/db/%s/item/%d", teamcraftLang(lang), m.ItemID), extGroupGeneral)
	}
	if item != nil && item.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(item.NameEn), extGroupGeneral)
	} else if m.Kind == gamedata.MusicKindOrchestrion && m.NameEn != "" {
		links = appendNonEmptyLink(links, "ctxmenu.open_gamer_escape", gamerEscapePageURL(m.NameEn+" Orchestrion Roll"), extGroupGeneral)
	}
	if item != nil && item.IsMarketable && item.ID > 0 {
		links = appendNonEmptyLink(links, "ctxmenu.open_universalis", fmt.Sprintf("https://universalis.app/market/%d", item.ID), extGroupGeneral)
	}
	return reorderPrimaryLink(links, lang)
}

func preferredDisplayName(lang i18n.Lang, primary, zh, ja, en string) string {
	switch lang {
	case i18n.LangZH:
		if s := strings.TrimSpace(zh); s != "" {
			return s
		}
	case i18n.LangJA:
		if s := strings.TrimSpace(ja); s != "" {
			return s
		}
	case i18n.LangEN:
		if s := strings.TrimSpace(en); s != "" {
			return s
		}
	}
	for _, s := range []string{primary, zh, ja, en} {
		if t := strings.TrimSpace(s); t != "" {
			return t
		}
	}
	return ""
}

func (a *App) isPrimaryChineseData() bool {
	if a.service == nil || a.service.Store() == nil {
		return false
	}
	return a.service.Store().PrimaryLang == sqpack.LangChineseSimplified
}

func (a *App) resolveZhName(nameZh, nameCn string) string {
	if s := strings.TrimSpace(nameZh); s != "" {
		return s
	}
	if a.isPrimaryChineseData() {
		return strings.TrimSpace(nameCn)
	}
	return ""
}

func (a *App) lookupItemSummaryPtr(itemID int) *gamedata.ItemSummary {
	if a.service == nil || itemID <= 0 {
		return nil
	}
	if it, ok := a.service.GetItemSummary(itemID); ok {
		it.NameZh = a.resolveZhName(it.NameZh, it.NameCn)
		return &it
	}
	return nil
}

// attachEntityContextMenu 将统一的列表项右键菜单绑定到指定 UI 元素上。
func (a *App) attachEntityContextMenu(c *ui.Context, target ui.Element, buildSpec func() *entityContextMenuSpec) {
	ensureContextMenuIcons()
	target.PopoverMenu(func(m *ui.Menu) {
		spec := buildSpec()
		if spec == nil {
			return
		}
		lang := a.Language()
		hasSection := false

		// 1. 复制操作（复制主名称 + 「复制……」子菜单）
		primaryCopy := strings.TrimSpace(spec.primaryName)
		copyPrimaryLbl := spec.copyPrimaryKey
		if copyPrimaryLbl == "" {
			copyPrimaryLbl = "ctxmenu.copy_name"
		}
		if primaryCopy != "" {
			if m.Item(a.t(copyPrimaryLbl)).Icon(ctxMenuIcoCopy).Chosen() {
				c.WriteClipboard(primaryCopy)
			}
			hasSection = true
		}

		type copyOpt struct {
			label string
			value string
		}
		var subCopies []copyOpt
		if lang != i18n.LangZH && strings.TrimSpace(spec.nameZh) != "" {
			subCopies = append(subCopies, copyOpt{a.t("ctxmenu.copy_zh"), strings.TrimSpace(spec.nameZh)})
		}
		if lang != i18n.LangJA && strings.TrimSpace(spec.nameJa) != "" {
			subCopies = append(subCopies, copyOpt{a.t("ctxmenu.copy_ja"), strings.TrimSpace(spec.nameJa)})
		}
		if lang != i18n.LangEN && strings.TrimSpace(spec.nameEn) != "" {
			subCopies = append(subCopies, copyOpt{a.t("ctxmenu.copy_en"), strings.TrimSpace(spec.nameEn)})
		}
		idVal := strings.TrimSpace(spec.idText)
		if idVal == "" && spec.id > 0 {
			idVal = strconv.Itoa(spec.id)
		}
		if idVal != "" {
			subCopies = append(subCopies, copyOpt{a.t("ctxmenu.copy_id"), idVal})
		}
		if strings.TrimSpace(spec.isearchName) != "" {
			macro := fmt.Sprintf(`/isearch "%s"`, strings.TrimSpace(spec.isearchName))
			subCopies = append(subCopies, copyOpt{a.t("ctxmenu.copy_isearch"), macro})
		}
		if spec.extraCopyLabelKey != "" && strings.TrimSpace(spec.extraCopyValue) != "" {
			subCopies = append(subCopies, copyOpt{a.t(spec.extraCopyLabelKey), strings.TrimSpace(spec.extraCopyValue)})
		}
		if len(subCopies) == 1 && primaryCopy == "" {
			if m.Item(subCopies[0].label).Icon(ctxMenuIcoCopy).Chosen() {
				c.WriteClipboard(subCopies[0].value)
			}
			hasSection = true
		} else if len(subCopies) > 0 {
			m.Submenu(a.t("ctxmenu.copy_more"), func(sub *ui.Menu) {
				for _, opt := range subCopies {
					if sub.Item(opt.label).Chosen() {
						c.WriteClipboard(opt.value)
					}
				}
			})
			hasSection = true
		}

		// 2. 收藏切换
		if spec.favoriteKind != "" && spec.favoriteID > 0 {
			if hasSection {
				m.Separator()
			}
			fav := a.isFavorite(spec.favoriteKind, spec.favoriteID)
			favLabel := a.t("ctxmenu.favorite_add")
			favIcon := ctxMenuIcoStar
			if fav {
				favLabel = a.t("ctxmenu.favorite_remove")
				favIcon = ctxMenuIcoStarOn
			}
			if m.Item(favLabel).Icon(favIcon).Chosen() {
				a.toggleFavorite(spec.favoriteKind, spec.favoriteID)
			}
			hasSection = true
		}

		// 3. 外部网站打开（首项快捷直达 + 其余归入「打开于……」子菜单）
		if len(spec.links) > 0 {
			if hasSection {
				m.Separator()
			}
			first := spec.links[0]
			if m.Item(a.t(first.labelKey)).Icon(ctxMenuIcoOpen).Chosen() {
				a.openExternalURL(c, first.url)
			}
			rest := spec.links[1:]
			if len(rest) == 1 {
				if m.Item(a.t(rest[0].labelKey)).Icon(ctxMenuIcoGlobe).Chosen() {
					a.openExternalURL(c, rest[0].url)
				}
			} else if len(rest) > 1 {
				m.Submenu(a.t("ctxmenu.open_in_more"), func(sub *ui.Menu) {
					prevGroup := rest[0].group
					for i, lk := range rest {
						if i > 0 && lk.group != prevGroup {
							sub.Separator()
						}
						prevGroup = lk.group
						if sub.Item(a.t(lk.labelKey)).Chosen() {
							a.openExternalURL(c, lk.url)
						}
					}
				}).Icon(ctxMenuIcoGlobe)
			}
		}
	}, contextMenuOpts(c))
}

func (a *App) buildItemContextSpec(item gamedata.ItemSummary) *entityContextMenuSpec {
	lang := a.Language()
	item.NameZh = a.resolveZhName(item.NameZh, item.NameCn)
	recipeID := 0
	isFishable := false
	if a.service != nil {
		recipeID = a.service.GetItemPrimaryRecipeID(item.ID)
		isFishable = a.service.IsItemFishable(item.ID)
	}
	disp := preferredDisplayName(lang, item.NameCn, item.NameZh, item.NameJa, item.NameEn)
	return &entityContextMenuSpec{
		primaryName:    disp,
		nameZh:         item.NameZh,
		nameJa:         item.NameJa,
		nameEn:         item.NameEn,
		id:             item.ID,
		copyPrimaryKey: "ctxmenu.copy_item_name",
		isearchName:    disp,
		favoriteKind:   config.RecordKindItem,
		favoriteID:     item.ID,
		links:          buildItemExternalLinks(item, recipeID, isFishable, lang),
	}
}

func (a *App) attachItemContextMenu(c *ui.Context, target ui.Element, item gamedata.ItemSummary) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildItemContextSpec(item)
	})
}

func (a *App) buildQuestContextSpec(q gamedata.QuestEntry) *entityContextMenuSpec {
	lang := a.Language()
	q.NameZh = a.resolveZhName(q.NameZh, q.NameCn)
	cleanCn := gamedata.CleanQuestTitle(q.NameCn)
	cleanZh := gamedata.CleanQuestTitle(q.NameZh)
	cleanJa := gamedata.CleanQuestTitle(q.NameJa)
	cleanEn := gamedata.CleanQuestTitle(q.NameEn)
	disp := preferredDisplayName(lang, cleanCn, cleanZh, cleanJa, cleanEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       cleanZh,
		nameJa:       cleanJa,
		nameEn:       cleanEn,
		id:           q.ID,
		favoriteKind: config.RecordKindQuest,
		favoriteID:   q.ID,
		links:        buildQuestExternalLinks(q, lang),
	}
}

func (a *App) attachQuestContextMenu(c *ui.Context, target ui.Element, q gamedata.QuestEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildQuestContextSpec(q)
	})
}

func (a *App) buildLeveContextSpec(lv gamedata.LeveEntry) *entityContextMenuSpec {
	lang := a.Language()
	lv.NameZh = a.resolveZhName(lv.NameZh, lv.NameCn)
	disp := preferredDisplayName(lang, lv.NameCn, lv.NameZh, lv.NameJa, lv.NameEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       lv.NameZh,
		nameJa:       lv.NameJa,
		nameEn:       lv.NameEn,
		id:           lv.ID,
		favoriteKind: config.RecordKindLeve,
		favoriteID:   lv.ID,
		links:        buildLeveExternalLinks(lv, lang),
	}
}

func (a *App) attachLeveContextMenu(c *ui.Context, target ui.Element, lv gamedata.LeveEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildLeveContextSpec(lv)
	})
}

func (a *App) buildAchievementContextSpec(ach gamedata.AchievementEntry, allowFavorite bool) *entityContextMenuSpec {
	lang := a.Language()
	ach.NameZh = a.resolveZhName(ach.NameZh, ach.NameCn)
	disp := preferredDisplayName(lang, ach.NameCn, ach.NameZh, ach.NameJa, ach.NameEn)
	spec := &entityContextMenuSpec{
		primaryName: disp,
		nameZh:      ach.NameZh,
		nameJa:      ach.NameJa,
		nameEn:      ach.NameEn,
		id:          ach.ID,
		links:       buildAchievementExternalLinks(ach, lang),
	}
	if allowFavorite {
		spec.favoriteKind = config.RecordKindAchievement
		spec.favoriteID = ach.ID
	}
	return spec
}

func (a *App) attachAchievementContextMenu(c *ui.Context, target ui.Element, ach gamedata.AchievementEntry, allowFavorite bool) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildAchievementContextSpec(ach, allowFavorite)
	})
}

func (a *App) buildDutyContextSpec(d gamedata.DutyEntry) *entityContextMenuSpec {
	lang := a.Language()
	d.NameZh = a.resolveZhName(d.NameZh, d.NameCn)
	disp := preferredDisplayName(lang, d.NameCn, d.NameZh, d.NameJa, d.NameEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       d.NameZh,
		nameJa:       d.NameJa,
		nameEn:       d.NameEn,
		id:           d.ID,
		favoriteKind: config.RecordKindDuty,
		favoriteID:   d.ID,
		links:        buildDutyExternalLinks(d, lang),
	}
}

func (a *App) attachDutyContextMenu(c *ui.Context, target ui.Element, d gamedata.DutyEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildDutyContextSpec(d)
	})
}

func (a *App) buildMountContextSpec(m gamedata.MountEntry) *entityContextMenuSpec {
	lang := a.Language()
	m.NameZh = a.resolveZhName(m.NameZh, m.NameCn)
	item := a.lookupItemSummaryPtr(m.ItemID)
	disp := preferredDisplayName(lang, m.NameCn, m.NameZh, m.NameJa, m.NameEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       m.NameZh,
		nameJa:       m.NameJa,
		nameEn:       m.NameEn,
		id:           m.ID,
		favoriteKind: config.RecordKindMount,
		favoriteID:   m.ID,
		links:        buildMountExternalLinks(m, item, lang),
	}
}

func (a *App) attachMountContextMenu(c *ui.Context, target ui.Element, m gamedata.MountEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildMountContextSpec(m)
	})
}

func (a *App) buildCompanionContextSpec(comp gamedata.CompanionEntry) *entityContextMenuSpec {
	lang := a.Language()
	comp.NameZh = a.resolveZhName(comp.NameZh, comp.NameCn)
	item := a.lookupItemSummaryPtr(comp.ItemID)
	disp := preferredDisplayName(lang, comp.NameCn, comp.NameZh, comp.NameJa, comp.NameEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       comp.NameZh,
		nameJa:       comp.NameJa,
		nameEn:       comp.NameEn,
		id:           comp.ID,
		favoriteKind: config.RecordKindCompanion,
		favoriteID:   comp.ID,
		links:        buildCompanionExternalLinks(comp, item, lang),
	}
}

func (a *App) attachCompanionContextMenu(c *ui.Context, target ui.Element, comp gamedata.CompanionEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildCompanionContextSpec(comp)
	})
}

func (a *App) buildTripleTriadContextSpec(card gamedata.TripleTriadCardEntry) *entityContextMenuSpec {
	lang := a.Language()
	card.NameZh = a.resolveZhName(card.NameZh, card.NameCn)
	item := a.lookupItemSummaryPtr(card.ItemID)
	disp := preferredDisplayName(lang, card.NameCn, card.NameZh, card.NameJa, card.NameEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       card.NameZh,
		nameJa:       card.NameJa,
		nameEn:       card.NameEn,
		id:           card.ID,
		favoriteKind: config.RecordKindTripleTriadCard,
		favoriteID:   card.ID,
		links:        buildTripleTriadExternalLinks(card, item, lang),
	}
}

func (a *App) attachTripleTriadContextMenu(c *ui.Context, target ui.Element, card gamedata.TripleTriadCardEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildTripleTriadContextSpec(card)
	})
}

func (a *App) buildActionContextSpec(act gamedata.JobActionEntry) *entityContextMenuSpec {
	lang := a.Language()
	act.NameZh = a.resolveZhName(act.NameZh, act.NameCn)
	disp := preferredDisplayName(lang, act.NameCn, act.NameZh, act.NameJa, act.NameEn)
	return &entityContextMenuSpec{
		primaryName:  disp,
		nameZh:       act.NameZh,
		nameJa:       act.NameJa,
		nameEn:       act.NameEn,
		id:           act.ID,
		favoriteKind: config.RecordKindAction,
		favoriteID:   act.ID,
		links:        buildActionExternalLinks(act, lang),
	}
}

func (a *App) attachActionContextMenu(c *ui.Context, target ui.Element, act gamedata.JobActionEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildActionContextSpec(act)
	})
}

func (a *App) buildTraitContextSpec(tr gamedata.JobTraitEntry) *entityContextMenuSpec {
	lang := a.Language()
	tr.NameZh = a.resolveZhName(tr.NameZh, tr.NameCn)
	disp := preferredDisplayName(lang, tr.NameCn, tr.NameZh, tr.NameJa, tr.NameEn)
	return &entityContextMenuSpec{
		primaryName: disp,
		nameZh:      tr.NameZh,
		nameJa:      tr.NameJa,
		nameEn:      tr.NameEn,
		id:          tr.ID,
		links:       buildTraitExternalLinks(tr, lang),
	}
}

func (a *App) attachTraitContextMenu(c *ui.Context, target ui.Element, tr gamedata.JobTraitEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildTraitContextSpec(tr)
	})
}

func (a *App) buildMusicContextSpec(m gamedata.MusicEntry) *entityContextMenuSpec {
	lang := a.Language()
	if m.Kind == gamedata.MusicKindOrchestrion {
		m.NameZh = a.resolveZhName(m.NameZh, m.NameCn)
	}
	item := a.lookupItemSummaryPtr(m.ItemID)
	disp := nonEmptyMusicText(
		preferredDisplayName(lang, m.Title, m.NameZh, m.NameJa, m.NameEn),
		m.FileStem,
		fmt.Sprintf("#%d", m.ID),
	)
	favKind := config.RecordKindBGM
	if m.Kind == gamedata.MusicKindOrchestrion {
		favKind = config.RecordKindOrchestrion
	}
	return &entityContextMenuSpec{
		primaryName:       disp,
		nameZh:            m.NameZh,
		nameJa:            m.NameJa,
		nameEn:            m.NameEn,
		id:                m.ID,
		extraCopyLabelKey: "ctxmenu.copy_audio_path",
		extraCopyValue:    m.File,
		favoriteKind:      favKind,
		favoriteID:        m.ID,
		links:             buildMusicExternalLinks(m, item, lang),
	}
}

func (a *App) attachMusicContextMenu(c *ui.Context, target ui.Element, m gamedata.MusicEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildMusicContextSpec(m)
	})
}

func (a *App) attachIconContextMenu(c *ui.Context, target ui.Element, ic gamedata.IconEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		path := sqpack.IconResourcePath(ic.ID, ic.DefaultVariant, ic.DefaultHR1)
		return &entityContextMenuSpec{
			primaryName:       ic.Code,
			id:                ic.ID,
			copyPrimaryKey:    "ctxmenu.copy_icon_code",
			extraCopyLabelKey: "ctxmenu.copy_icon_path",
			extraCopyValue:    path,
		}
	})
}

// buildRecordContextSpec 根据通用记录类型与 ID 构建右键菜单（供「最近」「全局搜索」与「版本对比」复用）。
func (a *App) buildRecordContextSpec(kind config.RecordKind, id int) *entityContextMenuSpec {
	if a.service == nil || id <= 0 {
		return nil
	}
	switch kind {
	case config.RecordKindItem:
		if it, ok := a.service.GetItemSummary(id); ok {
			return a.buildItemContextSpec(it)
		}
	case config.RecordKindQuest:
		if q := a.service.GetQuestDetail(id); q != nil {
			return a.buildQuestContextSpec(*q)
		}
	case config.RecordKindLeve:
		if lv := a.service.GetLeveDetail(id); lv != nil {
			return a.buildLeveContextSpec(*lv)
		}
	case config.RecordKindAchievement:
		if ach := a.service.GetAchievementDetail(id); ach != nil {
			return a.buildAchievementContextSpec(*ach, true)
		}
	case config.RecordKindDuty:
		if d := a.service.GetDutyDetail(id); d != nil {
			return a.buildDutyContextSpec(*d)
		}
	case config.RecordKindMount:
		if m := a.service.GetMountDetail(id); m != nil {
			return a.buildMountContextSpec(*m)
		}
	case config.RecordKindCompanion:
		if comp := a.service.GetCompanionDetail(id); comp != nil {
			return a.buildCompanionContextSpec(*comp)
		}
	case config.RecordKindTripleTriadCard:
		if card := a.service.GetTripleTriadCardDetail(id); card != nil {
			return a.buildTripleTriadContextSpec(*card)
		}
	case config.RecordKindAction:
		if act := a.service.GetActionDetail(id, 0); act != nil {
			return a.buildActionContextSpec(*act)
		}
	case config.RecordKindBGM:
		if m := a.service.GetMusicDetail(gamedata.MusicKindBGM, id); m != nil {
			return a.buildMusicContextSpec(*m)
		}
	case config.RecordKindOrchestrion:
		if m := a.service.GetMusicDetail(gamedata.MusicKindOrchestrion, id); m != nil {
			return a.buildMusicContextSpec(*m)
		}
	}
	return nil
}

func (a *App) attachRecordContextMenu(c *ui.Context, target ui.Element, kind config.RecordKind, id int) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		return a.buildRecordContextSpec(kind, id)
	})
}

func globalHitToRecordKind(hit gamedata.GlobalSearchHit) config.RecordKind {
	switch hit.Kind {
	case gamedata.GlobalHitItem:
		return config.RecordKindItem
	case gamedata.GlobalHitQuest:
		return config.RecordKindQuest
	case gamedata.GlobalHitLeve:
		return config.RecordKindLeve
	case gamedata.GlobalHitAchievement:
		return config.RecordKindAchievement
	case gamedata.GlobalHitDuty:
		return config.RecordKindDuty
	case gamedata.GlobalHitMount:
		return config.RecordKindMount
	case gamedata.GlobalHitCompanion:
		return config.RecordKindCompanion
	case gamedata.GlobalHitTripleTriadCard:
		return config.RecordKindTripleTriadCard
	case gamedata.GlobalHitAction:
		return config.RecordKindAction
	case gamedata.GlobalHitMusic:
		if hit.MusicKind == gamedata.MusicKindOrchestrion {
			return config.RecordKindOrchestrion
		}
		return config.RecordKindBGM
	default:
		return ""
	}
}

// attachDiffEntryContextMenu 为版本对比列表行绑定右键菜单（优先从当前客户端反查完整多语言信息，已移除条目则基于对比快照构建）。
func (a *App) attachDiffEntryContextMenu(c *ui.Context, target ui.Element, entry backup.DiffItemEntry) {
	a.attachEntityContextMenu(c, target, func() *entityContextMenuSpec {
		allowFav := entry.ChangeType != "removed"
		if allowFav {
			kind := diffEntityToRecordKind(entry)
			if spec := a.buildRecordContextSpec(kind, entry.ID); spec != nil {
				return spec
			}
		}
		lang := a.Language()
		zh := ""
		if lang == i18n.LangZH {
			zh = entry.NameCn
		}
		disp := preferredDisplayName(lang, entry.NameCn, zh, entry.NameJa, entry.NameEn)
		spec := &entityContextMenuSpec{
			primaryName: disp,
			nameZh:      zh,
			nameJa:      entry.NameJa,
			nameEn:      entry.NameEn,
			id:          entry.ID,
		}
		switch entry.EntityType {
		case "quest":
			spec.links = buildQuestExternalLinks(gamedata.QuestEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, lang)
		case "leve":
			spec.links = buildLeveExternalLinks(gamedata.LeveEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, lang)
		case "achievement":
			spec.links = buildAchievementExternalLinks(gamedata.AchievementEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, lang)
		case "duty":
			spec.links = buildDutyExternalLinks(gamedata.DutyEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, lang)
		case "mount":
			spec.links = buildMountExternalLinks(gamedata.MountEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, nil, lang)
		case "companion":
			spec.links = buildCompanionExternalLinks(gamedata.CompanionEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, nil, lang)
		case "tripletriad":
			spec.links = buildTripleTriadExternalLinks(gamedata.TripleTriadCardEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, nil, lang)
		case "action":
			spec.links = buildActionExternalLinks(gamedata.JobActionEntry{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, lang)
		case "bgm":
			spec.extraCopyLabelKey = "ctxmenu.copy_audio_path"
			spec.extraCopyValue = entry.File
			spec.links = buildMusicExternalLinks(gamedata.MusicEntry{ID: entry.ID, Kind: gamedata.MusicKindBGM, Title: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn, File: entry.File}, nil, lang)
		default:
			spec.copyPrimaryKey = "ctxmenu.copy_item_name"
			spec.isearchName = disp
			spec.links = buildItemExternalLinks(gamedata.ItemSummary{ID: entry.ID, NameCn: entry.NameCn, NameZh: zh, NameJa: entry.NameJa, NameEn: entry.NameEn}, 0, false, lang)
		}
		return spec
	})
}

func diffEntityToRecordKind(entry backup.DiffItemEntry) config.RecordKind {
	switch entry.EntityType {
	case "quest":
		return config.RecordKindQuest
	case "leve":
		return config.RecordKindLeve
	case "achievement":
		return config.RecordKindAchievement
	case "duty":
		return config.RecordKindDuty
	case "mount":
		return config.RecordKindMount
	case "companion":
		return config.RecordKindCompanion
	case "tripletriad":
		return config.RecordKindTripleTriadCard
	case "action":
		return config.RecordKindAction
	case "bgm":
		return config.RecordKindBGM
	default:
		return config.RecordKindItem
	}
}
