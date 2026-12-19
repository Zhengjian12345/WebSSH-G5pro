package service

import (
	"encoding/json"
	"fmt"
	"gossh/gin"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	trafficDailyDir       = "/data/kano_plugins/traffic_daily"
	trafficDailyFile      = trafficDailyDir + "/daily.json"
	trafficSampleInterval = 30 * time.Second
	trafficRetentionDays  = 400
)

// 设备时区固定为东八区，避免依赖系统 tzdata
var trafficDailyLocation = time.FixedZone("CST", 8*3600)

// TrafficDailyRecord 是某一天的累计上下行字节数
type TrafficDailyRecord struct {
	Date string `json:"date"`
	RX   uint64 `json:"rx"`
	TX   uint64 `json:"tx"`
}

type trafficDailyState struct {
	Interface  string               `json:"interface"`
	LastSample int64                `json:"last_sample"`
	LastRX     uint64               `json:"last_rx"`
	LastTX     uint64               `json:"last_tx"`
	Days       []TrafficDailyRecord `json:"days"`
}

var (
	trafficDailyMu    sync.Mutex
	trafficDailyCache *trafficDailyState
)

// InitTrafficDailyRecorder 启动独立于设备自带统计的每日流量记录器
func InitTrafficDailyRecorder() {
	go runTrafficDailyRecorder()
}

func runTrafficDailyRecorder() {
	sampleTrafficDaily()
	ticker := time.NewTicker(trafficSampleInterval)
	defer ticker.Stop()
	for range ticker.C {
		sampleTrafficDaily()
	}
}

func sampleTrafficDaily() {
	iface := detectWanInterface()
	if iface == "" {
		return
	}
	rx, tx, err := readInterfaceCounters(iface)
	if err != nil {
		return
	}
	now := time.Now().In(trafficDailyLocation)

	trafficDailyMu.Lock()
	state := loadTrafficDailyStateLocked()

	var deltaRX, deltaTX uint64
	if state.Interface == iface && state.LastSample > 0 {
		// 计数器单调递增，取两次采样差值；变小说明网卡重启或重拨，从 0 重新累计
		if rx >= state.LastRX {
			deltaRX = rx - state.LastRX
		} else {
			deltaRX = rx
		}
		if tx >= state.LastTX {
			deltaTX = tx - state.LastTX
		} else {
			deltaTX = tx
		}
	}

	state.Interface = iface
	state.LastRX = rx
	state.LastTX = tx
	state.LastSample = now.Unix()
	state.add(now.Format("2006-01-02"), deltaRX, deltaTX)
	state.prune(now)

	payload, err := json.Marshal(state)
	trafficDailyMu.Unlock()
	if err != nil {
		return
	}
	if err := os.MkdirAll(trafficDailyDir, 0755); err != nil {
		return
	}
	_ = writeAtomicFile(trafficDailyFile, payload)
}

func loadTrafficDailyStateLocked() *trafficDailyState {
	if trafficDailyCache != nil {
		return trafficDailyCache
	}
	state := &trafficDailyState{}
	if data, err := os.ReadFile(trafficDailyFile); err == nil {
		_ = json.Unmarshal(data, state)
	}
	if state.Days == nil {
		state.Days = []TrafficDailyRecord{}
	}
	trafficDailyCache = state
	return state
}

func (s *trafficDailyState) add(date string, rx, tx uint64) {
	for i := range s.Days {
		if s.Days[i].Date == date {
			s.Days[i].RX += rx
			s.Days[i].TX += tx
			return
		}
	}
	s.Days = append(s.Days, TrafficDailyRecord{Date: date, RX: rx, TX: tx})
	sort.Slice(s.Days, func(i, j int) bool { return s.Days[i].Date < s.Days[j].Date })
}

func (s *trafficDailyState) prune(now time.Time) {
	cutoff := now.AddDate(0, 0, -trafficRetentionDays).Format("2006-01-02")
	kept := s.Days[:0]
	for _, day := range s.Days {
		if day.Date >= cutoff {
			kept = append(kept, day)
		}
	}
	s.Days = kept
}

func (s *trafficDailyState) find(date string) (TrafficDailyRecord, bool) {
	for _, day := range s.Days {
		if day.Date == date {
			return day, true
		}
	}
	return TrafficDailyRecord{Date: date}, false
}

// TrafficDailyHandler GET /api/system/traffic/daily?days=30
func TrafficDailyHandler(c *gin.Context) {
	days := 30
	if raw := c.Query("days"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			days = value
		}
	}
	if days < 1 {
		days = 1
	}
	if days > 365 {
		days = 365
	}

	now := time.Now().In(trafficDailyLocation)
	today := now.Format("2006-01-02")

	trafficDailyMu.Lock()
	state := loadTrafficDailyStateLocked()
	todayRecord, _ := state.find(today)
	recent := make([]TrafficDailyRecord, 0, len(state.Days))
	for _, day := range state.Days {
		if day.Date >= now.AddDate(0, 0, -days+1).Format("2006-01-02") {
			recent = append(recent, day)
		}
	}
	iface := state.Interface
	updatedAt := state.LastSample
	trafficDailyMu.Unlock()

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"interface":  iface,
			"updated_at": updatedAt,
			"today":      todayRecord,
			"days":       recent,
		},
	})
}

// detectWanInterface 通过默认路由确定承载上网流量的网卡
func detectWanInterface() string {
	if name := defaultRouteInterfaceV4("/proc/net/route"); name != "" {
		return name
	}
	if name := defaultRouteInterfaceV6("/proc/net/ipv6_route"); name != "" {
		return name
	}
	return fallbackWanInterface("/proc/net/dev")
}

func defaultRouteInterfaceV4(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}
		if fields[1] != "00000000" || fields[7] != "00000000" {
			continue
		}
		flags, err := strconv.ParseUint(fields[3], 16, 32)
		if err != nil || flags&0x1 == 0 {
			continue
		}
		return fields[0]
	}
	return ""
}

func defaultRouteInterfaceV6(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		if strings.Trim(fields[0], "0") != "" || fields[1] != "00" {
			continue
		}
		if fields[9] == "lo" {
			continue
		}
		return fields[9]
	}
	return ""
}

func fallbackWanInterface(path string) string {
	names := listInterfaceNames(path)
	preferred := []string{"wwan", "rmnet", "usb", "ppp", "wan"}
	for _, prefix := range preferred {
		for _, name := range names {
			if name == prefix || strings.HasPrefix(name, prefix) {
				return name
			}
		}
	}
	return ""
}

func listInterfaceNames(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(string(data), "\n") {
		name, _, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if name == "" || name == "lo" || name == "Inter-|" {
			continue
		}
		names = append(names, name)
	}
	return names
}

func readInterfaceCounters(iface string) (uint64, uint64, error) {
	rx, err := readUintFile(filepath.Join("/sys/class/net", iface, "statistics", "rx_bytes"))
	if err != nil {
		return readProcNetDevCounters("/proc/net/dev", iface)
	}
	tx, err := readUintFile(filepath.Join("/sys/class/net", iface, "statistics", "tx_bytes"))
	if err != nil {
		return readProcNetDevCounters("/proc/net/dev", iface)
	}
	return rx, tx, nil
}

func readUintFile(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
}

func readProcNetDevCounters(path string, iface string) (uint64, uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		name, rest, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(name) != iface {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 9 {
			break
		}
		rx, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			break
		}
		tx, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			break
		}
		return rx, tx, nil
	}
	return 0, 0, fmt.Errorf("interface %s not found in %s", iface, path)
}
