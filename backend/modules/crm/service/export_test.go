package service

import (
	"testing"
	"time"

	"github.com/ts-gunner/forty-platform/common/entity"
	"gorm.io/datatypes"
)

func TestBuildCrmExportWorkbook(t *testing.T) {
	fields := []entity.CrmCustomerFields{
		{Id: 1, FieldKey: "customer_name", FieldName: "企业名称", DataType: "text"},
		{Id: 2, FieldKey: "remark", FieldName: "备注", DataType: "textarea"},
		{Id: 3, FieldKey: "is_key", FieldName: "重点客户", DataType: "bool"},
		{Id: 4, FieldKey: "detail_addr", FieldName: "详细地址", DataType: "location"},
		{Id: 5, FieldKey: "employee_count", FieldName: "员工数", DataType: "number"},
		{Id: 6, FieldKey: "region", FieldName: "区域地址", DataType: "region"},
	}
	rows := []crmExportRow{
		{
			CrmCustomerValues: entity.CrmCustomerValues{
				CustomerName: "测试企业",
				Remark:       "重点跟进",
				Values: datatypes.JSON([]byte(`{
					"is_key": true,
					"detail_addr": "{\"latitude\":23.1,\"longitude\":113.3,\"address\":\"广州市天河区测试路1号\"}",
					"employee_count": 12,
					"region": "44,4401,440114"
				}`)),
				BaseSchemaField: entity.BaseSchemaField{
					CreateTime: time.Date(2026, 11, 29, 10, 30, 0, 0, time.Local),
				},
			},
			UserName: "张三",
		},
	}

	file, err := buildCrmExportWorkbook(fields, rows)
	if err != nil {
		t.Fatalf("buildCrmExportWorkbook() error = %v", err)
	}
	defer file.Close()

	actual, err := file.GetRows(crmExportSheetName)
	if err != nil {
		t.Fatalf("GetRows() error = %v", err)
	}
	expected := [][]string{
		{"企业名称", "备注", "重点客户", "详细地址", "员工数", "区域地址", "所属业务员", "创建时间"},
		{"测试企业", "重点跟进", "是", "广州市天河区测试路1号", "12", "广东省 / 广州市 / 花都区", "张三", "2026-11-29 10:30:00"},
	}
	if len(actual) != len(expected) {
		t.Fatalf("row count = %d, want %d", len(actual), len(expected))
	}
	for rowIndex := range expected {
		if len(actual[rowIndex]) != len(expected[rowIndex]) {
			t.Fatalf("row %d column count = %d, want %d", rowIndex, len(actual[rowIndex]), len(expected[rowIndex]))
		}
		for columnIndex := range expected[rowIndex] {
			if actual[rowIndex][columnIndex] != expected[rowIndex][columnIndex] {
				t.Errorf(
					"cell[%d][%d] = %q, want %q",
					rowIndex,
					columnIndex,
					actual[rowIndex][columnIndex],
					expected[rowIndex][columnIndex],
				)
			}
		}
	}
}

func TestFormatCrmExportRegion(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{
			name:  "code string",
			value: "44,4401,440114",
			want:  "广东省 / 广州市 / 花都区",
		},
		{
			name:  "code slice",
			value: []any{"11", "1101", "110101"},
			want:  "北京市 / 市辖区 / 东城区",
		},
		{
			name:  "unknown code keeps original value",
			value: "99,9901",
			want:  "99 / 9901",
		},
		{
			name:  "empty",
			value: "",
			want:  "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := formatCrmExportRegion(test.value); got != test.want {
				t.Fatalf("formatCrmExportRegion() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFormatCrmExportValue(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "abc", want: "abc"},
		{name: "bool true", value: true, want: "是"},
		{name: "bool false", value: false, want: "否"},
		{name: "whole number", value: float64(12), want: "12"},
		{name: "decimal number", value: float64(12.5), want: "12.5"},
		{name: "region slice", value: []any{"44", "4401", "440101"}, want: "44,4401,440101"},
		{name: "nil", value: nil, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := formatCrmExportValue(test.value); got != test.want {
				t.Fatalf("formatCrmExportValue() = %q, want %q", got, test.want)
			}
		})
	}
}
