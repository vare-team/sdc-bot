package publish

import (
	"context"
	"sync"
	"time"

	"sdc/config"
	"sdc/domain"
	"sdc/store"
	"sdc/utils"
)

// guildSource loads guilds eligible for a post. *store.Store implements it.
type guildSource interface {
	PublishCandidates(ctx context.Context) ([]store.PublishCandidate, error)
	PublishCandidate(ctx context.Context, id string) (*store.PublishCandidate, error)
	PublishCandidatesByIDs(ctx context.Context, ids []string) ([]store.PublishCandidate, error)
}

// Job posts large guilds to VK and/or Telegram.
// The backlog is loaded once at start. Later guilds arrive from GuildCreate
// and from GuildUpdate when the member count crosses the threshold.
type Job struct {
	store     guildSource
	dataFile  string
	sendEvery time.Duration
	channels  []Channel

	mu      sync.Mutex
	sent    map[string]struct{}
	queue   map[string]store.PublishCandidate
	order   []string
	sending map[string]struct{}
	pending map[string]struct{} // seen before the feed is live; flushed in one query
	live    bool

	stopCh chan struct{}
	done   chan struct{}
}

func New(st *store.Store, cfg config.Config) (*Job, error) {
	sent, err := LoadSent(cfg.PublishDataFile)
	if err != nil {
		return nil, err
	}
	client := httpClient()
	var channels []Channel
	if cfg.VKToken != "" {
		channels = append(channels, VK{Token: cfg.VKToken, OwnerID: cfg.VKChannelID, Client: client})
	}
	if cfg.TelegramToken != "" {
		channels = append(channels, Telegram{Token: cfg.TelegramToken, ChatID: cfg.TelegramChannelID, Client: client})
	}
	return &Job{
		store:     st,
		dataFile:  cfg.PublishDataFile,
		sendEvery: cfg.PublishSendEvery,
		channels:  channels,
		sent:      sent,
		queue:     map[string]store.PublishCandidate{},
		sending:   map[string]struct{}{},
		pending:   map[string]struct{}{},
		stopCh:    make(chan struct{}),
		done:      make(chan struct{}),
	}, nil
}

func (j *Job) Enabled() bool {
	return j != nil && len(j.channels) > 0
}

// Start loads the backlog once, then posts one guild per send interval.
// GuildCreate during shard startup is recorded and flushed with that load,
// so boot does not query the database once per guild.
func (j *Job) Start() {
	if !j.Enabled() {
		utils.Log("Publish: VK_TOKEN and TELEGRAM_TOKEN are empty — publisher disabled")
		close(j.done)
		return
	}
	utils.Log("Publish: enabled, sent=%d, send=%s, file=%s", len(j.sent), j.sendEvery, j.dataFile)
	go j.loop()
}

func (j *Job) Stop() {
	if j == nil {
		return
	}
	select {
	case <-j.stopCh:
	default:
		close(j.stopCh)
	}
	<-j.done
}

func (j *Job) loop() {
	defer close(j.done)
	j.activate()

	send := time.NewTicker(j.sendEvery)
	defer send.Stop()

	for {
		select {
		case <-j.stopCh:
			return
		case <-send.C:
			j.sendOnce()
		}
	}
}

// OnGuildAdded accepts a guild from GuildCreate or a member-count crossing.
// Before activate, ids are remembered and loaded in one query. After that,
// only this guild is read.
func (j *Job) OnGuildAdded(ctx context.Context, id string, members int) {
	if j == nil || !j.Enabled() || id == "" || !domain.PublishEligible(members) {
		return
	}
	j.mu.Lock()
	if !j.live {
		if !j.alreadyLocked(id) {
			if j.pending == nil {
				j.pending = map[string]struct{}{}
			}
			j.pending[id] = struct{}{}
		}
		j.mu.Unlock()
		return
	}
	if j.alreadyLocked(id) {
		j.mu.Unlock()
		return
	}
	j.mu.Unlock()
	j.enqueueFromDB(ctx, id)
}

func (j *Job) activate() {
	j.queueOnce()

	j.mu.Lock()
	ids := make([]string, 0, len(j.pending))
	for id := range j.pending {
		if !j.alreadyLocked(id) {
			ids = append(ids, id)
		}
	}
	j.pending = map[string]struct{}{}
	j.live = true
	j.mu.Unlock()

	if len(ids) == 0 {
		utils.Log("Publish: listening for new guilds, queue=%d", j.queueLen())
		return
	}
	utils.Log("Publish: flushing %d guilds seen during startup", len(ids))
	j.enqueueIDs(context.Background(), ids)
	utils.Log("Publish: listening for new guilds, queue=%d", j.queueLen())
}

func (j *Job) queueLen() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.order)
}

func (j *Job) queueOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	items, err := j.store.PublishCandidates(ctx)
	if err != nil {
		utils.Log("Publish: queue query: %v", err)
		return
	}
	added := j.enqueue(items)
	if added > 0 {
		utils.Log("Publish: queued %d, queue=%d", added, len(j.order))
	}
}

func (j *Job) enqueueFromDB(ctx context.Context, id string) {
	if j.store == nil {
		return
	}
	item, err := j.store.PublishCandidate(ctx, id)
	if err != nil {
		utils.Log("Publish: load %s: %v", id, err)
		return
	}
	if item == nil {
		return
	}
	j.enqueue([]store.PublishCandidate{*item})
}

func (j *Job) enqueueIDs(ctx context.Context, ids []string) {
	if j.store == nil || len(ids) == 0 {
		return
	}
	items, err := j.store.PublishCandidatesByIDs(ctx, ids)
	if err != nil {
		utils.Log("Publish: load guilds: %v", err)
		return
	}
	j.enqueue(items)
}

func (j *Job) alreadyLocked(id string) bool {
	if _, ok := j.sent[id]; ok {
		return true
	}
	if _, ok := j.queue[id]; ok {
		return true
	}
	_, ok := j.sending[id]
	return ok
}

func (j *Job) enqueue(items []store.PublishCandidate) int {
	j.mu.Lock()
	defer j.mu.Unlock()
	added := 0
	for _, item := range items {
		if item.ID == "" || j.alreadyLocked(item.ID) {
			continue
		}
		j.queue[item.ID] = item
		j.order = append(j.order, item.ID)
		added++
		utils.Log("Publish: queued guild %s", item.ID)
	}
	return added
}

func (j *Job) sendOnce() {
	j.mu.Lock()
	if len(j.order) == 0 {
		j.mu.Unlock()
		return
	}
	id := j.order[0]
	item := j.queue[id]
	j.order = j.order[1:]
	delete(j.queue, id)
	if j.sending == nil {
		j.sending = map[string]struct{}{}
	}
	j.sending[id] = struct{}{}
	next := "none"
	if len(j.order) > 0 {
		n := j.queue[j.order[0]]
		next = n.Name + "(" + n.ID + ")"
	}
	j.mu.Unlock()

	utils.Log("Publish: sending %s; next: %s", item.ID, next)

	message := FormatMessage(item.Name, item.Description, item.ID, item.LegacyTags)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	okN, failN := 0, 0
	for _, ch := range j.channels {
		if err := ch.Send(ctx, item, message); err != nil {
			failN++
			utils.Log("Publish: %s error: %v", ch.Name(), err)
			continue
		}
		okN++
	}
	j.mu.Lock()
	delete(j.sending, id)
	if okN == 0 && failN > 0 {
		if _, ok := j.queue[id]; !ok {
			j.order = append([]string{id}, j.order...)
			j.queue[id] = item
		}
		j.mu.Unlock()
		utils.Log("Publish: %s stays in queue after failed send", item.ID)
		return
	}
	j.sent[id] = struct{}{}
	snapshot := make(map[string]struct{}, len(j.sent))
	for sentID := range j.sent {
		snapshot[sentID] = struct{}{}
	}
	j.mu.Unlock()
	if err := SaveSent(j.dataFile, snapshot); err != nil {
		utils.Log("Publish: save %s: %v", j.dataFile, err)
	}
}
