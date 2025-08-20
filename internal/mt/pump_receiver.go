package mt

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/encoding/json"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/model"
	"mtmanapi"
)

type RedisPayload struct {
	Channel string
	Message interface{}
}

type pumpEvent struct {
	code  int
	typ   int
	data  uintptr
	param uintptr
}

type PumpReceiver struct {
	mtapi      mtmanapi.CManagerInterface
	redis      *redis.Client
	ctx        context.Context
	wg         *sync.WaitGroup
	platform   string
	serverName string

	msgQueue       chan *RedisPayload
	stopChan       chan struct{}
	pumpEventQueue chan pumpEvent

	numPublishers int

	// --- Added for debounce throttling ---
	lastPriceUpdate time.Time
	priceUpdateMu   sync.Mutex
}

var redisPayloadPool = sync.Pool{
	New: func() interface{} {
		return new(RedisPayload)
	},
}

func NewPumpReceiver(mtapi mtmanapi.CManagerInterface, redis *redis.Client, ctx context.Context, wg *sync.WaitGroup, platform, serverName string) *PumpReceiver {
	r := &PumpReceiver{
		mtapi:          mtapi,
		redis:          redis,
		ctx:            ctx,
		wg:             wg,
		platform:       platform,
		serverName:     serverName,
		msgQueue:       make(chan *RedisPayload, 10000),
		stopChan:       make(chan struct{}),
		pumpEventQueue: make(chan pumpEvent, 100),
		numPublishers:  runtime.NumCPU(),
	}

	// Start Redis publisher workers
	for i := 0; i < r.numPublishers; i++ {
		go r.redisPublisher(i)
	}

	// Start pump event processor goroutine
	go r.pumpEventProcessor()

	return r
}

func (r *PumpReceiver) redisPublisher(id int) {
	log.Printf("[Publisher #%d] started", id)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopChan:
			log.Printf("[Publisher #%d] shutting down", id)
			return
		case <-r.ctx.Done():
			log.Printf("[Publisher #%d] context canceled", id)
			return
		case <-ticker.C:
			r.processBatch()
		}
	}
}

func (r *PumpReceiver) processBatch() {
	const batchSize = 100
	payloads := make([]*RedisPayload, 0, batchSize)

collectLoop:
	for i := 0; i < batchSize; i++ {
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

	pipe := r.redis.Pipeline()
	for _, payload := range payloads {
		data, err := json.Marshal(payload.Message)
		if err != nil {
			log.Printf("JSON marshal error: %v", err)
			redisPayloadPool.Put(payload)
			continue
		}
		pipe.Publish(r.ctx, payload.Channel, data)
		redisPayloadPool.Put(payload)
	}

	if _, err := pipe.Exec(r.ctx); err != nil {
		log.Printf("Redis pipeline exec error: %v", err)
	}
}

// OnPump no longer spawns goroutines but queues events
func (r *PumpReceiver) OnPump(code, typ int, data, param uintptr) {
	select {
	case r.pumpEventQueue <- pumpEvent{code, typ, data, param}:
	default:
		log.Printf("Pump event queue full, dropping event %d", code)
	}
}

// Dedicated event processor goroutine
func (r *PumpReceiver) pumpEventProcessor() {
	log.Println("[PumpProcessor] started")
	for {
		select {
		case <-r.stopChan:
			log.Println("[PumpProcessor] stopped by stopChan")
			return
		case <-r.ctx.Done():
			log.Println("[PumpProcessor] stopped by context")
			return
		case evt := <-r.pumpEventQueue:
			switch evt.code {
			case mtmanapi.PUMP_START_PUMPING:
				log.Println("Start pumping at", time.Now())
			case mtmanapi.PUMP_UPDATE_SYMBOLS:
				r.handleSymbolUpdates()
			case mtmanapi.PUMP_UPDATE_ONLINE, mtmanapi.PUMP_UPDATE_TRADES:
				r.handleTradeUpdates()
			case mtmanapi.PUMP_UPDATE_BIDASK:
				// --- throttled call ---
				if r.shouldProcessPriceUpdate() {
					r.handlePriceUpdates()
				}
			case mtmanapi.PUMP_UPDATE_GROUPS:
				r.handleGroupTradeableSymbols()
			case mtmanapi.PUMP_STOP_PUMPING:
				log.Println("Stop pumping at", time.Now())
				close(r.stopChan)
			}
		}
	}
}

// --- Added method for debounce throttling ---
func (r *PumpReceiver) shouldProcessPriceUpdate() bool {
	r.priceUpdateMu.Lock()
	defer r.priceUpdateMu.Unlock()

	now := time.Now()
	if now.Sub(r.lastPriceUpdate) >= 100*time.Millisecond {
		r.lastPriceUpdate = now
		return true
	}
	return false
}

func (r *PumpReceiver) handleSymbolUpdates() {
	total := 0
	pSymbols := r.mtapi.SymbolsGetAll(&total)
	if pSymbols == nil || total == 0 {
		log.Println("Failed to get symbols or no symbols returned")
		return
	}
	defer r.mtapi.MemFree(pSymbols.Swigcptr())

	for i := 0; i < total; i++ {
		symbol := mtmanapi.ConSymbolArray_getitem(pSymbols, i)
		if symbol == nil {
			continue
		}
		symName := symbol.GetSymbol()
		if ret := r.mtapi.SymbolAdd(symName); ret != 0 {
			log.Printf("Failed to add symbol %s: code %d", symName, ret)
		}
	}
}

func (r *PumpReceiver) handlePriceUpdates() {
	const maxSymbols = 1024
	siArray := mtmanapi.New_SymbolInfoArray(maxSymbols)
	if siArray == nil {
		log.Println("Failed to allocate SymbolInfoArray")
		return
	}
	defer mtmanapi.Delete_SymbolInfoArray(siArray)

	count := r.mtapi.SymbolInfoUpdated(siArray, maxSymbols)
	if count <= 0 {
		return
	}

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
		r.enqueueRedisMessage(channel, msg)
	}
}

func (r *PumpReceiver) handleTradeUpdates() {
	nTotalOnlineGot := 0
	pOnlinesInfo := r.mtapi.OnlineGet(&nTotalOnlineGot)
	if pOnlinesInfo == nil {
		log.Println("Failed to get online info")
		return
	}
	defer r.mtapi.MemFree(pOnlinesInfo.Swigcptr())

	logins := make([]int, 0, nTotalOnlineGot)
	for i := 0; i < nTotalOnlineGot; i++ {
		online := mtmanapi.OnlineRecordArray_getitem(pOnlinesInfo, i)
		if online != nil {
			logins = append(logins, online.GetLogin())
		}
	}

	nTotalTradeGot := 0
	pTradesInfo := r.mtapi.TradesGet(&nTotalTradeGot)
	if pTradesInfo == nil {
		log.Println("Failed to get trades info")
		return
	}
	defer r.mtapi.MemFree(pTradesInfo.Swigcptr())

	tradesByLogin := make(map[int][]model.OrderDetails)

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
	}

	for _, login := range logins {
		if _, exists := tradesByLogin[login]; !exists {
			tradesByLogin[login] = []model.OrderDetails{}
		}
	}

	for login, trades := range tradesByLogin {
		channel := fmt.Sprintf("orders:%s:%s:%d", r.platform, r.serverName, login)
		msg := model.OrderMessage{
			Event: "trades",
			Type:  "snapshot",
			Data:  trades,
		}
		r.enqueueRedisMessage(channel, msg)
	}
}

func (r *PumpReceiver) handleGroupTradeableSymbols() {
	log.Println("[PumpProcessor] Updating tradeable symbols per group...")

	groups := r.getAllGroups()
	if len(groups) == 0 {
		log.Println("No groups found to update")
		return
	}

	for _, groupName := range groups {
		group := mtmanapi.NewConGroup()
		if group == nil {
			log.Printf("Failed to create ConGroup for group %s", groupName)
			continue
		}

		ret := r.mtapi.GroupRecordGet(groupName, group)
		if ret != mtmanapi.RET_OK {
			log.Printf("GroupRecordGet failed for %s: %d", groupName, ret)
			mtmanapi.DeleteConGroup(group)
			continue
		}

		var parsedGroup model.ConGroup
		parsedGroup.ParseGroup(group)
		mtmanapi.DeleteConGroup(group)

		// Collect indices of SecGroups where Show == 1 and Trade == 1
		matchingIndexSet := make(map[int]struct{})
		for idx, sec := range parsedGroup.SecGroups {
			if sec.Show == 1 && sec.Trade == 1 {
				matchingIndexSet[idx] = struct{}{}
			}
		}

		total := 0
		pSymbols := r.mtapi.SymbolsGetAll(&total)
		if pSymbols == nil || total == 0 {
			log.Printf("No symbols found for group %s", groupName)
			continue
		}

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

		r.mtapi.MemFree(pSymbols.Swigcptr())

		key := fmt.Sprintf("tradeable_symbols:%s", groupName)
		data, err := json.Marshal(symbols)
		if err != nil {
			log.Printf("JSON marshal error for group %s: %v", groupName, err)
			continue
		}

		err = r.redis.Set(r.ctx, key, data, 0).Err()
		if err != nil {
			log.Printf("Failed to save tradeable symbols for group %s in Redis: %v", groupName, err)
		} else {
			log.Printf("Tradeable symbols updated in Redis for group %s", groupName)
		}
	}
}

func (r *PumpReceiver) getAllGroups() []string {
	var total int
	pGroups := r.mtapi.GroupsGet(&total)
	if pGroups == nil || total == 0 {
		log.Println("No groups found or failed to get groups")
		return nil
	}
	defer r.mtapi.MemFree(pGroups.Swigcptr())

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

func (r *PumpReceiver) enqueueRedisMessage(channel string, message interface{}) {
	select {
	case <-r.stopChan:
		return
	case <-r.ctx.Done():
		return
	default:
		payload := redisPayloadPool.Get().(*RedisPayload)
		payload.Channel = channel
		payload.Message = message

		select {
		case r.msgQueue <- payload:
		default:
			log.Printf("Warning: message queue full, dropping message for channel %s", channel)
			redisPayloadPool.Put(payload)
		}
	}
}
