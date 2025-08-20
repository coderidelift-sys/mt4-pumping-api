package model

import (
	"mtmanapi"
)

// Session Represents a single session (either quoting or trading)
type Session struct {
	OpenHour  int16
	OpenMin   int16
	CloseHour int16
	CloseMin  int16
	Open      int
	Close     int
	Align     *int16
}

// Sessions Holds both quoting and trading sessions
type Sessions struct {
	Quote          [3]Session
	Trade          [3]Session
	QuoteOvernight int
	TradeOvernight int
	Reserved       *int
}

// Symbol Represents the financial symbol model
type Symbol struct {
	// Common settings
	Symbol      string
	Description string
	Source      string
	Currency    string
	Type        int
	Digits      int
	Trade       int

	// Presentation settings
	BackgroundColor mtmanapi.COLORREF
	Count           int
	CountOriginal   int
	ExternalUnused  *int

	// Sessions
	Realtime       int
	Starting       int
	Expiration     int
	Sessions       mtmanapi.ConSessions
	ParsedSessions [7]Sessions

	// Profit calculation
	ProfitMode     int
	ProfitReserved int

	// Filtering quotes
	Filter          int
	FilterCounter   int
	FilterLimit     float64
	FilterSmoothing int
	FilterReserved  float32
	Logging         int

	// Spreads and swaps
	Spread            int
	SpreadBalance     int
	ExeMode           int
	SwapEnable        int
	SwapType          int
	SwapLong          float64
	SwapShort         float64
	SwapRollover3Days int
	ContractSize      float64
	TickValue         float64
	TickSize          float64
	StopsLevel        int
	GtcPendings       int

	// Margin calculation
	MarginMode        int
	MarginInitial     float64
	MarginMaintenance float64
	MarginHedged      float64
	MarginDivider     float64

	// Internal calculation
	Point        float64
	Multiply     float64
	BidTickValue float64
	AskTickValue float64

	// Additional fields
	LongOnly            int
	InstantMaxVolume    int
	MarginCurrency      string
	FreezeLevel         int
	MarginHedgedStrong  int
	ValueDate           int
	QuotesDelay         int
	SwapOpenPrice       int
	SwapVariationMargin int

	Unused *int
}

// ParseSymbol parse the ConSymbol struct and populates the Symbol struct
func (symbol *Symbol) ParseSymbol(s mtmanapi.ConSymbol) {
	// Common settings
	symbol.Symbol = s.GetSymbol()
	symbol.Description = s.GetDescription()
	symbol.Source = s.GetSource()
	symbol.Currency = s.GetCurrency()
	symbol.Type = s.GetXtype()
	symbol.Digits = s.GetDigits()
	symbol.Trade = s.GetTrade()

	// Presentation settings
	symbol.BackgroundColor = s.GetBackground_color()
	symbol.Count = s.GetCount()
	symbol.CountOriginal = s.GetCount_original()
	symbol.ExternalUnused = s.GetExternal_unused()

	// Get sessions and convert them
	sessions, ok := s.GetSessions().(mtmanapi.ConSessions)
	if !ok {
		// Handle the error if the type assertion fails
		// You can log an error or return early depending on your error handling strategy
		panic("Failed to assert type mtmanapi.ConSessions")
	}

	// Convert sessions and assign to symbol's Sessions field
	symbol.ParsedSessions = ParseSessions(sessions)

	// Profit calculation
	symbol.ProfitMode = s.GetProfit_mode()
	symbol.ProfitReserved = s.GetProfit_reserved()

	// Filtering quotes
	symbol.Filter = s.GetFilter()
	symbol.FilterCounter = s.GetFilter_counter()
	symbol.FilterLimit = s.GetFilter_limit()
	symbol.FilterSmoothing = s.GetFilter_smoothing()
	symbol.FilterReserved = s.GetFilter_reserved()
	symbol.Logging = s.GetLogging()

	// Spreads and swaps
	symbol.Spread = s.GetSpread()
	symbol.SpreadBalance = s.GetSpread_balance()
	symbol.ExeMode = s.GetExemode()
	symbol.SwapEnable = s.GetSwap_enable()
	symbol.SwapType = s.GetSwap_type()
	symbol.SwapLong = s.GetSwap_long()
	symbol.SwapShort = s.GetSwap_short()
	symbol.SwapRollover3Days = s.GetSwap_rollover3days()
	symbol.ContractSize = s.GetContract_size()
	symbol.TickValue = s.GetTick_value()
	symbol.TickSize = s.GetTick_size()
	symbol.StopsLevel = s.GetStops_level()
	symbol.GtcPendings = s.GetGtc_pendings()

	// Margin calculation
	symbol.MarginMode = s.GetMargin_mode()
	symbol.MarginInitial = s.GetMargin_initial()
	symbol.MarginMaintenance = s.GetMargin_maintenance()
	symbol.MarginHedged = s.GetMargin_hedged()
	symbol.MarginDivider = s.GetMargin_divider()

	// Internal calculation
	symbol.Point = s.GetPoint()
	symbol.Multiply = s.GetMultiply()
	symbol.BidTickValue = s.GetBid_tickvalue()
	symbol.AskTickValue = s.GetAsk_tickvalue()

	// Additional fields
	symbol.LongOnly = s.GetLong_only()
	symbol.InstantMaxVolume = s.GetInstant_max_volume()
	symbol.MarginCurrency = s.GetMargin_currency()
	symbol.FreezeLevel = s.GetFreeze_level()
	symbol.MarginHedgedStrong = s.GetMargin_hedged_strong()
	symbol.ValueDate = s.GetValue_date()
	symbol.QuotesDelay = s.GetQuotes_delay()
	symbol.SwapOpenPrice = s.GetSwap_openprice()
	symbol.SwapVariationMargin = s.GetSwap_variation_margin()

	symbol.Unused = s.GetUnused()
}

// ParseSessions parses all ConSessions into [7]Sessions
func ParseSessions(sessions mtmanapi.ConSessions) [7]Sessions {
	var parsed [7]Sessions

	for i := 0; i < 7; i++ {
		ss := mtmanapi.ConSessionsArray_getitem(sessions, i)

		for j := 0; j < 3; j++ {
			quote := mtmanapi.ConSessionArray_getitem(ss.GetQuote(), j)
			parsed[i].Quote[j].OpenHour = quote.GetOpen_hour()
			parsed[i].Quote[j].OpenMin = quote.GetOpen_min()
			parsed[i].Quote[j].CloseHour = quote.GetClose_hour()
			parsed[i].Quote[j].CloseMin = quote.GetClose_min()
			parsed[i].Quote[j].Open = quote.GetOpen()
			parsed[i].Quote[j].Close = quote.GetClose()
			parsed[i].Quote[j].Align = quote.GetAlign()

			trade := mtmanapi.ConSessionArray_getitem(ss.GetTrade(), j)
			parsed[i].Trade[j].OpenHour = trade.GetOpen_hour()
			parsed[i].Trade[j].OpenMin = trade.GetOpen_min()
			parsed[i].Trade[j].CloseHour = trade.GetClose_hour()
			parsed[i].Trade[j].CloseMin = trade.GetClose_min()
			parsed[i].Trade[j].Open = trade.GetOpen()
			parsed[i].Trade[j].Close = trade.GetClose()
			parsed[i].Trade[j].Align = trade.GetAlign()
		}

		parsed[i].QuoteOvernight = ss.GetQuote_overnight()
		parsed[i].TradeOvernight = ss.GetTrade_overnight()
		parsed[i].Reserved = ss.GetReserved()
	}

	return parsed
}

type Symbols []Symbol
