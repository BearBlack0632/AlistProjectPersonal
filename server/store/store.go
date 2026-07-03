package store

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// CSVStore provides generic CSV-based persistence for any struct slice.
type CSVStore struct {
	mu       sync.RWMutex
	filePath string
	headers  []string
	records  []map[string]string
	nextID   uint
}

// NewCSVStore creates a new store. Call Load() to initialize from disk.
func NewCSVStore(filePath string, headers []string) *CSVStore {
	return &CSVStore{
		filePath: filePath,
		headers:  headers,
		records:  make([]map[string]string, 0),
		nextID:   1,
	}
}

// Load reads the CSV file from disk. Creates the file if it doesn't exist.
func (s *CSVStore) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.Open(s.filePath)
	if os.IsNotExist(err) {
		s.records = make([]map[string]string, 0)
		return s.saveUnsafe()
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", s.filePath, err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	allRows, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("read %s: %w", s.filePath, err)
	}

	s.records = make([]map[string]string, 0, len(allRows))
	for rowIdx, row := range allRows {
		// Skip header row(s) — detect by checking if first field equals "id"
		if rowIdx == 0 || (len(row) > 0 && row[0] == "id") {
			continue
		}
		if len(row) < len(s.headers) {
			continue
		}
		rec := make(map[string]string, len(s.headers))
		for i, h := range s.headers {
			rec[h] = row[i]
		}
		s.records = append(s.records, rec)
		if id, _ := strconv.ParseUint(rec["id"], 10, 64); uint(id) >= s.nextID {
			s.nextID = uint(id) + 1
		}
	}
	return nil
}

// saveUnsafe writes all records to CSV. Caller must hold the write lock.
func (s *CSVStore) saveUnsafe() error {
	dir := filepath.Dir(s.filePath)
	if dir != "" {
		os.MkdirAll(dir, 0755)
	}
	f, err := os.Create(s.filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write(s.headers); err != nil {
		return err
	}
	for _, rec := range s.records {
		row := make([]string, len(s.headers))
		for i, h := range s.headers {
			row[i] = rec[h]
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

// save persists records to CSV file.
func (s *CSVStore) save() error {
	return s.saveUnsafe()
}

// List returns a copy of all records.
func (s *CSVStore) List() []map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]map[string]string, len(s.records))
	for i, r := range s.records {
		cp := make(map[string]string, len(r))
		for k, v := range r {
			cp[k] = v
		}
		out[i] = cp
	}
	return out
}

// FindByID returns the record with the given ID.
func (s *CSVStore) FindByID(id uint) (map[string]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	idStr := strconv.FormatUint(uint64(id), 10)
	for _, r := range s.records {
		if r["id"] == idStr {
			cp := make(map[string]string, len(r))
			for k, v := range r {
				cp[k] = v
			}
			return cp, true
		}
	}
	return nil, false
}

// Create adds a new record with auto-incremented ID.
func (s *CSVStore) Create(rec map[string]string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec["id"] = strconv.FormatUint(uint64(s.nextID), 10)
	s.nextID++
	now := time.Now().Format(time.RFC3339)
	if rec["created_at"] == "" {
		rec["created_at"] = now
	}
	rec["updated_at"] = now

	cp := make(map[string]string, len(rec))
	for k, v := range rec {
		cp[k] = v
	}
	s.records = append(s.records, cp)
	return cp, s.save()
}

// Update modifies a record by ID.
func (s *CSVStore) Update(id uint, updates map[string]string) (map[string]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idStr := strconv.FormatUint(uint64(id), 10)
	for i, r := range s.records {
		if r["id"] == idStr {
			for k, v := range updates {
				s.records[i][k] = v
			}
			s.records[i]["updated_at"] = time.Now().Format(time.RFC3339)
			cp := make(map[string]string, len(s.records[i]))
			for k, v := range s.records[i] {
				cp[k] = v
			}
			s.save()
			return cp, true
		}
	}
	return nil, false
}

// Delete removes a record by ID.
func (s *CSVStore) Delete(id uint) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	idStr := strconv.FormatUint(uint64(id), 10)
	for i, r := range s.records {
		if r["id"] == idStr {
			s.records = append(s.records[:i], s.records[i+1:]...)
			s.save()
			return true
		}
	}
	return false
}

// Count returns the number of records.
func (s *CSVStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}

// CountWhere returns the number of records matching a field=value predicate.
func (s *CSVStore) CountWhere(field, value string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, r := range s.records {
		if r[field] == value {
			n++
		}
	}
	return n
}

// FindWhere returns all records matching field=value.
func (s *CSVStore) FindWhere(field, value string) []map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []map[string]string
	for _, r := range s.records {
		if r[field] == value {
			cp := make(map[string]string, len(r))
			for k, v := range r {
				cp[k] = v
			}
			out = append(out, cp)
		}
	}
	return out
}

// FindOneWhere returns the first record matching field=value.
func (s *CSVStore) FindOneWhere(field, value string) (map[string]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.records {
		if r[field] == value {
			cp := make(map[string]string, len(r))
			for k, v := range r {
				cp[k] = v
			}
			return cp, true
		}
	}
	return nil, false
}

// --- Struct <-> Map conversion helpers ---

// StructToMap converts a struct to a map using "json" tags.
func StructToMap(v interface{}) map[string]string {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	rt := rv.Type()
	m := make(map[string]string, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		fv := rv.Field(i)
		m[name] = formatValue(fv)
	}
	return m
}

var timeType = reflect.TypeOf(time.Time{})

func formatValue(fv reflect.Value) string {
	if fv.Kind() == reflect.Ptr {
		if fv.IsNil() {
			return ""
		}
		fv = fv.Elem()
	}
	// time.Time must be checked before Kind() switch because its Kind is Struct
	if fv.Type() == timeType {
		t := fv.Interface().(time.Time)
		if t.IsZero() {
			return ""
		}
		return t.Format(time.RFC3339)
	}
	switch fv.Kind() {
	case reflect.Uint, reflect.Uint64, reflect.Uint32:
		return strconv.FormatUint(fv.Uint(), 10)
	case reflect.Int, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10)
	case reflect.Bool:
		return strconv.FormatBool(fv.Bool())
	case reflect.String:
		return fv.String()
	default:
		return fmt.Sprintf("%v", fv.Interface())
	}
}

// MapToStruct fills a struct from a map using "json" tags.
func MapToStruct(m map[string]string, v interface{}) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("MapToStruct requires pointer to struct")
	}
	rv = rv.Elem()
	rt := rv.Type()

	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		val, ok := m[name]
		if !ok {
			continue
		}
		if err := setField(rv.Field(i), val); err != nil {
			continue
		}
	}
	return nil
}

func setField(fv reflect.Value, val string) error {
	if !fv.CanSet() {
		return fmt.Errorf("cannot set field")
	}
	isPtr := fv.Kind() == reflect.Ptr
	var target reflect.Value
	if isPtr {
		if val == "" {
			fv.Set(reflect.Zero(fv.Type()))
			return nil
		}
		target = reflect.New(fv.Type().Elem())
		fv.Set(target)
		target = target.Elem()
	} else {
		target = fv
	}

	// time.Time has unexported fields, so reflect.Value.Set() panics on it.
	// We must use unsafe.Pointer to write the value directly to memory.
	if target.Type() == timeType {
		ptr := unsafe.Pointer(target.UnsafeAddr())
		if val == "" {
			*(*time.Time)(ptr) = time.Time{}
		} else {
			t, err := time.Parse(time.RFC3339, val)
			if err != nil {
				return err
			}
			*(*time.Time)(ptr) = t
		}
		return nil
	}

	switch target.Kind() {
	case reflect.Uint, reflect.Uint64, reflect.Uint32:
		if val == "" {
			target.SetUint(0)
		} else {
			n, _ := strconv.ParseUint(val, 10, 64)
			target.SetUint(n)
		}
	case reflect.Int, reflect.Int64:
		if val == "" {
			target.SetInt(0)
		} else {
			n, _ := strconv.ParseInt(val, 10, 64)
			target.SetInt(n)
		}
	case reflect.Bool:
		b, _ := strconv.ParseBool(val)
		target.SetBool(b)
	case reflect.String:
		target.SetString(val)
	}
	return nil
}
