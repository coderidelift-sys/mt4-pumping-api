package mt

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mtmanapi"

	"github.com/rs/zerolog/log"
	"github.com/segmentio/encoding/json"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/model"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/valkey"
)

// Constants for configuration
const (
	DefaultBatchSize            = 100
	DefaultQueueSize            = 10000
	DefaultPumpEventQueueSize   = 100
	DefaultPriceUpdateThrottle  = 100 * time.Millisecond
	DefaultBatchProcessInterval = 10 * time.Millisecond
	MaxSymbolsPerBatch          = 1024
	MaxSymbolsPerUpdate         = 1024
)

// RedisPayload represents a Redis message payload
type RedisPayload struct {
	Channel    string
	Message    interface{}
	Timestamp  time.Time
	RetryCount int
}

// pumpEvent represents a pump event from MT4
type pumpEvent struct {
	code      int
	typ       int
	data      uintptr
	param     uintptr
	timestamp time.Time
}

// PumpReceiver handles MT4 pump events and publishes to Redis
type PumpReceiver struct {
	mtapi      *MT4Manager
	redis      *valkey.RedisClient
	ctx        context.Context
	wg         *sync.WaitGroup
	platform   string
	serverName string

	msgQueue       chan *RedisPayload
	stopChan       chan struct{}
	pumpEventQueue chan pumpEvent

	numPublishers int
	batchSize     int
	batchInterval time.Duration

	// Price update throttling
	lastPriceUpdate     time.Time
	priceUpdateMu       sync.Mutex
	priceUpdateThrottle time.Duration

	// Metrics
	metrics *PumpReceiverMetrics
}

// PumpReceiverMetrics tracks pump receiver performance metrics
type PumpReceiverMetrics struct {
	TotalEventsProcessed   int64
	PriceUpdatesProcessed  int64
	OrderUpdatesProcessed  int64
	SymbolUpdatesProcessed int64
	RedisMessagesPublished int64
	RedisPublishErrors     int64
	EventQueueFullCount    int64
	MessageQueueFullCount  int64
	LastEventTime          time.Time
	mu                     sync.RWMutex
}

var redisPayloadPool = sync.Pool{
	New: func() interface{} {
		return &RedisPayload{
			Timestamp:  time.Now(),
			RetryCount: 0,
		}
	},
}

// NewPumpReceiver creates a new pump receiver with enhanced functionality
func NewPumpReceiver(mtapi *MT4Manager, redis *valkey.RedisClient, ctx context.Context, wg *sync.WaitGroup, platform, serverName string, cfg *config.PerformanceConfig) *PumpReceiver {
	r := &PumpReceiver{
		mtapi:               mtapi,
		redis:               redis,
		ctx:                 ctx,
		wg:                  wg,
		platform:            platform,
		serverName:          serverName,
		msgQueue:            make(chan *RedisPayload, cfg.QueueSize),
		stopChan:            make(chan struct{}),
		pumpEventQueue:      make(chan pumpEvent, DefaultPumpEventQueueSize),
		numPublishers:       cfg.WorkerCount,
		batchSize:           cfg.BatchSize,
		batchInterval:       DefaultBatchProcessInterval,
		priceUpdateThrottle: cfg.PriceUpdateThrottle,
		metrics:             &PumpReceiverMetrics{},
	}

	// Start Redis publisher workers
	for i := 0; i < r.numPublishers; i++ {
		wg.Add(1)
		go r.redisPublisher(i)
	}

	// Start pump event processor goroutine
	wg.Add(1)
	go r.pumpEventProcessor()

	return r
}

// redisPublisher processes Redis messages in batches
func (r *PumpReceiver) redisPublisher(id int) {
	defer r.wg.Done()

	log.Info().Int("publisher_id", id).Msg("Redis publisher started")
	ticker := time.NewTicker(r.batchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopChan:
			log.Info().Int("publisher_id", id).Msg("Redis publisher shutting down")
			return
		case <-r.ctx.Done():
			log.Info().Int("publisher_id", id).Msg("Redis publisher context canceled")
			return
		case <-ticker.C:
			r.processBatch()
		}
	}
}

// processBatch processes a batch of Redis messages
func (r *PumpReceiver) processBatch() {
	payloads := make([]*RedisPayload, 0, r.batchSize)

collectLoop:
	for i := 0; i < r.batchSize; i++ {
		select {
		case payload := <-r.msgQueue:
			payloads = append(payloads, payload)
		default:
			break collectLoop
		}
	}

	if len(payloads) == 0 {
		return
	}

	// Use Redis pipeline for batch operations
	pipe := r.redis.Pipeline()
	for _, payload := range payloads {
		data, err := json.Marshal(payload.Message)
		if err != nil {
			log.Error().Err(err).Str("channel", payload.Channel).Msg("JSON marshal error")
			r.metrics.recordRedisPublishError()
			redisPayloadPool.Put(payload)
			continue
		}

		pipe.Publish(r.ctx, payload.Channel, data)
		redisPayloadPool.Put(payload)
	}

	if _, err := pipe.Exec(r.ctx); err != nil {
		log.Error().Err(err).Msg("Redis pipeline exec error")
		r.metrics.recordRedisPublishError()
	} else {
		r.metrics.recordRedisMessagesPublished(int64(len(payloads)))
	}
}

// OnPump queues pump events for processing
func (r *PumpReceiver) OnPump(code, typ int, data, param uintptr) {
	select {
	case r.pumpEventQueue <- pumpEvent{
		code:      code,
		typ:       typ,
		data:      data,
		param:     param,
		timestamp: time.Now(),
	}:
		// Event queued successfully
	default:
		r.metrics.recordEventQueueFull()
		log.Warn().Int("code", code).Msg("Pump event queue full, dropping event")
	}
}

// pumpEventProcessor processes pump events sequentially
func (r *PumpReceiver) pumpEventProcessor() {
	defer r.wg.Done()

	log.Info().Msg("Pump event processor started")
	for {
		select {
		case <-r.stopChan:
			log.Info().Msg("Pump event processor stopped by stopChan")
			return
		case <-r.ctx.Done():
			log.Info().Msg("Pump event processor stopped by context")
			return
		case evt := <-r.pumpEventQueue:
			r.processPumpEvent(evt)
		}
	}
}

// processPumpEvent processes a single pump event
func (r *PumpReceiver) processPumpEvent(evt pumpEvent) {
	r.metrics.recordEventProcessed()

	switch evt.code {
	case mtmanapi.PUMP_START_PUMPING:
		log.Info().Time("timestamp", evt.timestamp).Msg("Start pumping")

	case mtmanapi.PUMP_UPDATE_SYMBOLS:
		r.handleSymbolUpdates()

	case mtmanapi.PUMP_UPDATE_ONLINE, mtmanapi.PUMP_UPDATE_TRADES:
		r.handleTradeUpdates()

	case mtmanapi.PUMP_UPDATE_BIDASK:
		if r.shouldProcessPriceUpdate() {
			r.handlePriceUpdates()
		}

	case mtmanapi.PUMP_UPDATE_GROUPS:
		r.handleGroupTradeableSymbols()

	case mtmanapi.PUMP_STOP_PUMPING:
		log.Info().Time("timestamp", evt.timestamp).Msg("Stop pumping")
		close(r.stopChan)

	default:
		log.Debug().Int("code", evt.code).Msg("Unhandled pump event")
	}
}

// shouldProcessPriceUpdate checks if price update should be processed (throttling)
func (r *PumpReceiver) shouldProcessPriceUpdate() bool {
	r.priceUpdateMu.Lock()
	defer r.priceUpdateMu.Unlock()

	now := time.Now()
	if now.Sub(r.lastPriceUpdate) >= r.priceUpdateThrottle {
		r.lastPriceUpdate = now
		return true
	}
	return false
}

// handleSymbolUpdates processes symbol updates
func (r *PumpReceiver) handleSymbolUpdates() {
	total := 0
	pSymbols := r.mtapi.GetAPI().SymbolsGetAll(&total)
	if pSymbols == nil || total == 0 {
		log.Debug().Msg("No symbols to update")
		return
	}
	defer r.mtapi.GetAPI().MemFree(pSymbols.Swigcptr())

	processedCount := 0
	for i := 0; i < total; i++ {
		symbol := mtmanapi.ConSymbolArray_getitem(pSymbols, i)
		if symbol == nil {
			continue
		}

		symName := symbol.GetSymbol()
		if ret := r.mtapi.GetAPI().SymbolAdd(symName); ret != 0 {
			log.Warn().Str("symbol", symName).Int("ret_code", ret).Msg("Failed to add symbol")
		} else {
			processedCount++
		}
	}

	r.metrics.recordSymbolUpdatesProcessed(int64(processedCount))
	log.Debug().Int("total_symbols", total).Int("processed_symbols", processedCount).Msg("Symbol updates processed")
}

// handlePriceUpdates processes price updates with batching
func (r *PumpReceiver) handlePriceUpdates() {
	siArray := mtmanapi.New_SymbolInfoArray(MaxSymbolsPerUpdate)
	if siArray == nil {
		log.Error().Msg("Failed to allocate SymbolInfoArray")
		return
	}
	defer mtmanapi.Delete_SymbolInfoArray(siArray)

	count := r.mtapi.GetAPI().SymbolInfoUpdated(siArray, MaxSymbolsPerUpdate)
	if count <= 0 {
		return
	}

	processedCount := 0
	for i := 0; i < count; i++ {
		si := mtmanapi.SymbolInfoArray_getitem(siArray, i)
		if si == nil {
			continue
		}

		channel := fmt.Sprintf("prices:%s:%s:%s", r.platform, r.serverName, si.GetSymbol())

		msg := model.PriceMessage{
			Time:       int64(si.GetLasttime()),
			Instrument: si.GetSymbol(),
			Bid:        si.GetBid(),
			Ask:        si.GetAsk(),
		}

		if r.enqueueRedisMessage(channel, msg) {
			processedCount++
		}
	}

	r.metrics.recordPriceUpdatesProcessed(int64(processedCount))
	log.Debug().Int("total_updates", count).Int("processed_updates", processedCount).Msg("Price updates processed")
}

// handleTradeUpdates processes trade updates
func (r *PumpReceiver) handleTradeUpdates() {
	// Get online users
	nTotalOnlineGot := 0
	pOnlinesInfo := r.mtapi.GetAPI().OnlineGet(&nTotalOnlineGot)
	if pOnlinesInfo == nil {
		log.Warn().Msg("Failed to get online info")
		return
	}
	defer r.mtapi.GetAPI().MemFree(pOnlinesInfo.Swigcptr())

	logins := make([]int, 0, nTotalOnlineGot)
	for i := 0; i < nTotalOnlineGot; i++ {
		online := mtmanapi.OnlineRecordArray_getitem(pOnlinesInfo, i)
		if online != nil {
			logins = append(logins, online.GetLogin())
		}
	}

	// Get trades
	nTotalTradeGot := 0
	pTradesInfo := r.mtapi.GetAPI().TradesGet(&nTotalTradeGot)
	if pTradesInfo == nil {
		log.Warn().Msg("Failed to get trades info")
		return
	}
	defer r.mtapi.GetAPI().MemFree(pTradesInfo.Swigcptr())

	tradesByLogin := make(map[int][]model.OrderDetails)
	processedCount := 0

	for j := 0; j < nTotalTradeGot; j++ {
		tr := mtmanapi.TradeRecordArray_getitem(pTradesInfo, j)
		if tr == nil {
			continue
		}

		login := tr.GetLogin()
		trade := model.OrderDetails{
			OrderID:     tr.GetOrder(),
			Type:        tr.GetCmd(),
			Price:       tr.GetOpen_price(),
			Time:        int64(tr.GetOpen_time()),
			Volume:      int(tr.GetVolume()),
			Instrument:  tr.GetSymbol(),
			Profit:      tr.GetProfit(),
			SL:          tr.GetSl(),
			TP:          tr.GetTp(),
			Comment:     tr.GetComment(),
			MagicNumber: tr.GetMagic(),
			Commission:  tr.GetCommission(),
			Swap:        tr.GetStorage(),
			Reason:      int(tr.GetReason()),
		}

		tradesByLogin[login] = append(tradesByLogin[login], trade)
		processedCount++
	}

	// Ensure all logins have an entry (even if empty)
	for _, login := range logins {
		if _, exists := tradesByLogin[login]; !exists {
			tradesByLogin[login] = []model.OrderDetails{}
		}
	}

	// Publish updates
	publishedCount := 0
	for login, trades := range tradesByLogin {
		channel := fmt.Sprintf("orders:%s:%s:%d", r.platform, r.serverName, login)
		msg := model.OrderMessage{
			Event: "trades",
			Type:  "snapshot",
			Data:  trades,
		}

		if r.enqueueRedisMessage(channel, msg) {
			publishedCount++
		}
	}

	r.metrics.recordOrderUpdatesProcessed(int64(processedCount))
	log.Debug().Int("total_trades", processedCount).Int("published_channels", publishedCount).Msg("Trade updates processed")
}

// handleGroupTradeableSymbols processes group tradeable symbols
func (r *PumpReceiver) handleGroupTradeableSymbols() {
	log.Debug().Msg("Updating tradeable symbols per group")

	groups := r.getAllGroups()
	if len(groups) == 0 {
		log.Debug().Msg("No groups found to update")
		return
	}

	processedGroups := 0
	for _, groupName := range groups {
		if r.processGroupSymbols(groupName) {
			processedGroups++
		}
	}

	log.Debug().Int("total_groups", len(groups)).Int("processed_groups", processedGroups).Msg("Group symbols processed")
}

// processGroupSymbols processes symbols for a specific group
func (r *PumpReceiver) processGroupSymbols(groupName string) bool {
	group := mtmanapi.NewConGroup()
	if group == nil {
		log.Warn().Str("group", groupName).Msg("Failed to create ConGroup")
		return false
	}
	defer mtmanapi.DeleteConGroup(group)

	ret := r.mtapi.GetAPI().GroupRecordGet(groupName, group)
	if ret != mtmanapi.RET_OK {
		log.Warn().Str("group", groupName).Int("ret_code", ret).Msg("GroupRecordGet failed")
		return false
	}

	var parsedGroup model.ConGroup
	parsedGroup.ParseGroup(group)

	// Collect indices of SecGroups where Show == 1 and Trade == 1
	matchingIndexSet := make(map[int]struct{})
	for idx, sec := range parsedGroup.SecGroups {
		if sec.Show == 1 && sec.Trade == 1 {
			matchingIndexSet[idx] = struct{}{}
		}
	}

	total := 0
	pSymbols := r.mtapi.GetAPI().SymbolsGetAll(&total)
	if pSymbols == nil || total == 0 {
		log.Debug().Str("group", groupName).Msg("No symbols found for group")
		return false
	}
	defer r.mtapi.GetAPI().MemFree(pSymbols.Swigcptr())

	var symbols model.Symbols
	for i := 0; i < total; i++ {
		s := mtmanapi.ConSymbolArray_getitem(pSymbols, i)
		if s == nil {
			continue
		}

		var symbol model.Symbol
		symbol.ParseSymbol(s)

		if _, ok := matchingIndexSet[symbol.Type]; ok {
			if symbol.Trade == 2 {
				symbols = append(symbols, symbol)
			}
		}
	}

	// Save to Redis
	key := fmt.Sprintf("tradeable_symbols:%s", groupName)
	data, err := json.Marshal(symbols)
	if err != nil {
		log.Error().Err(err).Str("group", groupName).Msg("JSON marshal error for group")
		return false
	}

	err = r.redis.Set(r.ctx, key, data, 0)
	if err != nil {
		log.Error().Err(err).Str("group", groupName).Msg("Failed to save tradeable symbols in Redis")
		return false
	}

	log.Debug().Str("group", groupName).Int("symbols_count", len(symbols)).Msg("Tradeable symbols updated in Redis")
	return true
}

// getAllGroups retrieves all available groups
func (r *PumpReceiver) getAllGroups() []string {
	var total int
	pGroups := r.mtapi.GetAPI().GroupsGet(&total)
	if pGroups == nil || total == 0 {
		log.Debug().Msg("No groups found or failed to get groups")
		return nil
	}
	defer r.mtapi.GetAPI().MemFree(pGroups.Swigcptr())

	groupNames := make([]string, 0, total)
	for i := 0; i < total; i++ {
		group := mtmanapi.ConGroupArray_getitem(pGroups, i)
		if group == nil {
			continue
		}
		groupNames = append(groupNames, group.GetGroup())
	}

	return groupNames
}

// enqueueRedisMessage enqueues a message for Redis publishing
func (r *PumpReceiver) enqueueRedisMessage(channel string, message interface{}) bool {
	select {
	case <-r.stopChan:
		return false
	case <-r.ctx.Done():
		return false
	default:
		payload := redisPayloadPool.Get().(*RedisPayload)
		payload.Channel = channel
		payload.Message = message
		payload.Timestamp = time.Now()

		select {
		case r.msgQueue <- payload:
			return true
		default:
			r.metrics.recordMessageQueueFull()
			log.Warn().Str("channel", channel).Msg("Message queue full, dropping message")
			redisPayloadPool.Put(payload)
			return false
		}
	}
}

// Stop stops the pump receiver
func (r *PumpReceiver) Stop() {
	close(r.stopChan)
}

// GetMetrics returns the current pump receiver metrics
func (r *PumpReceiver) GetMetrics() *PumpReceiverMetrics {
	r.metrics.mu.RLock()
	defer r.metrics.mu.RUnlock()
	// Return pointer to avoid mutex copying issues
	return r.metrics
}

// Metrics Methods

// recordEventProcessed records an event processing
func (prm *PumpReceiverMetrics) recordEventProcessed() {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.TotalEventsProcessed++
	prm.LastEventTime = time.Now()
}

// recordPriceUpdatesProcessed records price updates processing
func (prm *PumpReceiverMetrics) recordPriceUpdatesProcessed(count int64) {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.PriceUpdatesProcessed += count
}

// recordOrderUpdatesProcessed records order updates processing
func (prm *PumpReceiverMetrics) recordOrderUpdatesProcessed(count int64) {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.OrderUpdatesProcessed += count
}

// recordSymbolUpdatesProcessed records symbol updates processing
func (prm *PumpReceiverMetrics) recordSymbolUpdatesProcessed(count int64) {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.SymbolUpdatesProcessed += count
}

// recordRedisMessagesPublished records Redis messages published
func (prm *PumpReceiverMetrics) recordRedisMessagesPublished(count int64) {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.RedisMessagesPublished += count
}

// recordRedisPublishError records Redis publish errors
func (prm *PumpReceiverMetrics) recordRedisPublishError() {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.RedisPublishErrors++
}

// recordEventQueueFull records event queue full events
func (prm *PumpReceiverMetrics) recordEventQueueFull() {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.EventQueueFullCount++
}

// recordMessageQueueFull records message queue full events
func (prm *PumpReceiverMetrics) recordMessageQueueFull() {
	prm.mu.Lock()
	defer prm.mu.Unlock()
	prm.MessageQueueFullCount++
}
