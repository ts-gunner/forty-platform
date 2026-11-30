package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ts-gunner/forty-platform/common/constant"
	"github.com/ts-gunner/forty-platform/common/entity"
	"github.com/ts-gunner/forty-platform/common/enums"
	"github.com/ts-gunner/forty-platform/common/global"
	"github.com/ts-gunner/forty-platform/common/models"
	request "github.com/ts-gunner/forty-platform/common/request/crm"
	"github.com/ts-gunner/forty-platform/common/utils"
	"github.com/xuri/excelize/v2"
	"gorm.io/datatypes"
)

const (
	crmExportSheetName     = "客户数据"
	crmExportUserHeader    = "所属业务员"
	crmExportTimeHeader    = "创建时间"
	crmExportTimeLayout    = "2006-01-02 15:04:05"
	crmExportFileNameTime  = "20060102_150405"
	crmExportMaxColumnSize = 50.0
	crmExportMinColumnSize = 12.0
)

type crmExportRow struct {
	entity.CrmCustomerValues
	UserName string `gorm:"column:user_name"`
}

var crmExportFileNameReplacer = strings.NewReplacer(
	"\\", "_",
	"/", "_",
	":", "_",
	"*", "_",
	"?", "_",
	"\"", "_",
	"<", "_",
	">", "_",
	"|", "_",
	"\r", "_",
	"\n", "_",
)

// ExportEntityValueExcel exports non-deleted CRM values of an entity. When
// UserId is set, only the values belonging to that user are exported.
// ROLE_WECHAT_CRM_ADMIN can export all users' data; ROLE_WECHAT_CRM can only
// export its own data, regardless of the UserId in the request.
func (EntityValueService) ExportEntityValueExcel(ctx context.Context, req request.ExportCrmEntityValueRequest) ([]byte, string, error) {
	operatorId := utils.GetLoginUserId(ctx)
	isAdmin, err := global.Enforcer.HasGroupingPolicy(strconv.FormatInt(operatorId, 10), constant.ROLE_WECHAT_CRM_ADMIN)
	if err != nil {
		return nil, "", err
	}
	if !isAdmin {
		req.UserId = operatorId
	}

	entityObject, err := entityMapper.GetEntityById(req.EntityId)
	if err != nil {
		return nil, "", err
	}
	if entityObject == nil {
		return nil, "", errors.New("该实体不存在")
	}

	fields, err := entityFieldMapper.GetEntityFieldsByEntityId(global.DB, req.EntityId)
	if err != nil {
		return nil, "", err
	}
	sort.SliceStable(fields, func(i, j int) bool {
		if fields[i].SortOrder == fields[j].SortOrder {
			return fields[i].Id < fields[j].Id
		}
		return fields[i].SortOrder < fields[j].SortOrder
	})

	db := global.DB.Table("crm_customer_values c").
		Select("c.*, COALESCE(s.nickname, '') AS user_name").
		Joins("LEFT JOIN sys_user s ON c.user_id = s.user_id AND s.is_delete = 0").
		Where("c.entity_id = ? AND c.is_delete = 0", req.EntityId)
	if req.UserId != 0 {
		db = db.Where("c.user_id = ?", req.UserId)
	}

	var rows []crmExportRow
	if err := db.Order("c.create_time DESC, c.id DESC").Find(&rows).Error; err != nil {
		return nil, "", err
	}

	file, err := buildCrmExportWorkbook(fields, rows)
	if err != nil {
		return nil, "", fmt.Errorf("生成表格失败: %v", err)
	}
	defer file.Close()

	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, "", fmt.Errorf("生成表格失败: %v", err)
	}

	ownerName := ""
	if req.UserId != 0 {
		ownerName = getCrmExportUserName(req.UserId)
		if ownerName == "" {
			ownerName = fmt.Sprintf("用户%d", req.UserId)
		}
	}
	return buffer.Bytes(), buildCrmExportFileName(entityObject.EntityName, ownerName), nil
}

func getCrmExportUserName(userId int64) string {
	var user entity.SysUser
	if err := global.DB.Select("nickname").
		Where("user_id = ? AND is_delete = 0", userId).
		First(&user).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(user.NickName)
}

func buildCrmExportFileName(entityName, ownerName string) string {
	entityPart := sanitizeCrmExportFileNamePart(entityName)
	if entityPart == "" {
		entityPart = "客户数据"
	}
	ownerPart := sanitizeCrmExportFileNamePart(ownerName)
	if ownerPart == "" {
		ownerPart = "全部数据"
	}
	return fmt.Sprintf(
		"%s_%s_%s.xlsx",
		entityPart,
		ownerPart,
		time.Now().Format(crmExportFileNameTime),
	)
}

func sanitizeCrmExportFileNamePart(value string) string {
	value = strings.TrimSpace(crmExportFileNameReplacer.Replace(value))
	runes := []rune(value)
	if len(runes) > 60 {
		value = string(runes[:60])
	}
	return value
}

func buildCrmExportWorkbook(fields []entity.CrmCustomerFields, rows []crmExportRow) (*excelize.File, error) {
	file := excelize.NewFile()
	if err := file.SetSheetName(file.GetSheetName(0), crmExportSheetName); err != nil {
		return nil, err
	}

	headers := make([]string, 0, len(fields)+2)
	for _, field := range fields {
		headers = append(headers, field.FieldName)
	}
	headers = append(headers, crmExportUserHeader, crmExportTimeHeader)

	widths := make([]int, len(headers))
	for columnIndex, header := range headers {
		cell, err := excelize.CoordinatesToCellName(columnIndex+1, 1)
		if err != nil {
			return nil, err
		}
		if err := file.SetCellValue(crmExportSheetName, cell, header); err != nil {
			return nil, err
		}
		widths[columnIndex] = crmExportColumnWidth(header)
	}

	for rowIndex, row := range rows {
		values := parseCrmExportValues(row.Values)
		for columnIndex, field := range fields {
			cell, err := excelize.CoordinatesToCellName(columnIndex+1, rowIndex+2)
			if err != nil {
				return nil, err
			}
			value := formatCrmExportCell(field, row, values)
			if err := file.SetCellValue(crmExportSheetName, cell, value); err != nil {
				return nil, err
			}
			widths[columnIndex] = maxCrmExportWidth(widths[columnIndex], crmExportColumnWidth(value))
		}

		userCell, _ := excelize.CoordinatesToCellName(len(fields)+1, rowIndex+2)
		if err := file.SetCellValue(crmExportSheetName, userCell, row.UserName); err != nil {
			return nil, err
		}
		widths[len(fields)] = maxCrmExportWidth(widths[len(fields)], crmExportColumnWidth(row.UserName))

		timeCell, _ := excelize.CoordinatesToCellName(len(fields)+2, rowIndex+2)
		createTime := ""
		if !row.CreateTime.IsZero() {
			createTime = row.CreateTime.Format(crmExportTimeLayout)
		}
		if err := file.SetCellValue(crmExportSheetName, timeCell, createTime); err != nil {
			return nil, err
		}
		widths[len(fields)+1] = maxCrmExportWidth(widths[len(fields)+1], crmExportColumnWidth(createTime))
	}

	headerStyle, err := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{
			Type:    "pattern",
			Pattern: 1,
			Color:   []string{"E8EEF7"},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err == nil {
		lastColumn, _ := excelize.ColumnNumberToName(len(headers))
		_ = file.SetCellStyle(crmExportSheetName, "A1", lastColumn+"1", headerStyle)
		_ = file.SetRowHeight(crmExportSheetName, 1, 24)
	}

	for columnIndex, width := range widths {
		column, err := excelize.ColumnNumberToName(columnIndex + 1)
		if err != nil {
			return nil, err
		}
		_ = file.SetColWidth(crmExportSheetName, column, column, float64(width))
	}

	return file, nil
}

func crmExportColumnWidth(value string) int {
	width := int(crmExportMinColumnSize)
	for _, line := range strings.Split(value, "\n") {
		lineWidth := len([]rune(line))*2 + 4
		if lineWidth > width {
			width = lineWidth
		}
	}
	if float64(width) > crmExportMaxColumnSize {
		return int(crmExportMaxColumnSize)
	}
	return width
}

func maxCrmExportWidth(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func parseCrmExportValues(raw datatypes.JSON) map[string]any {
	values := make(map[string]any)
	if len(raw) == 0 {
		return values
	}
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return map[string]any{}
	}
	return values
}

func formatCrmExportCell(field entity.CrmCustomerFields, row crmExportRow, values map[string]any) string {
	switch field.FieldKey {
	case constant.CRM_CUSTOMER_NAME:
		if row.CustomerName != "" {
			return row.CustomerName
		}
	case constant.CRM_CUSTOMER_REMARK:
		if row.Remark != "" {
			return row.Remark
		}
	}

	value, ok := values[field.FieldKey]
	if !ok || value == nil {
		return ""
	}

	switch enums.CrmFieldDataType(field.DataType) {
	case enums.CrmDataTypeBoolean:
		return formatCrmExportBoolean(value)
	case enums.CrmDataTypeLocation:
		return formatCrmExportLocation(value)
	case enums.CrmDataTypeRegion:
		return formatCrmExportRegion(value)
	default:
		return formatCrmExportValue(value)
	}
}

func formatCrmExportBoolean(value any) string {
	switch typed := value.(type) {
	case bool:
		if typed {
			return "是"
		}
		return "否"
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "true":
			return "是"
		case "false":
			return "否"
		default:
			return typed
		}
	default:
		return formatCrmExportValue(value)
	}
}

func formatCrmExportLocation(value any) string {
	raw := formatCrmExportValue(value)
	var location models.LocationData
	if err := json.Unmarshal([]byte(raw), &location); err != nil {
		return raw
	}
	if location.Address == "" {
		return raw
	}
	return location.Address
}

func formatCrmExportValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		if typed {
			return "是"
		}
		return "否"
	case float64:
		if math.Trunc(typed) == typed {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case float32:
		if math.Trunc(float64(typed)) == float64(typed) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(float64(typed), 'f', -1, 32)
	case int:
		return strconv.Itoa(typed)
	case int8:
		return strconv.FormatInt(int64(typed), 10)
	case int16:
		return strconv.FormatInt(int64(typed), 10)
	case int32:
		return strconv.FormatInt(int64(typed), 10)
	case int64:
		return strconv.FormatInt(typed, 10)
	case json.Number:
		return typed.String()
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			parts = append(parts, formatCrmExportValue(item))
		}
		return strings.Join(parts, ",")
	case map[string]any:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(encoded)
	default:
		return fmt.Sprint(typed)
	}
}
