# Changelog

## [Unreleased]

## [3.0.4] - 2026-12-04

### Added
- **Job Skill Sheet Export (Images & Excel)**: Added an "Export" button on the Actions page to export the current job's skills, role actions, and traits (for both PvE and PvP) as a multi-sheet Excel workbook (`.xlsx`) or formatted skill-guide images. Image exports automatically include both a single full uncut sheet and evenly balanced split pages (each under 4 MB without cutting any skill or trait in half) for easy sharing and reading.

## [3.0.3] - 2026-12-04

### Changed
- **Upgraded 3D Character Rendering & Standing Pose**: Character try-on previews now use the game's natural idle standing pose instead of a stiff arms-out bind pose, with soft real-time shadows, more natural skin and hair shading, eyelid shading, and glossy eyes, plus heterochromia, lip color, and face paint support when importing in-game character preset files (`FFXIV_CHARA_*.dat`).

### Fixed
- **Hair Layering & Character Surface Fixes**: Fixed checkerboard artifacts and sorting issues on bangs and hair tips, and resolved material lighting and surface shading issues that caused characters to appear overly dark or washed out.

## [3.0.2] - 2026-12-01

### Changed
- **Item Page Refinements**: Added category icons before item type names in both the list and detail views; replaced the top-right Copy Name button with inline icon-only copy buttons next to each localized name; moved and merged the NQ/HQ switcher with the quality tag inside the detail header; removed the "Retainer" filter chip, renamed the fallback acquisition source to "Other", and aligned card widths on incomplete last rows in item detail grids.
- **Cleaner Visual Hierarchy**: Removed nested bordered boxes and redundant summary cards across Changelog, Settings, Music, and Version Diff, trimmed duplicate badges and decorative dots in AI Assistant, Triple Triad, Mounts, and Actions, and standardized right-aligned table numbers.
- **Clearer Multilingual Copy**: Trimmed verbose helper text and technical jargon across Setup, Settings, Terminology Translator, AI Assistant, and Full-Text Search, unified terminology across all views, and fixed missing localization on several error messages and Japanese terms.

### Fixed
- **Refresh & Full-Text Search Icons**: Fixed the off-center and bottom-clipped refresh/reset-view icon across the app so it matches the rest of the icon set, and fixed minor bottom-right clipping on the active Full-Text Search sidebar icon.

## [3.0.1] - 2026-12-01

### Added
- **List Item Context Menu**: Added a right-click menu across data lists, resource lists, Global Search, Recent, Favorites, Playlists, and Version Diff to open entries on HuijiWiki, Garland Tools, Teamcraft, Gamer Escape, Universalis, FFXIV Collect, BestCraft, ff14angler, and ffmomola, copy localized names, IDs, or `/isearch` macros, and toggle favorites.

### Changed
- **Item 3D Model Placement**: Moved the 3D model preview to the bottom of the Item detail page so stats and acquisition sources are easier to read first.

### Fixed
- **Duty Player Count & Role Breakdown**: Fixed player caps being multiplied by 8× for open-instance field duties (such as Eureka, Bozja, The Occult Crescent, and The Diadem), and fixed standard 4-player, 8-player, and Criterion duties displaying "Any Role" instead of their actual role breakdown.
- **3D Model Colors After Language Switch**: Fixed 3D model colors becoming scrambled and unrecoverable after switching languages, while preserving active dyes and camera angles across language switches.

## [3.0.0] - 2026-11-30

### Added
- **AI Service Settings**: Added AI configuration in Settings supporting OpenAI-compatible API Base URL, API Key, and Model (fetch and filter available models from your provider or enter a model ID manually), with one-click connection testing.
- **Terminology Translator**: Added "Terminology Translator" under Tools for Chinese, Japanese, and English translation (defaulting to Japanese → Chinese). Match and review official in-game terms extracted from your local client data (all checked by default, with per-term toggling) before translating with AI while preserving Markdown and BBCode formatting.
- **AI Assistant**: Added "AI Assistant" under Tools to answer complex questions grounded directly in your local game data (such as filtering high-item-level foods by stat bonuses, tracing related achievements, or finding PvP actions with specific status effects), with expandable query traces.

## [2.9.0] - 2026-11-30

### Added
- **Job Actions & PvP Action Sets**: Added "Actions" under the Data menu, organizing PvE actions (class/job actions, role actions, and traits) and PvP action sets (standard, Limit Break, common, role actions, and PvP haste notices) across all combat, crafting, gathering, and limited jobs. Inspect cast/recast timers, cost, range, radius, descriptions, and linked quests or upgrade chains, fully integrated with global search, cross-job search, Recent, Favorites, and Version Diff.

## [2.8.1] - 2026-11-30

### Changed
- **Application Rename**: Officially renamed the application to **FFXIV Explorer** (and the project repository to `xiv-explorer`).
- **Automatic Data Migration**: Updated the app data directory to `xiv-explorer`, automatically migrating existing settings, favorites, history, and cached snapshots on first launch.

## [2.8.0] - 2026-11-29

### Added
- **3D Model Preview & Character Try-On**: Added an interactive 3D model viewer to Item (for armor, accessories, weapons, housing items, and other modeled items), Mount, and Minion details with drag-to-orbit, pan, zoom, studio light/dark backdrop toggle, and expanded dialog view; armor and accessories also support Character Try-On, dual-channel dye previews, customizable appearance in the expanded preview dialog, and importing saved in-game character preset files (`.dat`) (weapons and shields display as standalone models).

### Changed
- **Two-Way Orchestrion Roll Links**: Orchestrion Roll items now show their unlocked Orchestrion track in Item Details, allowing one-click navigation to the matching track under Resources → Music.

## [2.7.0] - 2026-11-29

### Added
- **Mounts, Minions & Triple Triad Cards**: Added "Mounts", "Minions", and "Triple Triad" under the Data menu, featuring mount lore/seats/actions/ride BGM, minion lore and Lord of Verminion stats/skills, and Triple Triad card stats/sources/NPC opponents, fully integrated with global search, item unlock links, Recent, Favorites, Version Diff, and new-patch badges.

## [2.6.1] - 2026-11-28

### Added
- **Playlist Player**: Added "Playlists" under Tools. Add tracks while browsing Music into up to 5 custom playlists with reordering, renaming, clearing, deleting, and Repeat All, Shuffle, or Repeat One playback, fully integrated with the top-right mini music player for skipping tracks, switching modes, and jumping to the active playlist.

## [2.6.0] - 2026-11-28

### Added
- **Duties Browser & Version Diff**: Added a "Duties" page showing banners, level/item-level sync, party roles, rules, rewards, roulettes, unlock quests, and BGM, integrated with global search, Recent, Favorites, Version Diff, and new-patch badges.
- **Global Control Bar**: Added a global control bar below the window controls with GitHub link, light/dark appearance toggle, language switcher, and a contextual mini music player that expands on hover for playback controls and track jump.

### Changed
- **Remember Last Visited State**: Reopening the app now restores the last viewed item or page across Items, Quests, Leves, Achievements, Duties, Music, Icons, Recent, and Favorites.
- **Cleaner Pagination Controls**: Switched narrow side-list pagination buttons to compact icon-only buttons with tooltips, and wide views (Achievements, Version Diff, Text Search) to icon-and-label buttons.
- **Background Text Indexing**: Full-text search indexing now runs silently in the background after startup, showing live progress if opened early and becoming ready automatically.
- **Unified App Name**: Standardized the desktop application display name to `XIV Data Viewer`.

## [2.5.1] - 2026-11-27

### Added
- **New-Patch Badges & Filter**: When a historical snapshot is downloaded, newly added entries are marked across all lists and global search with a one-click filter.

### Changed
- **Faster Startup**: Sped up initial loading and moved full icon indexing to the background with per-version caching.
- **Cross-Language Text Search**: Search across Chinese, Japanese, and English simultaneously with match highlights, and simplified the header and actions column.
- **Version Diff & Snapshot Manager**: Redesigned the Snapshot Manager as a fixed-height table with filter tabs; upgraded Version Diff achievements to a full table and texts to a side-by-side layout.
- **Visual & Layout Polish**: Unified the Icons page framing and list styles, trimmed redundant cards and badges, improved Changelog section hierarchy, and made version headers clickable to fold.

### Fixed
- **Inline Text Diff Highlighting**: Fixed multiple changes in the same text block highlighting unchanged text in between.

## [2.5.0] - 2026-11-26

### Added
- **Version Diff Export**: Export all filtered diff results as CSV, JSON, or Markdown, or batch-export PNG icons and audio files to a folder or Zip.
- **Full-Text Search**: Added a Text Search page for fuzzy and exact searches across game tables, UI strings, and dialogue with translations and detail jumps.
- **Text Diff Partition**: Added a dedicated Texts partition in Version Diff tracking modified and removed texts with inline highlights.

### Changed
- **Online Version Snapshots**: Replaced automatic local backups with on-demand GitHub patch snapshots and dual-server switching for faster startup and lower disk use.
- **Sidebar Grouping**: Renamed the Compare group to Tools to house both Version Diff and Text Search.

## [2.4.0] - 2026-11-26

### Added
- **Game Icon Browser & Export**: Added an Icons page with 1,000-ID grouping, HD lightbox previews, usage reverse-lookup, and batch PNG / Zip export.
- **Music Browser & Player**: Added a Music page for BGM and Orchestrion playback, usage lookup, audio export, Recent history, and Favorites.
- **Quest & Music Cross-Links**: Linked cutscenes and BGM bidirectionally between Quest and Music details, plus a "With Cutscenes" quest filter.
- **Expanded Version Diff**: Added a dedicated Icons diff partition and BGM change tracking in Version Diff.

### Changed
- **Filter Bar Divider**: Added a vertical divider separating standard Version Diff categories from the standalone Icons partition.

### Fixed
- **Dialog Progress Bars**: Fixed progress bars not filling properly in export and update dialogs.

## [2.3.0] - 2026-11-25

### Added
- **Recent & Favorites**: Added a History sidebar group tracking recently viewed entries and letting you favorite items, quests, leves, and achievements.

### Changed
- **Item Header & App Icon**: Replaced the item detail recent strip with persistent ID, category, and item level info, and updated the app icon throughout.

### Fixed
- **Quest Ordering & Search**: Sorted quests by in-game journal order to fix cross-expansion misplacement, and prioritized exact matches in search.

## [2.2.0] - 2026-11-25

### Added
- **Changelog & Auto-Updates**: Added a Changelog page and "Check for Updates..." to check and download new releases automatically.
- **Global & In-Page Search**: Added `Ctrl+K` / `⌘K` global search and `Ctrl+F` / `⌘F` in-page search with auto-scroll and highlighting on jump.
- **Multilingual Support**: Added Simplified Chinese, Japanese, and English UI with OS language detection and secondary game text display.

### Changed
- **Language Switching & Compact Layout**: Switching languages keeps your current view, with improved Japanese/English typography and `1024 × 640` layout.

## [2.1.0] - 2026-11-24

### Added
- **Quests & Leves Views**: Added dedicated Quests and Leves pages featuring rewards, prerequisites, NPC coordinates, spoiler-protected story dialogue, turn-in items, and reward pools.
- **Collectable Exchange**: Integrated Collectable Appraiser, Custom Deliveries, and Firmament Supply turn-in tiers and scrip rewards into item details.
- **Expanded Version Diff**: Added quest, leve, and collectable tracking to Version Diff with entity filters and one-click detail jumps.

### Changed
- **Cleaner Game Text & Setup**: Expanded inline game references and removed unreadable special glyphs; streamlined first-launch folder selection and loading progress feedback.
- **Typography & UI Polish**: Embedded crisp Latin/numeric fonts and refined item list metadata and achievement category filters.

### Fixed
- **Icon Edge Halos**: Fixed bright white halos around transparent game icons on light and dark backgrounds.
- **App Data Directory**: Standardized config and snapshot storage under the `xiv-data-viewer` folder in your system app data directory.

## [2.0.0] - 2026-11-24

### Added
- First desktop release supporting read-only browsing of CN and Global clients, including items, recipe trees, timed gathering countdowns, shops, retainer ventures, achievements, version diffs, and full CSV export.
