package model

import "encoding/json"

type Catalog struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	TotalItem    int             `json:"totalItem"`
	Version      int             `json:"version"`
	CatalogPhoto string          `json:"catalogPhoto"`
	Path         string          `json:"path"`
	Raw          json.RawMessage `json:"raw,omitempty"`
}

type Product struct {
	ID           string          `json:"product_id"`
	CatalogID    string          `json:"catalog_id"`
	Name         string          `json:"product_name"`
	Price        string          `json:"price"`
	CurrencyUnit string          `json:"currency_unit"`
	Description  string          `json:"description"`
	Photos       []string        `json:"product_photos"`
	CreateTime   int64           `json:"create_time"`
	Raw          json.RawMessage `json:"raw,omitempty"`
}

type BankAccount struct {
	AccountID  int64  `json:"account_id"`
	BIN        int    `json:"bin"`
	BankNumber string `json:"bank_number"`
	HolderName string `json:"holder_name"`
	IsDefault  bool   `json:"is_default"`
}

type HiddenConv struct {
	ThreadID string `json:"thread_id"`
	IsGroup  int    `json:"is_group"`
}

type AutoDeleteConv struct {
	ThreadID IDAlias `json:"threadId"`
	IsGroup  int     `json:"isGroup"`
	TTL      int64   `json:"ttl"`
}

type IDAlias = ID
