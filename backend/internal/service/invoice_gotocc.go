package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/LuckyKuang/sub2api-plus/internal/config"
	infraerrors "github.com/LuckyKuang/sub2api-plus/internal/pkg/errors"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/resellersite"
	"github.com/shopspring/decimal"
)

const (
	SettingKeyInvoiceSettings = "gotocc_invoice_settings"

	InvoiceTitleTypePersonal   = "personal"
	InvoiceTitleTypeEnterprise = "enterprise"

	InvoiceStatusPending   = "pending"
	InvoiceStatusIssued    = "issued"
	InvoiceStatusRejected  = "rejected"
	InvoiceStatusCancelled = "cancelled"

	InvoiceOrderKindPayment = "payment"
	InvoiceOrderKindShop    = "shop"
)

var (
	ErrInvoiceNotFound          = infraerrors.NotFound("INVOICE_NOT_FOUND", "invoice record not found")
	ErrInvoiceTitleNotFound     = infraerrors.NotFound("INVOICE_TITLE_NOT_FOUND", "invoice title not found")
	ErrInvoiceTitleLimit        = infraerrors.Conflict("INVOICE_TITLE_LIMIT", "invoice title limit reached")
	ErrInvoiceInvalidInput      = infraerrors.BadRequest("INVOICE_INVALID_INPUT", "invalid invoice parameters")
	ErrInvoiceBelowMinAmount    = infraerrors.BadRequest("INVOICE_BELOW_MIN_AMOUNT", "invoice amount is below the minimum threshold")
	ErrInvoiceAmountExceeded    = infraerrors.Conflict("INVOICE_AMOUNT_EXCEEDED", "requested amount exceeds remaining invoiceable balance")
	ErrInvoiceCurrencyMismatch  = infraerrors.BadRequest("INVOICE_CURRENCY_MISMATCH", "selected orders must share the same currency")
	ErrInvoiceOrderUnavailable  = infraerrors.BadRequest("INVOICE_ORDER_UNAVAILABLE", "one or more selected orders cannot be invoiced")
	ErrInvoiceStatusConflict    = infraerrors.Conflict("INVOICE_STATUS_CONFLICT", "invoice status has already changed")
	ErrInvoiceFileNotFound      = infraerrors.NotFound("INVOICE_FILE_NOT_FOUND", "invoice file not found")
	ErrInvoiceFileInvalid       = infraerrors.BadRequest("INVOICE_FILE_INVALID", "unsupported or oversized invoice file")
	ErrInvoiceCustomerDisabled  = infraerrors.Forbidden("INVOICE_CUSTOMER_DISABLED", "invoices are not available for reseller customer accounts")
	ErrInvoiceDeliveryRequired  = infraerrors.BadRequest("INVOICE_DELIVERY_REQUIRED", "provide an invoice file, download link, or invoice number")
	ErrInvoiceRecipientRequired = infraerrors.BadRequest("INVOICE_RECIPIENT_REQUIRED", "recipient email is required")
)

type InvoiceSettings struct {
	MinAmount float64 `json:"min_amount"`
	Notice    string  `json:"notice"`
}

type InvoiceConfigResponse struct {
	MinAmount           float64 `json:"min_amount"`
	Notice              string  `json:"notice"`
	DefaultNotice       string  `json:"default_notice"`
	DefaultNoticeEN     string  `json:"default_notice_en"`
	MaxTitlesPerUser    int     `json:"max_titles_per_user"`
	MaxOrdersPerRequest int     `json:"max_orders_per_request"`
	MaxUploadBytes      int64   `json:"max_upload_bytes"`
}

type InvoiceTitle struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TitleType string    `json:"title_type"`
	TitleName string    `json:"title_name"`
	TaxID     string    `json:"tax_id"`
	Email     string    `json:"email"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type InvoiceTitleInput struct {
	TitleType string `json:"title_type"`
	TitleName string `json:"title_name"`
	TaxID     string `json:"tax_id"`
	Email     string `json:"email"`
	IsDefault bool   `json:"is_default"`
}

type InvoiceOrderListParams struct {
	Page      int
	PageSize  int
	Scope     string // invoiceable | all | invoiced | pending | completed | refunded | failed
	OrderKind string // "" | payment | shop
	Keyword   string
}

type InvoiceOrderItem struct {
	OrderKey           string    `json:"order_key"`
	OrderKind          string    `json:"order_kind"`
	PaymentOrderID     *int64    `json:"payment_order_id,omitempty"`
	ShopTradeNo        string    `json:"shop_trade_no,omitempty"`
	OrderNo            string    `json:"order_no"`
	OrderSource        string    `json:"order_source"`
	OrderType          string    `json:"order_type"`
	PaymentType        string    `json:"payment_type"`
	PlanName           string    `json:"plan_name,omitempty"`
	ProductName        string    `json:"product_name,omitempty"`
	Currency           string    `json:"currency"`
	PayAmount          float64   `json:"pay_amount"`
	FeeRate            float64   `json:"fee_rate"`
	CreditedAmount     float64   `json:"credited_amount"`
	BonusAmount        float64   `json:"bonus_amount"`
	RefundAmount       float64   `json:"refund_amount"`
	PrincipalAmount    float64   `json:"principal_amount"`
	InvoicedAmount     float64   `json:"invoiced_amount"`
	PendingAmount      float64   `json:"pending_amount"`
	RemainingAmount    float64   `json:"remaining_amount"`
	OrderStatus        string    `json:"order_status"`
	InvoiceStatus      string    `json:"invoice_status"`
	Invoiceable        bool      `json:"invoiceable"`
	IneligibleReason   string    `json:"ineligible_reason,omitempty"`
	ProviderInstanceID string    `json:"provider_instance_id,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type InvoiceRequestOrderInput struct {
	OrderKind      string  `json:"order_kind"`
	PaymentOrderID int64   `json:"payment_order_id"`
	ShopTradeNo    string  `json:"shop_trade_no"`
	Amount         float64 `json:"amount"`
}

type InvoiceCreateRequestInput struct {
	TitleID        *int64                     `json:"title_id"`
	TitleType      string                     `json:"title_type"`
	TitleName      string                     `json:"title_name"`
	TaxID          string                     `json:"tax_id"`
	RecipientEmail string                     `json:"recipient_email"`
	UserRemark     string                     `json:"user_remark"`
	SaveTitle      bool                       `json:"save_title"`
	Items          []InvoiceRequestOrderInput `json:"items"`
}

type InvoiceRequestItem struct {
	ID             int64     `json:"id"`
	RequestID      int64     `json:"request_id"`
	OrderKind      string    `json:"order_kind"`
	PaymentOrderID *int64    `json:"payment_order_id,omitempty"`
	ShopTradeNo    string    `json:"shop_trade_no,omitempty"`
	OrderNo        string    `json:"order_no"`
	Currency       string    `json:"currency"`
	Amount         float64   `json:"amount"`
	CreatedAt      time.Time `json:"created_at"`
}

type InvoiceRequest struct {
	ID              int64                `json:"id"`
	RequestNo       string               `json:"request_no"`
	UserID          int64                `json:"user_id"`
	UserEmail       string               `json:"user_email"`
	UserName        string               `json:"user_name"`
	TitleID         *int64               `json:"title_id,omitempty"`
	TitleType       string               `json:"title_type"`
	TitleName       string               `json:"title_name"`
	TaxID           string               `json:"tax_id"`
	RecipientEmail  string               `json:"recipient_email"`
	Currency        string               `json:"currency"`
	TotalAmount     float64              `json:"total_amount"`
	Status          string               `json:"status"`
	UserRemark      string               `json:"user_remark"`
	InvoiceNo       string               `json:"invoice_no"`
	HasFile         bool                 `json:"has_file"`
	FilePath        string               `json:"-"`
	FileName        string               `json:"file_name"`
	FileContentType string               `json:"file_content_type,omitempty"`
	FileSize        int64                `json:"file_size"`
	DownloadURL     string               `json:"download_url"`
	AdminRemark     string               `json:"admin_remark"`
	RejectReason    string               `json:"reject_reason"`
	ReviewedBy      *int64               `json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time           `json:"reviewed_at,omitempty"`
	EmailSentAt     *time.Time           `json:"email_sent_at,omitempty"`
	EmailError      string               `json:"email_error,omitempty"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	Items           []InvoiceRequestItem `json:"items"`
}

type InvoiceRequestListParams struct {
	Page     int
	PageSize int
	UserID   int64
	Status   string
	Keyword  string
}

type AdminInvoiceStats struct {
	PendingCount      int64              `json:"pending_count"`
	PendingByCurrency map[string]float64 `json:"pending_by_currency"`
	IssuedCount       int64              `json:"issued_count"`
	IssuedByCurrency  map[string]float64 `json:"issued_by_currency"`
	RejectedCount     int64              `json:"rejected_count"`
	CancelledCount    int64              `json:"cancelled_count"`
}

type AdminInvoiceListResponse struct {
	Stats    AdminInvoiceStats `json:"stats"`
	Settings InvoiceSettings   `json:"settings"`
	Items    []*InvoiceRequest `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

type InvoiceFileUpload struct {
	FileName string
	Data     []byte
}

type AdminInvoiceIssueInput struct {
	InvoiceNo   string
	DownloadURL string
	AdminRemark string
	SendEmail   bool
	RemoveFile  bool
	File        *InvoiceFileUpload
}

type InvoiceFileMeta struct {
	FilePath    string
	FileName    string
	ContentType string
	FileSize    int64
}

type InvoiceRepository interface {
	ListOrders(ctx context.Context, userID int64, params InvoiceOrderListParams) ([]*InvoiceOrderItem, int64, error)
	ListTitles(ctx context.Context, userID int64) ([]*InvoiceTitle, error)
	GetTitle(ctx context.Context, userID, id int64) (*InvoiceTitle, error)
	CreateTitle(ctx context.Context, userID int64, input InvoiceTitleInput, maxTitles int) (*InvoiceTitle, error)
	UpdateTitle(ctx context.Context, userID, id int64, input InvoiceTitleInput) (*InvoiceTitle, error)
	DeleteTitle(ctx context.Context, userID, id int64) error
	SetDefaultTitle(ctx context.Context, userID, id int64) (*InvoiceTitle, error)

	CreateRequest(ctx context.Context, user *User, requestNo string, input InvoiceCreateRequestInput, minAmount decimal.Decimal, maxTitles int) (*InvoiceRequest, error)
	ListRequests(ctx context.Context, params InvoiceRequestListParams) ([]*InvoiceRequest, int64, error)
	GetRequest(ctx context.Context, id int64) (*InvoiceRequest, error)
	CancelRequest(ctx context.Context, userID, id int64) (*InvoiceRequest, error)

	AdminStats(ctx context.Context) (AdminInvoiceStats, error)
	AdminIssue(ctx context.Context, id, adminID int64, invoiceNo, downloadURL, adminRemark string, file *InvoiceFileMeta) (*InvoiceRequest, error)
	AdminUpdateDelivery(ctx context.Context, id, adminID int64, invoiceNo, downloadURL, adminRemark string, file *InvoiceFileMeta, removeFile bool) (*InvoiceRequest, string, error)
	AdminReject(ctx context.Context, id, adminID int64, reason string) (*InvoiceRequest, error)
	RecordEmailStatus(ctx context.Context, id int64, sentAt *time.Time, emailErr string) error
}

type InvoiceService struct {
	repo         InvoiceRepository
	settings     SettingRepository
	userRepo     UserRepository
	redeem       *RedeemService
	emailService *EmailService
	storageDir   string
}

func NewInvoiceService(
	repo InvoiceRepository,
	settings SettingRepository,
	userRepo UserRepository,
	redeem *RedeemService,
	emailService *EmailService,
	cfg *config.Config,
) *InvoiceService {
	baseDir := "data"
	if cfg != nil && strings.TrimSpace(cfg.Pricing.DataDir) != "" {
		baseDir = strings.TrimSpace(cfg.Pricing.DataDir)
	}
	return &InvoiceService{
		repo:         repo,
		settings:     settings,
		userRepo:     userRepo,
		redeem:       redeem,
		emailService: emailService,
		storageDir:   filepath.Join(baseDir, "invoices"),
	}
}

func InvoiceErrWithMessage(base *infraerrors.ApplicationError, msg string) *infraerrors.ApplicationError {
	return infraerrors.New(infraerrors.Code(base), infraerrors.Reason(base), msg)
}

func InvoiceMaxUploadBytes() int64 {
	return invoiceMaxUploadBytes
}

func (s *InvoiceService) requirePlatformCustomerAllowed(ctx context.Context, userID int64) error {
	if resellersite.IsCustomer(ctx) {
		return ErrInvoiceCustomerDisabled
	}
	if s.redeem != nil {
		if err := s.redeem.requirePlatformFunding(ctx, userID); err != nil {
			if errors.Is(err, ErrResellerFundingViaOwner) {
				return ErrInvoiceCustomerDisabled
			}
			return err
		}
	}
	return nil
}

func (s *InvoiceService) GetSettings(ctx context.Context) (InvoiceSettings, error) {
	out := InvoiceSettings{
		MinAmount: invoiceDefaultMinAmount,
		Notice:    invoiceDefaultNotice,
	}
	if s.settings == nil {
		return out, nil
	}
	raw, err := s.settings.GetValue(ctx, SettingKeyInvoiceSettings)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return out, nil
		}
		return out, fmt.Errorf("load invoice settings: %w", err)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out, nil
	}
	var saved InvoiceSettings
	if err := json.Unmarshal([]byte(raw), &saved); err != nil {
		return out, nil
	}
	if saved.MinAmount >= 0.01 {
		out.MinAmount = decimal.NewFromFloat(saved.MinAmount).Round(2).InexactFloat64()
	}
	if strings.TrimSpace(saved.Notice) != "" {
		out.Notice = strings.TrimSpace(saved.Notice)
	}
	return out, nil
}

func (s *InvoiceService) GetConfig(ctx context.Context) (*InvoiceConfigResponse, error) {
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	return &InvoiceConfigResponse{
		MinAmount:           cfg.MinAmount,
		Notice:              cfg.Notice,
		DefaultNotice:       invoiceDefaultNotice,
		DefaultNoticeEN:     invoiceDefaultNoticeEN,
		MaxTitlesPerUser:    invoiceMaxTitlesPerUser,
		MaxOrdersPerRequest: invoiceMaxOrdersPerRequest,
		MaxUploadBytes:      invoiceMaxUploadBytes,
	}, nil
}

func (s *InvoiceService) UpdateSettings(ctx context.Context, input InvoiceSettings) (InvoiceSettings, error) {
	minDec := decimal.NewFromFloat(input.MinAmount).Round(2)
	if !minDec.GreaterThanOrEqual(decimal.NewFromFloat(0.01)) || minDec.GreaterThan(decimal.NewFromInt(1000000)) {
		return InvoiceSettings{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "最低开票金额必须在 0.01 至 1,000,000 之间")
	}
	notice := strings.TrimSpace(input.Notice)
	if utf8.RuneCountInString(notice) > 4000 {
		return InvoiceSettings{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "开票说明长度不能超过 4000 字")
	}
	saved := InvoiceSettings{
		MinAmount: minDec.InexactFloat64(),
		Notice:    notice,
	}
	encoded, err := json.Marshal(saved)
	if err != nil {
		return InvoiceSettings{}, err
	}
	if err := s.settings.Set(ctx, SettingKeyInvoiceSettings, string(encoded)); err != nil {
		return InvoiceSettings{}, fmt.Errorf("save invoice settings: %w", err)
	}
	if saved.Notice == "" {
		saved.Notice = invoiceDefaultNotice
	}
	return saved, nil
}

func (s *InvoiceService) ListOrders(ctx context.Context, userID int64, params InvoiceOrderListParams) ([]*InvoiceOrderItem, int64, error) {
	params.Scope = strings.TrimSpace(strings.ToLower(params.Scope))
	if params.Scope == "" {
		params.Scope = "invoiceable"
	}
	switch params.Scope {
	case "invoiceable", "all", "invoiced", "pending", "completed", "refunded", "failed":
	default:
		return nil, 0, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "invalid order scope")
	}
	params.OrderKind = strings.TrimSpace(strings.ToLower(params.OrderKind))
	if params.OrderKind != "" && params.OrderKind != InvoiceOrderKindPayment && params.OrderKind != InvoiceOrderKindShop {
		return nil, 0, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "invalid order kind")
	}
	params.Keyword = strings.TrimSpace(params.Keyword)
	return s.repo.ListOrders(ctx, userID, params)
}

func (s *InvoiceService) ListTitles(ctx context.Context, userID int64) ([]*InvoiceTitle, error) {
	return s.repo.ListTitles(ctx, userID)
}

func (s *InvoiceService) CreateTitle(ctx context.Context, userID int64, input InvoiceTitleInput) (*InvoiceTitle, error) {
	if err := s.requirePlatformCustomerAllowed(ctx, userID); err != nil {
		return nil, err
	}
	normalized, err := normalizeInvoiceTitleInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateTitle(ctx, userID, normalized, invoiceMaxTitlesPerUser)
}

func (s *InvoiceService) UpdateTitle(ctx context.Context, userID, id int64, input InvoiceTitleInput) (*InvoiceTitle, error) {
	if err := s.requirePlatformCustomerAllowed(ctx, userID); err != nil {
		return nil, err
	}
	normalized, err := normalizeInvoiceTitleInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateTitle(ctx, userID, id, normalized)
}

func (s *InvoiceService) DeleteTitle(ctx context.Context, userID, id int64) error {
	if err := s.requirePlatformCustomerAllowed(ctx, userID); err != nil {
		return err
	}
	return s.repo.DeleteTitle(ctx, userID, id)
}

func (s *InvoiceService) SetDefaultTitle(ctx context.Context, userID, id int64) (*InvoiceTitle, error) {
	if err := s.requirePlatformCustomerAllowed(ctx, userID); err != nil {
		return nil, err
	}
	return s.repo.SetDefaultTitle(ctx, userID, id)
}

func (s *InvoiceService) ListUserRequests(ctx context.Context, userID int64, params InvoiceRequestListParams) ([]*InvoiceRequest, int64, error) {
	params.UserID = userID
	params.Status = strings.TrimSpace(strings.ToLower(params.Status))
	params.Keyword = strings.TrimSpace(params.Keyword)
	if params.Status != "" && !isValidInvoiceStatus(params.Status) {
		return nil, 0, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "invalid invoice status")
	}
	items, total, err := s.repo.ListRequests(ctx, params)
	for _, item := range items {
		// SMTP diagnostics belong to the administrator only.
		item.EmailError = ""
	}
	return items, total, err
}

func (s *InvoiceService) CreateRequest(ctx context.Context, userID int64, input InvoiceCreateRequestInput) (*InvoiceRequest, error) {
	if err := s.requirePlatformCustomerAllowed(ctx, userID); err != nil {
		return nil, err
	}
	normalized, err := normalizeInvoiceCreateInput(input)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	minAmount := decimal.NewFromFloat(settings.MinAmount).Round(2)
	requestNo := generateInvoiceRequestNo()
	return s.repo.CreateRequest(ctx, user, requestNo, normalized, minAmount, invoiceMaxTitlesPerUser)
}

func (s *InvoiceService) CancelRequest(ctx context.Context, userID, id int64) (*InvoiceRequest, error) {
	if err := s.requirePlatformCustomerAllowed(ctx, userID); err != nil {
		return nil, err
	}
	return s.repo.CancelRequest(ctx, userID, id)
}

func (s *InvoiceService) GetUserFile(ctx context.Context, userID, requestID int64) (*InvoiceFileMeta, string, error) {
	req, err := s.repo.GetRequest(ctx, requestID)
	if err != nil {
		return nil, "", err
	}
	if req.UserID != userID {
		return nil, "", ErrInvoiceNotFound
	}
	return s.resolveStoredFile(req)
}

func (s *InvoiceService) AdminListRequests(ctx context.Context, params InvoiceRequestListParams) (*AdminInvoiceListResponse, error) {
	params.UserID = 0
	params.Status = strings.TrimSpace(strings.ToLower(params.Status))
	params.Keyword = strings.TrimSpace(params.Keyword)
	if params.Status != "" && !isValidInvoiceStatus(params.Status) {
		return nil, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "invalid invoice status")
	}
	items, total, err := s.repo.ListRequests(ctx, params)
	if err != nil {
		return nil, err
	}
	stats, err := s.repo.AdminStats(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	return &AdminInvoiceListResponse{
		Stats:    stats,
		Settings: settings,
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

func (s *InvoiceService) AdminGetRequest(ctx context.Context, id int64) (*InvoiceRequest, error) {
	return s.repo.GetRequest(ctx, id)
}

func (s *InvoiceService) AdminIssue(ctx context.Context, id, adminID int64, input AdminInvoiceIssueInput) (*InvoiceRequest, error) {
	invoiceNo := strings.TrimSpace(input.InvoiceNo)
	downloadURL := strings.TrimSpace(input.DownloadURL)
	adminRemark := strings.TrimSpace(input.AdminRemark)
	if err := validateAdminDeliveryFields(invoiceNo, downloadURL, adminRemark); err != nil {
		return nil, err
	}
	if input.File == nil && downloadURL == "" && invoiceNo == "" {
		return nil, ErrInvoiceDeliveryRequired
	}
	var stored *InvoiceFileMeta
	if input.File != nil {
		var err error
		stored, err = s.saveUploadedFile(id, input.File)
		if err != nil {
			return nil, err
		}
	}
	req, err := s.repo.AdminIssue(ctx, id, adminID, invoiceNo, downloadURL, adminRemark, stored)
	if err != nil {
		if stored != nil {
			s.removeStoredFile(stored.FilePath)
		}
		return nil, err
	}
	if input.SendEmail && strings.TrimSpace(req.RecipientEmail) != "" {
		s.deliverInvoiceEmail(ctx, req)
	}
	return req, nil
}

func (s *InvoiceService) AdminUpdateDelivery(ctx context.Context, id, adminID int64, input AdminInvoiceIssueInput) (*InvoiceRequest, error) {
	invoiceNo := strings.TrimSpace(input.InvoiceNo)
	downloadURL := strings.TrimSpace(input.DownloadURL)
	adminRemark := strings.TrimSpace(input.AdminRemark)
	if err := validateAdminDeliveryFields(invoiceNo, downloadURL, adminRemark); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.Status != InvoiceStatusIssued {
		return nil, InvoiceErrWithMessage(ErrInvoiceStatusConflict, "only issued invoices can update delivery details")
	}
	willHaveFile := (existing.FilePath != "" && !input.RemoveFile) || input.File != nil
	if !willHaveFile && downloadURL == "" && invoiceNo == "" {
		return nil, ErrInvoiceDeliveryRequired
	}
	var stored *InvoiceFileMeta
	if input.File != nil {
		stored, err = s.saveUploadedFile(id, input.File)
		if err != nil {
			return nil, err
		}
	}
	req, oldFilePath, err := s.repo.AdminUpdateDelivery(ctx, id, adminID, invoiceNo, downloadURL, adminRemark, stored, input.RemoveFile)
	if err != nil {
		if stored != nil {
			s.removeStoredFile(stored.FilePath)
		}
		return nil, err
	}
	if oldFilePath != "" && (stored != nil || input.RemoveFile) && oldFilePath != req.FilePath {
		s.removeStoredFile(oldFilePath)
	}
	if input.SendEmail && strings.TrimSpace(req.RecipientEmail) != "" {
		s.deliverInvoiceEmail(ctx, req)
	}
	return req, nil
}

func (s *InvoiceService) AdminReject(ctx context.Context, id, adminID int64, reason string) (*InvoiceRequest, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "请填写驳回原因")
	}
	if utf8.RuneCountInString(reason) > 500 {
		return nil, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "驳回原因不能超过 500 字")
	}
	return s.repo.AdminReject(ctx, id, adminID, reason)
}

func (s *InvoiceService) AdminResendEmail(ctx context.Context, id int64) (*InvoiceRequest, error) {
	req, err := s.repo.GetRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Status != InvoiceStatusIssued {
		return nil, InvoiceErrWithMessage(ErrInvoiceStatusConflict, "仅已开票的记录支持发送通知邮件")
	}
	if strings.TrimSpace(req.RecipientEmail) == "" {
		return nil, ErrInvoiceRecipientRequired
	}
	if err := s.deliverInvoiceEmail(ctx, req); err != nil {
		return nil, infraerrors.ServiceUnavailable("INVOICE_EMAIL_FAILED", "发送通知邮件失败: "+err.Error())
	}
	return req, nil
}

func (s *InvoiceService) AdminGetFile(ctx context.Context, requestID int64) (*InvoiceFileMeta, string, error) {
	req, err := s.repo.GetRequest(ctx, requestID)
	if err != nil {
		return nil, "", err
	}
	return s.resolveStoredFile(req)
}

func (s *InvoiceService) resolveStoredFile(req *InvoiceRequest) (*InvoiceFileMeta, string, error) {
	if req == nil || strings.TrimSpace(req.FilePath) == "" {
		return nil, "", ErrInvoiceFileNotFound
	}
	base := filepath.Base(req.FilePath)
	if base != req.FilePath || base == "." || base == ".." {
		return nil, "", ErrInvoiceFileNotFound
	}
	fullPath := filepath.Join(s.storageDir, base)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		return nil, "", ErrInvoiceFileNotFound
	}
	displayName := strings.TrimSpace(req.FileName)
	if displayName == "" {
		displayName = req.RequestNo + filepath.Ext(base)
	}
	ct := strings.TrimSpace(req.FileContentType)
	if ct == "" {
		ct = "application/octet-stream"
	}
	return &InvoiceFileMeta{
		FilePath:    base,
		FileName:    displayName,
		ContentType: ct,
		FileSize:    info.Size(),
	}, fullPath, nil
}

func (s *InvoiceService) saveUploadedFile(requestID int64, upload *InvoiceFileUpload) (*InvoiceFileMeta, error) {
	if upload == nil || len(upload.Data) == 0 {
		return nil, InvoiceErrWithMessage(ErrInvoiceFileInvalid, "上传文件不能为空")
	}
	if int64(len(upload.Data)) > invoiceMaxUploadBytes {
		return nil, InvoiceErrWithMessage(ErrInvoiceFileInvalid, "发票文件超出大小限制")
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(upload.FileName)))
	if !slices.Contains(invoiceAllowedFileExtensions, ext) {
		return nil, InvoiceErrWithMessage(ErrInvoiceFileInvalid, "仅支持 PDF、OFD 或常见图片格式的发票文件")
	}
	contentType, ok := detectInvoiceFileContentType(ext, upload.Data)
	if !ok {
		return nil, InvoiceErrWithMessage(ErrInvoiceFileInvalid, "文件内容与扩展名不匹配")
	}
	if err := os.MkdirAll(s.storageDir, 0o750); err != nil {
		return nil, fmt.Errorf("create invoice storage directory: %w", err)
	}
	randBytes := make([]byte, 8)
	if _, err := rand.Read(randBytes); err != nil {
		return nil, fmt.Errorf("generate invoice filename: %w", err)
	}
	storedName := fmt.Sprintf("inv_%d_%s%s", requestID, hex.EncodeToString(randBytes), ext)
	finalPath := filepath.Join(s.storageDir, storedName)
	tmp, err := os.CreateTemp(s.storageDir, ".inv-*")
	if err != nil {
		return nil, fmt.Errorf("create temp invoice file: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(upload.Data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("write temp invoice file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("close temp invoice file: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("commit invoice file: %w", err)
	}
	return &InvoiceFileMeta{
		FilePath:    storedName,
		FileName:    sanitizeInvoiceDisplayName(upload.FileName, storedName),
		ContentType: contentType,
		FileSize:    int64(len(upload.Data)),
	}, nil
}

func (s *InvoiceService) removeStoredFile(storedName string) {
	base := filepath.Base(storedName)
	if base != storedName || base == "" || base == "." || base == ".." {
		return
	}
	_ = os.Remove(filepath.Join(s.storageDir, base))
}

func (s *InvoiceService) deliverInvoiceEmail(ctx context.Context, req *InvoiceRequest) error {
	if s.emailService == nil {
		errMsg := "SMTP 邮件服务未初始化"
		_ = s.repo.RecordEmailStatus(ctx, req.ID, nil, errMsg)
		req.EmailError = errMsg
		return errors.New(errMsg)
	}
	siteName := "GoToCC"
	if s.settings != nil {
		if name, err := s.settings.GetValue(ctx, SettingKeySiteName); err == nil && strings.TrimSpace(name) != "" {
			siteName = strings.TrimSpace(name)
		}
	}
	subject := fmt.Sprintf("[%s] 电子普通发票已开具 (%s)", siteName, req.RequestNo)
	body := buildInvoiceIssuedEmailBody(siteName, req)
	emailCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := s.emailService.SendEmail(emailCtx, req.RecipientEmail, subject, body); err != nil {
		slog.Warn("发送电子发票通知邮件失败", "request_id", req.ID, "request_no", req.RequestNo, "error", err)
		errMsg := err.Error()
		if len(errMsg) > 500 {
			errMsg = errMsg[:500]
		}
		_ = s.repo.RecordEmailStatus(ctx, req.ID, nil, errMsg)
		req.EmailError = errMsg
		return err
	}
	now := time.Now()
	_ = s.repo.RecordEmailStatus(ctx, req.ID, &now, "")
	req.EmailSentAt = &now
	req.EmailError = ""
	return nil
}

func buildInvoiceIssuedEmailBody(siteName string, req *InvoiceRequest) string {
	escSite := html.EscapeString(siteName)
	escNo := html.EscapeString(req.RequestNo)
	escTitle := html.EscapeString(req.TitleName)
	titleTypeLabel := "企业"
	if req.TitleType == InvoiceTitleTypePersonal {
		titleTypeLabel = "个人"
	}
	amountStr := fmt.Sprintf("%s%.2f", invoiceCurrencySymbol(req.Currency), req.TotalAmount)
	var rows strings.Builder
	fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;width:110px;">申请单号</td><td style="padding:6px 0;color:#0f172a;font-family:monospace;">%s</td></tr>`, escNo)
	fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;">发票类型</td><td style="padding:6px 0;color:#0f172a;">电子普通发票（%s）</td></tr>`, titleTypeLabel)
	fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;">发票抬头</td><td style="padding:6px 0;color:#0f172a;">%s</td></tr>`, escTitle)
	if req.TaxID != "" {
		fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;">纳税人识别号</td><td style="padding:6px 0;color:#0f172a;font-family:monospace;">%s</td></tr>`, html.EscapeString(req.TaxID))
	}
	fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;">开票金额</td><td style="padding:6px 0;color:#0f172a;font-weight:600;">%s</td></tr>`, html.EscapeString(amountStr))
	if req.InvoiceNo != "" {
		fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;">发票号码</td><td style="padding:6px 0;color:#0f172a;font-family:monospace;">%s</td></tr>`, html.EscapeString(req.InvoiceNo))
	}
	if req.AdminRemark != "" {
		fmt.Fprintf(&rows, `<tr><td style="padding:6px 0;color:#64748b;">开票备注</td><td style="padding:6px 0;color:#0f172a;">%s</td></tr>`, html.EscapeString(req.AdminRemark))
	}
	downloadBlock := `<p style="margin:16px 0 0;color:#475569;font-size:14px;line-height:1.6;">请登录站点进入「发票中心 → 开票记录」下载您的电子发票文件。</p>`
	if req.DownloadURL != "" {
		escURL := html.EscapeString(req.DownloadURL)
		downloadBlock = fmt.Sprintf(
			`<p style="margin:16px 0 8px;color:#475569;font-size:14px;line-height:1.6;">您可以通过以下链接直接获取电子发票，或登录站点「发票中心 → 开票记录」下载：</p><p style="margin:0;"><a href="%s" style="color:#4f46e5;word-break:break-all;">%s</a></p>`,
			escURL, escURL,
		)
	}
	return fmt.Sprintf(`<!DOCTYPE html><html><body style="margin:0;padding:24px;background:#f8fafc;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;">
<div style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:12px;padding:24px;">
  <h2 style="margin:0 0 12px;font-size:18px;color:#0f172a;">%s 电子发票已开具</h2>
  <p style="margin:0 0 16px;color:#475569;font-size:14px;line-height:1.6;">您的开票申请已审核通过并完成开具，详情如下：</p>
  <table style="width:100%%;border-collapse:collapse;font-size:14px;">%s</table>
  %s
</div></body></html>`, escSite, rows.String(), downloadBlock)
}

func invoiceCurrencySymbol(currency string) string {
	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "HKD":
		return "HK$"
	default:
		return "¥"
	}
}

func detectInvoiceFileContentType(ext string, data []byte) (string, bool) {
	switch ext {
	case ".pdf":
		if bytes.HasPrefix(data, []byte("%PDF-")) {
			return "application/pdf", true
		}
		return "", false
	case ".ofd":
		if bytes.HasPrefix(data, []byte("PK\x03\x04")) || bytes.HasPrefix(data, []byte("PK\x05\x06")) {
			return "application/ofd", true
		}
		return "", false
	case ".png":
		if http.DetectContentType(data) == "image/png" {
			return "image/png", true
		}
		return "", false
	case ".jpg", ".jpeg":
		if http.DetectContentType(data) == "image/jpeg" {
			return "image/jpeg", true
		}
		return "", false
	case ".webp":
		if http.DetectContentType(data) == "image/webp" {
			return "image/webp", true
		}
		return "", false
	default:
		return "", false
	}
}

func sanitizeInvoiceDisplayName(raw, fallback string) string {
	name := filepath.Base(strings.TrimSpace(raw))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == '"' || r == '\\' || r == '/' || r == ';' {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return fallback
	}
	if utf8.RuneCountInString(name) > 180 {
		ext := filepath.Ext(name)
		runes := []rune(strings.TrimSuffix(name, ext))
		if len(runes) > 160 {
			runes = runes[:160]
		}
		name = string(runes) + ext
	}
	return name
}

func isValidInvoiceStatus(status string) bool {
	switch status {
	case InvoiceStatusPending, InvoiceStatusIssued, InvoiceStatusRejected, InvoiceStatusCancelled:
		return true
	default:
		return false
	}
}

func normalizeInvoiceTitleInput(in InvoiceTitleInput) (InvoiceTitleInput, error) {
	out := InvoiceTitleInput{
		TitleType: strings.TrimSpace(strings.ToLower(in.TitleType)),
		TitleName: strings.TrimSpace(in.TitleName),
		TaxID:     strings.ToUpper(strings.TrimSpace(in.TaxID)),
		Email:     strings.TrimSpace(in.Email),
		IsDefault: in.IsDefault,
	}
	if out.TitleType != InvoiceTitleTypePersonal && out.TitleType != InvoiceTitleTypeEnterprise {
		return InvoiceTitleInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "抬头类型必须是个人或企业")
	}
	if out.TitleName == "" || utf8.RuneCountInString(out.TitleName) > 200 {
		return InvoiceTitleInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "发票抬头名称不能为空且不超过 200 字")
	}
	if out.TitleType == InvoiceTitleTypeEnterprise {
		if len(out.TaxID) < 6 || len(out.TaxID) > 64 || strings.ContainsAny(out.TaxID, " \t\r\n") {
			return InvoiceTitleInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "企业抬头必须填写有效的纳税人识别号")
		}
	} else {
		out.TaxID = ""
	}
	if out.Email != "" {
		if err := validateInvoiceEmail(out.Email); err != nil {
			return InvoiceTitleInput{}, err
		}
	}
	return out, nil
}

func normalizeInvoiceCreateInput(in InvoiceCreateRequestInput) (InvoiceCreateRequestInput, error) {
	title, err := normalizeInvoiceTitleInput(InvoiceTitleInput{
		TitleType: in.TitleType,
		TitleName: in.TitleName,
		TaxID:     in.TaxID,
		Email:     in.RecipientEmail,
	})
	if err != nil {
		return InvoiceCreateRequestInput{}, err
	}
	if title.Email == "" {
		return InvoiceCreateRequestInput{}, ErrInvoiceRecipientRequired
	}
	remark := strings.TrimSpace(in.UserRemark)
	if utf8.RuneCountInString(remark) > 500 {
		return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "备注长度不能超过 500 字")
	}
	if len(in.Items) == 0 || len(in.Items) > invoiceMaxOrdersPerRequest {
		return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, fmt.Sprintf("请选择 1 至 %d 笔订单", invoiceMaxOrdersPerRequest))
	}
	seen := make(map[string]struct{}, len(in.Items))
	items := make([]InvoiceRequestOrderInput, 0, len(in.Items))
	for _, raw := range in.Items {
		kind := strings.TrimSpace(strings.ToLower(raw.OrderKind))
		amt := decimal.NewFromFloat(raw.Amount)
		if !amt.IsPositive() || !amt.Equal(amt.Round(2)) {
			return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "每笔订单的开票金额必须大于 0 且最多两位小数")
		}
		var key string
		switch kind {
		case InvoiceOrderKindPayment:
			if raw.PaymentOrderID <= 0 {
				return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "缺少有效的支付订单编号")
			}
			key = fmt.Sprintf("payment:%d", raw.PaymentOrderID)
		case InvoiceOrderKindShop:
			tradeNo := strings.TrimSpace(raw.ShopTradeNo)
			if tradeNo == "" {
				return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "缺少有效的小铺订单号")
			}
			raw.ShopTradeNo = tradeNo
			key = "shop:" + tradeNo
		default:
			return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "不支持的订单类型")
		}
		if _, dup := seen[key]; dup {
			return InvoiceCreateRequestInput{}, InvoiceErrWithMessage(ErrInvoiceInvalidInput, "请勿重复选择同一笔订单")
		}
		seen[key] = struct{}{}
		items = append(items, InvoiceRequestOrderInput{
			OrderKind:      kind,
			PaymentOrderID: raw.PaymentOrderID,
			ShopTradeNo:    raw.ShopTradeNo,
			Amount:         amt.Round(2).InexactFloat64(),
		})
	}
	return InvoiceCreateRequestInput{
		TitleID:        in.TitleID,
		TitleType:      title.TitleType,
		TitleName:      title.TitleName,
		TaxID:          title.TaxID,
		RecipientEmail: title.Email,
		UserRemark:     remark,
		SaveTitle:      in.SaveTitle,
		Items:          items,
	}, nil
}

func validateInvoiceEmail(raw string) error {
	if len(raw) > 255 {
		return InvoiceErrWithMessage(ErrInvoiceInvalidInput, "收票邮箱格式无效")
	}
	parsed, err := mail.ParseAddress(raw)
	if err != nil || parsed.Address != raw {
		return InvoiceErrWithMessage(ErrInvoiceInvalidInput, "收票邮箱格式无效")
	}
	return nil
}

func validateAdminDeliveryFields(invoiceNo, downloadURL, adminRemark string) error {
	if utf8.RuneCountInString(invoiceNo) > 128 {
		return InvoiceErrWithMessage(ErrInvoiceInvalidInput, "发票号码长度不能超过 128 字符")
	}
	if utf8.RuneCountInString(adminRemark) > 1000 {
		return InvoiceErrWithMessage(ErrInvoiceInvalidInput, "管理员备注长度不能超过 1000 字")
	}
	if downloadURL != "" {
		if len(downloadURL) > 1000 {
			return InvoiceErrWithMessage(ErrInvoiceInvalidInput, "下载链接过长")
		}
		u, err := url.Parse(downloadURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return InvoiceErrWithMessage(ErrInvoiceInvalidInput, "发票下载链接必须以 http:// 或 https:// 开头")
		}
	}
	return nil
}

func generateInvoiceRequestNo() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("INV%s%s", time.Now().Format("20060102150405"), strings.ToUpper(hex.EncodeToString(b)))
}

// ComputePaymentOrderPrincipal computes the exact invoiceable paid principal
// (excluding fees, bonuses, and refunded portion) for a payment_orders row.
func ComputePaymentOrderPrincipal(
	orderSource, status string,
	amount, payAmount, feeRate, refundAmount decimal.Decimal,
	affiliatePrincipal, affiliateFee *decimal.Decimal,
) decimal.Decimal {
	src := strings.TrimSpace(orderSource)
	if src == "" {
		src = OrderSourcePayment
	}
	if src == OrderSourceRedeem {
		return decimal.Zero
	}
	if status != OrderStatusCompleted && status != OrderStatusPartiallyRefunded {
		return decimal.Zero
	}
	var gross decimal.Decimal
	if affiliatePrincipal != nil {
		gross = *affiliatePrincipal
		paidPrincipal := payAmount
		if affiliateFee != nil {
			paidPrincipal = paidPrincipal.Sub(*affiliateFee)
		}
		if paidPrincipal.IsNegative() {
			paidPrincipal = decimal.Zero
		}
		if paidPrincipal.LessThan(gross) {
			gross = paidPrincipal
		}
		gross = gross.Round(2)
	} else if feeRate.IsPositive() {
		divisor := decimal.NewFromInt(1).Add(feeRate.Div(decimal.NewFromInt(100)))
		gross = payAmount.Div(divisor).Round(2)
	} else {
		gross = payAmount.Round(2)
	}
	if !gross.IsPositive() {
		return decimal.Zero
	}
	if refundAmount.IsPositive() && amount.IsPositive() {
		ratio := refundAmount.Div(amount)
		if ratio.GreaterThan(decimal.NewFromInt(1)) {
			ratio = decimal.NewFromInt(1)
		}
		if ratio.IsNegative() {
			ratio = decimal.Zero
		}
		refundedPrincipal := gross.Mul(ratio).Round(2)
		net := gross.Sub(refundedPrincipal).Round(2)
		if !net.IsPositive() {
			return decimal.Zero
		}
		return net
	}
	return gross
}

// ComputeShopOrderPrincipal computes the exact invoiceable principal for a shop_orders row.
func ComputeShopOrderPrincipal(status string, creditedAmount, bonusAmount decimal.Decimal) decimal.Decimal {
	if strings.ToLower(strings.TrimSpace(status)) != "completed" {
		return decimal.Zero
	}
	principal := creditedAmount.Sub(bonusAmount).Round(2)
	if !principal.IsPositive() {
		return decimal.Zero
	}
	return principal
}
