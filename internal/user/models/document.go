package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// DocumentModel ...
type DocumentModel struct{ Cache utils.Cache }

// NewDocumentModel ...
func NewDocumentModel(cache utils.Cache) *DocumentModel { return &DocumentModel{Cache: cache} }

// cache prefixes
const (
	DocumentPrefixDetail = "document"
	DocumentPrefixList   = "documents"
)

// short cols
var sortDocumentCols = map[string]string{
	"document_number": "d.document_number",
	"document_type":   "d.document_type",
	"created_at":      "d.created_at",
	"updated_at":      "d.updated_at",
}

// GetOne ...
func (m DocumentModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Document, error) {
	key := utils.DetailKey(DocumentPrefixDetail, id)
	var one responses.Document
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		d.id,
		d.user_id,
		d.document_type,
		d.document_number,
		d.file_url,
		d.updated_at,
		d.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.documents d
	LEFT JOIN sc_user.users u ON u.id = d.user_id
	WHERE d.id = $1
	LIMIT 1`
	var list []responses.Document
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Document{}, err
	}
	if len(list) == 0 {
		return responses.Document{}, sql.ErrNoRows
	}
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m DocumentModel) GetAll(ctx context.Context, qy responses.DocumentQuery) (items []responses.Document, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf("(d.document_number ILIKE $%d OR COALESCE(d.file_url,'') ILIKE $%d)", len(args)+1, len(args)+2),
			"%"+s+"%", "%"+s+"%",
		)
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("d.user_id = $%d", len(args)+1), *qy.UserID)
	}
	if s := strings.TrimSpace(qy.DocumentType); s != "" {
		add(fmt.Sprintf("d.document_type = $%d::sc_user.document_type", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		DocumentPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.DocumentType)),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprintf("%d", qy.Page),
		fmt.Sprintf("%d", qy.PerPage),
	)
	kCount := utils.CountListKey(
		DocumentPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.DocumentType)),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_user.documents d" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{Page: qy.Page, PerPage: qy.PerPage, Sort: qy.Sort, Order: qy.Order},
	)
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortDocumentCols, "d.created_at")

	var cached struct {
		Items []responses.Document
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
	SELECT
		d.id,
		d.user_id,
		d.document_type,
		d.document_number,
		d.file_url,
		d.updated_at,
		d.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.documents d
	LEFT JOIN sc_user.users u ON u.id = d.user_id` + ws +
		" ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Document
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))
	return items, meta, nil
}
