package handler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/gin-gonic/gin"
)

type InvoiceHandler struct {
	svc *service.InvoiceService
}

func NewInvoiceHandler(svc *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{svc: svc}
}

func parseInvoiceIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid invoice ID")
		return 0, false
	}
	return id, true
}

func (h *InvoiceHandler) GetConfig(c *gin.Context) {
	if _, ok := middleware.GetReadSubjectFromContext(c); !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	cfg, err := h.svc.GetConfig(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, cfg)
	}
}

func (h *InvoiceHandler) ListOrders(c *gin.Context) {
	subject, ok := middleware.GetReadSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, total, err := h.svc.ListOrders(c.Request.Context(), subject.UserID, service.InvoiceOrderListParams{
		Page:      page,
		PageSize:  pageSize,
		Scope:     c.Query("scope"),
		OrderKind: c.Query("order_kind"),
		Keyword:   c.Query("keyword"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

func (h *InvoiceHandler) ListTitles(c *gin.Context) {
	subject, ok := middleware.GetReadSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.svc.ListTitles(c.Request.Context(), subject.UserID)
	if !response.ErrorFrom(c, err) {
		response.Success(c, items)
	}
}

func (h *InvoiceHandler) CreateTitle(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req service.InvoiceTitleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid invoice title: "+err.Error())
		return
	}
	item, err := h.svc.CreateTitle(c.Request.Context(), subject.UserID, req)
	if !response.ErrorFrom(c, err) {
		response.Created(c, item)
	}
}

func (h *InvoiceHandler) UpdateTitle(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	var req service.InvoiceTitleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid invoice title: "+err.Error())
		return
	}
	item, err := h.svc.UpdateTitle(c.Request.Context(), subject.UserID, id, req)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) DeleteTitle(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteTitle(c.Request.Context(), subject.UserID, id); !response.ErrorFrom(c, err) {
		response.Success(c, gin.H{"deleted": true})
	}
}

func (h *InvoiceHandler) SetDefaultTitle(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	item, err := h.svc.SetDefaultTitle(c.Request.Context(), subject.UserID, id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) ListRequests(c *gin.Context) {
	subject, ok := middleware.GetReadSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, pageSize := response.ParsePagination(c)
	items, total, err := h.svc.ListUserRequests(c.Request.Context(), subject.UserID, service.InvoiceRequestListParams{
		Page:     page,
		PageSize: pageSize,
		Status:   c.Query("status"),
		Keyword:  c.Query("keyword"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, pageSize)
}

func (h *InvoiceHandler) CreateRequest(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req service.InvoiceCreateRequestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid invoice request: "+err.Error())
		return
	}
	created, err := h.svc.CreateRequest(c.Request.Context(), subject.UserID, req)
	if !response.ErrorFrom(c, err) {
		response.Created(c, created)
	}
}

func (h *InvoiceHandler) CancelRequest(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	updated, err := h.svc.CancelRequest(c.Request.Context(), subject.UserID, id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, updated)
	}
}

func (h *InvoiceHandler) DownloadFile(c *gin.Context) {
	subject, ok := middleware.GetReadSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	meta, fullPath, err := h.svc.GetUserFile(c.Request.Context(), subject.UserID, id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	serveInvoiceFile(c, meta, fullPath)
}

// --- Admin Handlers ---

func (h *InvoiceHandler) AdminListRequests(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	result, err := h.svc.AdminListRequests(c.Request.Context(), service.InvoiceRequestListParams{
		Page:     page,
		PageSize: pageSize,
		Status:   c.Query("status"),
		Keyword:  c.Query("keyword"),
	})
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *InvoiceHandler) AdminGetRequest(c *gin.Context) {
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	item, err := h.svc.AdminGetRequest(c.Request.Context(), id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) AdminIssue(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	input, err := parseAdminInvoiceDeliveryInput(c, true)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	item, err := h.svc.AdminIssue(c.Request.Context(), id, subject.UserID, input)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) AdminUpdateDelivery(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	input, err := parseAdminInvoiceDeliveryInput(c, false)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	item, err := h.svc.AdminUpdateDelivery(c.Request.Context(), id, subject.UserID, input)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) AdminReject(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid reject payload: "+err.Error())
		return
	}
	item, err := h.svc.AdminReject(c.Request.Context(), id, subject.UserID, req.Reason)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) AdminResendEmail(c *gin.Context) {
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	item, err := h.svc.AdminResendEmail(c.Request.Context(), id)
	if !response.ErrorFrom(c, err) {
		response.Success(c, item)
	}
}

func (h *InvoiceHandler) AdminDownloadFile(c *gin.Context) {
	id, ok := parseInvoiceIDParam(c)
	if !ok {
		return
	}
	meta, fullPath, err := h.svc.AdminGetFile(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	serveInvoiceFile(c, meta, fullPath)
}

func (h *InvoiceHandler) AdminGetSettings(c *gin.Context) {
	cfg, err := h.svc.GetConfig(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, cfg)
	}
}

func (h *InvoiceHandler) AdminUpdateSettings(c *gin.Context) {
	var req service.InvoiceSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid invoice settings: "+err.Error())
		return
	}
	saved, err := h.svc.UpdateSettings(c.Request.Context(), req)
	if !response.ErrorFrom(c, err) {
		response.Success(c, saved)
	}
}

func parseAdminInvoiceDeliveryInput(c *gin.Context, defaultSendEmail bool) (service.AdminInvoiceIssueInput, error) {
	ct := strings.ToLower(c.ContentType())
	if strings.HasPrefix(ct, "multipart/form-data") {
		maxUpload := service.InvoiceMaxUploadBytes()
		const maxMultipartOverhead = 2 << 20
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload+maxMultipartOverhead)
		if err := c.Request.ParseMultipartForm(maxUpload + maxMultipartOverhead); err != nil {
			return service.AdminInvoiceIssueInput{}, service.InvoiceErrWithMessage(service.ErrInvoiceFileInvalid, "表单数据解析失败或文件过大")
		}
		if c.Request.MultipartForm != nil {
			defer func() { _ = c.Request.MultipartForm.RemoveAll() }()
		}
		sendEmail := defaultSendEmail
		if raw := strings.TrimSpace(strings.ToLower(c.PostForm("send_email"))); raw != "" {
			sendEmail = raw == "true" || raw == "1"
		}
		removeFile := strings.TrimSpace(strings.ToLower(c.PostForm("remove_file")))
		in := service.AdminInvoiceIssueInput{
			InvoiceNo:   c.PostForm("invoice_no"),
			DownloadURL: c.PostForm("download_url"),
			AdminRemark: c.PostForm("admin_remark"),
			SendEmail:   sendEmail,
			RemoveFile:  removeFile == "true" || removeFile == "1",
		}
		file, header, err := c.Request.FormFile("file")
		if err == nil {
			defer func() { _ = file.Close() }()
			limited := io.LimitReader(file, maxUpload+1)
			data, readErr := io.ReadAll(limited)
			if readErr != nil {
				return service.AdminInvoiceIssueInput{}, service.InvoiceErrWithMessage(service.ErrInvoiceFileInvalid, "读取发票文件失败")
			}
			in.File = &service.InvoiceFileUpload{
				FileName: header.Filename,
				Data:     data,
			}
		} else if err != http.ErrMissingFile {
			return service.AdminInvoiceIssueInput{}, service.InvoiceErrWithMessage(service.ErrInvoiceFileInvalid, "读取上传文件失败")
		}
		return in, nil
	}

	var body struct {
		InvoiceNo   string `json:"invoice_no"`
		DownloadURL string `json:"download_url"`
		AdminRemark string `json:"admin_remark"`
		SendEmail   *bool  `json:"send_email"`
		RemoveFile  bool   `json:"remove_file"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		return service.AdminInvoiceIssueInput{}, service.InvoiceErrWithMessage(service.ErrInvoiceInvalidInput, "无效的提交参数")
	}
	sendEmail := defaultSendEmail
	if body.SendEmail != nil {
		sendEmail = *body.SendEmail
	}
	return service.AdminInvoiceIssueInput{
		InvoiceNo:   body.InvoiceNo,
		DownloadURL: body.DownloadURL,
		AdminRemark: body.AdminRemark,
		SendEmail:   sendEmail,
		RemoveFile:  body.RemoveFile,
	}, nil
}

func serveInvoiceFile(c *gin.Context, meta *service.InvoiceFileMeta, fullPath string) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Type", meta.ContentType)
	encoded := url.PathEscape(meta.FileName)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="invoice"; filename*=UTF-8''%s`, encoded))
	c.File(fullPath)
}
