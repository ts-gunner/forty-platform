package controller

import (
	"fmt"
	"mime"
	"net/http"
	"strconv"

	"github.com/samber/lo"

	"github.com/gin-gonic/gin"
	"github.com/ts-gunner/forty-platform/common/global"
	request "github.com/ts-gunner/forty-platform/common/request/crm"
	"github.com/ts-gunner/forty-platform/common/response"
	crmResponse "github.com/ts-gunner/forty-platform/common/response/crm"
	"go.uber.org/zap"
)

type EntityValueRouter struct{}

func (EntityRouter) InitEntityValueRouter(moduleName string, router *gin.RouterGroup) {
	routerGroup := router.Group(fmt.Sprintf("/%s/value", moduleName))
	routerGroup.POST("/list", getEntityValueList)
	routerGroup.POST("/listBySelf", getEntityValueListBySelf)
	routerGroup.POST("/listByAdmin", getEntityValueListByAdmin)
	routerGroup.GET("/detail", getEntityValueDetail)
	routerGroup.POST("/insert", insertEntityValue)
	routerGroup.POST("/update", updateEntityValue)
	routerGroup.POST("/delete", deleteEntityValue)
	routerGroup.POST("/uploadCrmExcel", uploadCrmExcel)
	routerGroup.POST("/adminUploadCrmExcel", adminUploadCrmExcel)
	routerGroup.GET("/getCrmValueCount", getCrmValueCount)
	routerGroup.POST("/assign", assignEntityValue)
	routerGroup.GET("/export", exportEntityValueExcel)

}

// @Tags CrmEntityValueController
// @ID getEntityValueListBySelf
// @Router /crm/value/listBySelf [post]
// @Summary 客户端 - 获取自己创建的客户信息
// @Accept json
// @Produce json
// @Param request body request.GetCrmEntityValueListRequest true "查询实体数据参数"
// @Success 200 {object} response.ApiResult[crmResponse.CrmEntityValueObjectVo]
func getEntityValueListBySelf(c *gin.Context) {
	var req request.GetCrmEntityValueListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	result, err := entityValueService.GetEntityValuePageListBySelf(c.Request.Context(), req)
	if err != nil {
		global.Logger.Error("获取客户实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("获取客户实体表数据失败: %v", err), c)
		return
	}
	response.Data[crmResponse.CrmEntityValueObjectVo](*result, c)
}

// @Tags CrmEntityValueController
// @ID getEntityValueList
// @Router /crm/value/list [post]
// @Summary 客户端 - 获取对应的实体表数据
// @Accept json
// @Produce json
// @Param request body request.GetCrmEntityValueListRequest true "查询实体数据参数"
// @Success 200 {object} response.ApiResult[crmResponse.CrmEntityValueObjectVo]
func getEntityValueList(c *gin.Context) {
	var req request.GetCrmEntityValueListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	result, err := entityValueService.GetEntityValuePageList(req)
	if err != nil {
		global.Logger.Error("获取客户实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("获取客户实体表数据失败: %v", err), c)
		return
	}

	response.Data[crmResponse.CrmEntityValueObjectVo](*result, c)
}

// @Tags CrmEntityValueController
// @ID getEntityValueListByAdmin
// @Router /crm/value/listByAdmin [post]
// @Summary 运营端 - 获取对应的实体表数据
// @Accept json
// @Produce json
// @Param request body request.AdminGetCrmEntityValueListRequest true "查询实体数据参数"
// @Success 200 {object} response.ApiResult[crmResponse.CrmEntityValueObjectVo]
func getEntityValueListByAdmin(c *gin.Context) {
	var req request.AdminGetCrmEntityValueListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	result, err := entityValueService.AdminGetEntityValuePageList(req)
	if err != nil {
		global.Logger.Error("获取客户实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("获取客户实体表数据失败: %v", err), c)
		return
	}

	response.Data[crmResponse.CrmEntityValueObjectVo](*result, c)
}

// @Tags CrmEntityValueController
// @ID getEntityValueDetail
// @Router /crm/value/detail [get]
// @Summary 获取对应的实体数据明细
// @Produce json
// @Param entityValueId query string true "实体数据id" in:query
// @Success 200 {object} response.ApiResult[crmResponse.CrmEntityValueVo]
func getEntityValueDetail(c *gin.Context) {
	var req request.GetCrmEntityValueDetailRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	result, err := entityValueService.GetEntityValueDetail(req.EntityValueId)
	if err != nil {
		global.Logger.Error("获取客户数据明细失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("获取客户数据明细失败: %v", err), c)
		return
	}
	response.Data[crmResponse.CrmEntityValueVo](*result, c)
}

// @Tags CrmEntityValueController
// @ID insertEntityValue
// @Router /crm/value/insert [post]
// @Summary 插入实体数据
// @Accept json
// @Produce json
// @Param request body request.InsertCrmEntityValueRequest true "写入实体数据参数"
// @Success 200 {object} response.ApiResult[any]
func insertEntityValue(c *gin.Context) {
	var req request.InsertCrmEntityValueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	err := entityValueService.InsertEntityValueData(c.Request.Context(), req)
	if err != nil {
		global.Logger.Error("写入客户实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("写入客户实体表数据失败: %v", err), c)
		return
	}

	response.Ok(c)
}

// @Tags CrmEntityValueController
// @ID updateEntityValue
// @Router /crm/value/update [post]
// @Summary 更新实体数据
// @Accept json
// @Produce json
// @Param request body request.UpdateCrmEntityValueRequest true "更新实体数据参数"
// @Success 200 {object} response.ApiResult[any]
func updateEntityValue(c *gin.Context) {
	var req request.UpdateCrmEntityValueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	err := entityValueService.UpdateEntityValueData(c.Request.Context(), req)
	if err != nil {
		global.Logger.Error("更新客户实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("更新失败: %v", err), c)
		return
	}

	response.Ok(c)
}

// @Tags CrmEntityValueController
// @ID deleteEntityValue
// @Router /crm/value/delete [post]
// @Summary 删除实体数据
// @Accept json
// @Produce json
// @Param request body request.DeleteCrmEntityValueRequest true "删除实体数据参数"
// @Success 200 {object} response.ApiResult[any]
func deleteEntityValue(c *gin.Context) {
	var req request.DeleteCrmEntityValueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	err := entityValueService.DeleteEntityValueData(c.Request.Context(), req.Id)
	if err != nil {
		global.Logger.Error("删除失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("删除失败: %v", err), c)
		return
	}

	response.Ok(c)
}

// @Tags CrmEntityValueController
// @ID adminUploadCrmExcel
// @Router /crm/value/adminUploadCrmExcel [post]
// @Summary 管理端 - 上传表格，添加客户数据
// @Accept mpfd
// @Produce json
// @Param file formData file false "上传的表格数据"
// @Param entityId formData string false "实体表id"
// @Param userId formData string false "用户id"
// @Success 200 {object} response.ApiResult[any]
func adminUploadCrmExcel(c *gin.Context) {
	var req request.AdminUploadCrmValueRequest
	if err := c.ShouldBind(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}
	err := entityValueService.HandleUploadExcel(c.Request.Context(), request.UploadCrmValueRequest{
		EntityId: req.EntityId,
		File:     req.File,
	}, &req.UserId)
	if err != nil {
		global.Logger.Error("上传实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("上传实体表数据失败: %v", err), c)
		return
	}
	response.Ok(c)
}

// @Tags CrmEntityValueController
// @ID uploadCrmExcel
// @Router /crm/value/uploadCrmExcel [post]
// @Summary 客户端 - 上传表格，添加客户数据
// @Accept mpfd
// @Produce json
// @Param file formData file false "上传的表格数据"
// @Param entityId formData string false "实体表id"
// @Success 200 {object} response.ApiResult[any]
func uploadCrmExcel(c *gin.Context) {
	var req request.UploadCrmValueRequest
	if err := c.ShouldBind(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}
	err := entityValueService.HandleUploadExcel(c.Request.Context(), req, nil)
	if err != nil {
		global.Logger.Error("上传实体表数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("上传实体表数据失败: %v", err), c)
		return
	}
	response.Ok(c)
}

// @Tags CrmEntityValueController
// @ID getCrmValueCount
// @Router /crm/value/getCrmValueCount [get]
// @Summary 获取CRM客户信息的统计数据
// @Produce json
// @Param entityId query string true "实体id" in:query
// @Success 200 {object} response.ApiResult[crmResponse.CrmValueCountVo]
func getCrmValueCount(c *gin.Context) {
	var req request.CountValueRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	vo, err := entityValueService.CountValue(c.Request.Context(), req.EntityId)
	if err != nil {
		global.Logger.Error("统计数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("统计数据失败: %v", err), c)
		return
	}
	response.Data[crmResponse.CrmValueCountVo](vo, c)
}

// @Tags CrmEntityValueController
// @ID exportEntityValueExcel
// @Router /crm/value/export [get]
// @Summary 导出CRM客户数据表格
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param entityId query string true "实体表id"
// @Param userId query string false "用户id，管理员不传则导出该实体全部数据，非管理员强制只导出自己的数据"
// @Success 200 {file} file
func exportEntityValueExcel(c *gin.Context) {
	var req request.ExportCrmEntityValueRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}

	fileBytes, fileName, err := entityValueService.ExportEntityValueExcel(c.Request.Context(), req)
	if err != nil {
		global.Logger.Error("导出客户数据失败", zap.Error(err))
		response.Fail(http.StatusBadRequest, fmt.Sprintf("导出客户数据失败: %v", err), c)
		return
	}

	contentDisposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": fileName,
	})
	if contentDisposition == "" {
		contentDisposition = "attachment"
	}
	c.Header("Content-Disposition", contentDisposition)
	c.Data(
		http.StatusOK,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		fileBytes,
	)
}

// @Tags CrmEntityValueController
// @ID assignEntityValue
// @Router /crm/value/assign [post]
// @Summary 转让实体数据给其他用户
// @Accept json
// @Produce json
// @Param request body request.AssignValueRequest true "转让实体数据数据参数"
// @Success 200 {object} response.ApiResult[any]
func assignEntityValue(c *gin.Context) {
	var req request.AssignValueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.Logger.Error("参数校验异常:"+err.Error(), zap.Any("request", req))
		response.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}
	entityIds := lo.Map(req.EntityIds, func(it string, idx int) int64 {
		id, _ := strconv.ParseInt(it, 10, 64)
		return id
	})
	if err := entityValueService.AssignEntityValue(c.Request.Context(), entityIds, req.TargetId); err != nil {
		response.Fail(http.StatusBadRequest, err.Error(), c)
		return
	}
	response.Ok(c)
}
