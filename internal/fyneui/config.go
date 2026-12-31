package fyneui

import (
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// 内置 locale 标识。
const (
	LocaleZhCN = "zh-CN"
	LocaleEnUS = "en-US"
)

// 内置文案键，可在 ConfigProviderConfig.Overrides 中覆盖。
const (
	LocaleKeyTableEmpty           = "table.empty"
	LocaleKeyEmptyDefault         = "empty.default"
	LocaleKeyLogViewEmpty         = "logview.empty"
	LocaleKeyLogViewNoMatch       = "logview.noMatch"
	LocaleKeyLogViewNoMatchDetail = "logview.noMatchDetail"
	LocaleKeyTaskPanelEmpty       = "taskpanel.empty"
	LocaleKeyTransferEmpty        = "transfer.empty"
	LocaleKeyCommonOK             = "common.ok"
	LocaleKeyCommonCancel         = "common.cancel"
)

var builtinLocaleTexts = map[string]map[string]string{
	LocaleZhCN: {
		LocaleKeyTableEmpty:           "暂无数据",
		LocaleKeyEmptyDefault:         "暂无数据",
		LocaleKeyLogViewEmpty:         "暂无日志",
		LocaleKeyLogViewNoMatch:       "无匹配日志",
		LocaleKeyLogViewNoMatchDetail: "调整级别过滤或搜索关键字",
		LocaleKeyTaskPanelEmpty:       "暂无任务",
		LocaleKeyTransferEmpty:        "暂无数据",
		LocaleKeyCommonOK:             "确定",
		LocaleKeyCommonCancel:         "取消",
	},
	LocaleEnUS: {
		LocaleKeyTableEmpty:           "No data",
		LocaleKeyEmptyDefault:         "No data",
		LocaleKeyLogViewEmpty:         "No logs yet",
		LocaleKeyLogViewNoMatch:       "No matching logs",
		LocaleKeyLogViewNoMatchDetail: "Adjust level filter or search keyword",
		LocaleKeyTaskPanelEmpty:       "No tasks",
		LocaleKeyTransferEmpty:        "No data",
		LocaleKeyCommonOK:             "OK",
		LocaleKeyCommonCancel:         "Cancel",
	},
}

func normalizeLocale(locale string) string {
	switch strings.ToLower(strings.TrimSpace(locale)) {
	case "en", "en-us", "en_us", "english":
		return LocaleEnUS
	case "", "zh", "zh-cn", "zh_cn", "chinese":
		return LocaleZhCN
	default:
		return LocaleZhCN
	}
}

func localePack(locale string, overrides map[string]string) (string, map[string]string) {
	loc := normalizeLocale(locale)
	base := builtinLocaleTexts[loc]
	out := make(map[string]string, len(base)+len(overrides))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overrides {
		if k != "" {
			out[k] = v
		}
	}
	return loc, out
}

var (
	localeMu       sync.RWMutex
	activeLocale   = LocaleZhCN
	activeTexts    = cloneStringMap(builtinLocaleTexts[LocaleZhCN])
	localeSubs     = map[*localeSubscription]struct{}{}
	activeProvider *ConfigProvider
)

func cloneStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// localeSubscription 用于让已创建组件响应 locale 切换。
type localeSubscription struct {
	fn     func()
	mu     sync.Mutex
	active bool
}

func (s *localeSubscription) stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.active = false
	s.mu.Unlock()
	localeMu.Lock()
	delete(localeSubs, s)
	localeMu.Unlock()
}

func subscribeLocaleChange(fn func()) *localeSubscription {
	if fn == nil {
		return nil
	}
	s := &localeSubscription{fn: fn, active: true}
	localeMu.Lock()
	localeSubs[s] = struct{}{}
	localeMu.Unlock()
	return s
}

func notifyLocaleChange() {
	localeMu.RLock()
	subs := make([]*localeSubscription, 0, len(localeSubs))
	for s := range localeSubs {
		subs = append(subs, s)
	}
	localeMu.RUnlock()
	for _, s := range subs {
		s.mu.Lock()
		active := s.active
		s.mu.Unlock()
		if active {
			s.fn()
		}
	}
}

// LocaleText 返回当前生效 locale 下某个键的文案；未命中时回退 zh-CN 内置文案，仍缺失则返回 key。
func LocaleText(key string) string {
	localeMu.RLock()
	v, ok := activeTexts[key]
	localeMu.RUnlock()
	if ok {
		return v
	}
	if v, ok := builtinLocaleTexts[LocaleZhCN][key]; ok {
		return v
	}
	return key
}

// ActiveLocale 返回当前生效的 locale 标识。
func ActiveLocale() string {
	localeMu.RLock()
	defer localeMu.RUnlock()
	return activeLocale
}

// SetLocale 切换全局默认 locale 并通知已订阅的组件（Empty / Table / LogView / TaskPanel 等）。
func SetLocale(locale string) {
	loc, texts := localePack(locale, nil)
	localeMu.Lock()
	activeLocale = loc
	activeTexts = texts
	activeProvider = nil
	localeMu.Unlock()
	notifyLocaleChange()
}

// ConfigProviderConfig 是全局配置提供者配置（对应 Ant Design ConfigProvider）。
type ConfigProviderConfig struct {
	// Locale 为 locale 标识：LocaleZhCN / LocaleEnUS，也接受 zh / en 等简写；未知值回退 zh-CN。
	Locale string
	// Overrides 按文案键覆盖当前 locale 的内置文案。
	Overrides map[string]string
	// Child 为被包裹的内容，可为 nil（仅用于设置 locale 上下文）。
	Child fyne.CanvasObject
}

// ConfigProvider 包裹内容并提供 locale 文案上下文；创建时自动激活为当前生效配置。
type ConfigProvider struct {
	widget.BaseWidget
	mu        sync.RWMutex
	cfg       ConfigProviderConfig
	locale    string
	texts     map[string]string
	overrides map[string]string
	render    *configProviderRenderer
}

// NewConfigProvider 创建配置提供者并激活其 locale。
func NewConfigProvider(cfg ConfigProviderConfig, child fyne.CanvasObject) *ConfigProvider {
	cfg.Child = child
	loc, texts := localePack(cfg.Locale, cfg.Overrides)
	p := &ConfigProvider{
		cfg: cfg, locale: loc, texts: texts,
		overrides: cloneStringMap(cfg.Overrides),
	}
	p.cfg.Locale = loc
	p.ExtendBaseWidget(p)
	p.activate()
	return p
}

func (p *ConfigProvider) activate() {
	p.mu.RLock()
	loc := p.locale
	texts := cloneStringMap(p.texts)
	p.mu.RUnlock()
	localeMu.Lock()
	activeLocale = loc
	activeTexts = texts
	activeProvider = p
	localeMu.Unlock()
	notifyLocaleChange()
}

// Locale 返回当前 provider 的 locale。
func (p *ConfigProvider) Locale() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.locale
}

// Text 返回当前 provider 下某个键的文案。
func (p *ConfigProvider) Text(key string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if v, ok := p.texts[key]; ok {
		return v
	}
	if v, ok := builtinLocaleTexts[LocaleZhCN][key]; ok {
		return v
	}
	return key
}

// SetLocale 切换当前 provider 的 locale（保留 Overrides），并激活为全局当前配置。
func (p *ConfigProvider) SetLocale(locale string) {
	loc, texts := localePack(locale, p.snapshotOverrides())
	p.mu.Lock()
	p.locale = loc
	p.cfg.Locale = loc
	p.texts = texts
	p.mu.Unlock()
	p.activate()
}

// SetOverride 设置单条文案覆盖并立即生效。
func (p *ConfigProvider) SetOverride(key, value string) {
	if key == "" {
		return
	}
	p.mu.Lock()
	if p.overrides == nil {
		p.overrides = map[string]string{}
	}
	p.overrides[key] = value
	loc, texts := localePack(p.locale, p.overrides)
	p.locale = loc
	p.texts = texts
	p.mu.Unlock()
	p.activate()
}

// ClearOverride 移除单条文案覆盖并恢复当前 locale 的内置文案。
func (p *ConfigProvider) ClearOverride(key string) {
	p.mu.Lock()
	if _, ok := p.overrides[key]; !ok {
		p.mu.Unlock()
		return
	}
	delete(p.overrides, key)
	loc, texts := localePack(p.locale, p.overrides)
	p.locale = loc
	p.texts = texts
	p.mu.Unlock()
	p.activate()
}

func (p *ConfigProvider) snapshotOverrides() map[string]string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return cloneStringMap(p.overrides)
}

// SetChild 替换被包裹内容。
func (p *ConfigProvider) SetChild(child fyne.CanvasObject) {
	p.mu.Lock()
	p.cfg.Child = child
	p.mu.Unlock()
	if p.render != nil {
		p.render.setChild(child)
	}
	p.Refresh()
}

// Child 返回被包裹内容。
func (p *ConfigProvider) Child() fyne.CanvasObject {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.cfg.Child
}

func (p *ConfigProvider) CreateRenderer() fyne.WidgetRenderer {
	p.mu.RLock()
	child := p.cfg.Child
	p.mu.RUnlock()
	r := &configProviderRenderer{owner: p, child: child, spacer: canvas.NewRectangle(color.Transparent)}
	p.render = r
	return r
}

type configProviderRenderer struct {
	owner  *ConfigProvider
	child  fyne.CanvasObject
	spacer *canvas.Rectangle
}

func (r *configProviderRenderer) setChild(child fyne.CanvasObject) {
	r.child = child
}

func (r *configProviderRenderer) Layout(size fyne.Size) {
	if r.child != nil {
		r.child.Resize(size)
		r.child.Move(fyne.NewPos(0, 0))
		return
	}
	r.spacer.Resize(size)
	r.spacer.Move(fyne.NewPos(0, 0))
}

func (r *configProviderRenderer) MinSize() fyne.Size {
	if r.child != nil {
		return r.child.MinSize()
	}
	return fyne.Size{}
}

func (r *configProviderRenderer) Refresh() {
	if r.child != nil {
		r.child.Refresh()
	}
	r.Layout(r.owner.Size())
}

func (r *configProviderRenderer) Objects() []fyne.CanvasObject {
	if r.child != nil {
		return []fyne.CanvasObject{r.child}
	}
	return []fyne.CanvasObject{r.spacer}
}

func (r *configProviderRenderer) Destroy() {}
