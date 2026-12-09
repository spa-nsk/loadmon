// Команда zabbixmock — эмулятор Zabbix JSON-RPC API для локального стенда
// Loadmon: позволяет metrics_grpc собирать server_metric и мощность без
// реального Zabbix.
//
// Реализованы методы, которые реально вызывают потребители проекта:
//   - host.get    (zabbixmetrics: output hostid/host/name; zabbix: + interfaces)
//   - item.get    (метрики хостов и "Present Power Reading" для zabbixpower)
//   - history.get (значения item в окне time_from..time_till)
//   - apiinfo.version / user.login
//
// Значения генерируются от текущего времени, поэтому окно свежести
// (zabbixmetrics берёт последние 3 минуты) всегда непустое.
//
// Запуск:
//
//	go run ./tools/zabbixmock -addr 127.0.0.1:18080 -token zbx-token
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Auth    string          `json:"auth"`
	ID      any             `json:"id"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
	ID      any       `json:"id"`
}

// itemSpec описывает один эмулируемый item и генератор его значения.
type itemSpec struct {
	key   string
	name  string
	units string
	gen   func(now time.Time, seed int) float64
}

var baseItems = []itemSpec{
	{"system.cpu.util", "CPU utilization", "%", func(t time.Time, s int) float64 {
		return 30 + 12*math.Sin(float64(t.Unix())/300+float64(s)) + float64(s%5)
	}},
	{"vm.memory.util", "Memory utilization", "%", func(t time.Time, s int) float64 {
		return 55 + 8*math.Sin(float64(t.Unix())/600+float64(s))
	}},
	{"vfs.dev.read[sda,sps]", "Disk read sectors/s", "", func(t time.Time, s int) float64 {
		return 3500 + 1200*math.Sin(float64(t.Unix())/180+float64(s))
	}},
	{"vfs.dev.write[sda,sps]", "Disk write sectors/s", "", func(t time.Time, s int) float64 {
		return 1800 + 700*math.Sin(float64(t.Unix())/240+float64(s))
	}},
	{"vfs.dev.read.await[sda]", "Disk read await", "ms", func(t time.Time, s int) float64 {
		return 2.2 + 0.6*math.Sin(float64(t.Unix())/200+float64(s))
	}},
	{"vfs.dev.write.await[sda]", "Disk write await", "ms", func(t time.Time, s int) float64 {
		return 2.8 + 0.7*math.Sin(float64(t.Unix())/260+float64(s))
	}},
	{"vfs.dev.queue_size[sda]", "Disk queue size", "", func(t time.Time, s int) float64 {
		return 0.5 + 0.3*math.Sin(float64(t.Unix())/150+float64(s))
	}},
	{"net.if.in[\"eth0\",bytes]", "Network in", "Bps", func(t time.Time, s int) float64 {
		return 7_500_000 + 2_000_000*math.Sin(float64(t.Unix())/170+float64(s))
	}},
	{"net.if.out[\"eth0\",bytes]", "Network out", "Bps", func(t time.Time, s int) float64 {
		return 3_800_000 + 1_100_000*math.Sin(float64(t.Unix())/190+float64(s))
	}},
}

var powerItem = itemSpec{
	key: "hw.power.present", name: "Present Power Reading", units: "W",
	gen: func(t time.Time, s int) float64 {
		return 380 + 60*math.Sin(float64(t.Unix())/240+float64(s))
	},
}

type host struct {
	hostid int
	host   string
	name   string
	ip     string
}

type server struct {
	token     string
	hosts     []host
	byItemID  map[string]int // itemid -> индекс baseItems
	powerByID map[string]int // itemid -> индекс хоста
}

func main() {
	addr := flag.String("addr", "127.0.0.1:18080", "адрес прослушивания")
	token := flag.String("token", "zbx-token", "ожидаемый Bearer-токен (пусто — не проверять)")
	hostCount := flag.Int("hosts", 5, "сколько хостов эмулировать (если не заданы -names)")
	names := flag.String("names", "", "имена хостов через запятую (должны совпадать с ServerSprRecords.Name)")
	flag.Parse()

	if *hostCount < 1 {
		*hostCount = 1
	}
	ts := time.Now()
	_ = ts

	namesList := []string{}
	for _, n := range strings.Split(*names, ",") {
		if n = strings.TrimSpace(n); n != "" {
			namesList = append(namesList, n)
		}
	}
	if len(namesList) > 0 {
		*hostCount = len(namesList)
	}
	srv := &server{token: *token, byItemID: map[string]int{}, powerByID: map[string]int{}}
	for i := 0; i < *hostCount; i++ {
		hostName := fmt.Sprintf("mock-host-%02d", i+1)
		if i < len(namesList) {
			hostName = namesList[i]
		}
		h := host{hostid: 10001 + i, host: hostName, name: hostName, ip: fmt.Sprintf("10.99.0.%d", i+1)}
		srv.hosts = append(srv.hosts, h)
		for j := range baseItems {
			srv.byItemID[itemID(h.hostid, j)] = j
		}
		srv.powerByID[powerID(h.hostid)] = i
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api_jsonrpc.php", srv.handle)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	log.Printf("zabbixmock: http://%s/api_jsonrpc.php, хостов=%d, токен %q", *addr, len(srv.hosts), *token)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func itemID(hostid, idx int) string { return strconv.Itoa(hostid*100 + idx) }
func powerID(hostid int) string     { return strconv.Itoa(hostid*100 + 99) }

func (s *server) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if s.token != "" {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+s.token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}

	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	var resp rpcResponse
	resp.JSONRPC = "2.0"
	resp.ID = req.ID

	switch req.Method {
	case "apiinfo.version":
		resp.Result = "7.0.0"
	case "user.login":
		resp.Result = "mock-session-token"
	case "host.get":
		resp.Result = s.hostGet()
	case "item.get":
		resp.Result = s.itemGet(req.Params)
	case "history.get":
		resp.Result = s.historyGet(req.Params)
	default:
		resp.Error = &rpcError{Code: -32601, Message: "Incorrect method", Data: req.Method}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *server) hostGet() []any {
	out := make([]any, 0, len(s.hosts))
	for _, h := range s.hosts {
		out = append(out, map[string]any{
			"hostid": strconv.Itoa(h.hostid),
			"host":   h.host,
			"name":   h.name,
			"status": "0",
			"interfaces": []any{
				map[string]any{"ip": h.ip, "port": "10050", "main": "1", "type": "1"},
			},
			"groups": []any{map[string]any{"groupid": "1185", "name": "Loadmon mock"}},
		})
	}
	return out
}

func (s *server) itemGet(raw json.RawMessage) []any {
	params := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &params)
	}
	hostFilter := map[string]bool{}
	for _, key := range []string{"hostids"} {
		if ids, ok := params[key].([]any); ok {
			for _, id := range ids {
				hostFilter[fmt.Sprint(id)] = true
			}
		}
	}
	searchKey := ""
	searchName := ""
	if search, ok := params["search"].(map[string]any); ok {
		if v, ok := search["key_"].(string); ok {
			searchKey = v
		}
		if v, ok := search["name"].(string); ok {
			searchName = v
		}
	}
	// Запрос мощности: search по имени "Present Power Reading".
	wantPower := strings.Contains(strings.ToLower(searchName), "power")

	now := time.Now()
	out := make([]any, 0, len(s.hosts)*len(baseItems))
	for _, h := range s.hosts {
		if len(hostFilter) > 0 && !hostFilter[strconv.Itoa(h.hostid)] {
			continue
		}
		if wantPower {
			out = append(out, s.itemJSON(h, powerItem, powerID(h.hostid), now))
			continue
		}
		for j, spec := range baseItems {
			if searchKey != "" && !strings.Contains(spec.key, searchKey) {
				continue
			}
			out = append(out, s.itemJSON(h, spec, itemID(h.hostid, j), now))
		}
	}
	return out
}

func (s *server) itemJSON(h host, spec itemSpec, id string, now time.Time) map[string]any {
	v := spec.gen(now, h.hostid)
	return map[string]any{
		"itemid":     id,
		"hostid":     strconv.Itoa(h.hostid),
		"key_":       spec.key,
		"name":       spec.name,
		"value_type": "0",
		"units":      spec.units,
		"status":     "0",
		"state":      "0",
		"lastvalue":  strconv.FormatFloat(v, 'f', 3, 64),
		"lastclock":  strconv.FormatInt(now.Unix(), 10),
		"hosts": []any{
			map[string]any{"hostid": strconv.Itoa(h.hostid), "host": h.host, "name": h.name},
		},
	}
}

func (s *server) historyGet(raw json.RawMessage) []any {
	params := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &params)
	}
	var ids []string
	if arr, ok := params["itemids"].([]any); ok {
		for _, v := range arr {
			ids = append(ids, fmt.Sprint(v))
		}
	}
	now := time.Now()
	from := now.Add(-10 * time.Minute)
	till := now.Add(time.Minute)
	if v, ok := intParam(params["time_from"]); ok {
		from = time.Unix(v, 0)
	}
	if v, ok := intParam(params["time_till"]); ok {
		till = time.Unix(v, 0)
	}
	if from.After(now) {
		from = now.Add(-time.Minute)
	}
	if !till.After(now) {
		till = now
	}

	sort.Strings(ids)
	out := make([]any, 0, len(ids)*8)
	step := time.Minute
	for _, id := range ids {
		spec, isPower := powerItem, false
		seed := 0
		if j, ok := s.byItemID[id]; ok {
			spec = baseItems[j]
			if h := s.hostForItemID(id); h != nil {
				seed = h.hostid
			}
		} else if hi, ok := s.powerByID[id]; ok {
			isPower = true
			seed = s.hosts[hi].hostid
		} else {
			continue
		}
		_ = isPower
		for t := from; !t.After(till); t = t.Add(step) {
			out = append(out, map[string]any{
				"itemid": id,
				"clock":  strconv.FormatInt(t.Unix(), 10),
				"ns":     "0",
				"value":  strconv.FormatFloat(spec.gen(t, seed), 'f', 3, 64),
			})
		}
	}
	return out
}

func (s *server) hostForItemID(id string) *host {
	n, err := strconv.Atoi(id)
	if err != nil {
		return nil
	}
	hostid := n / 100
	for i := range s.hosts {
		if s.hosts[i].hostid == hostid {
			return &s.hosts[i]
		}
	}
	return nil
}

func intParam(v any) (int64, bool) {
	switch x := v.(type) {
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	case float64:
		return int64(x), true
	case json.Number:
		n, err := x.Int64()
		return n, err == nil
	}
	return 0, false
}
