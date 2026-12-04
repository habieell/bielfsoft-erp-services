package utils

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"

	"github.com/fatih/structs"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
)

// UpdateCond ...
type UpdateCond struct {
	Col string
	Val interface{}
}

func fieldName(sf *structs.Field) string {
	if v := sf.Tag("db"); v != "" && v != "-" {
		return v
	}
	if v := sf.Tag("form"); v != "" && v != "-" {
		return v
	}
	if v := sf.Tag("json"); v != "" && v != "-" {
		return v
	}
	return strings.ToLower(sf.Name())
}

func isZeroValue(v interface{}) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface:
		return rv.IsNil()
	case reflect.Slice, reflect.Map, reflect.Array, reflect.String:
		return rv.Len() == 0
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Struct:
		if rv.Type().String() == "uuid.UUID" {
			u := v.(uuid.UUID)
			return u == uuid.UUID{}
		}
		if rv.Type().String() == "time.Time" {
			m := rv.MethodByName("IsZero")
			if m.IsValid() {
				out := m.Call(nil)
				if len(out) == 1 && out[0].Kind() == reflect.Bool {
					return out[0].Bool()
				}
			}
		}
	}
	z := reflect.Zero(rv.Type()).Interface()
	return reflect.DeepEqual(v, z)
}

func FlexibleInsertReturnUUID(table string, form interface{}, returningCol string, colExpr map[string]string) (uuid.UUID, error) {
	s := structs.New(form)
	s.TagName = "json"

	cols := []string{}
	phs := []string{}
	args := []interface{}{}
	i := 0

	for _, f := range s.Fields() {
		col := fieldName(f)
		if col == "" || col == "-" {
			continue
		}
		val := f.Value()
		include := true
		if f.Kind() != reflect.Ptr && isZeroValue(val) {
			include = false
		}
		if !include {
			continue
		}
		i++
		cols = append(cols, `"`+col+`"`)
		if expr, ok := colExpr[col]; ok && expr != "" {
			phs = append(phs, fmt.Sprintf(expr, i))
		} else {
			phs = append(phs, fmt.Sprintf("$%d", i))
		}
		args = append(args, val)
	}

	if len(cols) == 0 {
		return uuid.UUID{}, fmt.Errorf("no values to insert")
	}

	q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) RETURNING %s`,
		table, strings.Join(cols, ","), strings.Join(phs, ","), returningCol)

	var id uuid.UUID
	if err := db.GetDB().Db.QueryRow(q, args...).Scan(&id); err != nil {
		return uuid.UUID{}, err
	}
	return id, nil
}

func FlexibleUpdateByID(table string, form interface{}, idCol string, idVal interface{}, colExpr map[string]string) (int64, error) {
	s := structs.New(form)
	s.TagName = "json"

	sets := []string{}
	args := []interface{}{}
	for _, f := range s.Fields() {
		col := fieldName(f)
		if col == "" || col == "-" {
			continue
		}
		val := f.Value()
		// hanya update untuk pointer non-nil (pola partial update)
		if f.Kind() != reflect.Ptr || reflect.ValueOf(val).IsNil() {
			continue
		}
		// expr khusus
		if expr, ok := colExpr[col]; ok && expr != "" {
			sets = append(sets, fmt.Sprintf(`"%s"=%s`, col, fmt.Sprintf(expr, len(args)+1)))
		} else {
			sets = append(sets, fmt.Sprintf(`"%s"=$%d`, col, len(args)+1))
		}
		args = append(args, reflect.ValueOf(val).Elem().Interface())
	}
	// selalu update updated_at
	sets = append(sets, `updated_at=NOW()`)

	if len(sets) == 0 {
		return 0, sql.ErrNoRows
	}

	args = append(args, idVal)
	q := fmt.Sprintf(`UPDATE %s SET %s WHERE %s=$%d`, table, strings.Join(sets, ","), idCol, len(args))

	res, err := db.GetDB().Db.Exec(q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// FlexibleDeleteByID ...
func FlexibleDeleteByID(table string, idCol string, idVal interface{}) (int64, error) {
	q := fmt.Sprintf(`DELETE FROM %s WHERE %s=$1`, table, idCol)
	res, err := db.GetDB().Db.Exec(q, idVal)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
