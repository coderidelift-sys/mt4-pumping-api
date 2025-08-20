package model

import (
	"mtmanapi"
)

type ConGroupSec struct {
	Show             int     `json:"show"`
	Trade            int     `json:"trade"`
	Execution        int     `json:"execution"`
	CommBase         float64 `json:"comm_base"`
	CommType         int     `json:"comm_type"`
	CommLots         int     `json:"comm_lots"`
	CommAgent        float64 `json:"comm_agent"`
	CommAgentType    int     `json:"comm_agent_type"`
	SpreadDiff       int     `json:"spread_diff"`
	LotMin           int     `json:"lot_min"`
	LotMax           int     `json:"lot_max"`
	LotStep          int     `json:"lot_step"`
	IEDeviation      int     `json:"ie_deviation"`
	Confirmation     int     `json:"confirmation"`
	TradeRights      int     `json:"trade_rights"`
	IEQuickMode      int     `json:"ie_quick_mode"`
	AutoCloseoutMode int     `json:"autocloseout_mode"`
	CommTax          float64 `json:"comm_tax"`
	CommAgentLots    int     `json:"comm_agent_lots"`
	FreeMarginMode   int     `json:"freemargin_mode"`
	Reserved         [3]int  `json:"reserved"`
}

type ConGroupMargin struct {
	Symbol        string  `json:"symbol"` // Max 12 characters
	SwapLong      float64 `json:"swap_long"`
	SwapShort     float64 `json:"swap_short"`
	MarginDivider float64 `json:"margin_divider"`
	Reserved      [7]int  `json:"reserved"`
}

type ConGroup struct {
	// Common settings
	Group   string `json:"group"` // Max 16 chars
	Enable  int    `json:"enable"`
	Timeout int    `json:"timeout"`
	OTPMode int    `json:"otp_mode"`

	// Reports
	Company      string `json:"company"`       // Max 128 chars
	Signature    string `json:"signature"`     // Max 128 chars
	SupportPage  string `json:"support_page"`  // Max 128 chars
	SMTPServer   string `json:"smtp_server"`   // Max 64 chars
	SMTPLogin    string `json:"smtp_login"`    // Max 32 chars
	SMTPPassword string `json:"smtp_password"` // Max 32 chars
	SupportEmail string `json:"support_email"` // Max 64 chars
	Templates    string `json:"templates"`     // Max 32 chars
	Copies       int    `json:"copies"`
	Reports      int    `json:"reports"`

	// Defaults
	DefaultLeverage int     `json:"default_leverage"`
	DefaultDeposit  float64 `json:"default_deposit"`

	// Symbol settings
	MaxSecurities   int              `json:"max_securities"`
	SecGroups       []ConGroupSec    `json:"sec_groups"`  // MAX_SEC_GROUPS
	SecMargins      []ConGroupMargin `json:"sec_margins"` // MAX_SEC_GROPS_MARGIN
	SecMarginsTotal int              `json:"sec_margins_total"`

	// Margin and interest
	Currency      string  `json:"currency"` // Max 12 chars
	Credit        float64 `json:"credit"`
	MarginCall    int     `json:"margin_call"`
	MarginMode    int     `json:"margin_mode"`
	MarginStopout int     `json:"margin_stopout"`
	InterestRate  float64 `json:"interest_rate"`
	UseSwap       int     `json:"use_swap"`

	// Permissions
	News            int    `json:"news"`
	Rights          int    `json:"rights"`
	CheckIEPrices   int    `json:"check_ie_prices"`
	MaxPositions    int    `json:"max_positions"`
	CloseReopen     int    `json:"close_reopen"`
	HedgeProhibited int    `json:"hedge_prohibited"`
	CloseFIFO       int    `json:"close_fifo"`
	HedgeLargeLeg   int    `json:"hedge_largeleg"`
	UnusedRights    [2]int `json:"unused_rights"`
	SecuritiesHash  string `json:"securities_hash"` // Max 16 chars

	// Margin type
	MarginType int `json:"margin_type"`

	// Archiving
	ArchivePeriod        int `json:"archive_period"`
	ArchiveMaxBalance    int `json:"archive_max_balance"`
	StopoutSkipHedged    int `json:"stopout_skip_hedged"`
	ArchivePendingPeriod int `json:"archive_pending_period"`

	// News settings
	NewsLanguages      [8]uint32 `json:"news_languages"`
	NewsLanguagesTotal uint32    `json:"news_languages_total"`

	// Reserved
	Reserved [17]int `json:"reserved"`
}

func (g *ConGroup) ParseGroup(ptr mtmanapi.ConGroup) {
	g.Group = ptr.GetGroup()
	g.Enable = ptr.GetEnable()
	g.Timeout = ptr.GetTimeout()
	g.OTPMode = ptr.GetOtp_mode()

	g.Company = ptr.GetCompany()
	g.Signature = ptr.GetSignature()
	g.SupportPage = ptr.GetSupport_page()
	g.SMTPServer = ptr.GetSmtp_server()
	g.SMTPLogin = ptr.GetSmtp_login()
	g.SMTPPassword = ptr.GetSmtp_password()
	g.SupportEmail = ptr.GetSupport_email()
	g.Templates = ptr.GetTemplates()
	g.Copies = ptr.GetCopies()
	g.Reports = ptr.GetReports()

	g.DefaultLeverage = ptr.GetDefault_leverage()
	g.DefaultDeposit = ptr.GetDefault_deposit()

	g.MaxSecurities = ptr.GetMaxsecurities()
	g.SecGroups = ParseConGroupSecArray(ptr.GetSecgroups())
	g.SecMargins = ParseConGroupMarginArray(ptr.GetSecmargins())
	g.SecMarginsTotal = ptr.GetSecmargins_total()

	g.Currency = ptr.GetCurrency()
	g.Credit = ptr.GetCredit()
	g.MarginCall = ptr.GetMargin_call()
	g.MarginMode = ptr.GetMargin_mode()
	g.MarginStopout = ptr.GetMargin_stopout()
	g.InterestRate = ptr.GetInterestrate()
	g.UseSwap = ptr.GetUse_swap()

	g.News = ptr.GetNews()
	g.Rights = ptr.GetRights()
	g.CheckIEPrices = ptr.GetCheck_ie_prices()
	g.MaxPositions = ptr.GetMaxpositions()
	g.CloseReopen = ptr.GetClose_reopen()
	g.HedgeProhibited = ptr.GetHedge_prohibited()
	g.CloseFIFO = ptr.GetClose_fifo()
	g.HedgeLargeLeg = ptr.GetHedge_largeleg()
	g.SecuritiesHash = ptr.GetSecurities_hash()

	g.MarginType = ptr.GetMargin_type()

	g.ArchivePeriod = ptr.GetArchive_period()
	g.ArchiveMaxBalance = ptr.GetArchive_max_balance()
	g.StopoutSkipHedged = ptr.GetStopout_skip_hedged()
	g.ArchivePendingPeriod = ptr.GetArchive_pending_period()
}

func ParseConGroupSecArray(arr mtmanapi.ConGroupSec) []ConGroupSec {
	const MAX_SEC_GROUPS = 32

	result := make([]ConGroupSec, 0, MAX_SEC_GROUPS)

	for i := 0; i < MAX_SEC_GROUPS; i++ {
		item := mtmanapi.ConGroupSecArray_getitem(arr, i)
		var sec ConGroupSec
		sec.ParseConGroupSec(item)
		result = append(result, sec)
	}

	return result
}

func (s *ConGroupSec) ParseConGroupSec(ptr mtmanapi.ConGroupSec) {
	s.Show = ptr.GetShow()
	s.Trade = ptr.GetTrade()
	s.Execution = ptr.GetExecution()
	s.CommBase = ptr.GetComm_base()
	s.CommType = ptr.GetComm_type()
	s.CommLots = ptr.GetComm_lots()
	s.CommAgent = ptr.GetComm_agent()
	s.CommAgentType = ptr.GetComm_agent_type()
	s.SpreadDiff = ptr.GetSpread_diff()
	s.LotMin = ptr.GetLot_min()
	s.LotMax = ptr.GetLot_max()
	s.LotStep = ptr.GetLot_step()
	s.IEDeviation = ptr.GetIe_deviation()
	s.Confirmation = ptr.GetConfirmation()
	s.TradeRights = ptr.GetTrade_rights()
	s.IEQuickMode = ptr.GetIe_quick_mode()
	s.AutoCloseoutMode = ptr.GetAutocloseout_mode()
	s.CommTax = ptr.GetComm_tax()
	s.CommAgentLots = ptr.GetComm_agent_lots()
	s.FreeMarginMode = ptr.GetFreemargin_mode()
}

func ParseConGroupMarginArray(arr mtmanapi.ConGroupMargin) []ConGroupMargin {
	const MAX_SEC_GROUPS_MARGIN = 128 // or the actual max length expected

	result := make([]ConGroupMargin, 0, MAX_SEC_GROUPS_MARGIN)

	for i := 0; i < MAX_SEC_GROUPS_MARGIN; i++ {
		item := mtmanapi.ConGroupMarginArray_getitem(arr, i)
		var margin ConGroupMargin
		margin.ParseConGroupMargin(item)
		result = append(result, margin)
	}

	return result
}

func (c *ConGroupMargin) ParseConGroupMargin(margin mtmanapi.ConGroupMargin) {
	c.Symbol = margin.GetSymbol()
	c.SwapLong = margin.GetSwap_long()
	c.SwapShort = margin.GetSwap_short()
	c.MarginDivider = margin.GetMargin_divider()
}
