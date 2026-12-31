package fyneui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// ColumnWidths 是按列 Key 记录的列宽表（像素）。只包含显式设置或用户拖拽调整过的列。
type ColumnWidths map[string]float32

// ColumnWidthStore 是列宽持久化存储接口；配合 TableConfig.TableKey 使用，
// 让同一表格在不同实例 / 页面重新打开时恢复用户拖拽过的列宽。
type ColumnWidthStore interface {
	LoadWidths(tableKey string) map[string]float32
	SaveWidths(tableKey string, widths map[string]float32)
}

// MemoryColumnWidthStore 是进程内线程安全的列宽存储，适合测试与临时会话。
type MemoryColumnWidthStore struct {
	mu   sync.RWMutex
	data map[string]map[string]float32
}

// NewMemoryColumnWidthStore 创建内存列宽存储。
func NewMemoryColumnWidthStore() *MemoryColumnWidthStore {
	return &MemoryColumnWidthStore{data: map[string]map[string]float32{}}
}

func cloneWidthMap(in map[string]float32) map[string]float32 {
	if len(in) == 0 {
		return map[string]float32{}
	}
	out := make(map[string]float32, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// LoadWidths 读取指定表格的列宽副本。
func (s *MemoryColumnWidthStore) LoadWidths(tableKey string) map[string]float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneWidthMap(s.data[tableKey])
}

// SaveWidths 保存指定表格的列宽（写时拷贝）。
func (s *MemoryColumnWidthStore) SaveWidths(tableKey string, widths map[string]float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.data = map[string]map[string]float32{}
	}
	s.data[tableKey] = cloneWidthMap(widths)
}

// Clear 清除指定表格的列宽记录。
func (s *MemoryColumnWidthStore) Clear(tableKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, tableKey)
}

// FileColumnWidthStore 把列宽持久化为本地 JSON 文件（跨进程/重启恢复）。
type FileColumnWidthStore struct {
	mu      sync.RWMutex
	path    string
	data    map[string]map[string]float32
	lastErr error
}

// NewFileColumnWidthStore 打开或创建列宽持久化文件；文件不存在时视为空存储。
func NewFileColumnWidthStore(path string) (*FileColumnWidthStore, error) {
	if path == "" {
		return nil, fmt.Errorf("column width store path is empty")
	}
	s := &FileColumnWidthStore{path: path, data: map[string]map[string]float32{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(raw) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, err
	}
	if s.data == nil {
		s.data = map[string]map[string]float32{}
	}
	return s, nil
}

// LoadWidths 读取指定表格的列宽副本。
func (s *FileColumnWidthStore) LoadWidths(tableKey string) map[string]float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneWidthMap(s.data[tableKey])
}

// SaveWidths 保存指定表格的列宽并写回文件；写入失败可通过 LastError 查询。
func (s *FileColumnWidthStore) SaveWidths(tableKey string, widths map[string]float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.data = map[string]map[string]float32{}
	}
	s.data[tableKey] = cloneWidthMap(widths)
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		s.lastErr = err
		return
	}
	if dir := filepath.Dir(s.path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			s.lastErr = err
			return
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		s.lastErr = err
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		s.lastErr = err
		return
	}
	s.lastErr = nil
}

// Clear 清除指定表格的列宽并写回文件。
func (s *FileColumnWidthStore) Clear(tableKey string) {
	s.SaveWidths(tableKey, map[string]float32{})
}

// LastError 返回最近一次持久化写入错误（nil 表示成功）。
func (s *FileColumnWidthStore) LastError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastErr
}

func (t *Table) columnWidthKey(idx int) string {
	if idx >= 0 && idx < len(t.cfg.Columns) {
		if k := t.cfg.Columns[idx].Key; k != "" {
			return k
		}
	}
	return fmt.Sprintf("#%d", idx)
}

func (t *Table) applyColumnWidthMap(widths map[string]float32) {
	if len(widths) == 0 {
		return
	}
	for i := range t.cfg.Columns {
		if w, ok := widths[t.columnWidthKey(i)]; ok && w > 0 {
			t.widths[i] = w
		}
	}
}

// ColumnWidths 返回当前显式列宽（列 Key → 像素）的副本。
func (t *Table) ColumnWidths() map[string]float32 {
	out := make(map[string]float32, len(t.widths))
	for i, w := range t.widths {
		if w > 0 && i >= 0 && i < len(t.cfg.Columns) {
			out[t.columnWidthKey(i)] = w
		}
	}
	return out
}

func (t *Table) persistColumnWidths() {
	if t.cfg.WidthStore != nil && t.cfg.TableKey != "" {
		t.cfg.WidthStore.SaveWidths(t.cfg.TableKey, t.ColumnWidths())
	}
	if t.cfg.OnColumnWidthsChanged != nil {
		t.cfg.OnColumnWidthsChanged(t.ColumnWidths())
	}
}

// SetColumnWidths 应用一组列宽（列 Key → 像素），并同步持久化与回调。
func (t *Table) SetColumnWidths(widths map[string]float32) {
	for i := range t.cfg.Columns {
		if w, ok := widths[t.columnWidthKey(i)]; ok {
			if w < t.minColWidth(i) {
				w = t.minColWidth(i)
			}
			t.widths[i] = w
		}
	}
	t.persistColumnWidths()
	t.refreshView()
}

// SetColumnWidth 设置指定列宽（像素）；列不存在或宽度 <= 0 返回 false。
func (t *Table) SetColumnWidth(colKey string, width float32) bool {
	idx := t.colIndex(colKey)
	if idx < 0 || width <= 0 {
		return false
	}
	if width < t.minColWidth(idx) {
		width = t.minColWidth(idx)
	}
	t.widths[idx] = width
	t.persistColumnWidths()
	t.refreshView()
	return true
}

// ResetColumnWidths 清除拖拽/持久化的列宽，恢复 Column.Width 初始配置。
func (t *Table) ResetColumnWidths() {
	t.widths = map[int]float32{}
	for i, c := range t.cfg.Columns {
		if c.Width > 0 {
			t.widths[i] = c.Width
		}
	}
	if t.cfg.WidthStore != nil && t.cfg.TableKey != "" {
		t.cfg.WidthStore.SaveWidths(t.cfg.TableKey, map[string]float32{})
	}
	if t.cfg.OnColumnWidthsChanged != nil {
		t.cfg.OnColumnWidthsChanged(map[string]float32{})
	}
	t.refreshView()
}

// ExpandedRowKeysSorted 返回排序后的展开行键（导出给测试/内部调用）。
func sortedExpandedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
