package moynalog

import (
	"time"
)

// AuthRequest is the payload sent to POST /auth/lkfl.
type AuthRequest struct {
	Username   string     `json:"username"`
	Password   string     `json:"password"`
	DeviceInfo DeviceInfo `json:"deviceInfo"`
}

// DeviceInfo describes the calling device, required by the auth endpoint.
type DeviceInfo struct {
	SourceDeviceId string      `json:"sourceDeviceId"`
	SourceType     string      `json:"sourceType"`
	AppVersion     string      `json:"appVersion"`
	MetaDetails    MetaDetails `json:"metaDetails"`
}

// MetaDetails carries optional device metadata.
type MetaDetails struct {
	UserAgent string `json:"userAgent"`
}

// AuthResponse is the response from the auth endpoint.
type AuthResponse struct {
	Token string `json:"token"`
}

// CreateIncomeRequest is the payload sent to POST /income.
type CreateIncomeRequest struct {
	OperationTime                   time.Time    `json:"operationTime"`
	RequestTime                     time.Time    `json:"requestTime"`
	Services                        []Service    `json:"services"`
	TotalAmount                     string       `json:"totalAmount"`
	Client                          IncomeClient `json:"client"`
	PaymentType                     string       `json:"paymentType"`
	IgnoreMaxTotalIncomeRestriction bool         `json:"ignoreMaxTotalIncomeRestriction"`
}

// Service represents a single line item (service/product) on a receipt.
type Service struct {
	Name     string  `json:"name"`
	Amount   float64 `json:"amount"`
	Quantity int     `json:"quantity"`
}

// IncomeClient describes the payer on a receipt.
type IncomeClient struct {
	ContactPhone *string `json:"contactPhone,omitempty"`
	DisplayName  *string `json:"displayName,omitempty"`
	INN          *string `json:"inn,omitempty"`
	IncomeType   string  `json:"incomeType"`
}

// CreateIncomeResponse is the response from the create-income endpoint.
type CreateIncomeResponse struct {
	ID            string       `json:"id"`
	OperationTime time.Time    `json:"operationTime"`
	RequestTime   time.Time    `json:"requestTime"`
	Services      []Service    `json:"services"`
	TotalAmount   string       `json:"totalAmount"`
	Client        IncomeClient `json:"client"`
	PaymentType   string       `json:"paymentType"`
	Status        string       `json:"status"`
}
